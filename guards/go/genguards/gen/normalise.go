package gen

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	beadsWord = regexp.MustCompile(`(?:^|\s)BEADS_DIR=(\S+)`)
	// "ok  \tpkg\t0.012s", "FAIL\tpkg\t0.003s" and "(cached)".
	packageTiming = regexp.MustCompile(`(?m)^(ok  \t[^\t\n]+|FAIL\t[^\t\n]+)\t(?:\d+\.\d+s|\(cached\))`)
	testTiming    = regexp.MustCompile(`(?m)^(\s*--- FAIL: \S+) \(\d+\.\d+s\)`)
	offset        = regexp.MustCompile(` \+0x[0-9a-f]+`)
	// A trailing ? marks a stack argument the runtime is unsure of.
	uncertainHex = regexp.MustCompile(`0x[0-9a-fA-F]+\?`)
	hexAddress   = regexp.MustCompile(`0x[0-9a-fA-F]{4,}`)
	loopbackPort = regexp.MustCompile(`127\.0\.0\.1:\d+`)
	goroutineID  = regexp.MustCompile(`([Gg])oroutine \d+`)
	shuffleSeed  = regexp.MustCompile(`-test\.shuffle \d+`)
	// The two access lines of a race report name the read or write;
	// which side the detector reports first varies from run to run.
	raceAccess         = regexp.MustCompile(`(?m)^(?:Atomic )?(?:Read|Write) at `)
	racePreviousAccess = regexp.MustCompile(`(?m)^Previous (?:atomic )?(?:read|write) at `)
	raceGoroutine      = regexp.MustCompile(`(?m)^Goroutine \d+ \([a-z ]+\)`)
)

// normaliser is the one ordered list of rewrites applied to every
// command line and every output, so a regenerated README does not
// change with the machine or the run.
type normaliser []func(string) string

// newNormaliser builds the rule list for one guard: its absolute
// directory, the bin directory of the logs, the demo beads directory
// named by a BEADS_DIR= word of its commands, then the go test
// timings and the other run-to-run numbers. machinePaths are the Go
// root and module cache of this machine, written $GOROOT and
// $GOMODCACHE right after the guard directory. After the demo beads
// directory come the guards directory, written .., and the home
// directory, written $HOME where it ends at a path boundary.
func newNormaliser(guardDir, binDir string, commands []string, machinePaths goPaths, home string) normaliser {
	rules := normaliser{
		replacing(guardDir, "."),
		replacing(binDir, "bin"),
	}
	if machinePaths.root != "" {
		rules = append(rules, replacing(machinePaths.root, "$GOROOT"))
	}
	if machinePaths.modCache != "" {
		rules = append(rules, replacing(machinePaths.modCache, "$GOMODCACHE"))
	}
	for _, cmd := range commands {
		if m := beadsWord.FindStringSubmatch(cmd); m != nil {
			rules = append(rules, replacing(m[1], "$BEADS_DIR"))
			break
		}
	}
	rules = append(rules, replacing(filepath.Dir(guardDir), ".."))
	if home != "" {
		rules = append(rules, replacingHome(home))
	}
	return append(rules,
		func(s string) string { return packageTiming.ReplaceAllString(s, "$1") },
		func(s string) string { return testTiming.ReplaceAllString(s, "$1") },
		func(s string) string { return offset.ReplaceAllString(s, "") },
		func(s string) string { return uncertainHex.ReplaceAllString(s, "0xADDR?") },
		func(s string) string { return hexAddress.ReplaceAllString(s, "0xADDR") },
		func(s string) string { return loopbackPort.ReplaceAllString(s, "127.0.0.1:PORT") },
		func(s string) string { return raceAccess.ReplaceAllString(s, "Access at ") },
		func(s string) string { return racePreviousAccess.ReplaceAllString(s, "Previous access at ") },
		func(s string) string { return raceGoroutine.ReplaceAllString(s, "Goroutine N (STATE)") },
		func(s string) string { return goroutineID.ReplaceAllString(s, "${1}oroutine N") },
		func(s string) string { return shuffleSeed.ReplaceAllString(s, "-test.shuffle N") },
		elideRangeInfos,
	)
}

