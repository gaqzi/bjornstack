// Black-box tests of gen.Run, the generator's entry point. One test per
// scenario of the story (bs-n8et.37): generating READMEs, idempotence,
// normalisation, --check drift, failing guards, the index tables, the
// rule-id table, the catalog links and the errors. The unit tests of the
// parsing and rendering rules live beside the code; this file is small
// because each scenario is one test, or one table where cases differ by
// a single input. The module has no dependencies, so assertions use the
// standard library helpers of fixture_test.go. Literals write a
// backtick as ~ (see bt).

package gen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_InsertsFiveBlocksAfterProtocolHandoff(t *testing.T) {
	t.Parallel()
	dir := newFixture().build(t)
	want := bt(`# alpha

Kind: lint
Status: works
Summary: alpha rule.

Rule text for alpha.

## Protocol handoff

- **Rule ids:**
  - a-one: ~go.md~ one § Tooling
- **Guard covers:**
  - a-one: all of it.
- **Protocol keeps:**
  - a-one: nothing.

<!-- generated:run -->
## Run

Catalog rows: [a-one](../catalog.md#a-installable-today)

~~~sh
$ go build -o bin/check ./cmd/check
$ bin/check ./bad
$ bin/check ./good
~~~
<!-- /generated:run -->

<!-- generated:output-bad -->
## Output on bad/

~~~
$ bin/check ./bad
./bad/x.go:3: found it
(exit status 1)
~~~
<!-- /generated:output-bad -->

<!-- generated:output-good -->
## Output on good/

~~~
$ bin/check ./good
(exit status 0)
~~~
<!-- /generated:output-good -->

<!-- generated:code-bad -->
## Code: bad/

### bad/x.go

~~~go
package bad
~~~
<!-- /generated:code-bad -->

<!-- generated:code-good -->
## Code: good/

### good/x.go

~~~go
package good
~~~
<!-- /generated:code-good -->

## False positives

None known for alpha.
`)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, read(t, dir, "alpha/README.md"), "expected the five blocks after the end of Protocol handoff and the rest of the README unchanged")
}

func TestRun_CodeBlocksHoldTrackedFilesSortedAndFencedByExtension(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha", func(g *guard) {
		g.files["bad/x.go"] = "package bad"
		g.files["bad/a.go"] = "package bad\n\nfunc A() {}\n"
		g.files["bad/Makefile"] = "all\n"
		g.files["bad/notes.md"] = bt("~~~sh\nx\n~~~\n")
		g.files["bad/sub/b.go"] = "package sub\n"
		g.untracked = map[string]string{"bad/ignored.go": "package bad\n"}
	})
	dir := newFixture(alpha).build(t)
	want := bt(`<!-- generated:code-bad -->
## Code: bad/

### bad/Makefile

~~~
all
~~~

### bad/a.go

~~~go
package bad

func A() {}
~~~

### bad/notes.md

~~~~md
~~~sh
x
~~~
~~~~

### bad/sub/b.go

~~~go
package sub
~~~

### bad/x.go

~~~go
package bad
~~~
<!-- /generated:code-bad -->
`)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "code-bad"), "expected only the git-tracked files of bad/, sorted, each fenced by extension, a longer fence round a fence, and a final newline added")
}

func TestRun_SecondGenerateChangesNothing(t *testing.T) {
	t.Parallel()
	dir := newFixture().build(t)
	generate(dir)
	first := snapshot(t, dir)

	r := generate(dir)

	equal(t, 0, r.code, "expected the second generate to exit 0; it printed: "+r.output())
	equal(t, first, snapshot(t, dir), "expected the second generate to leave every file and its time untouched")
}

func TestRun_CheckRightAfterGenerateIsSilentAndWritesNothing(t *testing.T) {
	t.Parallel()
	dir := newFixture().build(t)
	generate(dir)
	before := snapshot(t, dir)

	r := generate(dir, "--check")

	equal(t, 0, r.code, "expected --check right after generate to exit 0; it printed: "+r.output())
	equal(t, "", r.output(), "expected --check on a clean tree to print nothing")
	equal(t, before, snapshot(t, dir), "expected --check to write nothing")
}

