# conv-conventions-record

Kind: tool
Status: partial: `b-old-forms-sync` is not built
Summary: `.bjornstack/conventions.md` entries are well formed and not past review

The guard that convention **v-conventions-record** unlocks: rank 16
under "Conventions that unlock guards" in `guards/go/catalog.md`
(branch `guards/catalog-conventions`), catalog row
`c-old-forms-review`. Result: **works** for that row; the second row
the convention feeds, `b-old-forms-sync`, is not built here (see
below). Mechanism: the catalog's "CI script", written in Go
(`record/` holds the parsing and the date rule as one pure function
with unit tests, `cmd/conventions-record/` reads the files), since the
parsing needs unit tests a shell script would not get.

## The convention

Each `.bjornstack/conventions.md` entry is a top-level list item with
fixed fields, one per line, indented:

```
- old-form: encoding/json v1
  packages: internal/billing
  why: v2 changes wire output
  trigger: a full pass over the billing API
  review-by: 2027-06-01
```

The kind is `old-form` (`strategies/recorded-old-forms.md`),
`exception` (a local exception a `languages/go.md` rule names, such as
layout-cmd's root `main`) or `deviation` (a nolint the project agreed
to, which conv-agreed-deviation reads). `packages`, `why`, `trigger` and
`review-by` (YYYY-MM-DD) are required, once each. Headings and prose
outside list items are left alone; a blank line ends an entry.

## Rule enforced

- `strategies/recorded-old-forms.md`, step 3
  **review-record-periodically**: go through the record and raise each
  entry whose trigger has fired. Under the convention, an entry whose
  `review-by` date has passed fails CI, which makes the review happen.
- `strategies/recorded-old-forms.md`, step 1
  **keep-conventions-record**: each entry says what the code uses, why,
  and what would trigger the move; the format makes those fields
  required.

## What it reports

- an entry past its `review-by` date (a date equal to today passes);
- a missing, empty, unknown or repeated field; a `review-by` that is not
  a date; a line inside an entry that is not `<field>: <value>`;
- a list item of a kind other than `old-form`, `exception` or `deviation`, or with no
  subject.

## Protocol handoff

- **Convention:** Write each `.bjornstack/conventions.md` entry as a
  top-level `old-form` or `exception` list item with the fields
  `packages`, `why`, `trigger` and `review-by` (YYYY-MM-DD), one per
  line. When an entry's review date passes, review it, then move the
  date or migrate and remove the entry.

  ```
  - old-form: encoding/json v1
    packages: internal/billing
    why: v2 changes wire output
    trigger: a full pass over the billing API
    review-by: 2027-06-01
  ```

- **Rule ids:**
  - c-old-forms-review: `strategies/recorded-old-forms.md`
    review-record-periodically § Recorded Old Forms.
- **Guard covers:**
  - c-old-forms-review: an entry past its `review-by` date fails CI;
    so does an entry missing a field, with a field twice or unknown, or
    not in the format, which also holds the what, why and trigger that
    keep-conventions-record asks each entry to say.
- **Protocol keeps:**
  - c-old-forms-review: the review itself (a date moved forward with no
    review passes); whether `packages` names the real packages, which
    b-old-forms-sync would check and is not built.

<!-- generated:run -->
## Run

Catalog rows: [c-old-forms-review](../catalog.md#c-not-mechanically-checkable)

```sh
$ go test ./record/...
$ go build -o bin/conventions-record ./cmd/conventions-record
$ bin/conventions-record -today 2026-12-15 bad/.bjornstack/conventions.md
$ bin/conventions-record -today 2026-12-15 good/.bjornstack/conventions.md
```
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

```
$ bin/conventions-record -today 2026-12-15 bad/.bjornstack/conventions.md
bad/.bjornstack/conventions.md:13: old-form "encoding/json v1" was due for review on 2026-06-01; review it, then move the date or migrate and remove the entry (c-old-forms-review, strategies/recorded-old-forms.md)
bad/.bjornstack/conventions.md:15: old-form entry has no packages field (c-old-forms-review, strategies/recorded-old-forms.md)
bad/.bjornstack/conventions.md:15: old-form entry has no review-by field (c-old-forms-review, strategies/recorded-old-forms.md)
bad/.bjornstack/conventions.md:19: entry does not start with "- old-form: <subject>", "- exception: <subject>" or "- deviation: <subject>" (c-old-forms-review, strategies/recorded-old-forms.md)
(exit status 1)
```
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

```
$ go test ./record/...
ok  	github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record
(exit status 0)
```

```
$ bin/conventions-record -today 2026-12-15 good/.bjornstack/conventions.md
(exit status 0)
```
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/.bjornstack/conventions.md

```md
# Conventions

Breaks c-old-forms-review (guards/go/catalog.md,
v-conventions-record): entries without the fixed fields, one past its
review date, and one in no known kind. Source:
strategies/recorded-old-forms.md keep-conventions-record and
review-record-periodically.

- old-form: encoding/json v1
  packages: internal/billing
  why: v2 changes wire output
  trigger: a full pass over the billing API
  review-by: 2026-06-01

- old-form: github.com/google/uuid
  why: ids are UUIDv4 in the partner contract
  trigger: the partner accepts UUIDv7

- layout-cmd: main stays at the root for the single binary
```
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/.bjornstack/conventions.md

```md
# Conventions

Passes c-old-forms-review (v-conventions-record): every entry has the
fixed fields and a review date still ahead.

- old-form: encoding/json v1
  packages: internal/billing
  why: v2 changes wire output
  trigger: a full pass over the billing API
  review-by: 2027-06-01

- exception: layout-cmd
  packages: .
  why: one binary, so main stays at the root
  trigger: a second binary
  review-by: 2027-12-01
```
<!-- /generated:code-good -->

## Run notes

`go test ./record/...` prints
`ok  	github.com/gaqzi/bjornstack/guards/go/conv-conventions-record/record`; the table pins
each problem's line and text.

`-today` pins the date so the output above reproduces; CI leaves it out and gets today in UTC.

## Known false positives and negatives

- False positive by design: CI fails on a date with no code change.
  That is the escalation the convention asks for; a team that prefers
  a warning runs the command in a non-blocking job.
- False negative: a `review-by` moved forward without a review passes;
  the review itself stays judgment.
- False negative: an entry indented as a nested list item (`  - old-form:`)
  is read as part of the entry above it and reported as a line that is
  not a field, not as its own entry.
- Nothing checks that `packages` names a real package; that is
  b-old-forms-sync's job.

`bs-guards-go check` reads the record for `old-form: encoding/json v1`
and stops reporting that import in the packages `packages` names
([Run on a project](../README.md#run-on-a-project)). The uuid packages
and forbidigo's exceptions are not read from it.

## Not built: b-old-forms-sync

The convention also gives b-old-forms-sync (depguard and forbidigo
exceptions in `.golangci.yml` must name a package an entry records) the
parseable `packages` field it waits for. That check needs the
`.golangci.yml` exceptions mapped back to package paths (a depguard
`files` glob such as `!**/billing/**`, a forbidigo exclusion `path`
regex), which is a separate guard; it is left for its own branch.

## Tried / didn't work

- `guards/cmd-layout`'s way of reading the record, a grep for a word
  (`layout-cmd`) anywhere in the file, takes an unrelated mention as an
  entry; with this format a consumer reads `- exception: layout-cmd`
  only. The `exception` kind exists for that case, which the catalog's
  example (old forms only) did not cover.
