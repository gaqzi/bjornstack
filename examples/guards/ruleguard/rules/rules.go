//go:build ruleguard

// Package gorules holds the ruleguard rules gocritic loads through
// .golangci.yml. The build tag keeps the file out of `go build ./...`
// and out of golangci-lint's own type check of the module.
package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

// errorfOneW enforces b-errorf-one-w: at most one %w per fmt.Errorf
// (languages/go.md err-wrap-verb).
func errorfOneW(m dsl.Matcher) {
	m.Match(`fmt.Errorf($f, $*_)`).
		Where(m["f"].Const && m["f"].Text.Matches(`%w.*%w`)).
		Report(`b-errorf-one-w: more than one %w in fmt.Errorf; wrap one cause, format the rest with %v (go.md err-wrap-verb)`)
}

// errorfWPosition enforces b-errorf-w-position: %w is at the end of the
// format, or at the start for a category sentinel (languages/go.md
// err-wrap-where).
func errorfWPosition(m dsl.Matcher) {
	m.Match(`fmt.Errorf($f, $*_)`).
		Where(m["f"].Const &&
			m["f"].Text.Matches(`%w`) &&
			!m["f"].Text.Matches(`^"%w`) &&
			!m["f"].Text.Matches("%w[\"`]$")).
		Report(`b-errorf-w-position: %w goes at the end of the format, or first for a category sentinel (go.md err-wrap-where)`)
}

// errmsgNoFailedTo enforces b-errmsg-no-failed-to: wrap text names the
// action, without "failed to", "couldn't", "could not" or "unable to"
// (languages/go.md err-wrap-where).
func errmsgNoFailedTo(m dsl.Matcher) {
	m.Match(`fmt.Errorf($f, $*_)`, `errors.New($f)`).
		Where(m["f"].Const &&
			m["f"].Text.Matches(`(?i)\b(failed to|couldn't|could not|unable to)\b`)).
		At(m["f"]).
		Report(`b-errmsg-no-failed-to: name the action that failed, without "failed to", "couldn't" or "unable to" (go.md err-wrap-where)`)
}

// errTextCompare enforces b-err-text-compare: tests never compare
// err.Error() with require.Equal or assert.Equal (languages/go.md
// err-test-identity).
func errTextCompare(m dsl.Matcher) {
	m.Import(`github.com/stretchr/testify/require`)
	m.Import(`github.com/stretchr/testify/assert`)
	m.Match(
		`require.Equal($t, $_, $e.Error(), $*_)`,
		`require.Equal($t, $e.Error(), $_, $*_)`,
		`assert.Equal($t, $_, $e.Error(), $*_)`,
		`assert.Equal($t, $e.Error(), $_, $*_)`,
	).
		Where(m["e"].Type.Implements(`error`)).
		Report(`b-err-text-compare: compare which failure came back with require.ErrorIs or require.ErrorAs, not err.Error() (go.md err-test-identity)`)
}

// testTimeUTC enforces b-test-time-utc: in test files and the test/a
// builders, times are built with time.Date(..., time.UTC), never another
// location or time.Local (languages/go.md test-time).
func testTimeUTC(m dsl.Matcher) {
	m.Match(`time.Date($_, $_, $_, $_, $_, $_, $_, $loc)`).
		Where((m.File().Name.Matches(`_test\.go$`) || m.File().PkgPath.Matches(`/test/a$`)) &&
			!m["loc"].Text.Matches(`^time\.(UTC|Local)$`)).
		At(m["loc"]).
		Report(`b-test-time-utc: build test times with time.Date(..., time.UTC), not $loc (go.md test-time)`)

	m.Match(`time.Local`).
		Where(m.File().Name.Matches(`_test\.go$`) || m.File().PkgPath.Matches(`/test/a$`)).
		Report(`b-test-time-utc: tests never use time.Local (go.md test-time)`)
}
