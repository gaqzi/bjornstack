# one-line-enables

Six linters that each need one line or one setting: errname, nilerr,
errcheck with `check-blank`, musttag, embeddedstructfieldcheck with
`forbid-mutex`, sloglint with `static-msg` (catalog build order 11, rows
a-errname, a-nilerr, a-errcheck, a-wire-tags, a-no-mutex-embed,
a-slog-static-msg in `docs/guards/go-catalog.md`). nolintlint is on so
the `_ =` escape hatch must name errcheck and a reason.

## Rules it enforces

| bad/ file | linter | Rule (path, heading, id) |
|---|---|---|
| `errname.go` | errname | `languages/go.md`, "Errors", **err-identity** |
| `nilerr.go` | nilerr | `tenets/fail-early-and-loud.md`, violation **silent-default-substitution** |
| `errcheck.go` | errcheck, `check-blank: true` | `languages/go.md`, "Go pitfalls", **err-check** |
| `musttag.go` | musttag | `languages/go.md`, "Wire formats", **wire-tags**; `strategies/boundary-communication.md` **explicit-contract** |
| `embeddedstructfieldcheck.go` | embeddedstructfieldcheck, `forbid-mutex: true` | `languages/go.md`, "Go pitfalls", **iface-grow** (never embed a `sync.Mutex`) |
| `sloglint.go` | sloglint, `static-msg: true` | `languages/go.md`, "Go style", **log-style** |

## Protocol handoff

- **Rule ids:**
  - a-errname: `languages/go.md` err-identity § Pattern mappings >
    Errors.
  - a-nilerr: `tenets/fail-early-and-loud.md`
    silent-default-substitution § Fail Early and Loud.
  - a-errcheck: `languages/go.md` err-check § Go pitfalls.
  - a-wire-tags: `languages/go.md` wire-tags § Pattern mappings > Wire
    formats; `strategies/boundary-communication.md` explicit-contract §
    Boundary Communication.
  - a-no-mutex-embed: `languages/go.md` iface-grow § Go pitfalls.
  - a-slog-static-msg: `languages/go.md` log-style § Go style.
- **Guard covers:**
  - a-errname: a sentinel not named `Err...` and an error type not
    named `...Error`.
  - a-nilerr: returning nil while a checked error is non-nil.
  - a-errcheck: every unchecked error, and every `_` for one, unless it
    carries `//nolint:errcheck // <why>`.
  - a-wire-tags: an untagged exported field of a struct passed to
    `json` (v1 and v2), `yaml` or `xml` Marshal and Unmarshal.
  - a-no-mutex-embed: an embedded `sync.Mutex`.
  - a-slog-static-msg: a log message that is not a literal or constant.
- **Protocol keeps:**
  - a-errname: nothing.
  - a-nilerr: nothing.
  - a-errcheck: whether a `_`'s reason is a real one; a bare
    `defer f.Close()` on a read-only file, which err-check allows but
    errcheck reports, takes a nolint (C1), and the written-file half is
    b-defer-close-written.
  - a-wire-tags: structs marshalled through jsontext streams
    (`MarshalEncode`, `UnmarshalDecode`) or any call musttag does not
    list.
  - a-no-mutex-embed: nothing.
  - a-slog-static-msg: nothing.

## Run

From this directory:

```sh
golangci-lint run ./bad/...
golangci-lint run ./good/...
```

## Output on bad/

```text
$ golangci-lint run ./bad/...
bad/embeddedstructfieldcheck.go:10:2: sync.Mutex should not be embedded (embeddedstructfieldcheck)
	sync.Mutex
	^
bad/errcheck.go:11:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(a)
	         ^
bad/errcheck.go:12:2: Error return value of `os.Remove` is not checked (errcheck)
	_ = os.Remove(b)
	^
bad/errname.go:9:5: the sentinel error name `NotFound` should conform to the `ErrXxx` format (errname)
var NotFound = errors.New("not found")
    ^
bad/errname.go:12:6: the error type name `Invalid` should conform to the `XxxError` format (errname)
type Invalid struct{ Field string }
     ^
bad/musttag.go:17:59: the given struct should be annotated with the `json` tag (musttag)
func Encode(u User) ([]byte, error) { return json.Marshal(u) }
                                                          ^
bad/nilerr.go:13:3: error is not nil (line 11) but it returns nil (nilerr)
		return 0, nil
		^
bad/sloglint.go:15:23: message should be a string literal or a constant (sloglint)
	log.InfoContext(ctx, fmt.Sprintf("user %s logged in", user))
	                     ^
8 issues:
* embeddedstructfieldcheck: 1
* errcheck: 2
* errname: 2
* musttag: 1
* nilerr: 1
* sloglint: 1
(exit status 1)
```

## Output on good/

```text
$ golangci-lint run ./good/...
0 issues.
(exit status 0)
```

## Tried / didn't work

- **musttag does not know `encoding/json/v2`.** go.md **new-stdlib**
  wants json/v2 on go ≥ 1.27, and with musttag's defaults an untagged
  struct passed to `json/v2.Marshal` gave "0 issues.". The
  `musttag.functions` setting in `.golangci.yml` adds `Marshal`,
  `MarshalWrite`, `Unmarshal` and `UnmarshalRead` from json/v2; with it
  all three probed calls were reported. `MarshalEncode`/`UnmarshalDecode`
  (jsontext streams) are not listed and stay unchecked.
- **errcheck reports a bare `defer f.Close()` on a file that was only
  read**, which go.md err-check allows. There is no setting that tells a
  read-only file from a written one (that is catalog
  b-defer-close-written); such a close takes
  `//nolint:errcheck // read-only file` or an exclusion. The v2
  `std-error-handling` exclusion preset would hide it, but also hides
  the written-file case, so it stays off as the catalog row says.
- go.md's own example `n, _ := b.Write(p) // bytes.Buffer.Write never
  fails` passes with `check-blank: true`: errcheck's built-in exclude
  list already covers `bytes.Buffer.Write`. A `_` on a call that can
  fail, with only a plain comment (`n, _ := f.Write(p) // best effort`),
  is reported; the reason has to be a `//nolint:errcheck // <why>`.
- With `forbid-mutex: false` embeddedstructfieldcheck does not report
  the embedded `sync.Mutex` at all. With the setting on it also keeps
  its default check (embedded fields first, then a blank line), which
  is not a go.md rule but did not fire on any example here.
- sloglint `static-msg` reports a message held in a variable
  (`msg := "dynamic"; slog.Info(msg)`) as well as a `fmt.Sprintf`, and
  accepts a `const`.
- nilerr here repeats the core set's nilerr (`guards/golangci-core`) on
  its own catalog row, a-nilerr.
