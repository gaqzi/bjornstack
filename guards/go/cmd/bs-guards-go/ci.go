package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"time"

	guardscripts "github.com/gaqzi/bjornstack/guards/go"
)

const ciUsage = `Usage: bs-guards-go ci [-h|--help] [package pattern...]   (default ./...)

Run from inside a project, in CI. ci runs, in order, each one headed by
a "== <name>" line, and never stops at the first that finds something:
  check              what "bs-guards-go check" runs: go-mod-tidy, vet,
                     golangci-lint and the other guards that do not run
                     the tests again, each under its own line (see
                     "bs-guards-go check -h")
  tz-matrix          the tests in three time zones, with -count=1
  shuffle            go test -race -shuffle=on -count=2

tz-matrix and shuffle are apart from check because they run the tests
again and cannot use go's test cache.

At a go.work root with no go.mod, ci runs every guard from that directory
with the patterns, and exits 2.

golangci-lint v2 must be on PATH. Without it ci runs the other guards,
without vet and golangci-lint, and exits 2.

Environment:
  GUARDS_CONFIG  golangci-lint config file for check
  GOTMPDIR       go's temporary files (default $HOME/.cache/go-tmp)

Exit: 0 when every step is clean, 1 when a step has findings or a test
fails, 2 when a tool or the build fails, or golangci-lint is missing.
`

const conventionsRecord = ".bjornstack/conventions.md"

const guardsModule = "github.com/gaqzi/bjornstack/guards/go"

// stepResult is the exit code and output of one step.
type stepResult struct {
	name   string
	code   int
	output string
}

// projectFacts are what check and ci find out about the project to choose
// its conditional guards.
type projectFacts struct {
	HasMain              bool
	HasFlagsPackage      bool
	HasTestDir           bool
	HasConventionsRecord bool
}

// wholeModule is what the guards that judge a whole module look at: the
// directory they run in and the patterns that name its packages.
type wholeModule struct {
	root     string
	patterns []string
}

// wholeModuleOf is the module of the nearest go.mod, with hasGoMod true.
// With no go.mod it is the working directory and the caller's patterns.
// It fails when a go.mod cannot be read.
func wholeModuleOf(patterns []string) (module wholeModule, hasGoMod bool, err error) {
	gomod, _, err := nearestGoMod(".")
	if errors.Is(err, errNoGoMod) {
		return wholeModule{root: ".", patterns: patterns}, false, nil
	}
	if err != nil {
		return wholeModule{}, false, err
	}
	return wholeModule{root: filepath.Dir(gomod), patterns: []string{"./..."}}, true, nil
}

// stepSpec is one step to run: an embedded script run with sh, a command,
// or a guard in this process. A script path is relative to the guards
// module.
type stepSpec struct {
	Name     string
	Script   string
	Command  []string
	Args     []string
	Deadcode bool
	// AtRoot runs the step at the module's root instead of the working
	// directory.
	AtRoot bool
	// Findings, when set, is the step: it runs in this process and returns
	// one line per finding, or an error when it cannot look.
	Findings func(module wholeModule) ([]string, error)
}

// stepsStatus is the exit code over the results of check's or ci's steps: 2
// when any step exited above 1, else 1 when any exited 1, else 0.
func stepsStatus(results []stepResult) int {
	status := 0
	for _, r := range results {
		if r.code > 1 {
			return 2
		}
		if r.code == 1 {
			status = 1
		}
	}
	return status
}

