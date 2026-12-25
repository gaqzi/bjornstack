package test_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type result struct {
	Exit   int
	Stdout string
	Stderr string
}

// flagged is a run that flags the lines. "exit status 1" is go run's own.
func flagged(lines ...string) result {
	return result{Exit: 1, Stdout: strings.Join(lines, "\n") + "\n", Stderr: "exit status 1\n"}
}

func clean() result { return result{} }

// cleanEnv drops what a caller's environment could steer the script or git
// with; git rebase --exec exports GIT_DIR.
func cleanEnv() []string {
	return slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "GIT_") ||
			strings.HasPrefix(kv, "GITHUB_TOKEN=") ||
			strings.HasPrefix(kv, "SOURCE_DRIFT_")
	})
}

// run starts script/source-drift in dir. A later env entry wins.
func run(t *testing.T, dir string, env []string, args ...string) result {
	t.Helper()
	script, err := filepath.Abs("../../../source-drift")
	require.NoError(t, err, "expected to locate the script")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "sh", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(), env...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = 10 * time.Second

	err = cmd.Run()

	var exit *exec.ExitError
	if err != nil {
		require.ErrorAs(t, err, &exit, "expected %v to run to an exit", cmd.Args)
	}
	return result{Exit: cmd.ProcessState.ExitCode(), Stdout: stdout.String(), Stderr: stderr.String()}
}

// runOn writes goMD to a fresh directory and runs the script on it by a
// relative path, against the GitHub API at api.
func runOn(t *testing.T, goMD, api string, env ...string) result {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.md"), goMD)
	base := []string{
		"SOURCE_DRIFT_GITHUB_API=" + api,
		"SOURCE_DRIFT_GIT_BASE=" + filepath.Join(dir, "no-repos"),
	}
	return run(t, dir, append(base, env...), "go.md")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	err := os.WriteFile(path, []byte(content), 0o644)
	require.NoError(t, err, "expected to write %s", path)
}

const sourcesTable = "## Sources\n\n" +
	"| Key | Source | Pin |\n" +
	"|---|---|---|\n" +
	"| owner comment, owner ruling | Comments on a bead | read 2026-11-17 |\n" +
	"| bs-6nd | Bead description | closed 2026-03-21 |\n" +
	"| bs-n8et.68, bs-n8et.81 | Bead descriptions | closed 2026-12-23 |\n" +
	"| coordinator call | A call | 2026-11-16 |\n" +
	"| P0 | Briefs | briefkasten `b4bc5df`, read 2026-11-03 |\n" +
	"| TD | References | plugin 1.16.0, read 2026-11-03 |\n" +
	"| R | `tmp/exp_test.go` | read 2026-11-03 |\n" +
	"| EG | Effective Go | read 2026-11-16 |\n" +
	"| CS | \"Contexts and structs\" | posted 2021-02-24, read 2026-11-16 |\n" +
	"| ER | \"Working with Errors\" | posted 2019-10-17, read 2026-11-16 |\n" +
	"| ML | \"Organizing a Go module\" | read 2026-11-16 |\n" +
	"| RN21-RN27 | Release notes | read 2026-11-16 |\n" +
	"| TC, CRC | Go Wiki | `go.googlesource.com/wiki` `fe2268bb04c9`, read 2026-11-16 |\n" +
	"| G, D, BP | Google Go style guide | `github.com/google/styleguide` `a9c5f82b1981`, read 2026-11-16 |\n" +
	"| U | Uber Go Style Guide, `style.md` | `github.com/uber-go/guide` `1d60a91aa5e8`, read 2026-11-16 |\n" +
	"| JB | JetBrains | `github.com/JetBrains/go-modern-guidelines` `155dc7c`, read 2026-11-16 |\n" +
	"| T, TF, EH, CX, PL, SI, SF | samber skills | `github.com/samber/cc-skills-golang` `d68d80a`, read 2026-11-16 |\n" +
	"| CU | cxuu | `github.com/cxuu/golang-skills` `91f0c2e`, read 2026-11-16 |\n" +
	"| ES | eduardo-sl | `github.com/eduardo-sl/go-agent-skills` `e25b517`, read 2026-11-16 |\n"

func rule(id, source string) string {
	return "**" + id + ".** A rule.\nSource: " + source + ".\nRows: A 1.\n"
}

func differingRule(id, source string) string {
	return "**" + id + ".** A rule.\nSource: " + source + ".\nDiffers: we do otherwise.\nRows: A 1.\n"
}

func goMD(rules ...string) string {
	return "# Go\n\n" + strings.Join(rules, "\n") + "\n" + sourcesTable
}

type response struct {
	status int
	body   string
}

type changedFile struct {
	Filename string `json:"filename"`
	Status   string `json:"status"`
	Patch    string `json:"patch,omitempty"`
}

func modified(path, patch string) changedFile {
	return changedFile{Filename: path, Status: "modified", Patch: patch}
}

// ahead is a comparison of a pin with a HEAD that has moved on from it.
func ahead(files ...changedFile) response {
	body, err := json.Marshal(map[string]any{"status": "ahead", "files": append([]changedFile{}, files...)})
	if err != nil {
		panic(err)
	}
	return response{status: http.StatusOK, body: string(body)}
}

