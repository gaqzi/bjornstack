# conv-cover-script

The guard that convention **v-cover-script** unlocks: rank 13 under
"Conventions that unlock guards" in `docs/guards/go-catalog.md`
(branch `guards/catalog-conventions`), catalog row `c-tool-coverage`.
Result: **works**. Mechanism: a `check.sh` (the catalog's "grep in
CI"), in the shape of `guards/cmd-layout`'s.

## The convention

Coverage runs through one script, `script/cover`, that holds the
flags. Nothing else passes a coverage flag to `go test`.

## Rule enforced

- `languages/go.md`, rule **tool-coverage**, under `## Tooling`: code
  that only other packages' tests exercise, black-box tests among them,
  needs `-coverpkg=./...`; a coverage run of parallel tests without
  `-race` passes `-covermode=atomic`.

## What it reports

`check.sh <root>` reads CI config and scripts under the root
(`.github/workflows/*`, `.gitlab-ci.yml`, `.circleci/*`, `Makefile`,
`*.mk`, `justfile`, `Taskfile.y*ml`, `script/*`, `scripts/*`, `*.sh`),
joins backslash-continued lines, and finds each `go test` command:

- outside `script/cover`, one with `-cover`, `-coverprofile`,
  `-coverpkg` or `-covermode` fails, even when its flags are right:
  the convention is that the flags live in one place;
- in `script/cover`, one without `-coverpkg=./...`, or without
  `-covermode=atomic` when it has no `-race`, fails.

| File | Row | Shows |
|---|---|---|
| `bad/.github/workflows/ci.yml` | c-tool-coverage | `-coverprofile` in CI, no `-coverpkg` |
| `bad/Makefile` | c-tool-coverage | correct flags, but outside the script, split over two lines |
| `bad/script/cover` | c-tool-coverage | the script lacks `-coverpkg` and `-covermode=atomic` |
| `good/.github/workflows/ci.yml` | - | calls `script/cover`; the plain test run has no coverage flag |
| `good/script/cover` | - | the one script, with the flags |
| `good/price`, `good/test` | - | a package only a black-box test reaches |

## Protocol handoff

- **Convention:** Run coverage only through `script/cover`, which holds
  the coverage flags; no other CI config, Makefile or script passes a
  coverage flag to `go test`.

  ```sh
  # script/cover
  go test -coverpkg=./... -covermode=atomic -coverprofile=cover.out ./...
  ```

- **Rule ids:**
  - c-tool-coverage: `languages/go.md` tool-coverage § Tooling.
- **Guard covers:**
  - c-tool-coverage: a `go test` with a coverage flag outside
    `script/cover`, in the CI config and script files it reads; in
    `script/cover`, a `go test` without `-coverpkg=./...`, or without
    `-covermode=atomic` when it has no `-race`.
- **Protocol keeps:**
  - c-tool-coverage: coverage runs the guard cannot see: through
    another runner (`gotestsum`), flags in a variable, or files outside
    its list (a `ci/` directory, a `magefile.go`).

## Commands

From this directory:

```sh
./check.sh bad
./check.sh good
```

Output on `bad/` (verbatim, exit 1):

```
.github/workflows/ci.yml:11: coverage flags outside script/cover; run script/cover instead (c-tool-coverage, languages/go.md tool-coverage)
Makefile:5: coverage flags outside script/cover; run script/cover instead (c-tool-coverage, languages/go.md tool-coverage)
script/cover:5: go test without -coverpkg=./...; code only other packages' tests reach shows as uncovered (c-tool-coverage, languages/go.md tool-coverage)
script/cover:5: go test without -covermode=atomic or -race; parallel tests race on the counters (c-tool-coverage, languages/go.md tool-coverage)
```

Output on `good/`: nothing, exit 0.

Why the flag matters, on `good/` (verbatim): plain `-cover` reports
the black-box-only package as uncovered,

```
$ go test -cover ./good/...
	example.com/guards/conv-cover-script/good/price		coverage: 0.0% of statements
ok  	example.com/guards/conv-cover-script/good/test	0.008s	coverage: [no statements]
```

and the script counts it:

```
$ good/script/cover ./good/...
	example.com/guards/conv-cover-script/good/price		coverage: 0.0% of statements
ok  	example.com/guards/conv-cover-script/good/test	0.006s	coverage: 100.0% of statements in ./...
```

## Measured on real modules

`check.sh` over the 206 modules in the local module cache that have
`.github/workflows` or a `Makefile`: 112 lines in 84 modules flagged,
none of them a comment or a non-command mention. None has adopted the
convention, so every hit is a coverage run outside `script/cover`; 18
of the 112 already pass `-coverpkg`, and would be flagged only for
where they live.

## Known false positives and negatives

- False positive of the underlying rule, not of the convention: a
  one-package module needs no `-coverpkg`, but under the convention
  its coverage still goes through `script/cover`.
- False negative: a coverage run through another runner
  (`gotestsum -- -coverprofile=...`, `go tool test2json`), or through a
  variable (`go test $COVERFLAGS ./...`), is not seen.
- False negative: files outside the list (a `ci/` directory of YAML, a
  `magefile.go`) are not read.
- False negative: `script/cover` passing `-coverpkg` for a narrower
  pattern (`-coverpkg=./internal/...`) is flagged as missing
  `./...`, which is right under go.md; one passing `-coverpkg=./...`
  in a variable is flagged although it is correct (false positive).
- A missing `script/cover` is not reported: a project with no coverage
  run passes.

## Tried / didn't work

- A first idea, checking only for a missing `-coverpkg` anywhere (the
  catalog's convention text), leaves the Makefile in `bad/` passing:
  its flags are right, yet the convention's point, one place for the
  flags, is broken. The check flags any coverage flag outside the
  script instead, which is the row's wording ("outside the one
  coverage script").