// spewRangeInfosHeader matches the first line of a spew dump of a
// rangeInfos slice, capturing the prefix and indent before its name.
var spewRangeInfosHeader = regexp.MustCompile(`^(.*?)rangeInfos: \(\[\]interface \{\}\) \(len=\d+\) \{$`)

// elideRangeInfos replaces each spew rangeInfos block, from its header
// line to its matching close line, with one line saying the order
// varies. The order of its entries varies between runs, so the block
// cannot be compared. The close line has the header's prefix and
// indent followed by "}" or "},"; it is consumed with the block.
func elideRangeInfos(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		m := spewRangeInfosHeader.FindStringSubmatch(lines[i])
		if m == nil {
			out = append(out, lines[i])
			continue
		}
		closeIdx := -1
		for j := i + 1; j < len(lines); j++ {
			if lines[j] == m[1]+"}" || lines[j] == m[1]+"}," {
				closeIdx = j
				break
			}
		}
		if closeIdx < 0 {
			out = append(out, lines[i])
			continue
		}
		out = append(out, m[1]+"rangeInfos: <elided: order varies>")
		i = closeIdx
	}
	return strings.Join(out, "\n")
}

// goPaths are the directories of this machine that appear in Go's output.
type goPaths struct{ root, modCache string }

// readGoPaths asks the go command for its GOROOT and GOMODCACHE.
func readGoPaths() (goPaths, error) {
	out, err := exec.Command("go", "env", "GOROOT", "GOMODCACHE").Output()
	if err != nil {
		return goPaths{}, fmt.Errorf("running go env GOROOT GOMODCACHE: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 {
		return goPaths{}, fmt.Errorf("go env GOROOT GOMODCACHE printed %d lines, want 2: %q", len(lines), out)
	}
	return goPaths{root: lines[0], modCache: lines[1]}, nil
}

// usableHome is home without trailing slashes, or "" when it is empty
// or the root, which no rule or check can use.
func usableHome(home string) string {
	return strings.TrimRight(home, "/")
}

// replacingHome writes home as $HOME where it is followed by a path
// separator, whitespace, a quote, a colon or the end of the text.
func replacingHome(home string) func(string) string {
	re := regexp.MustCompile(regexp.QuoteMeta(home) + `(/|[\s"':]|$)`)
	return func(s string) string { return re.ReplaceAllString(s, "$$HOME${1}") }
}

func replacing(old, replacement string) func(string) string {
	return func(s string) string { return strings.ReplaceAll(s, old, replacement) }
}

func (n normaliser) apply(s string) string {
	for _, rule := range n {
		s = rule(s)
	}
	return s
}

// normaliseChecks returns the checks of the named guard with the rule
// list applied to each command and output; an output also loses its
// trailing whitespace. It is an error when text still holds the home
// directory afterwards, since the README would then name this machine.
func normaliseChecks(name string, checks []check, guardDir, binDir string, machinePaths goPaths, home string) ([]check, error) {
	home = usableHome(home)
	commands := make([]string, len(checks))
	for i, c := range checks {
		commands[i] = c.cmd
	}
	n := newNormaliser(guardDir, binDir, commands, machinePaths, home)
	out := make([]check, len(checks))
	for i, c := range checks {
		c.cmd = n.apply(c.cmd)
		c.out = strings.TrimRight(n.apply(c.out), " \t\r\n")
		if home != "" && (strings.Contains(c.cmd, home) || strings.Contains(c.out, home)) {
			return nil, fmt.Errorf("guard %s: check %d still holds the home directory %s after normalising", name, c.n, home)
		}
		out[i] = c
	}
	return out, nil
}