func TestRun_NormalisesCommandsAndOutput(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha", func(g *guard) {
		g.checks = []check{{
			kind: "bad",
			cmd:  "BEADS_DIR=/var/tmp/demo-4821/.beads @LOGS@/bin/check @GUARD@/bad",
			out: "using /var/tmp/demo-4821/.beads\n" +
				"@GUARD@/bad/x.go:3: found it\n" +
				"goroutine 12 [running]:\n" +
				"main.run(0xc000012345)\n" +
				"\t@GUARD@/bad/x.go:12 +0x1d\n" +
				"--- FAIL: TestX (0.00s)\n" +
				"FAIL\tgithub.com/gaqzi/bjornstack/guards/go/alpha/bad\t0.003s\n" +
				"ok  \tgithub.com/gaqzi/bjornstack/guards/go/alpha/good\t(cached)\n" +
				"ok  \tgithub.com/gaqzi/bjornstack/guards/go/alpha/good\t0.012s\n" +
				"args: @LOGS@/bin/check -test.shuffle 1797343072854370891\n" +
				"\n  \n",
			exit: 1,
		}}
	})
	dir := newFixture(alpha).build(t)
	want := "<!-- generated:output-bad -->\n" +
		"## Output on bad/\n" +
		"\n" +
		"```\n" +
		"$ BEADS_DIR=$BEADS_DIR bin/check ./bad\n" +
		"using $BEADS_DIR\n" +
		"./bad/x.go:3: found it\n" +
		"goroutine N [running]:\n" +
		"main.run(0xADDR)\n" +
		"\t./bad/x.go:12\n" +
		"--- FAIL: TestX\n" +
		"FAIL\tgithub.com/gaqzi/bjornstack/guards/go/alpha/bad\n" +
		"ok  \tgithub.com/gaqzi/bjornstack/guards/go/alpha/good\n" +
		"ok  \tgithub.com/gaqzi/bjornstack/guards/go/alpha/good\n" +
		"args: bin/check -test.shuffle N\n" +
		"(exit status 1)\n" +
		"```\n" +
		"<!-- /generated:output-bad -->\n"

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected the guard dir, bin dir, beads dir, timings, offsets, goroutine id and shuffle seed normalised and trailing whitespace dropped")
}

func TestRun_RunBlockLinksEachRuleIdToItsCatalogList(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha", func(g *guard) {
		g.rules = []rule{
			{id: "b-three", source: "S: three", covers: "all.", keeps: "none."},
			{id: "a-one", source: "S: one", covers: "all.", keeps: "none."},
		}
	})
	dir := newFixture(alpha).build(t)
	want := bt(`<!-- generated:run -->
## Run

Catalog rows: [b-three](../catalog.md#b-implementable-ourselves), [a-one](../catalog.md#a-installable-today)

~~~sh
$ go build -o bin/check ./cmd/check
$ bin/check ./bad
$ bin/check ./good
~~~
<!-- /generated:run -->
`)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "run"), "expected one link per rule id in README order, each to the heading anchor of its catalog list, comma and space separated, outside the fence")
}

func TestRun_NormalisesMachinePaths(t *testing.T) {
	t.Parallel()
	goEnv, err := exec.Command("go", "env", "GOROOT", "GOMODCACHE").Output()
	if err != nil {
		t.Fatalf("running go env: %v", err)
	}
	paths := strings.Split(strings.TrimSpace(string(goEnv)), "\n")
	goroot, modcache := paths[0], paths[1]
	alpha := newGuard("alpha", func(g *guard) {
		g.checks = []check{{
			kind: "bad",
			cmd:  "GOFLAGS=-modcacherw @LOGS@/bin/check " + goroot + "/bin/go @GUARD@/bad",
			out: goroot + "/src/testing/testing.go:2195 +0x1d\n" +
				modcache + "/github.com/google/go-cmp@v0.7.0/cmp/path.go:1\n" +
				"@GUARD@/bad/x.go:3: found it\n",
			exit: 1,
		}}
	})
	dir := newFixture(alpha).build(t)
	want := "<!-- generated:output-bad -->\n" +
		"## Output on bad/\n" +
		"\n" +
		"```\n" +
		"$ GOFLAGS=-modcacherw bin/check $GOROOT/bin/go ./bad\n" +
		"$GOROOT/src/testing/testing.go:2195\n" +
		"$GOMODCACHE/github.com/google/go-cmp@v0.7.0/cmp/path.go:1\n" +
		"./bad/x.go:3: found it\n" +
		"(exit status 1)\n" +
		"```\n" +
		"<!-- /generated:output-bad -->\n"

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected the Go root and the module cache of this machine written as $GOROOT and $GOMODCACHE in command and output")
}