// planSteps is check's guards after golangci-lint, in the order they run:
// the guards of every project, then those the facts call for. The
// patterns go to the guards that do not judge the whole module, which
// module names. now is when the run started, for the review dates.
func planSteps(facts projectFacts, module wholeModule, patterns []string, now time.Time) []stepSpec {
	atRoot := func(name, path string, args ...string) stepSpec {
		return stepSpec{Name: name, Script: path, Args: args, AtRoot: true}
	}
	inProcess := func(name string, findings func(wholeModule) ([]string, error)) stepSpec {
		return stepSpec{Name: name, Findings: findings}
	}

	steps := []stepSpec{
		atRoot("cmd-layout", "cmd-layout/check.sh", "."),
		atRoot("test-sections", "test-sections/check.sh", "."),
		{Name: "goleak-present", Script: "goleak-present/check.sh", Args: patterns},
		{Name: "go-fix", Command: append([]string{"go", "fix", "-diff", "-atomictypes=false"}, patterns...)},
		inProcess("bb-real-infra", bbRealInfraFindings),
		inProcess("compliance-names", complianceNamesFindings),
		inProcess("errors-is-as", errorsIsAsFindings),
		atRoot("cover-script", "conv-cover-script/check.sh", "."),
		inProcess("agreed-deviation", agreedDeviationStepFindings),
	}
	if facts.HasMain {
		external := atRoot("external-tests", "conv-external-tests/check.sh", module.patterns...)
		external.Deadcode = true
		steps = append(steps, external)
	}
	if facts.HasFlagsPackage {
		steps = append(steps, atRoot("flag-registry", "conv-flag-registry/check.sh", "."))
	}
	if facts.HasTestDir {
		steps = append(steps, atRoot("test-scope", "conv-test-scope/check.sh", "internal/test"))
	}
	if facts.HasConventionsRecord {
		steps = append(steps, inProcess("conventions-record", func(module wholeModule) ([]string, error) {
			return conventionsRecordFindings(module, now)
		}))
	}
	return steps
}

// slowSteps is what ci runs after check's guards: the steps that run the
// tests again and so cannot use go's test cache.
func slowSteps(patterns []string) []stepSpec {
	return []stepSpec{
		{Name: "tz-matrix", Script: "tz-matrix/check.sh", Args: patterns},
		{Name: "shuffle", Command: append([]string{"go", "test", "-race", "-shuffle=on", "-count=2"}, patterns...)},
	}
}

// tidyStatus is the step's exit code from go mod tidy -diff's exit code
// and stdout. go exits 1 both for a diff and for a failure, so only a
// diff on stdout makes 1 a finding; any other nonzero exit is 2.
func tidyStatus(code int, stdout string) int {
	switch {
	case code == 0:
		return 0
	case code == 1 && strings.HasPrefix(stdout, "diff "):
		return 1
	default:
		return 2
	}
}

// goModTidyStep runs go mod tidy -diff in the working directory, which
// changes no file. The output of a finding is the diff; that of a
// failure also holds go's messages.
func goModTidyStep(env []string) stepResult {
	const name = "go-mod-tidy"
	var diff, messages bytes.Buffer
	cmd := exec.Command("go", "mod", "tidy", "-diff")
	// The caller's GOFLAGS can hide a finding, as -e or -modfile does.
	cmd.Env = append(env[:len(env):len(env)], "GOFLAGS=-mod=readonly")
	cmd.Stdout = &diff
	cmd.Stderr = &messages
	code := 0
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return stepResult{name: name, code: 2, output: fmt.Sprintf("running go mod tidy -diff: %v", err)}
		}
		code = tidyStatus(exit.ExitCode(), diff.String())
	}
	output := diff.String()
	if code > 1 {
		output += messages.String()
	}
	return stepResult{name: name, code: code, output: strings.TrimRight(output, "\n")}
}

// runCI is the ci subcommand: args are what follows "ci". It returns
// the process exit code.
func runCI(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprint(stdout, ciUsage)
		return 0
	}
	if err := refuseFlags(args); err != nil {
		fmt.Fprintf(stderr, "ci: %v\n", err)
		return 2
	}
	patterns := args
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	env, err := guardEnv()
	if err != nil {
		fmt.Fprintf(stderr, "ci: %v\n", err)
		return 2
	}
	module, _, err := wholeModuleOf(patterns)
	if err != nil {
		fmt.Fprintf(stderr, "ci: %v\n", err)
		return 2
	}
	scripts, err := os.MkdirTemp("", "bs-guards-go-scripts-*")
	if err != nil {
		fmt.Fprintf(stderr, "ci: making a directory for the embedded scripts: %v\n", err)
		return 2
	}
	defer os.RemoveAll(scripts)

	fmt.Fprintln(stdout, "== check")
	var results []stepResult
	var usableLint *lintSetup
	lint, err := setUpLint()
	if err != nil {
		fmt.Fprintf(stderr, "check: %v\n", err)
		results = append(results, stepResult{name: "vet and golangci-lint", code: 2})
	} else {
		defer lint.cleanup()
		usableLint = &lint
		if lint.uncheckedWork != "" {
			fmt.Fprintf(stderr, "check: there is no go.mod and %s applies, so the project import rules were not checked; run check inside each module for them\n", lint.uncheckedWork)
		}
	}

	run := guardRun{command: "ci", module: module, patterns: patterns, env: env, scripts: scripts, now: time.Now()}
	results = append(results, run.checkGuards(usableLint, stdout, stderr)...)
	results = append(results, run.steps(slowSteps(patterns), stdout)...)

	status := stepsStatus(results)
	if status == 2 {
		fmt.Fprintln(stderr, "ci: a tool or the build failed in a step; see the output above")
	}
	return status
}

