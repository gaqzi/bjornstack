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

	guardscripts "github.com/gaqzi/bjornstack/guards/go"
)

const ciUsage = `Usage: bs-guards-go ci [-h|--help] [package pattern...]   (default ./...)

Run from inside a project, in CI. ci runs, in order, each one headed by
a "== <name>" line, and never stops at the first that finds something:
  go-mod-tidy      go.mod and go.sum are tidy (go mod tidy -diff)
  check            what "bs-guards-go check" runs
  tz-matrix        the tests in three time zones, with -count=1
  shuffle          go test -race -shuffle=on -count=2
  cmd-layout, test-sections, goleak-present, go-fix
  bb-real-infra, compliance-names, errors-is-as, cover-script,
  agreed-deviation   every nolint but errcheck's names an agreed deviation
and, when the project calls for it:
  external-tests     a main package is among the patterns
  flag-registry      a non-test .go file lies under a directory named flags
  test-scope         ./internal/test exists
  conventions-record .bjornstack/conventions.md exists

golangci-lint v2 must be on PATH (see "bs-guards-go check -h").

Environment:
  GUARDS_CONFIG  golangci-lint config file for check
  GOTMPDIR       go's temporary files (default $HOME/.cache/go-tmp)

Exit: 0 when every step is clean, 1 when a step has findings or a test
fails, 2 when a tool or the build fails, or golangci-lint is missing.
`

const conventionsRecord = ".bjornstack/conventions.md"

const guardsModule = "github.com/gaqzi/bjornstack/guards/go"

// stepResult is the exit code and output of one ci step.
type stepResult struct {
	name   string
	code   int
	output string
}

// projectFacts are what ci finds out about the project to choose its
// conditional steps.
type projectFacts struct {
	HasMain              bool
	HasFlagsPackage      bool
	HasTestDir           bool
	HasConventionsRecord bool
}

// stepSpec is one step to run: an embedded script run with sh, or a
// command. A script path is relative to the guards module.
type stepSpec struct {
	Name     string
	Script   string
	Command  []string
	Args     []string
	Deadcode bool
	// Run, when set, is the step: it runs in this process and its
	// output and exit code are the step's.
	Run func(stdout, stderr io.Writer) int
}

// stepsStatus is ci's exit code: 2 when any step exited above 1, else 1
// when any exited 1, else 0.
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