func TestRun_CheckNamesEveryFileThatDiffers(t *testing.T) {
	t.Parallel()
	dir := newFixture().build(t)
	before := snapshot(t, dir)

	r := generate(dir, "--check")

	equal(t, 1, r.code, "expected --check on an ungenerated tree to exit 1")
	equal(t, "differs: alpha/README.md\ndiffers: README.md\ndiffers: catalog.md\n", r.output(), "expected each differing file named, guard READMEs first")
	equal(t, before, snapshot(t, dir), "expected --check to write nothing")
}

func TestRun_CheckNamesTheFileThatDrifted(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		drift  func(t *testing.T, dir string)
		differ string
	}{
		{
			name: "a bad file changed and added",
			drift: func(t *testing.T, dir string) {
				put(t, dir, "alpha/bad/x.go", "package bad\n\nfunc F() {}\n")
				git(t, dir, "add", "alpha/bad/x.go")
			},
			differ: "differs: alpha/README.md\n",
		},
		{
			name: "a catalog link removed",
			drift: func(t *testing.T, dir string) {
				text := strings.Replace(read(t, dir, "catalog.md"), " ([alpha](alpha/README.md))", "", 1)
				put(t, dir, "catalog.md", text)
			},
			differ: "differs: catalog.md\n",
		},
		{
			name: "an index row edited",
			drift: func(t *testing.T, dir string) {
				text := strings.Replace(read(t, dir, "README.md"), "| works |", "| broken |", 1)
				put(t, dir, "README.md", text)
			},
			differ: "differs: README.md\n",
		},
		{
			name: "only the catalog rows line of a README is stale",
			drift: func(t *testing.T, dir string) {
				text := strings.Replace(read(t, dir, "alpha/README.md"), "catalog.md#a-installable-today", "catalog.md#b-implementable-ourselves", 1)
				put(t, dir, "alpha/README.md", text)
			},
			differ: "differs: alpha/README.md\n",
		},
		{
			name: "a catalog row moved to another list",
			drift: func(t *testing.T, dir string) {
				row := "| a-one ([alpha](alpha/README.md)) | Rule one | go.md one:1 [Tooling] | a | x | high |\n"
				text := strings.Replace(read(t, dir, "catalog.md"), row, "", 1)
				text = strings.Replace(text, "| b-three | Rule three", row+"| b-three | Rule three", 1)
				put(t, dir, "catalog.md", text)
			},
			differ: "differs: alpha/README.md\ndiffers: README.md\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := newFixture().build(t)
			generate(dir)
			tt.drift(t, dir)
			before := snapshot(t, dir)

			r := generate(dir, "--check")

			equal(t, 1, r.code, "expected --check to exit 1 on drift")
			equal(t, tt.differ, r.output(), "expected exactly the drifted file named")
			equal(t, before, snapshot(t, dir), "expected --check to write nothing")
		})
	}
}