// guardRun is one run of the guards, by the command named.
type guardRun struct {
	command  string
	module   wholeModule
	patterns []string
	env      []string
	scripts  string
	now      time.Time
}

// checkGuards runs check's guards, each under its "== <name>" line, and
// returns their results. vet and golangci-lint are left out when lint is
// nil. When the project's facts cannot be found, the conditional guards
// are left out, named on stderr, with a result of 2.
func (r guardRun) checkGuards(lint *lintSetup, stdout, stderr io.Writer) []stepResult {
	// Under GOFLAGS=-mod=mod, go list and the later guards rewrite go.mod,
	// so its tidiness is checked before them.
	tidy := goModTidyStep(r.env)
	fmt.Fprintf(stdout, "== %s\n", tidy.name)
	printOutput(stdout, tidy.output)
	results := []stepResult{tidy}

	if lint != nil {
		results = append(results, runLint(*lint, r.env, r.patterns, stdout, stderr))
	}

	// On an error the facts are empty, which leaves out the conditional guards.
	facts, err := findProjectFacts(r.env, r.module.root, r.module.patterns)
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v; external-tests, flag-registry, test-scope and conventions-record were not run\n", r.command, err)
		results = append(results, stepResult{name: "project facts", code: 2})
	}
	return append(results, r.steps(planSteps(facts, r.module, r.patterns, r.now), stdout)...)
}

// steps runs each spec under its "== <name>" line and returns the results.
func (r guardRun) steps(specs []stepSpec, stdout io.Writer) []stepResult {
	var results []stepResult
	for _, spec := range specs {
		fmt.Fprintf(stdout, "== %s\n", spec.Name)
		res := r.step(spec)
		printOutput(stdout, res.output)
		results = append(results, res)
	}
	return results
}

// step runs one step.
func (r guardRun) step(spec stepSpec) stepResult {
	if spec.Findings != nil {
		return findingsResult(spec, r.module)
	}
	env := r.env
	if spec.Deadcode {
		deadcode, err := buildDeadcode(env, r.scripts)
		if err != nil {
			return stepResult{name: spec.Name, code: 2, output: "building deadcode: " + err.Error()}
		}
		env = append(env[:len(env):len(env)], "DEADCODE="+deadcode)
	}
	command := spec.Command
	if spec.Script != "" {
		path, err := writeScript(r.scripts, spec.Script)
		if err != nil {
			return stepResult{name: spec.Name, code: 2, output: err.Error()}
		}
		command = append([]string{"sh", path}, spec.Args...)
	}
	dir := ""
	if spec.AtRoot {
		dir = r.module.root
	}
	res := runToolIn(env, dir, command[0], command[1:]...)
	return stepResult{name: spec.Name, code: res.code, output: res.output}
}

// findingsResult runs a step that runs in this process: 2 when it cannot
// look, else 1 when it has findings.
func findingsResult(spec stepSpec, module wholeModule) stepResult {
	lines, err := spec.Findings(module)
	if err != nil {
		return stepResult{name: spec.Name, code: 2, output: err.Error()}
	}
	code := 0
	if len(lines) > 0 {
		code = 1
	}
	return stepResult{name: spec.Name, code: code, output: strings.Join(lines, "\n")}
}

