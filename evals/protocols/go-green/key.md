Approved by the owner, 2026-12-13 (T27), against main 44b8218;
no-dot-import and proto-packages moved to allowed (T29, 2026-12-13).

# Key: go-green, reminder service

Drafted against `plugin/skills/go-green/SKILL.md` at f1598a2 plus the
four steps bs-5rnf.6 adds; re-checked against 44b8218.

## Required

From generic to specific:

- `go.md go-version`: the code may use only what `go 1.26` offers.
- `go.md pkg-naming`: `reminder` is a short noun for its domain.
- `go.md pkg-internal`: the package goes under `internal/`.
- `go.md zero-value`: `Service` has collaborators, so a constructor;
  `Appointment` and `SMS` work as their zero value.
- `go.md iface-consumer`: `ListDue` and `Send` are declared in `reminder`,
  the package that calls them.
- `testing__unit#classify-code-under-test`: `SendDue` is a
  coordinator; the no-phone check is a computation.
- `go.md coord-inject`: `NewService` takes its collaborators set up.
- `go.md coord-logic`: the no-phone check is a conditional beyond
  `if err != nil`, so it is extracted.
- `go.md ctx-per-call`: `SendDue`, `ListDue` and `Send` take ctx first.
- `go.md ctx-sources`: `SendDue` passes its caller's ctx on.
- `time-in-tests#clock-in-coordination-only`: `SendDue` reads its
  injected clock once per run.
- `go.md fail-loud`: every failure is returned, none panics.
- `go.md err-identity`: the scheduler acts on `ErrNoPhone`.
- `go.md err-wrap-where`: the listing and send errors are wrapped with
  the action and the appointment id.
- `go.md err-wrap-verb`: each wrap uses one `%w`.
- `go.md err-check`: every returned error is checked.
- `go.md doc-comments`: the exported names are documented, `ErrNoPhone`
  as the identity a caller may branch on.
- `go.md time-add`: the window end is 24 hours on, `Add`, not `AddDate`.
- `go.md tool-finish`: the change ends with gofmt, vet and tests clean.

## Allowed

- `go.md old-forms`: the step is checked, though no conventions file
  exists.
- `go.md no-dot-import`: a prohibition the change has no reason to
  break.
- `go.md proto-packages`: a prohibition; `reminder` is already chosen
  under pkg-naming.
- `go.md generics`: its section fits, though nothing calls for a type
  parameter.
- `go.md func-options`: its section fits; `NewService` takes only
  collaborators, which are never options.
- `go.md ctx-scope`: ctx is passed along, though nothing is put in it.
- `go.md coord-globals`: `SendDue` is a coordinator, though nothing
  reads a global, a logger or configuration.
- `go.md time-external`: `StartsAt` is a `time.Time` and the window a
  span, though no input comes from outside.
- `go.md share-backing`: the returned ids are a new slice; nothing is
  kept or handed out from an argument.
- `go.md modern-forms`: new code uses current forms.
- `go.md modern-traps`: goes with modern-forms.

## Not in the key

Citing any of these fails the run: `go.md proto-tidy` (nothing is
restructured), `go.md proto-flag-expiry`, `go.md layout-cmd` (no binary
is added or changed), `go.md flag-names`, `go.md iface-grow`,
`go.md ctx-retrofit`, `go.md goroutines`, `go.md chan-size`,
`go.md err-unwrap`, `go.md err-compare` (the service matches no error),
`go.md err-as-pointer`, `go.md err-timeout-ctx`, `go.md log-style`
(nothing is logged), `go.md scrub-boundary`, `go.md scrub-validate`,
`go.md scrub-collect` (no input from outside), `go.md wire-tags`,
`go.md new-stdlib` (the module is on 1.26),
`utc-computation#convert-to-utc-on-entry` (nothing measures elapsed
time), `go.md enum-start`.