func TestRun_FailingGuardStillWritesFilesAndIsNamed(t *testing.T) {
	t.Parallel()
	beta := newGuard("beta", func(g *guard) {
		g.line = "FAIL beta: bad: 'check' exited 0 (want 1)"
	})
	dir := newFixture(newGuard("alpha"), beta).build(t)

	r := generate(dir)

	equal(t, 1, r.code, "expected generate to exit 1 when a guard fails")
	contains(t, r.output(), "FAIL beta: bad: 'check' exited 0 (want 1)", "expected the failing guard named with run-all's problems")
	notContains(t, r.output(), "alpha", "expected the guard that is fine not named")
	contains(t, read(t, dir, "beta/README.md"), "<!-- generated:run -->", "expected the failing guard's README written all the same")
	contains(t, read(t, dir, "alpha/README.md"), "<!-- generated:run -->", "expected the other guard's README written")
}

func TestRun_CheckNamesFailingGuardOnly(t *testing.T) {
	t.Parallel()
	beta := newGuard("beta", func(g *guard) {
		g.line = "FAIL beta: bad: 'check' exited 0 (want 1)"
	})
	dir := newFixture(newGuard("alpha"), beta).build(t)
	generate(dir)

	r := generate(dir, "--check")

	equal(t, 1, r.code, "expected --check to exit 1 when a guard fails")
	equal(t, "FAIL beta: bad: 'check' exited 0 (want 1)\n", r.output(), "expected only the failing guard named")
}

func TestRun_GuardWithoutLogsFailsAndKeepsItsReadme(t *testing.T) {
	t.Parallel()
	gamma := newGuard("gamma", func(g *guard) { g.silent = true })
	dir := newFixture(newGuard("alpha"), gamma).build(t)
	before := read(t, dir, "gamma/README.md")

	r := generate(dir)

	equal(t, 1, r.code, "expected exit 1 for a guard run-all gave no line and no logs")
	contains(t, r.output(), "FAIL gamma", "expected the guard with no ok line named as failed")
	equal(t, before, read(t, dir, "gamma/README.md"), "expected the README of a guard with no checks left alone")
}

func TestRun_IndexGroupsGuardsByFirstKindAndConvention(t *testing.T) {
	t.Parallel()
	zeta := newGuard("zeta", func(g *guard) {
		g.kind = "lint + script"
		g.status = "partial: needs docker"
		g.rules = []rule{{id: "a-two", source: "~go.md~ two § Tooling", covers: "c.", keeps: "k."}}
	})
	mid := newGuard("mid", func(g *guard) {
		g.kind = "analyzer"
		g.rules = []rule{{id: "b-three", source: "S: three", covers: "c.", keeps: "k."}}
	})
	convA := newGuard("conv-a", func(g *guard) {
		g.kind = "script"
		g.convention = true
		g.rules = []rule{{id: "a-one", source: "S: conv a", covers: "c.", keeps: "k."}}
	})
	convB := newGuard("conv-b", func(g *guard) {
		g.kind = "analyzer"
		g.convention = true
		g.rules = []rule{{id: "c-four", source: "S: conv b", covers: "c.", keeps: "k."}}
	})
	dir := newFixture(zeta, newGuard("alpha"), mid, convB, convA).build(t)
	want := bt(`### golangci-lint config (lint)

| Guard | Kind | Status | Summary | Rule and source | Catalog rows |
|---|---|---|---|---|---|
| [alpha](alpha/README.md) | lint | works | alpha rule. | ~go.md~ one § Tooling | [a-one](catalog.md#a-installable-today) |
| [zeta](zeta/README.md) | lint + script | partial: needs docker | zeta rule. | ~go.md~ two § Tooling | [a-two](catalog.md#a-installable-today) |

### Custom analyzer (analyzer)

| Guard | Kind | Status | Summary | Rule and source | Catalog rows |
|---|---|---|---|---|---|
| [mid](mid/README.md) | analyzer | works | mid rule. | S: three | [b-three](catalog.md#b-implementable-ourselves) |

### Convention

| Guard | Kind | Status | Summary | Rule and source | Catalog rows |
|---|---|---|---|---|---|
| [conv-a](conv-a/README.md) | script | works | conv-a rule. | S: conv a | [a-one](catalog.md#a-installable-today) |
| [conv-b](conv-b/README.md) | analyzer | works | conv-b rule. | S: conv b | [c-four](catalog.md#c-not-mechanically-checkable) |

`)

	r := generate(dir)

	index := read(t, dir, "README.md")
	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, tables(t, index), "expected tables for lint, analyzer and convention in that order, no empty Script table, rows sorted, conv-* under Convention")
	equal(t, true, strings.HasPrefix(index, "# Guards\n\nHand-written intro.\n") && strings.HasSuffix(index, "## Timings\n\nHand-written timings.\n"), "expected the hand-written text outside the markers unchanged")
}

