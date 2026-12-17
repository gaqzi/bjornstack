package gen

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// verdict is run-all's line for one guard.
type verdict struct {
	ok       bool
	problems string
	stderr   string // run-all's own stderr, for a guard it printed no verdict for
}

// runAll runs run-all.sh for the named guards with its logs in logs and
// returns each guard's verdict. A non-zero exit of run-all is its way
// of saying a guard failed, so only a failure to run it is an error.
func runAll(dir string, names []string, logs string) (map[string]verdict, error) {
	if len(names) == 0 {
		return nil, nil
	}
	script := filepath.Join(dir, "run-all.sh")
	cmd := exec.Command("sh", append([]string{script}, names...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "LOGS="+logs)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return nil, fmt.Errorf("running %s: %w", script, err)
		}
	}
	verdicts := parseVerdicts(stdout.String())
	for _, name := range names {
		if _, ok := verdicts[name]; !ok {
			verdicts[name] = verdict{stderr: strings.TrimSpace(stderr.String())}
		}
	}
	return verdicts, nil
}

var okLine = regexp.MustCompile(`^ok\s+(\S+)`)

// parseVerdicts reads run-all's `ok   <name> ...` and
// `FAIL <name>: <problems>` lines; other lines are ignored.
func parseVerdicts(out string) map[string]verdict {
	verdicts := map[string]verdict{}
	for _, line := range strings.Split(out, "\n") {
		if m := okLine.FindStringSubmatch(line); m != nil {
			verdicts[m[1]] = verdict{ok: true}
			continue
		}
		rest, found := strings.CutPrefix(line, "FAIL ")
		if !found {
			continue
		}
		name, problems := rest, ""
		if i := strings.IndexAny(rest, " :"); i >= 0 {
			name, problems = rest[:i], strings.TrimLeft(rest[i:], " :;")
		}
		verdicts[name] = verdict{problems: strings.TrimSpace(problems)}
	}
	return verdicts
}

// check is one command run-all ran for a guard.
type check struct {
	n    int
	kind string
	cmd  string
	out  string
	exit int
}

var cmdFile = regexp.MustCompile(`^(.+)\.(\d+)\.(bad|good|build)\.cmd$`)

// readChecks reads the checks run-all logged for one guard, in order.
func readChecks(logs, guard string) ([]check, error) {
	entries, err := os.ReadDir(logs)
	if err != nil {
		return nil, fmt.Errorf("listing logs in %s: %w", logs, err)
	}
	var checks []check
	for _, e := range entries {
		m := cmdFile.FindStringSubmatch(e.Name())
		if m == nil || m[1] != guard {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		base := filepath.Join(logs, guard+"."+m[2]+"."+m[3])
		c := check{n: n, kind: m[3]}
		cmd, err := readText(base + ".cmd")
		if err != nil {
			return nil, err
		}
		c.cmd = strings.TrimSuffix(cmd, "\n")
		if c.out, err = readText(base + ".log"); err != nil {
			return nil, err
		}
		status, err := readText(base + ".exit")
		if err != nil {
			return nil, err
		}
		if c.exit, err = strconv.Atoi(strings.TrimSpace(status)); err != nil {
			return nil, fmt.Errorf("reading the exit status in %s.exit: %w", base, err)
		}
		checks = append(checks, c)
	}
	sort.Slice(checks, func(i, j int) bool { return checks[i].n < checks[j].n })
	return checks, nil
}
