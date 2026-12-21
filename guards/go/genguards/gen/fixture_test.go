package gen_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/genguards/gen"
)

// bt turns every ~ in a literal into a backtick, so a raw string can
// hold Markdown fences and inline code.
func bt(s string) string {
	return strings.ReplaceAll(s, "~", "`")
}

// rule is one id of a guard's Protocol handoff.
type rule struct {
	id, source, covers, keeps string
}

// check is one command the fake run-all.sh logs for a guard.
type check struct {
	kind, cmd, out string
	exit           int
}

// guard is one guard dir of the fixture.
type guard struct {
	name, kind, status, summary string
	convention                  bool
	rules                       []rule
	checks                      []check
	files                       map[string]string // tracked, relative to the guard dir
	untracked                   map[string]string
	readme                      string // replaces the rendered README
	line                        string // replaces the fake run-all line
	silent                      bool   // the fake run-all logs and prints no verdict line
	stderr                      string // the fake run-all writes this to stderr and exits non-zero
}

func newGuard(name string, mods ...func(*guard)) guard {
	g := guard{
		name:    name,
		kind:    "lint",
		status:  "works",
		summary: name + " rule.",
		rules: []rule{{
			id:     "a-one",
			source: "~go.md~ one § Tooling",
			covers: "all of it.",
			keeps:  "nothing.",
		}},
		checks: []check{
			{kind: "build", cmd: "go build -o @LOGS@/bin/check ./cmd/check", exit: 0},
			{kind: "bad", cmd: "@LOGS@/bin/check @GUARD@/bad", out: "@GUARD@/bad/x.go:3: found it\n", exit: 1},
			{kind: "good", cmd: "@LOGS@/bin/check @GUARD@/good", exit: 0},
		},
		files: map[string]string{
			"bad/x.go":  "package bad\n",
			"good/x.go": "package good\n",
		},
	}
	for _, m := range mods {
		m(&g)
	}
	return g
}

func (g guard) render() string {
	if g.readme != "" {
		return g.readme
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\nKind: %s\nStatus: %s\nSummary: %s\n\n", g.name, g.kind, g.status, g.summary)
	fmt.Fprintf(&b, "Rule text for %s.\n\n## Protocol handoff\n\n", g.name)
	if g.convention {
		b.WriteString("- **Convention:** a convention note.\n")
	}
	b.WriteString("- **Rule ids:**\n")
	for _, r := range g.rules {
		fmt.Fprintf(&b, "  - %s: %s\n", r.id, r.source)
	}
	b.WriteString("- **Guard covers:**\n")
	for _, r := range g.rules {
		fmt.Fprintf(&b, "  - %s: %s\n", r.id, r.covers)
	}
	b.WriteString("- **Protocol keeps:**\n")
	for _, r := range g.rules {
		fmt.Fprintf(&b, "  - %s: %s\n", r.id, r.keeps)
	}
	fmt.Fprintf(&b, "\n## False positives\n\nNone known for %s.\n", g.name)
	return bt(b.String())
}

func (g guard) runAllLine() string {
	if g.line != "" {
		return g.line + "\n"
	}
	return fmt.Sprintf("ok   %s %d checks\n", g.name, len(g.checks))
}

const defaultIndex = `# Guards

Hand-written intro.

## Guards

<!-- generated:guards -->
<!-- /generated:guards -->

<!-- generated:rule-ids -->
<!-- /generated:rule-ids -->

## Timings

Hand-written timings.
`

const defaultCatalog = `# Catalog

See a-one for details.

## (a) Installable today

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| a-one | Rule one | go.md one:1 [Tooling] | a | x | high |
| a-two | Rule two | go.md two:2 [Tooling] | a | y | high |

## (b) Implementable ourselves

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| b-three | Rule three | T: three.md | b | z | med |

## (c) Not mechanically checkable

| ID | Rule | Source | List | Mechanism and setting | Confidence |
|---|---|---|---|---|---|
| c-four | Rule four | T: four.md | c | why | c |
`

// fakeRunAll stands in for run-all.sh: for each guard it is given it
// copies the guard's canned log files into $LOGS, filling in the real
// paths (@LOGS@, @GUARD@, @DIR@ for the guards directory, @HOME@), and
// prints the guard's canned verdict line. A canned stderr file is
// written to stderr and makes the exit status non-zero.
const fakeRunAll = `#!/bin/sh
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$LOGS/bin"
status=0
for g in "$@"; do
	d=$here/fake/$g
	[ -d "$d" ] || continue
	for f in "$d"/*; do
		name=$(basename "$f")
		[ "$name" = line ] && continue
		[ "$name" = stderr ] && continue
		sed -e "s|@LOGS@|$LOGS|g" -e "s|@GUARD@|$here/$g|g" -e "s|@DIR@|$here|g" -e "s|@HOME@|$HOME|g" "$f" >"$LOGS/$g.$name"
	done
	if [ -f "$d/line" ]; then
		cat "$d/line"
		if grep -q '^FAIL' "$d/line"; then status=1; fi
	fi
	if [ -f "$d/stderr" ]; then
		cat "$d/stderr" >&2
		status=1
	fi
done
exit $status
`

// golangciSource is the fixture's .golangci.yml. Two lines end with the
// example-only marker; the comment that mentions the marker mid-line
// does not, so it stays.
const golangciSource = `# Shared config.
version: "2"

linters:
  enable:
    - revive
    - exampleonly   # example-only
  settings:
    # example-only lines are dropped by the generator.
    revive:
      severity: error
	# example-only
`

// golangciInstalled is golangciSource without its marked lines: what
// the generator writes to cmd/bs-guards-go/golangci.yml.
const golangciInstalled = `# Shared config.
version: "2"

linters:
  enable:
    - revive
  settings:
    # example-only lines are dropped by the generator.
    revive:
      severity: error
`

// golangciInstalledPath is the generated config, relative to the guards dir.
const golangciInstalledPath = "cmd/bs-guards-go/golangci.yml"

type fixture struct {
	guards    []guard
	index     string
	catalog   string
	golangci  string // the .golangci.yml of the guards dir
	installed string // cmd/bs-guards-go/golangci.yml, as it was last generated
}

func newFixture(guards ...guard) fixture {
	if len(guards) == 0 {
		guards = []guard{newGuard("alpha")}
	}
	return fixture{
		guards:    guards,
		index:     defaultIndex,
		catalog:   defaultCatalog,
		golangci:  golangciSource,
		installed: golangciInstalled,
	}
}

// build writes the guards/go tree and returns its directory.
func (f fixture) build(t *testing.T) string {
	t.Helper()
	return f.buildIn(t, t.TempDir())
}

// buildIn writes the guards/go tree into dir, creating it, and returns dir.
func (f fixture) buildIn(t *testing.T, dir string) string {
	t.Helper()
	put(t, dir, "run-all.sh", fakeRunAll)
	put(t, dir, "README.md", f.index)
	put(t, dir, "catalog.md", f.catalog)
	put(t, dir, ".golangci.yml", f.golangci)
	put(t, dir, golangciInstalledPath, f.installed)
	for _, g := range f.guards {
		put(t, dir, g.name+"/README.md", g.render())
		for p, text := range g.files {
			put(t, dir, g.name+"/"+p, text)
		}
		if g.stderr != "" {
			put(t, dir, "fake/"+g.name+"/stderr", g.stderr)
		}
		if g.silent {
			continue
		}
		put(t, dir, "fake/"+g.name+"/line", g.runAllLine())
		for i, c := range g.checks {
			base := fmt.Sprintf("fake/%s/%d.%s", g.name, i+1, c.kind)
			put(t, dir, base+".cmd", c.cmd+"\n")
			put(t, dir, base+".log", c.out)
			put(t, dir, base+".exit", fmt.Sprintf("%d\n", c.exit))
		}
	}
	git(t, dir, "init", "-q")
	git(t, dir, "add", "-A")
	for _, g := range f.guards {
		for p, text := range g.untracked {
			put(t, dir, g.name+"/"+p, text)
		}
	}
	return dir
}

func put(t *testing.T, dir, rel, text string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatalf("creating the directory of %s: %v", p, err)
	}
	if err := os.WriteFile(p, []byte(text), 0o755); err != nil {
		t.Fatalf("writing %s: %v", p, err)
	}
}