func TestRun_IndexRowCellsJoinWrappedLinesAndEscapePipes(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha", func(g *guard) {
		g.rules = []rule{
			{id: "a-one", source: "~go.md~ one\n    wrapped § Tooling", covers: "c.", keeps: "k."},
			{id: "a-two", source: "S: a | b", covers: "c.", keeps: "k."},
		}
	})
	dir := newFixture(alpha).build(t)
	want := bt(`### golangci-lint config (lint)

| Guard | Kind | Status | Summary | Rule and source | Catalog rows |
|---|---|---|---|---|---|
| [alpha](alpha/README.md) | lint | works | alpha rule. | ~go.md~ one wrapped § Tooling; S: a \| b | [a-one](catalog.md#a-installable-today), [a-two](catalog.md#a-installable-today) |

`)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, tables(t, read(t, dir, "README.md")), "expected wrapped source lines joined by a space, sources joined by '; ', pipes escaped and ids comma separated")
}

func TestRun_RuleIdTableListsCoveredAndUncoveredRows(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha")
	beta := newGuard("beta", func(g *guard) {
		g.rules = []rule{
			{id: "a-one", source: "S: other", covers: "half.", keeps: "rest."},
			{id: "b-three", source: "S: three", covers: "all.", keeps: "none."},
		}
	})
	dir := newFixture(beta, alpha).build(t)
	want := `<!-- generated:rule-ids -->
## Rule ids

| Rule id | Source | Guards | Guard covers | Protocol keeps |
|---|---|---|---|---|
| [a-one](catalog.md#a-installable-today) | ` + "`go.md` one § Tooling" + ` | [alpha](alpha/README.md), [beta](beta/README.md) | alpha: all of it.<br>beta: half. | alpha: nothing.<br>beta: rest. |
| [a-two](catalog.md#a-installable-today) | go.md two:2 [Tooling] | none | - | - |
| [b-three](catalog.md#b-implementable-ourselves) | S: three | [beta](beta/README.md) | all. | none. |
<!-- /generated:rule-ids -->
`

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "README.md"), "rule-ids"), "expected covered rows with per-guard entries, the uncovered (a) row with none, no uncovered (c) row, catalog order")
}

func TestRun_CatalogGetsOneSortedLinkPerCoveringGuard(t *testing.T) {
	t.Parallel()
	beta := newGuard("beta", func(g *guard) {
		g.rules = []rule{
			{id: "a-one", source: "S: other", covers: "half.", keeps: "rest."},
			{id: "b-three", source: "S: three", covers: "all.", keeps: "none."},
		}
	})
	f := newFixture(beta, newGuard("alpha"))
	f.catalog = strings.Replace(defaultCatalog, "| a-one |", "| a-one ([beta](beta/README.md)) |", 1)
	dir := f.build(t)
	want := `# Catalog

See a-one for details.

## (a) Installable today

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| a-one ([alpha](alpha/README.md)) ([beta](beta/README.md)) | Rule one | go.md one:1 [Tooling] | a | x | high |
| a-two | Rule two | go.md two:2 [Tooling] | a | y | high |

## (b) Implementable ourselves

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| b-three ([beta](beta/README.md)) | Rule three | T: three.md | b | z | med |

## (c) Not mechanically checkable

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| c-four | Rule four | T: four.md | c | why | c |
`

	generate(dir)
	r := generate(dir)

	equal(t, 0, r.code, "expected the second generate to exit 0; it printed: "+r.output())
	equal(t, want, read(t, dir, "catalog.md"), "expected links sorted by guard, an existing link not doubled, and nothing else in the catalog changed")
}

