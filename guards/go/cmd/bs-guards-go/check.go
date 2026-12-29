package main

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

//go:embed golangci.yml
var embeddedConfig []byte

const checkUsage = `Usage: bs-guards-go check [-h|--help] [package pattern...]   (default ./...)

Run from inside a project, beside go test. check runs every guard that
does not run the tests again, in this order, each one headed by a
"== <name>" line, and never stops at the first that finds something:
  go-mod-tidy        go.mod and go.sum are tidy (go mod tidy -diff)
  vet                go vet -vettool=<this binary> <patterns>
  golangci-lint      golangci-lint run -c <config> <patterns>
  cmd-layout, test-sections, goleak-present, go-fix
  bb-real-infra, compliance-names, errors-is-as, cover-script
  agreed-deviation   every nolint but errcheck's names an agreed deviation
and, when the project calls for it:
  external-tests     the module has a main package
  flag-registry      a non-test .go file lies under a directory named flags
  test-scope         ./internal/test exists
  conventions-record .bjornstack/conventions.md exists

vet, golangci-lint, goleak-present and go-fix take the patterns, from the
directory check is run in. The other guards, and the conditions above,
look at the whole module of the nearest go.mod, whatever the patterns,
and their paths are relative to its root. golangci-lint v2 must be on
PATH, or check runs no guard.

The embedded config's import rules get the module path of the project,
read from the nearest go.mod. With no go.mod but a go.work in effect,
only vet and golangci-lint run, with the rules unfilled: check says on
stderr that the other guards and the project import rules were left out
(run check inside each module for them) and exits as the two tools do;
the rules that name no module path still apply. With neither file check
exits 2, as it does when the module path is not a valid import path.

With the embedded config, .bjornstack/conventions.md beside that go.mod
is read: an "- old-form: encoding/json v1" entry stops new-stdlib
reporting encoding/json in the packages its packages field names, as
patterns relative to the module root, separated by commas (a/b, a/b/...,
".", ./...). A pattern that is not such a path makes check exit 2. The
record is not read with GUARDS_CONFIG set, or at a go.work root with no
go.mod.

Environment:
  GUARDS_CONFIG  golangci-lint config file (default: the config embedded
                 in this binary), used as written
  GOTMPDIR       go's temporary files (default $HOME/.cache/go-tmp)

Exit: 0 when every guard is clean, 1 when a guard has findings, 2 when
golangci-lint is missing, a tool or its config fails, or a package does
not load or type-check (a tool or build error, not a finding); 2 wins
over 1. When the packages cannot be listed, the conditional guards are
left out and named on stderr.

Not part of check, because they run the tests again and cannot use go's
test cache; "bs-guards-go ci" runs them after what check runs:
  - tz-matrix: runs the tests with -count=1 once per time zone, since
    the test cache ignores TZ;
  - shuffle: paralleltest's go test -race -shuffle=on -count=2.
`

// errNoGoMod is nearestGoMod's error when there is no go.mod at or
// above the directory.
var errNoGoMod = errors.New("no go.mod")

// toolResult is the exit code and combined output of one tool run.
type toolResult struct {
	code   int
	output string
}

// lintStatus is the exit code of the two tool runs, vet and
// golangci-lint: 2 when either tool failed rather than found something,
// else 1 when either is nonzero, else 0.
func lintStatus(vet, lint toolResult) int {
	// vet exits 1 for findings; a package that does not type-check is
	// reported as "vet: <error>". golangci-lint exits 3 when its config
	// or the load fails; a package that does not parse or type-check is
	// a finding tagged (typecheck).
	if vet.code > 1 || hasLine(vet.output, func(l string) bool { return strings.HasPrefix(l, "vet: ") }) {
		return 2
	}
	if lint.code > 1 || hasLine(lint.output, func(l string) bool { return strings.HasSuffix(l, "(typecheck)") }) {
		return 2
	}
	if vet.code != 0 || lint.code != 0 {
		return 1
	}
	return 0
}

func hasLine(output string, match func(string) bool) bool {
	for _, line := range strings.Split(output, "\n") {
		if match(line) {
			return true
		}
	}
	return false
}

// refuseFlags fails on the first of args that starts with "-". check and
// ci take package patterns only, and a flag among them would reach the
// tools: go fix -diff=false rewrites the project's files.
func refuseFlags(args []string) error {
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") {
			return fmt.Errorf("%q is a flag; the arguments are package patterns (see -h)", arg)
		}
	}
	return nil
}

