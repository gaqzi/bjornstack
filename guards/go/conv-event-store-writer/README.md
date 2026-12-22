# conv-event-store-writer

Kind: lint + script
Status: works
Summary: only the event store and `//bs:projector` packages import the database driver

The guard that convention **v-event-store-writer** unlocks: a depguard
rule that denies the database driver outside the event store and the
packages marked `//bs:projector`, run through a script that lists the
marked packages. Convention rank 26 in "Conventions that unlock
guards", `guards/go/catalog.md`; it unlocks row `c-replay`, the
violation state-only-from-projectors only.

## The convention

Only the event store and the projectors write state: they alone import
the database driver. A projector says so in its package doc:

```go
// Package userview projects user events into the users table.
//
//bs:projector
package userview
```

## Rule enforced

- `tenets/design-for-replay.md`, violation
  **state-only-from-projectors**: current state written by the code
  that stores the event (the sign-up handler inserts the user row in
  the same transaction as "user created"), so a rebuild runs different
  code from the live path. `bad/signup` is that example.
- Stays judgment: act-only-after-stored ordering, and reactions that
  skip recorded work (the tenet's other violations).

## What it reports

`.golangci.yml`: depguard rule `state-only-from-projectors` denies
`database/sql` and `github.com/jackc/pgx` (a prefix, so `pgx/v5` too)
in every file except under a directory named `eventstore`.

`check.sh <dir>...` finds the `.go` files under the directories that
hold the line `//bs:projector`, writes a copy of `.golangci.yml` with
one `"!**/<dir>/**"` exclusion per projector directory after the
`# projectors` line, runs golangci-lint with that copy, and removes it.
Run directly, `golangci-lint run` treats every projector as a
violation, which is why the script is the entry point.

## Protocol handoff

- **Convention:** Write current state only from the event store and
  from projector packages, which alone import the database driver;
  mark each projector with `//bs:projector` in its package doc.

  ```go
  // Package userview projects user events into the users table.
  //
  //bs:projector
  package userview
  ```

- **Rule ids:**
  - c-replay: `tenets/design-for-replay.md` (all violations) § Design
    for Replay.
- **Guard covers:**
  - c-replay: violation state-only-from-projectors only: an import of
    `database/sql` or pgx outside an `eventstore` directory and the
    `//bs:projector` packages.
- **Protocol keeps:**
  - c-replay: every other violation (act-only-after-stored ordering,
    reactions that skip recorded work, and the rest); placing the
    marker (whether a package only applies events); state written
    another way (an ORM or driver off the list, a service, a file, a
    cache, or a store's exported write helper).

<!-- generated:run -->
## Run

Catalog rows: [c-replay](../catalog.md#c-not-mechanically-checkable)

```sh
$ sh check.sh bad
$ sh check.sh good
$ sh names-test.sh
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ sh check.sh bad
bad/signup/signup.go:10:2: import 'database/sql' is not allowed from list 'state-only-from-projectors': only the event store and //bs:projector packages write state (tenets/design-for-replay.md state-only-from-projectors) (depguard)
	"database/sql"
	^
bad/userview/userview.go:9:2: import 'database/sql' is not allowed from list 'state-only-from-projectors': only the event store and //bs:projector packages write state (tenets/design-for-replay.md state-only-from-projectors) (depguard)
	"database/sql"
	^
2 issues:
* depguard: 2
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ sh check.sh good
projector: good/userview
0 issues.
(exit status 0)
```

```
$ sh names-test.sh
ok a projector directory with only allowed characters is excluded
ok a space in a projector directory exits 2
ok a backslash-r in a projector directory exits 2
ok a name that adds an exclusion through a quote exits 2
ok a newline in a projector directory exits 2
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/eventstore/eventstore.go

```go
// Package eventstore appends events. It is the one package besides the
// projectors that writes to the database.
package eventstore

import (
	"context"
	"database/sql"
	"fmt"
)

// Event is one stored fact.
type Event struct {
	Stream string
	Type   string
	Data   []byte
}

// Store appends events to the events table.
type Store struct{ db *sql.DB }

// New returns a Store over db.
func New(db *sql.DB) *Store { return &Store{db: db} }

// Append stores e.
func (s *Store) Append(ctx context.Context, e Event) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO events (stream, type, data) VALUES ($1, $2, $3)`, e.Stream, e.Type, e.Data); err != nil {
		return fmt.Errorf("append %s to %s: %w", e.Type, e.Stream, err)
	}
	return nil
}
```

### bad/signup/signup.go

```go
// Package signup registers users. Breaks v-event-store-writer
// (guards/go/catalog.md, "Conventions that unlock guards"; row
// c-replay, violation state-only-from-projectors): the handler inserts
// the user row itself, in the transaction that stores the event, so a
// rebuild from events runs different code from the live path.
package signup

import (
	"context"
	"database/sql"
	"fmt"
)

// Handler signs users up.
type Handler struct{ db *sql.DB }

// New returns a Handler over db.
func New(db *sql.DB) *Handler { return &Handler{db: db} }

// SignUp stores "user created" and writes the users row.
func (h *Handler) SignUp(ctx context.Context, email string) (err error) {
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("sign up %s: %w", email, err)
	}
	defer func() {
		if err != nil {
			err = fmt.Errorf("sign up %s: %w", email, err)
			_ = tx.Rollback() // the first error is the one to report
		}
	}()
	if _, err = tx.ExecContext(ctx, `INSERT INTO events (stream, type, data) VALUES ($1, 'user-created', $2)`, "user-"+email, email); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO users (email) VALUES ($1)`, email); err != nil {
		return err
	}
	return tx.Commit()
}
```

### bad/userview/userview.go

```go
// Package userview projects user events into the users table. Breaks
// v-event-store-writer (guards/go/catalog.md, "Conventions that
// unlock guards"; row c-replay): it imports the driver with no
// //bs:projector marker, so nothing records it as a projector.
package userview

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-event-store-writer/bad/eventstore"
)