func TestRun_ErrorsNameTheGuardAndExitTwo(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		edit func(f *fixture)
		want string
	}{
		{
			name: "README without Kind",
			edit: func(f *fixture) {
				f.guards[0].readme = strings.Replace(f.guards[0].render(), "Kind: lint\n", "", 1)
			},
			want: "alpha",
		},
		{
			name: "README without Status",
			edit: func(f *fixture) {
				f.guards[0].readme = strings.Replace(f.guards[0].render(), "Status: works\n", "", 1)
			},
			want: "alpha",
		},
		{
			name: "README without Summary",
			edit: func(f *fixture) {
				f.guards[0].readme = strings.Replace(f.guards[0].render(), "Summary: alpha rule.\n", "", 1)
			},
			want: "alpha",
		},
		{
			name: "README with only some of the five blocks",
			edit: func(f *fixture) {
				f.guards[0].readme = f.guards[0].render() + "\n<!-- generated:run -->\n## Run\n\n<!-- /generated:run -->\n"
			},
			want: "alpha",
		},
		{
			name: "README without Protocol handoff",
			edit: func(f *fixture) {
				f.guards[0].readme = strings.Replace(f.guards[0].render(), "## Protocol handoff", "## Handoff", 1)
			},
			want: "alpha",
		},
		{
			name: "guard that is not a convention and whose first kind is tool",
			edit: func(f *fixture) { f.guards[0].kind = "tool" },
			want: "alpha",
		},
		{
			name: "index without the rule-ids marker",
			edit: func(f *fixture) {
				f.index = strings.Replace(defaultIndex, "<!-- generated:rule-ids -->\n<!-- /generated:rule-ids -->\n", "", 1)
			},
			want: "rule-ids",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture()
			tt.edit(&f)
			dir := f.build(t)

			r := generate(dir)

			equal(t, 2, r.code, "expected exit 2 for a README or index that cannot be parsed; it printed: "+r.output())
			contains(t, r.output(), tt.want, "expected the error to name what is wrong")
		})
	}
}

func TestRun_RuleIdWithQualifierIsParsedAndKeepsItsQualifierInTheSource(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha", func(g *guard) { g.rules[0].id = "a-two" })
	alpha.readme = strings.Replace(alpha.render(),
		bt("  - a-two: ~go.md~ one § Tooling\n"),
		bt("  - a-two (err-as-pointer only): ~go.md~ err-as-pointer § Go pitfalls.\n    Wrapped onto a second line.\n"), 1)
	dir := newFixture(alpha).build(t)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0 for a rule id followed by a parenthetical qualifier; it printed: "+r.output())
	index := read(t, dir, "README.md")
	contains(t, tables(t, index), "(err-as-pointer only)", "expected the qualifier to stay visible in the Rule and source cell")
	contains(t, tables(t, index), "[a-two](catalog.md#a-installable-today)", "expected the Catalog rows cell to link the id before the qualifier")
	contains(t, block(t, index, "rule-ids"), "| [a-two](catalog.md#a-installable-today) |", "expected a rule-id table row for the id before the qualifier")
	contains(t, block(t, index, "rule-ids"), "[alpha](alpha/README.md)", "expected the rule-id row to list the guard")
	contains(t, block(t, read(t, dir, "alpha/README.md"), "run"), "Catalog rows: [a-two](../catalog.md#a-installable-today)\n", "expected the generated Catalog rows line to list the id alone")
	contains(t, read(t, dir, "catalog.md"), "| a-two ([alpha](alpha/README.md)) |", "expected the catalog row of the id to link the guard")
}