// runCheck is the check subcommand: args are what follows "check". It
// returns the process exit code.
func runCheck(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, checkUsage)
		return 0
	}
	if err := refuseFlags(args); err != nil {
		fmt.Fprintf(stderr, "check: %v\n", err)
		return 2
	}
	patterns := args
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}

	lint, err := setUpLint()
	if err != nil {
		fmt.Fprintf(stderr, "check: %v\n", err)
		return 2
	}
	defer lint.cleanup()
	module, hasGoMod, err := wholeModuleOf(patterns)
	if err != nil {
		fmt.Fprintf(stderr, "check: %v\n", err)
		return 2
	}
	env, err := guardEnv()
	if err != nil {
		fmt.Fprintf(stderr, "check: %v\n", err)
		return 2
	}
	if !hasGoMod {
		work, err := goWork(".")
		if err != nil {
			fmt.Fprintf(stderr, "check: %v\n", err)
			return 2
		}
		if work != "" {
			return runCheckAtWorkRoot(lint, work, env, patterns, stdout, stderr)
		}
	}
	scripts, err := os.MkdirTemp("", "bs-guards-go-scripts-*")
	if err != nil {
		fmt.Fprintf(stderr, "check: making a directory for the embedded scripts: %v\n", err)
		return 2
	}
	defer os.RemoveAll(scripts)

	run := guardRun{command: "check", module: module, patterns: patterns, env: env, scripts: scripts, now: time.Now()}
	return stepsStatus(run.checkGuards(&lint, stdout, stderr))
}

// runCheckAtWorkRoot is check at the root of the go.work at work, where
// there is no module for the other guards to look at: it runs vet and
// golangci-lint, says so on stderr and returns the exit code.
func runCheckAtWorkRoot(lint lintSetup, work string, env, patterns []string, stdout, stderr io.Writer) int {
	res := runLint(lint, env, patterns, stdout, stderr)
	// uncheckedWork is empty with GUARDS_CONFIG, whose rules are used as written.
	without := ""
	if lint.uncheckedWork != "" {
		without = ", without the project import rules"
	}
	fmt.Fprintf(stderr, "check: there is no go.mod and %s applies, so only vet and golangci-lint ran%s; run check inside each module for the rest\n", work, without)
	return res.code
}

// lintSetup is what vet and golangci-lint need to run. uncheckedWork is
// as configFile returns it. cleanup removes the config made for them.
type lintSetup struct {
	golangciLint  string
	self          string
	config        string
	uncheckedWork string
	cleanup       func()
}

// setUpLint finds golangci-lint and this binary and makes the config. It
// fails when one of them cannot be had; the caller then owes no cleanup.
func setUpLint() (lintSetup, error) {
	golangciLint, err := exec.LookPath("golangci-lint")
	if err != nil {
		return lintSetup{}, fmt.Errorf("golangci-lint is not on PATH (v2 is needed): %w", err)
	}
	self, err := os.Executable()
	if err != nil {
		return lintSetup{}, fmt.Errorf("finding this binary: %w", err)
	}
	config, uncheckedWork, cleanup, err := configFile()
	if err != nil {
		return lintSetup{}, err
	}
	return lintSetup{golangciLint: golangciLint, self: self, config: config, uncheckedWork: uncheckedWork, cleanup: cleanup}, nil
}

// runLint runs vet and then golangci-lint over the patterns, each under
// its "== <name>" line, and returns the one result of both.
func runLint(lint lintSetup, env, patterns []string, stdout, stderr io.Writer) stepResult {
	fmt.Fprintln(stdout, "== vet")
	vet := runTool(env, "go", append([]string{"vet", "-vettool=" + lint.self}, patterns...)...)
	printOutput(stdout, vet.output)

	fmt.Fprintln(stdout, "== golangci-lint")
	res := runTool(env, lint.golangciLint, append([]string{"run", "-c", lint.config}, patterns...)...)
	printOutput(stdout, res.output)

	status := lintStatus(vet, res)
	if status == 2 {
		fmt.Fprintln(stderr, "check: a tool, its config or a package load failed; see the output above")
	}
	return stepResult{name: "vet and golangci-lint", code: status}
}

// configFile returns the path of the golangci-lint config to use and
// a function that removes it: GUARDS_CONFIG when set, else the
// embedded config of embeddedFor the working directory, written to a
// temporary file. uncheckedWork is as embeddedFor returns it, and
// empty with GUARDS_CONFIG.
func configFile() (path, uncheckedWork string, cleanup func(), err error) {
	if path := os.Getenv("GUARDS_CONFIG"); path != "" {
		return path, "", func() {}, nil
	}
	config, uncheckedWork, err := embeddedFor(".")
	if err != nil {
		return "", "", nil, fmt.Errorf("filling the embedded config: %w", err)
	}
	f, err := os.CreateTemp("", "bs-guards-go-*.yml")
	if err != nil {
		return "", "", nil, fmt.Errorf("writing the embedded config: %w", err)
	}
	cleanup = func() { os.Remove(f.Name()) }
	if _, err := f.Write(config); err != nil {
		f.Close()
		cleanup()
		return "", "", nil, fmt.Errorf("writing the embedded config to %s: %w", f.Name(), err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return "", "", nil, fmt.Errorf("closing the embedded config %s: %w", f.Name(), err)
	}
	return f.Name(), uncheckedWork, cleanup, nil
}

// embeddedFor returns the embedded config for the project in dir,
// filled with its module path and exempting what the conventions record
// beside its go.mod records. With no go.mod at or above dir but a
// go.work in effect, it returns the config without a module path, its
// file globs matching below any directory, and that go.work's path as
// uncheckedWork.
func embeddedFor(dir string) (config []byte, uncheckedWork string, err error) {
	gomod, content, err := nearestGoMod(dir)
	if err == nil {
		module, err := modulePath(gomod, content)
		if err != nil {
			return nil, "", err
		}
		config, err := exemptRecorded(fillModule(embeddedConfig, module), filepath.Dir(gomod))
		return config, "", err
	}
	if !errors.Is(err, errNoGoMod) {
		return nil, "", err
	}
	work, workErr := goWork(dir)
	if workErr != nil {
		return nil, "", workErr
	}
	if work == "" {
		return nil, "", err
	}
	return belowAnyDirectory(embeddedConfig), work, nil
}

// goWork returns the path of the go.work in effect in dir, or "" when
// none is.
func goWork(dir string) (string, error) {
	cmd := exec.Command("go", "env", "GOWORK")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("running go env GOWORK in %s: %w: %s", dir, err, strings.TrimSpace(stderr.String()))
	}
	work := strings.TrimSpace(string(out))
	if work == "off" {
		return "", nil
	}
	return work, nil
}