func read(t *testing.T, dir, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatalf("reading %s: %v", rel, err)
	}
	return string(b)
}

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	full := append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		switch {
		case strings.HasPrefix(kv, "GIT_DIR="),
			strings.HasPrefix(kv, "GIT_WORK_TREE="),
			strings.HasPrefix(kv, "GIT_INDEX_FILE="),
			strings.HasPrefix(kv, "GIT_PREFIX="):
		default:
			cmd.Env = append(cmd.Env, kv)
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
}

// setHomeWithoutTelemetry makes home, a temporary directory, the HOME
// of the test with Go telemetry off in it. The go command otherwise
// writes counters under it in the background, which races the
// directory's removal. XDG_CONFIG_HOME is cleared first, so that the
// mode file never lands in the user's own config directory.
func setHomeWithoutTelemetry(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("finding the config directory under %s: %v", home, err)
	}
	put(t, config, "go/telemetry/mode", "off")
}

type result struct {
	code   int
	stdout string
	stderr string
}

// output is everything Run printed, whichever stream it chose.
func (r result) output() string {
	return r.stdout + r.stderr
}

func generate(dir string, extra ...string) result {
	var stdout, stderr bytes.Buffer
	code := gen.Run(append([]string{"-dir", dir}, extra...), &stdout, &stderr)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

type fileState struct {
	text    string
	modTime int64
}

// snapshot records every file of the tree outside .git.
func snapshot(t *testing.T, dir string) map[string]fileState {
	t.Helper()
	got := map[string]fileState{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		got[rel] = fileState{text: string(b), modTime: info.ModTime().UnixNano()}
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dir, err)
	}
	return got
}

// block returns a generated block, marker lines included.
func block(t *testing.T, text, part string) string {
	t.Helper()
	open := "<!-- generated:" + part + " -->\n"
	closing := "<!-- /generated:" + part + " -->\n"
	i := strings.Index(text, open)
	j := strings.Index(text, closing)
	if i < 0 || j < i {
		t.Fatalf("no generated:%s block in:\n%s", part, text)
	}
	return text[i : j+len(closing)]
}

// tables returns the part of the index's guards block from its first
// "### " heading up to the closing marker.
func tables(t *testing.T, text string) string {
	t.Helper()
	b := block(t, text, "guards")
	i := strings.Index(b, "### ")
	if i < 0 {
		t.Fatalf("no ### heading in the guards block:\n%s", b)
	}
	return strings.TrimSuffix(b[i:], "<!-- /generated:guards -->\n")
}

func equal(t *testing.T, want, got any, msg string) {
	t.Helper()
	if !reflect.DeepEqual(want, got) {
		t.Fatalf("%s\nwant:\n%v\ngot:\n%v", msg, want, got)
	}
}

func contains(t *testing.T, text, sub, msg string) {
	t.Helper()
	if !strings.Contains(text, sub) {
		t.Fatalf("%s\nwant %q in:\n%s", msg, sub, text)
	}
}

func notContains(t *testing.T, text, sub, msg string) {
	t.Helper()
	if strings.Contains(text, sub) {
		t.Fatalf("%s\nwant no %q in:\n%s", msg, sub, text)
	}
}