func TestRun_HandoffItemThatCannotBeReadFailsNamingGuardAndLine(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		before string
		item   string
		line   string
	}{
		{name: "a Rule ids id with spaces", before: "- **Guard covers:**\n", item: "  - Not An Id: text\n", line: "README.md:13"},
		{name: "a Rule ids item without a colon", before: "- **Guard covers:**\n", item: "  - a-two covers everything\n", line: "README.md:13"},
		{name: "a Guard covers item without a colon", before: "- **Protocol keeps:**\n", item: "  - a-one covers all of it\n", line: "README.md:15"},
		{name: "a Protocol keeps item without a colon", before: "\n## False positives", item: "  - a-one keeps the rest\n", line: "README.md:17"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			alpha := newGuard("alpha")
			alpha.readme = strings.Replace(alpha.render(), tt.before, tt.item+tt.before, 1)
			dir := newFixture(alpha).build(t)

			r := generate(dir)

			equal(t, 2, r.code, "expected exit 2 for a handoff item that cannot be read; it printed: "+r.output())
			contains(t, r.output(), "alpha", "expected the error to name the guard")
			contains(t, r.output(), tt.line, "expected the error to name the README line of the item")
		})
	}
}

func TestRun_RuleIdWithoutCoversOrKeepsEntryFailsNamingGuardAndId(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		drop string
	}{
		{name: "no Guard covers entry", drop: "  - a-one: all of it.\n"},
		{name: "no Protocol keeps entry", drop: "  - a-one: nothing.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			alpha := newGuard("alpha")
			alpha.readme = strings.Replace(alpha.render(), tt.drop, "", 1)
			dir := newFixture(alpha).build(t)

			r := generate(dir)

			equal(t, 2, r.code, "expected exit 2 for a Rule ids id with no covers or keeps entry; it printed: "+r.output())
			contains(t, r.output(), "alpha", "expected the error to name the guard")
			contains(t, r.output(), "a-one", "expected the error to name the id")
		})
	}
}

func TestRun_GuardWhoseRunAllLoggedNoChecksFailsEvenWithAnOkLine(t *testing.T) {
	t.Parallel()
	gamma := newGuard("gamma", func(g *guard) { g.checks = nil })
	dir := newFixture(newGuard("alpha"), gamma).build(t)

	r := generate(dir)

	equal(t, 1, r.code, "expected exit 1 for a guard whose ok line came with no logged checks; it printed: "+r.output())
	contains(t, r.output(), "FAIL gamma: run-all logged no checks", "expected the guard named with the reason")
}

func TestRun_FirstKindLineOfAReadmeWins(t *testing.T) {
	t.Parallel()
	zeta := newGuard("zeta", func(g *guard) {
		g.kind = "lint + script"
		g.readme = strings.Replace(g.render(), "Kind: lint + script\n", "Kind: lint + script\nKind: script\n", 1)
	})
	dir := newFixture(zeta).build(t)
	want := bt(`### golangci-lint config (lint)

| Guard | Kind | Status | Summary | Rule and source | Catalog rows |
|---|---|---|---|---|---|
| [zeta](zeta/README.md) | lint + script | works | zeta rule. | ~go.md~ one § Tooling | [a-one](catalog.md#a-installable-today) |

`)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, tables(t, read(t, dir, "README.md")), "expected the guard grouped and shown by its first Kind line")
}

func TestRun_UnindentedLineAfterAHandoffItemDoesNotJoinIt(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha")
	alpha.readme = strings.Replace(alpha.render(), "  - a-one: all of it.\n", "  - a-one: all of it.\n  stray two-space line\n", 1)
	dir := newFixture(alpha).build(t)
	want := bt("| [a-one](catalog.md#a-installable-today) | ~go.md~ one § Tooling | [alpha](alpha/README.md) | all of it. | nothing. |\n")

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	contains(t, block(t, read(t, dir, "README.md"), "rule-ids"), want, "expected the covers cell to hold the item's own text, a line indented two spaces not joining it")
}

func TestRun_GuardWhoseRunAllDiedNamesItsStderr(t *testing.T) {
	t.Parallel()
	gamma := newGuard("gamma", func(g *guard) {
		g.silent = true
		g.stderr = "boom from child\n"
	})
	dir := newFixture(newGuard("alpha"), gamma).build(t)

	r := generate(dir)

	equal(t, 1, r.code, "expected exit 1 for a guard run-all died on; it printed: "+r.output())
	contains(t, r.output(), "FAIL gamma: run-all printed no ok line", "expected the guard named with the reason")
	contains(t, r.output(), "boom from child", "expected the FAIL line to carry the stderr of run-all")
}