// Projector writes the users table from events.
type Projector struct{ db *sql.DB }

// New returns a Projector over db.
func New(db *sql.DB) *Projector { return &Projector{db: db} }

// Apply writes the state e implies.
func (p *Projector) Apply(ctx context.Context, e eventstore.Event) error {
	if e.Type != "user-created" {
		return nil
	}
	if _, err := p.db.ExecContext(ctx, `INSERT INTO users (email) VALUES ($1)`, string(e.Data)); err != nil {
		return fmt.Errorf("project %s: %w", e.Type, err)
	}
	return nil
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/eventstore/eventstore.go

```go
// Package eventstore appends events. It is the one package besides the
// projectors that writes to the database.
package eventstore

import (
	"context"
	"database/sql"
	"fmt"
)

// Event is one stored fact.
type Event struct {
	Stream string
	Type   string
	Data   []byte
}

// Store appends events to the events table.
type Store struct{ db *sql.DB }

// New returns a Store over db.
func New(db *sql.DB) *Store { return &Store{db: db} }

// Append stores e.
func (s *Store) Append(ctx context.Context, e Event) error {
	if _, err := s.db.ExecContext(ctx, `INSERT INTO events (stream, type, data) VALUES ($1, $2, $3)`, e.Stream, e.Type, e.Data); err != nil {
		return fmt.Errorf("append %s to %s: %w", e.Type, e.Stream, err)
	}
	return nil
}
```

### good/signup/signup.go

```go
// Package signup registers users by storing an event; the users table
// is the projector's.
package signup

import (
	"context"
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-event-store-writer/good/eventstore"
)

// Handler signs users up.
type Handler struct{ store *eventstore.Store }

// New returns a Handler storing to store.
func New(store *eventstore.Store) *Handler { return &Handler{store: store} }

// SignUp stores "user created" for email.
func (h *Handler) SignUp(ctx context.Context, email string) error {
	if err := h.store.Append(ctx, eventstore.Event{Stream: "user-" + email, Type: "user-created", Data: []byte(email)}); err != nil {
		return fmt.Errorf("sign up %s: %w", email, err)
	}
	return nil
}
```

### good/userview/userview.go

```go
// Package userview projects user events into the users table.
//
//bs:projector
package userview

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/gaqzi/bjornstack/guards/go/conv-event-store-writer/good/eventstore"
)

// Projector writes the users table from events.
type Projector struct{ db *sql.DB }

// New returns a Projector over db.
func New(db *sql.DB) *Projector { return &Projector{db: db} }

// Apply writes the state e implies.
func (p *Projector) Apply(ctx context.Context, e eventstore.Event) error {
	if e.Type != "user-created" {
		return nil
	}
	if _, err := p.db.ExecContext(ctx, `INSERT INTO users (email) VALUES ($1)`, string(e.Data)); err != nil {
		return fmt.Errorf("project %s: %w", e.Type, err)
	}
	return nil
}
```
<!-- /generated:code-good -->

## Run notes

`bad/signup` writes the users row beside the event; `bad/userview` is a
real projector with no marker.

`golangci-lint run ./good/...` without the script reports
`good/userview/userview.go:8:2: import 'database/sql' is not allowed
...`, exit 1: the generated exclusion is what lets the marked projector
through.

The script passes `--allow-parallel-runners` because other
golangci-lint runs shared this machine's lock while it was built
("Error: parallel golangci-lint is running", exit 3).

## False positives and negatives

From reading the rule and script, not from runs:

- False negative: the marker is self-declared. Marking `signup`
  `//bs:projector` silences the report; whether a package really only
  applies events stays judgment, made when the marker is placed and seen
  in review.
- False negative: a write through another path passes: an ORM or a
  driver not in the deny list, an HTTP call to a service that stores
  state, a file, or a cache. The list has to name every way the system
  stores state.
- False negative: a package that imports a projector's or the store's
  exported "write" helper writes state without importing the driver.
- False positive: a read-only query package (a report that only reads)
  imports `database/sql` and is reported; it needs its own exclusion or
  a marker that means something other than projector.
- Any directory named `eventstore`, at any depth, is exempt, and a
  `//bs:projector` line anywhere in a file (not only in the package
  doc) marks its directory.

## Cost and conflict

Cost: high; the architecture must already be event-sourced, with one
store package and projectors as packages of their own. Conflict, left
for the owner: none in text, but tension with
`tenets/earned-abstraction.md` (Rationale, Cross-references, Design for
Replay): "each system writes the specific events, table and loop it
needs; a shared bus is extracted only after about three have been
written by hand". The convention assumes one store package per system
that every writer goes through, an abstraction the tenet wants earned
first; a system still writing its first events by hand has no
`eventstore` package to exempt.

## Tried / didn't work

- No approach failed outright. depguard has no way to read a marker
  in a package, so the marker list has to be turned into file globs
  before depguard runs; the script generates them rather than having a
  maintained list in `.golangci.yml` drift from the markers.
