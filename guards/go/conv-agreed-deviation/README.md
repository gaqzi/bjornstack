# conv-agreed-deviation

Kind: tool
Status: works
Summary: a deviating nolint names an agreement entry in .bjornstack/conventions.md

The guard that convention **v-agreed-deviation** unlocks: a Go tool, the
`agreed-deviation` subcommand of `bs-guards-go`, that fails a deviating
nolint with no agreement, or one whose agreement the project's
`.bjornstack/conventions.md` does not record. Convention rank 24 in
"Conventions that unlock guards", `guards/go/catalog.md`; it unlocks row
`c-pbp-review`, the half "a reference exists". `agreeddeviation/` holds
the scanning and the rule as functions with unit tests;
`cmd/bs-guards-go/agreed_deviation.go` reads the files.

## The convention

A nolint that deviates from a rule (not one of the rule's own allowed
cases, such as errcheck's `_` that cannot fail) names an agreement, a
lowercase name of words joined by hyphens, in its reason. The project
records the agreement in `.bjornstack/conventions.md` as a `deviation`
entry with the fixed fields of conv-conventions-record:

```go
Unset Status = iota //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
```

```
- deviation: enum-zero-unset
  packages: .
  why: zero is the unset state, so the enum starts at zero
  trigger: a state that needs a default other than unset
  review-by: 2099-01-01
```

## Rule enforced

- `tenets/practicality-beats-purity.md`, violation
  **self-approved-deviation**: documenting the tradeoff but skipping
  peer review, so the exception was never stress-tested by someone who
  could push back. The tool checks that a reference to an agreement
  exists and the record holds it; whether the agreement stress-tested
  the deviation stays judgment.

## What it reports

`bs-guards-go agreed-deviation [dir]` reads the `.go` files under `dir`
(skipping directories that start with a dot, `vendor` and
`node_modules`) for `//nolint:<list>` comments, and
`<dir>/.bjornstack/conventions.md` for its `- deviation: <name>`
entries. A missing record counts as no entries. A nolint fails when:

- its reason has no `(agreed <name>)`, or the name is not lowercase
  words joined by hyphens (`Set_Once` counts as no agreement);
- the record has no `- deviation: <name>` entry for the name.

A nolint naming only errcheck is the rule's own allowed case and is
left alone. A nolint with no linter list is left to a-nolint-reason
(`guards/nolint-reason`, nolintlint's `require-explanation`). Exit 0
when clean, 1 when a nolint is reported, 2 when the record or a file
cannot be read. `bs-guards-go check` and `ci` run it.

The entry's own fields and review date are checked by
conv-conventions-record, which accepts `deviation` as a kind.

## Protocol handoff

- **Convention:** When a nolint deviates from a rule, rather than
  taking one of the rule's own allowed cases, name in its reason the
  agreement a second person gave, as `(agreed <name>)`, and record it
  in `.bjornstack/conventions.md` as a `- deviation: <name>` entry once
  agreed.

  ```go
  Unset Status = iota //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
  ```

- **Rule ids:**
  - c-pbp-review: `tenets/practicality-beats-purity.md`
    self-approved-deviation § Practicality Beats Purity.
- **Guard covers:**
  - c-pbp-review: a nolint for any linter but errcheck with no
    `(agreed <name>)`, or naming an agreement the record has no
    `- deviation: <name>` entry for.
- **Protocol keeps:**
  - c-pbp-review: whether the agreement stress-tested the deviation
    (an entry anyone added passes, the author included); a nolint with
    no linter list, left to a-nolint-reason.

<!-- generated:run -->
## Run

Catalog rows: [c-pbp-review](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./agreeddeviation/...
$ go build -o bin/bs-guards-go ../cmd/bs-guards-go
$ bin/bs-guards-go agreed-deviation bad
$ bin/bs-guards-go agreed-deviation good
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/bs-guards-go agreed-deviation bad
bad/status.go:12: nolint:enumstart deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)
bad/status.go:17: nolint:gochecknoglobals names agreement set-once, which .bjornstack/conventions.md has no "- deviation: set-once" entry for (c-pbp-review)
bad/status.go:21: nolint:gochecknoglobals deviates from a rule with no (agreed <name>) in its reason (c-pbp-review)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./agreeddeviation/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-agreed-deviation/agreeddeviation
(exit status 0)
```

```
$ bin/bs-guards-go agreed-deviation good
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/.bjornstack/conventions.md

```md
# Conventions

Breaks c-pbp-review (v-agreed-deviation) only by what it lacks: the
agreement that status.go's nolint names, set-once, is not here.

- deviation: cache-read-mostly
  packages: .
  why: a read-mostly cache that is filled once
  trigger: a second writer of the cache
  review-by: 2099-01-01
```

### bad/status.go

```go
// Package bad breaks v-agreed-deviation (guards/go/catalog.md,
// "Conventions that unlock guards"; row c-pbp-review).
package bad

import "bytes"

// Status is an order's state.
type Status int

// Breaks c-pbp-review: a deviation with a reason but no agreement.
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state
	Placed
)

// Breaks c-pbp-review: the record has no "- deviation: set-once" entry.
var cache = map[string]Status{} //nolint:gochecknoglobals // read-mostly cache (agreed set-once)

// Breaks c-pbp-review: the name is not lowercase words joined by
// hyphens, so it counts as no agreement.
var registry = map[string]string{} //nolint:gochecknoglobals // set once in init (agreed Set_Once)

// Render writes s; the errcheck nolint is the rule's own allowed case,
// not a deviation, so it needs only a reason.
func Render(s Status) string {
	var b bytes.Buffer
	b.WriteString(registry[cache["x"].String()]) //nolint:errcheck // bytes.Buffer.WriteString never fails
	return b.String()
}

// String names the status.
func (s Status) String() string {
	if s == Placed {
		return "placed"
	}
	return "unset"
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/.bjornstack/conventions.md

```md
# Conventions

Passes c-pbp-review (v-agreed-deviation): the deviation that
status.go's nolint names is recorded here.

- deviation: enum-zero-unset
  packages: .
  why: zero is the unset state, so the enum starts at zero
  trigger: a state that needs a default other than unset
  review-by: 2099-01-01
```

### good/status.go

```go
// Package good follows v-agreed-deviation: its one deviation names an
// agreement that .bjornstack/conventions.md records.
package good

import "bytes"

// Status is an order's state.
type Status int

// The states an order moves through.
const (
	Unset Status = iota //nolint:enumstart // zero is the unset state (agreed enum-zero-unset)
	Placed
)

// Render writes s. errcheck already leaves bytes.Buffer writes alone,
// so the call needs no nolint.
func Render(s Status) string {
	var b bytes.Buffer
	b.WriteString(s.String())
	return b.String()
}

// String names the status.
func (s Status) String() string {
	if s == Placed {
		return "placed"
	}
	return "unset"
}
```
<!-- /generated:code-good -->

## Run notes

`bad/status.go:26`, `//nolint:errcheck // bytes.Buffer.WriteString
never fails`, is errcheck's allowed case and is not reported.

## False positives and negatives

- False negative: any `deviation` entry satisfies the check, whatever
  it says and whoever added it, the author included.
- False negative: a nolint for errcheck needs no agreement, whatever
  the reason.
- False negative: a `//nolint` with no linter list (`//nolint // why`)
  is not read; nolintlint's `require-specific` (a-nolint-reason) fails
  it first.
- False positive: a nolint for a linter nobody meant as a deviation
  needs an agreement too, since every linter but errcheck counts.

## Cost and conflict

Cost: low, an entry per deviation in a file the project keeps anyway.
Conflict: none; it is heavier than `languages/go.md` **err-check**
("Go pitfalls") asks for its allowed case, "with a comment saying
why", which is why errcheck is left out.

## Tried / didn't work

- The first version was a shell script reading closed beads with `bd`
  and `jq`. It needed a beads database in CI, and read a database
  outage as a missing bead until it told the two apart. Recording the
  agreement in the conventions file drops both dependencies.