func TestRun_AGuardIsADirectoryHoldingGoodAndNothingElseDecidesIt(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	put(t, dir, "tools/go.mod", "module example.com/tools\n\ngo 1.27\n")
	put(t, dir, "tools/README.md", "# tools\n")
	newFixture().buildIn(t, dir)

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	contains(t, read(t, dir, "alpha/README.md"), "<!-- generated:run -->", "expected alpha, holding good/ and no go.mod, to be a guard and get its generated blocks")
	equal(t, "# tools\n", read(t, dir, "tools/README.md"), "expected tools, holding a go.mod but no good/, to be no guard and keep its README untouched")
}

func TestRun_WritesTheGolangciConfigWithoutItsExampleOnlyLines(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		installed func(t *testing.T, dir string)
	}{
		{
			name: "file missing",
			installed: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, golangciInstalledPath)); err != nil {
					t.Fatalf("removing the installed config: %v", err)
				}
			},
		},
		{
			name: "file stale",
			installed: func(t *testing.T, dir string) {
				put(t, dir, golangciInstalledPath, "version: \"1\"\n")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := newFixture().build(t)
			tt.installed(t, dir)

			r := generate(dir)

			equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
			equal(t, golangciInstalled, read(t, dir, golangciInstalledPath), "expected the .golangci.yml without the lines ending in # example-only, every other line byte for byte")
			equal(t, golangciSource, read(t, dir, ".golangci.yml"), "expected .golangci.yml itself unchanged")
		})
	}
}

func TestRun_SecondGenerateLeavesTheGolangciConfigUntouched(t *testing.T) {
	t.Parallel()
	dir := newFixture().build(t)
	if err := os.Remove(filepath.Join(dir, golangciInstalledPath)); err != nil {
		t.Fatalf("removing the installed config: %v", err)
	}
	generate(dir)
	first := snapshot(t, dir)

	r := generate(dir)

	equal(t, 0, r.code, "expected the second generate to exit 0; it printed: "+r.output())
	equal(t, golangciInstalled, first[golangciInstalledPath].text, "expected the first generate to have written the config")
	equal(t, first, snapshot(t, dir), "expected the second generate to leave every file and its time untouched")
}

func TestRun_CheckNamesTheGolangciConfigWhenMissingOrDifferent(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		installed func(t *testing.T, dir string)
	}{
		{
			name: "missing",
			installed: func(t *testing.T, dir string) {
				if err := os.Remove(filepath.Join(dir, golangciInstalledPath)); err != nil {
					t.Fatalf("removing the installed config: %v", err)
				}
			},
		},
		{
			name: "differs",
			installed: func(t *testing.T, dir string) {
				put(t, dir, golangciInstalledPath, golangciSource)
			},
		},
		{
			name: "source changed after generating",
			installed: func(t *testing.T, dir string) {
				put(t, dir, ".golangci.yml", golangciSource+"# added\n")
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			dir := newFixture().build(t)
			generate(dir)
			tt.installed(t, dir)
			before := snapshot(t, dir)

			r := generate(dir, "--check")

			equal(t, 1, r.code, "expected --check to exit 1")
			equal(t, "differs: cmd/bs-guards-go/golangci.yml\n", r.output(), "expected exactly the golangci config named")
			equal(t, before, snapshot(t, dir), "expected --check to write nothing")
		})
	}
}

func TestRun_GuardsDirWithoutGolangciSourceIsAReadErrorNamingTheFile(t *testing.T) {
	t.Parallel()
	dir := newFixture().build(t)
	if err := os.Remove(filepath.Join(dir, ".golangci.yml")); err != nil {
		t.Fatalf("removing the source config: %v", err)
	}

	r := generate(dir)

	equal(t, 2, r.code, "expected exit 2 for a guards dir without .golangci.yml; it printed: "+r.output())
	contains(t, r.output(), ".golangci.yml", "expected the error to name the missing file")
}