type request struct {
	URI  string
	Auth string
}

// fakeGitHub answers by request URI, 404 for any other, and records requests.
type fakeGitHub struct {
	url       string
	responses map[string]response

	mu       sync.Mutex
	requests []request
}

func newGitHub(t *testing.T, responses map[string]response) *fakeGitHub {
	t.Helper()
	f := &fakeGitHub{responses: responses}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	f.url = srv.URL
	return f
}

func (f *fakeGitHub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	f.requests = append(f.requests, request{URI: r.URL.RequestURI(), Auth: r.Header.Get("Authorization")})
	f.mu.Unlock()
	res, ok := f.responses[r.URL.RequestURI()]
	if !ok {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return
	}
	// GitHub wraps a file's content in JSON unless the raw form is asked for.
	if strings.Contains(r.URL.Path, "/contents/") && r.Header.Get("Accept") != "application/vnd.github.raw+json" {
		http.Error(w, "the raw media type was not asked for", http.StatusNotAcceptable)
		return
	}
	w.WriteHeader(res.status)
	_, _ = w.Write([]byte(res.body))
}

// seen is the requests made, sorted: their order is not part of the contract.
func (f *fakeGitHub) seen() []request {
	f.mu.Lock()
	defer f.mu.Unlock()
	got := slices.Clone(f.requests)
	slices.SortFunc(got, func(a, b request) int { return strings.Compare(a.URI, b.URI) })
	return got
}

const (
	uberCompare  = "/repos/uber-go/guide/compare/1d60a91aa5e8...HEAD"
	uberContents = "/repos/uber-go/guide/contents/style.md?ref=1d60a91aa5e8"
	styleCompare = "/repos/google/styleguide/compare/a9c5f82b1981...HEAD"
)

// styleMD is uber-go/guide's style.md at the pin, one element per line, so
// element i is line i+1.
var styleMD = strings.Join([]string{
	"# Uber Go Style Guide",
	"",
	"## Channel Size is One or None", // 3
	"",
	"Channels are unbuffered.", // 5
	"",
	"## Start Enums at One", // 7
	"",
	"Start enums at one.", // 9
	"",
	"```sh",
	"# not a heading", // 12
	"go vet",
	"```",
	"",
	"### Zero values", // 16
	"",
	"Zero means unset.", // 18
	"",
	"## Use `\"time\"` to handle time", // 20
	"",
	"Time is hard.", // 22
}, "\n") + "\n"

func uber(t *testing.T, compare response) *fakeGitHub {
	t.Helper()
	return newGitHub(t, map[string]response{
		uberCompare:  compare,
		uberContents: {status: http.StatusOK, body: styleMD},
	})
}

// failedSources cuts each failure line on stderr after its source and group,
// leaving out the reason, and sorts the lines.
func failedSources(stderr string) []string {
	var got []string
	for line := range strings.Lines(stderr) {
		line = strings.TrimSuffix(line, "\n")
		if source, _, ok := strings.Cut(line, "): "); ok {
			line = source + ")"
		}
		got = append(got, line)
	}
	slices.Sort(got)
	return got
}

func sortedLines(s string) []string {
	got := slices.Collect(strings.Lines(s))
	slices.Sort(got)
	return got
}

// git runs git in dir with a fixed identity and no outside configuration.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(),
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
	)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "expected git %v to succeed:\n%s", args, out)
	return strings.TrimSpace(string(out))
}

// bareRepo makes <base>/name with one commit of before and one of after, and
// returns base and the first commit's short hash.
func bareRepo(t *testing.T, name string, before, after map[string]string) (base, pin string) {
	t.Helper()
	work, base := t.TempDir(), t.TempDir()
	git(t, work, "init", "--quiet", "--initial-branch=main")
	commit := func(files map[string]string) {
		for path, content := range files {
			writeFile(t, filepath.Join(work, path), content)
		}
		git(t, work, "add", ".")
		git(t, work, "commit", "--quiet", "-m", "change")
	}
	commit(before)
	pin = git(t, work, "rev-parse", "--short=12", "HEAD")
	commit(after)
	git(t, base, "clone", "--quiet", "--bare", work, name)
	return base, pin
}

// pinCells finds, for each wanted key, its "not checked:" line and keeps the
// wanted date when the line holds it, else the line.
func pinCells(stdout string, want map[string]string) map[string]string {
	got := map[string]string{}
	for line := range strings.Lines(stdout) {
		rest, ok := strings.CutPrefix(line, "not checked: ")
		if !ok {
			continue
		}
		cell, pin, _ := strings.Cut(rest, ": ")
		for key := range strings.SplitSeq(cell, ",") {
			key = strings.TrimSpace(key)
			// The coordinator's row may or may not carry its date in the key.
			if strings.HasPrefix(key, "coordinator call") {
				key = "coordinator call"
			}
			date, wanted := want[key]
			if !wanted {
				continue
			}
			got[key] = strings.TrimSpace(line)
			if strings.Contains(pin, date) {
				got[key] = date
			}
		}
	}
	return got
}