// planSteps is the steps after check, in the order they run: the steps
// of every project, then those the facts call for.
func planSteps(facts projectFacts, patterns []string) []stepSpec {
	script := func(name, path string, args ...string) stepSpec {
		return stepSpec{Name: name, Script: path, Args: args}
	}
	command := func(name string, command ...string) stepSpec {
		return stepSpec{Name: name, Command: command}
	}
	run := func(pkg string) []string { return []string{"go", "run", guardsModule + "/" + pkg} }

	steps := []stepSpec{
		script("tz-matrix", "tz-matrix/check.sh", patterns...),
		command("shuffle", append([]string{"go", "test", "-race", "-shuffle=on", "-count=2"}, patterns...)...),
		script("cmd-layout", "cmd-layout/check.sh", "."),
		script("test-sections", "test-sections/check.sh", "."),
		script("goleak-present", "goleak-present/check.sh", patterns...),
		command("go-fix", append([]string{"go", "fix", "-diff", "-atomictypes=false"}, patterns...)...),
		command("bb-real-infra", append(run("conv-bb-real-infra/cmd/bb-real-infra"), ".")...),
		command("compliance-names", append(run("conv-compliance-names/cmd/conv-compliance-names"), append([]string{"-C", "."}, patterns...)...)...),
		command("errors-is-as", append(run("conv-errors-is-as/cmd/conv-errors-is-as"), append([]string{"-C", "."}, patterns...)...)...),
		script("cover-script", "conv-cover-script/check.sh", "."),
		{Name: "agreed-deviation", Run: func(stdout, stderr io.Writer) int {
			return runAgreedDeviation(nil, stdout, stderr)
		}},
	}
	if facts.HasMain {
		external := script("external-tests", "conv-external-tests/check.sh", patterns...)
		external.Deadcode = true
		steps = append(steps, external)
	}
	if facts.HasFlagsPackage {
		steps = append(steps, script("flag-registry", "conv-flag-registry/check.sh", "."))
	}
	if facts.HasTestDir {
		steps = append(steps, script("test-scope", "conv-test-scope/check.sh", "internal/test"))
	}
	if facts.HasConventionsRecord {
		steps = append(steps, command("conventions-record", append(run("conv-conventions-record/cmd/conventions-record"), conventionsRecord)...))
	}
	return steps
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
	patterns := args
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	env, err := toolEnv()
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

	// Under GOFLAGS=-mod=mod, go list and the later steps rewrite go.mod,
	// so its tidiness is checked before them.
	tidy := goModTidyStep(env)
	fmt.Fprintf(stdout, "== %s\n", tidy.name)
	printOutput(stdout, tidy.output)
	results := []stepResult{tidy}

	facts, err := findProjectFacts(env, patterns)
	if err != nil {
		fmt.Fprintf(stderr, "ci: %v\n", err)
		return 2
	}

	fmt.Fprintln(stdout, "== check")
	results = append(results, stepResult{name: "check", code: runCheck(patterns, stdout, stderr)})

	for _, spec := range planSteps(facts, patterns) {
		fmt.Fprintf(stdout, "== %s\n", spec.Name)
		res := runStep(spec, scripts, env)
		printOutput(stdout, res.output)
		results = append(results, res)
	}
	status := stepsStatus(results)
	if status == 2 {
		fmt.Fprintln(stderr, "ci: a tool or the build failed in a step; see the output above")
	}
	return status
}

// runStep runs one step with the project as its working directory.
func runStep(spec stepSpec, scripts string, env []string) stepResult {
	if spec.Run != nil {
		var out, errOut bytes.Buffer
		code := spec.Run(&out, &errOut)
		output := out.String()
		if code > 1 {
			output += errOut.String()
		}
		return stepResult{name: spec.Name, code: code, output: strings.TrimRight(output, "\n")}
	}
	if spec.Deadcode {
		deadcode, err := buildDeadcode(env, scripts)
		if err != nil {
			return stepResult{name: spec.Name, code: 2, output: "building deadcode: " + err.Error()}
		}
		env = append(env[:len(env):len(env)], "DEADCODE="+deadcode)
	}
	command := spec.Command
	if spec.Script != "" {
		path, err := writeScript(scripts, spec.Script)
		if err != nil {
			return stepResult{name: spec.Name, code: 2, output: err.Error()}
		}
		command = append([]string{"sh", path}, spec.Args...)
	}
	res := runTool(env, command[0], command[1:]...)
	return stepResult{name: spec.Name, code: res.code, output: res.output}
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

// findProjectFacts looks at the working directory and the patterns'
// packages for the conditions of the conditional steps. It returns an
// error quoting the output of go list when go list fails, and one
// naming the path when the directory walk fails.
func findProjectFacts(env []string, patterns []string) (projectFacts, error) {
	list := runTool(env, "go", append([]string{"list", "-f", "{{.Name}}"}, patterns...)...)
	if list.code != 0 {
		return projectFacts{}, fmt.Errorf("listing the packages of %v: go list exited %d: %s", patterns, list.code, list.output)
	}

	var entries []string
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		if d.IsDir() {
			if skippedDir(d.Name()) {
				return filepath.SkipDir
			}
			entries = append(entries, filepath.ToSlash(path)+"/")
			return nil
		}
		entries = append(entries, filepath.ToSlash(path))
		return nil
	})
	if err != nil {
		return projectFacts{}, fmt.Errorf("walking the project for its files: %w", err)
	}

	facts := projectFactsFrom(strings.Fields(list.output), entries)
	if _, err := os.Stat(conventionsRecord); err == nil {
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