// fillModule returns a copy of config with every occurrence of the
// guards' module path replaced by module.
func fillModule(config []byte, module string) []byte {
	return bytes.ReplaceAll(config, []byte(guardsModule), []byte(module))
}

// belowAnyDirectory returns a copy of config whose file globs, anchored
// at the module root, match below any directory instead: at a go.work
// root there is no module root to anchor them at.
func belowAnyDirectory(config []byte) []byte {
	config = bytes.ReplaceAll(config, []byte("${base-path}/**/"), []byte("**/"))
	return bytes.ReplaceAll(config, []byte("${base-path}/"), []byte("**/"))
}

// modulePath returns the module path of the go.mod at path, whose content
// is content. It fails when the content cannot be parsed, names no module,
// or its module path is not a valid import path: the path is pasted into
// the golangci-lint config, so it must not be able to change that YAML.
func modulePath(path string, content []byte) (string, error) {
	file, err := modfile.ParseLax(path, content, nil)
	if err != nil {
		return "", fmt.Errorf("parsing %s: %w", path, err)
	}
	if file.Module == nil || file.Module.Mod.Path == "" {
		return "", fmt.Errorf("no module path in %s", path)
	}
	// The error quotes the offending path.
	if err := module.CheckImportPath(file.Module.Mod.Path); err != nil {
		return "", fmt.Errorf("checking the module path in %s: %w", path, err)
	}
	return file.Module.Mod.Path, nil
}

// nearestGoMod returns the path and content of the nearest go.mod at or
// above dir. It fails with errNoGoMod when there is none.
func nearestGoMod(dir string) (string, []byte, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", nil, fmt.Errorf("finding the go.mod of %s: %w", dir, err)
	}
	for current := abs; ; current = filepath.Dir(current) {
		path := filepath.Join(current, "go.mod")
		content, err := os.ReadFile(path)
		if errors.Is(err, fs.ErrNotExist) {
			if current == filepath.Dir(current) {
				return "", nil, fmt.Errorf("%w at or above %s", errNoGoMod, abs)
			}
			continue
		}
		if err != nil {
			return "", nil, fmt.Errorf("reading %s: %w", path, err)
		}
		return path, content, nil
	}
}

// toolEnv is the environment of the tools: go's temporary files go
// under $HOME unless GOTMPDIR is set, since builds of larger projects
// overflow a small /tmp.
func toolEnv() ([]string, error) {
	env := os.Environ()
	if os.Getenv("GOTMPDIR") != "" {
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("choosing a GOTMPDIR: %w", err)
	}
	dir := filepath.Join(home, ".cache", "go-tmp")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("making GOTMPDIR %s: %w", dir, err)
	}
	return append(env, "GOTMPDIR="+dir), nil
}

// guardEnv is toolEnv for a run of the guards. It also sets GOTMPDIR in
// this process: compliance-names and errors-is-as run go list from it,
// with its environment.
func guardEnv() ([]string, error) {
	env, err := toolEnv()
	if err != nil {
		return nil, err
	}
	for _, entry := range env {
		dir, found := strings.CutPrefix(entry, "GOTMPDIR=")
		if !found {
			continue
		}
		if err := os.Setenv("GOTMPDIR", dir); err != nil {
			return nil, fmt.Errorf("setting GOTMPDIR to %s: %w", dir, err)
		}
	}
	return env, nil
}

// runTool runs one tool and returns its exit code and combined output;
// a tool that cannot start counts as exit 2 with the error as output.
func runTool(env []string, name string, args ...string) toolResult {
	return runToolIn(env, "", name, args...)
}

// runToolIn is runTool with dir as the tool's working directory; an empty
// dir is this process's.
func runToolIn(env []string, dir, name string, args ...string) toolResult {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = env
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	out := strings.TrimRight(buf.String(), "\n")
	if err == nil {
		return toolResult{code: 0, output: out}
	}
	if exit, ok := err.(*exec.ExitError); ok {
		return toolResult{code: exit.ExitCode(), output: out}
	}
	return toolResult{code: 2, output: fmt.Sprintf("running %s: %v", name, err)}
}

func printOutput(w io.Writer, output string) {
	if output != "" {
		fmt.Fprintln(w, output)
	}
}
