# conv-bb-real-infra

Kind: tool + lint
Status: partial: the TestMain half fits only services whose black-box tests need infrastructure; `good/test/orders` needs Docker and is only vetted
Summary: black-box tests start real infrastructure in TestMain, never an in-memory fake

The guard that convention **v-bb-real-infra** unlocks: rank 17 under
"Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-bb-infra-real`.
Result: **works** on its examples; the TestMain half is only right for
a service whose black-box tests need infrastructure (see the
measurement below). Mechanism, as the catalog names: `depguard` under
`**/test/**` (the setup of `guards/depguard`), plus a check that a
`test/` package's `TestMain` starts something through testcontainers-go,
written in Go (`infracheck/` is a pure function over the package's
source with unit tests; `cmd/bb-real-infra/` walks the tree) rather than
shell, since it parses Go.

## The convention

Black-box infrastructure starts in `TestMain` through testcontainers-go
or its compose module only, and `test/` imports no in-process imitation.

## Rule enforced

- `languages/go.md`, rule **tool-bb-infra**, under `## Tooling`:
  black-box tests start the service's own infrastructure for real,
  with testcontainers-go or docker-compose.
- `languages/go.md`, rule **bb-infra**, under `### Black-box tests`:
  shared infrastructure starts once per test package, in `TestMain` (or
  a testify suite's `SetupSuite`).

## What it reports

- depguard rule `bb-real-infra` (`.golangci.yml`): a file under any
  `test/` directory importing a listed imitation: miniredis, go-sqlmock,
  go-sqlite3, modernc sqlite, ramsql, go-mysql-server's memory engine,
  gofakes3, the Pub/Sub `pstest` fake. The list is the judgment the
  convention leaves.
- `cmd/bb-real-infra <root>`: each directory below `<root>/test/` with
  `_test.go` files (skipping `testdata`, `vendor` and dot directories)
  that has no `TestMain`, or whose `TestMain` neither uses a name
  imported from `github.com/testcontainers/testcontainers-go` (any
  module below it, compose included) nor calls a function of the
  package that does, through any depth of calls.

| File | Reported by | Shows |
|---|---|---|
| `bad/test/cache/main_test.go` | both | TestMain starts miniredis in-process |
| `bad/test/orders/orders_test.go` | both | sqlmock, and no TestMain |
| `good/test/orders/main_test.go` | - | TestMain starts Postgres through a helper that calls the testcontainers postgres module |

## Protocol handoff

- **Convention:** Start black-box infrastructure in `TestMain` through
  testcontainers-go or its compose module only. Import no in-process
  imitation (an in-memory database, miniredis, sqlmock) under `test/`.

  ```go
  func TestMain(m *testing.M) {
  	pg, err := postgres.Run(ctx, "postgres:17")
  	...
  	os.Exit(m.Run())
  }
  ```

- **Rule ids:**
  - c-bb-infra-real: `languages/go.md` tool-bb-infra § Tooling;
    `languages/go.md` bb-infra § Pattern mappings > Black-box tests.
- **Guard covers:**
  - c-bb-infra-real: a file under `test/` importing a listed imitation
    (depguard); a black-box package under the root `test/` with no
    `TestMain`, or whose `TestMain` reaches no testcontainers-go call
    through functions of its own package.
- **Protocol keeps:**
  - c-bb-infra-real: the imitation deny list; whether the containers
    started are the real dependency (any testcontainers call passes,
    and an imitation off the list is not seen); a black-box package
    that needs no infrastructure, which the guard reports (C6), and a
    suite starting it in `SetupSuite`, which go.md allows; compose run
    through `os/exec`, which the convention does not take.

<!-- generated:run -->
## Run

Catalog rows: [c-bb-infra-real](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./infracheck/...
$ go build -o bin/bb-real-infra ./cmd/bb-real-infra
$ bin/bb-real-infra bad
$ bin/bb-real-infra good
$ golangci-lint run --allow-parallel-runners ./bad/...
$ golangci-lint run --allow-parallel-runners ./good/...
$ go vet ./good/...
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/bb-real-infra bad
bad/test/cache/main_test.go:16: TestMain starts no infrastructure through testcontainers-go or its compose module (c-bb-infra-real, languages/go.md tool-bb-infra)
bad/test/orders/orders_test.go: black-box test package has no TestMain; start its infrastructure there with testcontainers-go (c-bb-infra-real, languages/go.md bb-infra)
(exit status 1)
```

```
$ golangci-lint run --allow-parallel-runners ./bad/...
bad/test/cache/main_test.go:11:2: import 'github.com/alicebob/miniredis/v2' is not allowed from list 'bb-real-infra': start Redis with testcontainers-go (go.md tool-bb-infra) (depguard)
	"github.com/alicebob/miniredis/v2"
	^
bad/test/orders/orders_test.go:10:2: import 'github.com/DATA-DOG/go-sqlmock' is not allowed from list 'bb-real-infra': start the database with testcontainers-go (go.md tool-bb-infra) (depguard)
	"github.com/DATA-DOG/go-sqlmock"
	^
2 issues:
* depguard: 2
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./infracheck/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck
(exit status 0)
```

```
$ bin/bb-real-infra good
(exit status 0)
```

```
$ golangci-lint run --allow-parallel-runners ./good/...
0 issues.
(exit status 0)
```

```
$ go vet ./good/...
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/test/cache/cache_test.go

```go
package cache_test

import "testing"

func TestCache_Starts(t *testing.T) {
	t.Log(redisAddr)
}
```

### bad/test/cache/main_test.go

```go
// Breaks c-bb-infra-real (guards/go/catalog.md, v-bb-real-infra):
// the black-box suite imports an in-process imitation (depguard rule
// bb-real-infra), and TestMain starts nothing through testcontainers-go
// (cmd/bb-real-infra). Source: languages/go.md tool-bb-infra, bb-infra.
package cache_test

import (
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
)

var redisAddr string

func TestMain(m *testing.M) {
	srv, err := miniredis.Run()
	if err != nil {
		panic(err)
	}
	redisAddr = srv.Addr()
	code := m.Run()
	srv.Close()
	os.Exit(code)
}
```

### bad/test/orders/orders_test.go

```go
// Breaks c-bb-infra-real (guards/go/catalog.md, v-bb-real-infra):
// a mocked database driver in a black-box suite (depguard rule
// bb-real-infra), and no TestMain at all (cmd/bb-real-infra).
// Source: languages/go.md tool-bb-infra, bb-infra.
package orders_test

import (
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOrders_List(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
}
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/test/orders/main_test.go

```go
// Passes c-bb-infra-real (v-bb-real-infra): TestMain starts the
// service's own database for real, once per package, through a helper
// that calls testcontainers-go. Source: languages/go.md tool-bb-infra,
// bb-infra.

package orders_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var dsn string

func TestMain(m *testing.M) {
	ctx := context.Background()
	pg, stop, err := startPostgres(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	dsn = pg
	code := m.Run()
	if err := stop(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(code)
}

func startPostgres(ctx context.Context) (string, func() error, error) {
	ctr, err := postgres.Run(ctx, "postgres:17", postgres.BasicWaitStrategies())
	if err != nil {
		return "", nil, fmt.Errorf("start postgres: %w", err)
	}
	stop := func() error { return ctr.Terminate(ctx) }
	conn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return "", nil, fmt.Errorf("read the postgres address: %w", errors.Join(err, stop()))
	}
	return conn, stop, nil
}
```

### good/test/orders/orders_test.go

```go
// The order rules are unit tested where they live. This file keeps
// only the check that a black-box test reaches the database TestMain
// started, which no unit test can see.

package orders_test

import "testing"

func TestOrders_Started(t *testing.T) {
	t.Parallel()
	t.Log(dsn)
}
```
<!-- /generated:code-good -->

## Run notes

On `good/`: `bb-real-infra` prints nothing, exit 0; golangci-lint
prints `0 issues.`, exit 0. The good tests were compiled (`go vet
./...`) but not run: they need Docker.

`go test ./infracheck/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck`.

## Measured on real modules

`bb-real-infra` over every module in the local module cache with a
root `test/` directory: 5 modules, 9 packages reported (golangci-lint
v1 and v2, 4 each; revive, 1), all "no TestMain". Every one is a
false positive: these are linters whose black-box tests run the binary
and need no infrastructure at all. A first run that took any directory
named `test` anywhere also reported logrus's `hooks/test` (a helper
package named `test`) and `x/crypto/ssh/test`; the check now takes the
root `test/` path only (bs-o3yj's black-box path).

## Known false positives and negatives

- False positive: a black-box package that needs no infrastructure (a
  CLI tool, a library's end-to-end tests) fails for having no
  `TestMain`, as all nine real-module hits did. A project with no
  infrastructure runs only the depguard half.
- False positive: a testify suite that starts infrastructure in
  `SetupSuite`, which go.md bb-infra also allows, fails, since only
  `TestMain` is read.
- False negative: a testcontainers call anywhere TestMain reaches
  passes, even one that starts something unrelated while the real
  dependency is faked by a package not on the deny list.
- False positive: a TestMain that starts infrastructure through a
  helper in another package (`infra.Start(ctx)` from `test/infra`) is
  reported; only functions of the same package are followed.
- False positive: docker-compose run through `os/exec` is reported,
  though go.md tool-bb-infra allows docker-compose; the convention
  takes the compose module only.

## Tried / didn't work

- `go mod tidy` and `go vet` first failed with "disk quota exceeded"
  writing to `/tmp`: testcontainers-go pulls in the Docker client and
  its build filled the quota. `GOTMPDIR` set to a directory in `$HOME`
  fixed it; nothing in the example depends on it.
- Taking any `test` path segment as black-box (as the depguard `files`
  glob does) reported helper packages named `test` in real modules;
  see the measurement above.
