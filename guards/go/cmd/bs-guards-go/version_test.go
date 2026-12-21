package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const revision = "0123456789abcdef0123456789abcdef01234567"

func TestVersionLine(t *testing.T) {
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "a tagged module version is printed as given",
			info: &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}},
			want: "bs-guards-go v0.1.0",
		},
		{
			name: "a pseudo-version is printed as given",
			info: &debug.BuildInfo{Main: debug.Module{Version: "v0.1.1-0.20261221120000-abcdef123456"}},
			want: "bs-guards-go v0.1.1-0.20261221120000-abcdef123456",
		},
		{
			name: "a clean devel build shows the first 12 of the revision",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: revision},
					{Key: "vcs.modified", Value: "false"},
				},
			},
			want: "bs-guards-go devel 0123456789ab",
		},
		{
			name: "a modified devel build is marked dirty",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: revision},
					{Key: "vcs.modified", Value: "true"},
				},
			},
			want: "bs-guards-go devel 0123456789ab+dirty",
		},
		{
			name: "an empty version is a devel build",
			info: &debug.BuildInfo{
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: revision},
					{Key: "vcs.modified", Value: "false"},
				},
			},
			want: "bs-guards-go devel 0123456789ab",
		},
		{
			name: "a devel build without a revision shows only devel",
			info: &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			want: "bs-guards-go devel",
		},
		{
			name: "no build info shows only devel",
			info: nil,
			want: "bs-guards-go devel",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := versionLine(tt.info)

			require.Equal(t, tt.want, got, "expected the version line for the build info")
		})
	}
}

func TestRunVersion_WritesOneLine(t *testing.T) {
	orig := readBuildInfo
	t.Cleanup(func() { readBuildInfo = orig })
	readBuildInfo = func() (*debug.BuildInfo, bool) {
		return &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}, true
	}
	var stdout bytes.Buffer

	code := runVersion(&stdout)

	require.Equal(t, 0, code, "expected runVersion to exit 0")
	require.Equal(t, "bs-guards-go v0.1.0\n", stdout.String(), "expected one version line ending in a newline")
}

// environWithoutGit returns the process environment minus every GIT_
// variable, so a run under git rebase --exec cannot point the scratch
// clones at the real repository.
func environWithoutGit() []string {
	var kept []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			kept = append(kept, kv)
		}
	}
	return kept
}

// run runs name with args in dir and env added to the environment, and
// returns stdout; a failure fails the test with the combined output.
func run(t *testing.T, dir string, env []string, name string, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd := exec.CommandContext(t.Context(), name, args...)
	cmd.Dir = dir
	cmd.Env = append(environWithoutGit(), env...)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	require.NoError(t, cmd.Run(), "expected %s %v to succeed in %s: %s", name, args, dir, stderr.String())
	return stdout.String()
}

func requireTools(t *testing.T) {
	t.Helper()
	for _, tool := range []string{"go", "git"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is not available", tool)
		}
	}
	if _, err := os.Stat("../../../../.git"); err != nil {
		t.Skip("the .git directory is not available")
	}
}

// scratchClone clones the repository into a temp dir, copies this package's
// sources and script/bump over the clone's and commits them, so the clone's
// HEAD holds the binary under test. It puts the clone on main, since
// script/bump refuses to tag elsewhere. It returns the clone path and its HEAD.
func scratchClone(t *testing.T) (string, string) {
	t.Helper()
	root, err := filepath.Abs("../../../..")
	require.NoError(t, err, "expected the repo root to resolve")
	clone := filepath.Join(t.TempDir(), "clone")
	run(t, "", nil, "git", "clone", "--local", "--no-tags", "--quiet", root, clone)
	sources, err := filepath.Glob("*.go")
	require.NoError(t, err, "expected the package sources to glob")
	for _, src := range append(sources, "golangci.yml") {
		copyFile(t, src, filepath.Join(clone, "guards/go/cmd/bs-guards-go", src))
	}
	copyFile(t, filepath.Join(root, "script/bump"), filepath.Join(clone, "script/bump"))
	run(t, clone, nil, "git", "add", "-A")
	run(t, clone, nil, "git",
		"-c", "user.name=Test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false",
		"commit", "--quiet", "--allow-empty", "-m", "Overlay the sources under test")
	run(t, clone, nil, "git", "checkout", "-q", "-B", "main")
	head := strings.TrimSpace(run(t, clone, nil, "git", "rev-parse", "HEAD"))
	return clone, head
}