// buildDeadcode builds deadcode under dir and returns the binary's path.
// It builds in a copy of the guards module's go.mod and go.sum, not in
// the project's module, and ignores the caller's GOWORK and GOFLAGS. The
// error of a failed build holds go's output.
func buildDeadcode(env []string, dir string) (string, error) {
	module := filepath.Join(dir, "deadcode-module")
	if err := os.CopyFS(module, guardscripts.Module); err != nil {
		return "", fmt.Errorf("copying the guards module's go.mod and go.sum to %s: %w", module, err)
	}
	env = append(env[:len(env):len(env)], "GOWORK=off", "GOFLAGS=-mod=readonly")
	// go build -C reads a relative -o from the module's directory.
	build := runTool(env, "go", "build", "-C", module, "-o", "../deadcode", "golang.org/x/tools/cmd/deadcode")
	if build.code != 0 {
		return "", fmt.Errorf("go build in %s exited %d: %s", module, build.code, build.output)
	}
	return filepath.Join(dir, "deadcode"), nil
}

// writeScript writes an embedded script under dir, keeping its path,
// and returns where it is.
func writeScript(dir, script string) (string, error) {
	body, err := fs.ReadFile(guardscripts.Scripts, script)
	if err != nil {
		return "", fmt.Errorf("reading the embedded script %s: %w", script, err)
	}
	path := filepath.Join(dir, script)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("making the directory of %s: %w", path, err)
	}
	if err := os.WriteFile(path, body, 0o644); err != nil {
		return "", fmt.Errorf("writing the embedded script to %s: %w", path, err)
	}
	return path, nil
}

// findProjectFacts looks at the module in dir and the patterns' packages,
// listed from dir, for the conditions of the conditional guards. It
// returns an error quoting the output of go list when go list fails, and
// one naming the directory when the directory walk fails.
func findProjectFacts(env []string, dir string, patterns []string) (projectFacts, error) {
	list := runToolIn(env, dir, "go", append([]string{"list", "-f", "{{.Name}}"}, patterns...)...)
	if list.code != 0 {
		return projectFacts{}, fmt.Errorf("listing the packages of %v: go list exited %d: %s", patterns, list.code, list.output)
	}

	var entries []string
	err := fs.WalkDir(os.DirFS(dir), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if d.IsDir() {
			if skippedDir(d.Name()) {
				return fs.SkipDir
			}
			entries = append(entries, path+"/")
			return nil
		}
		entries = append(entries, path)
		return nil
	})
	if err != nil {
		return projectFacts{}, fmt.Errorf("walking %s for the project's files: %w", dir, err)
	}

	facts := projectFactsFrom(strings.Fields(list.output), entries)
	if _, err := os.Stat(filepath.Join(dir, conventionsRecord)); err == nil {
		facts.HasConventionsRecord = true
	}
	return facts, nil
}

// projectFactsFrom decides the facts that package names and project
// entries give. Entries are slash-separated paths relative to the
// project root; a directory carries a trailing slash. It ignores
// entries under a skipped directory, and leaves HasConventionsRecord
// unset.
func projectFactsFrom(packageNames []string, entries []string) projectFacts {
	var facts projectFacts
	for _, name := range packageNames {
		if name == "main" {
			facts.HasMain = true
		}
	}
	for _, entry := range entries {
		if underSkippedDir(entry) {
			continue
		}
		if entry == "internal/test/" {
			facts.HasTestDir = true
		}
		dir, file := path.Split(entry)
		if strings.HasSuffix(file, ".go") && !strings.HasSuffix(file, "_test.go") && path.Base(dir) == "flags" {
			facts.HasFlagsPackage = true
		}
	}
	return facts
}

// underSkippedDir reports whether a directory above the entry's own
// name is skipped.
func underSkippedDir(entry string) bool {
	parts := strings.Split(strings.TrimSuffix(entry, "/"), "/")
	for _, dir := range parts[:len(parts)-1] {
		if skippedDir(dir) {
			return true
		}
	}
	return false
}

// skippedDir reports whether a directory of this name is left out when
// looking at the project: a name starting with a dot, vendor, or
// node_modules.
func skippedDir(name string) bool {
	return strings.HasPrefix(name, ".") || name == "vendor" || name == "node_modules"
}