func copyFile(t *testing.T, from, to string) {
	t.Helper()
	data, err := os.ReadFile(from)
	require.NoError(t, err, "expected %s to be readable", from)
	info, err := os.Stat(from)
	require.NoError(t, err, "expected %s to have a mode", from)
	require.NoError(t, os.MkdirAll(filepath.Dir(to), 0o755), "expected the destination dir to be created")
	require.NoError(t, os.WriteFile(to, data, info.Mode().Perm()), "expected %s to be written", to)
}

func buildAndVersion(t *testing.T, clone string) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "bin", "bs-guards-go")
	env := []string{"GOFLAGS=-mod=mod", "GOPROXY=off"}
	run(t, filepath.Join(clone, "guards/go"), env, "go", "build", "-o", bin, "./cmd/bs-guards-go")
	return run(t, "", nil, bin, "-version")
}

func TestVersionFlag_BuiltFromACheckout(t *testing.T) {
	requireTools(t)

	tests := []struct {
		name   string
		change func(t *testing.T, clone string)
		want   string
	}{
		{
			name:   "a clean checkout prints the first 12 of HEAD",
			change: func(t *testing.T, clone string) {},
			want:   "bs-guards-go devel %s\n",
		},
		{
			name: "uncommitted changes under guards/go add +dirty",
			change: func(t *testing.T, clone string) {
				t.Helper()
				require.NoError(t, os.WriteFile(filepath.Join(clone, "guards/go/untracked.txt"), []byte("x\n"), 0o644), "expected an untracked file to be written")
			},
			want: "bs-guards-go devel %s+dirty\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clone, head := scratchClone(t)
			tt.change(t, clone)

			got := buildAndVersion(t, clone)

			require.Equal(t, strings.Replace(tt.want, "%s", head[:12], 1), got, "expected the devel version line for the checkout")
		})
	}
}

func TestVersionFlag_PinnedAtATaggedRelease(t *testing.T) {
	requireTools(t)
	if testing.Short() {
		t.Skip("the pinned build takes a while")
	}
	clone, _ := scratchClone(t)
	run(t, clone, nil, "script/bump", "--target", "go", "patch")
	realCache := strings.TrimSpace(run(t, "", nil, "go", "env", "GOMODCACHE"))
	depsProxy := "file://" + filepath.Join(realCache, "cache", "download")
	env := []string{
		"GOFLAGS=-modcacherw",
		"GOSUMDB=off",
		"GONOSUMDB=*",
	}
	// Only the fetch step reaches the clone, through git, never from a
	// released copy in a proxy or the real module cache. The consumer gets
	// no git route to it, so only the scratch proxy can serve the module.
	gitToClone := []string{
		"GONOPROXY=github.com/gaqzi/bjornstack",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=url." + clone + ".insteadOf",
		"GIT_CONFIG_VALUE_0=https://github.com/gaqzi/bjornstack",
		"GIT_CONFIG_KEY_1=protocol.file.allow",
		"GIT_CONFIG_VALUE_1=always",
	}

	fetched := t.TempDir()
	fetchEnv := append(append(env, gitToClone...), "GOMODCACHE="+filepath.Join(fetched, "mod"), "GOPROXY="+depsProxy+",direct")
	fetchDir := filepath.Join(fetched, "fetch")
	require.NoError(t, os.MkdirAll(fetchDir, 0o755), "expected the fetch dir to be created")
	require.NoError(t, os.WriteFile(filepath.Join(fetchDir, "go.mod"), []byte("module example.com/fetch\n\ngo 1.24\n"), 0o644), "expected go.mod to be written")
	run(t, fetchDir, fetchEnv, "go", "mod", "download", "github.com/gaqzi/bjornstack/guards/go@v0.1.0")

	proxy := "file://" + filepath.Join(fetched, "mod", "cache", "download")
	consumer := filepath.Join(t.TempDir(), "consumer")
	require.NoError(t, os.MkdirAll(consumer, 0o755), "expected the consumer dir to be created")
	consumerEnv := append(env, "GOMODCACHE="+filepath.Join(t.TempDir(), "mod"), "GOPROXY="+proxy+","+depsProxy)
	run(t, consumer, consumerEnv, "go", "mod", "init", "example.com/consumer")
	run(t, consumer, consumerEnv, "go", "get", "-tool", "github.com/gaqzi/bjornstack/guards/go/cmd/bs-guards-go@v0.1.0")

	got := run(t, consumer, consumerEnv, "go", "tool", "bs-guards-go", "-version")

	require.Equal(t, "bs-guards-go v0.1.0\n", got, "expected the pinned tool to print its module version")
}
