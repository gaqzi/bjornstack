// The black-box tests of script/source-drift, run through its command line
// against a fake GitHub API and local bare repos. The cite forms, the
// key-to-path mapping, the line and section limits and the other reasons a
// source cannot be checked are unit tests in internal/gomd and internal/drift,
// which keeps this file to what a consumer of the command line sees.

package test_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const enumStart = "enum-start: github.com/uber-go/guide style.md 1d60a91aa5e8 "

func TestDrift_only_the_rule_whose_section_changed_is_flagged(t *testing.T) {
	t.Parallel()
	// The table moves U to another pin, and the fake answers only at that one.
	gh := newGitHub(t, map[string]response{
		"/repos/uber-go/guide/compare/0123456789ab...HEAD": ahead(modified("style.md",
			"@@ -8,3 +8,3 @@\n \n-Start enums at one.\n+Start enums at 1.\n ")),
		"/repos/uber-go/guide/contents/style.md?ref=0123456789ab": {status: http.StatusOK, body: styleMD},
	})
	md := strings.Replace(goMD(
		rule("chan-size", `U "Channel Size is One or None"`),
		differingRule("enum-start", `U "Start Enums at One"`),
	), "1d60a91aa5e8", "0123456789ab", 1)

	got := runOn(t, md, gh.url)

	want := flagged(`enum-start: github.com/uber-go/guide style.md 0123456789ab "Start Enums at One" - Differs: check the stance still differs`)
	require.Equal(t, want, got, "expected source-drift to flag only the rule whose section changed")
}

func TestDrift_a_Differs_rule_whose_section_is_unchanged_is_not_flagged(t *testing.T) {
	t.Parallel()
	gh := uber(t, ahead(modified("style.md",
		"@@ -8,3 +8,3 @@\n \n-Start enums at one.\n+Start enums at 1.\n ")))
	md := goMD(differingRule("chan-size", `U "Channel Size is One or None"`))

	got := runOn(t, md, gh.url)

	require.Equal(t, clean(), got, "expected source-drift to flag nothing for an unchanged section")
}

func TestDrift_cites(t *testing.T) {
	t.Parallel()
	const (
		headingLine = "@@ -6,3 +6,3 @@\n \n-## Start Enums at One\n+## Start Enums at 1\n "
		line5       = "@@ -4,3 +4,3 @@\n \n-Channels are unbuffered.\n+Channels are small.\n "
		line18      = "@@ -17,3 +17,3 @@\n \n-Zero means unset.\n+Zero is unset.\n "
	)
	lines := flagged(enumStart + "lines 7-9")
	cases := []struct {
		name string
		cite string
		file changedFile
		want result
	}{
		{"a line range is flagged when its first line changed", "U `style.md:7-9`", modified("style.md", headingLine), lines},
		{"a heading takes in its subsections", `U "Start Enums at One"`, modified("style.md", line18), flagged(enumStart + `"Start Enums at One"`)},
		{"a path alone is flagged by any change to the file", "U `style.md`", modified("style.md", line5), flagged(enumStart + "whole file")},
		{"a removed file flags a line cite", "U `style.md:7-9`", changedFile{Filename: "style.md", Status: "removed", Patch: ""}, lines},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			gh := uber(t, ahead(tc.file))

			got := runOn(t, goMD(rule("enum-start", tc.cite)), gh.url)

			require.Equal(t, tc.want, got, "expected source-drift's result for the cite %q", tc.cite)
		})
	}
}

func TestDrift_one_compare_serves_every_path_of_a_repo_and_pin(t *testing.T) {
	t.Parallel()
	gh := newGitHub(t, map[string]response{
		styleCompare: ahead(modified("go/decisions.md", "@@ -1,3 +1,3 @@\n a\n-b\n+c\n d")),
		uberCompare:  ahead(),
	})
	md := goMD(
		rule("go-conventions", "G, D and BP"),
		rule("interfaces", "D:2-3; U"),
		rule("channels", "U"),
	)

	got := runOn(t, md, gh.url)

	want := flagged(
		"go-conventions: github.com/google/styleguide go/decisions.md a9c5f82b1981 whole file",
		"interfaces: github.com/google/styleguide go/decisions.md a9c5f82b1981 lines 2-3",
	)
	require.Equal(t, want, got, "expected source-drift to flag only the rules citing the changed file")
	wantRequests := []request{{URI: styleCompare, Auth: ""}, {URI: uberCompare, Auth: ""}}
	require.Equal(t, wantRequests, gh.seen(), "expected one compare for each repo and pin")
}

func TestDrift_GITHUB_TOKEN_is_sent_with_every_request(t *testing.T) {
	t.Parallel()
	gh := uber(t, ahead(modified("style.md", "@@ -4,3 +4,3 @@\n \n-Channels are unbuffered.\n+Channels are small.\n ")))

	got := runOn(t, goMD(rule("enum-start", `U "Start Enums at One"`)), gh.url, "GITHUB_TOKEN=sekrit")

	require.Equal(t, clean(), got, "expected source-drift to flag nothing for an unchanged section")
	wantRequests := []request{{URI: uberCompare, Auth: "Bearer sekrit"}, {URI: uberContents, Auth: "Bearer sekrit"}}
	require.Equal(t, wantRequests, gh.seen(), "expected the token on every request")
}

func TestDrift_dated_sources_and_records_are_listed_and_not_fetched(t *testing.T) {
	t.Parallel()
	gh := newGitHub(t, nil)
	md := goMD(
		rule("one", `CS "Exception to the rule"; ER "Errors and package APIs"; EG "Defer", "The blank identifier"`),
		rule("two", "ML \"Package layout\"; RN21; RN27; P0 slice 2 brief, \"Finish criteria\"; TD `conventions.md` rule 2; R `exp_test.go`"),
		rule("three", "owner ruling 2026-11-16; owner comments 2026-09-08 09:04; owner, bs-n8et.68,\nbs-n8et.81; bs-6nd; coordinator call 2026-11-16"),
	)

	got := runOn(t, md, gh.url)

	want := []string{
		"not checked: CS: posted 2021-02-24, read 2026-11-16\n",
		"not checked: EG: read 2026-11-16\n",
		"not checked: ER: posted 2019-10-17, read 2026-11-16\n",
		"not checked: ML: read 2026-11-16\n",
		"not checked: P0: briefkasten `b4bc5df`, read 2026-11-03\n",
		"not checked: R: read 2026-11-03\n",
		"not checked: RN21-RN27: read 2026-11-16\n",
		"not checked: TD: plugin 1.16.0, read 2026-11-03\n",
		"not checked: bs-6nd: closed 2026-03-21\n",
		"not checked: bs-n8et.68, bs-n8et.81: closed 2026-12-23\n",
		"not checked: coordinator call: 2026-11-16\n",
		"not checked: owner comment, owner ruling: read 2026-11-17\n",
	}
	require.Equal(t, want, sortedLines(got.Stdout), "expected each dated source and record listed as not checked")
	require.Equal(t, 0, got.Exit, "expected exit 0, got %#v", got)
	require.Empty(t, got.Stderr, "expected nothing on stderr")
	require.Empty(t, gh.seen(), "expected no request")
}

func TestDrift_a_key_without_a_Sources_row_stops_the_run_before_any_request(t *testing.T) {
	t.Parallel()
	gh := newGitHub(t, nil)
	md := goMD(rule("chan-size", "U"), rule("enum-start", "owner, bs-9zz"))

	got := runOn(t, md, gh.url)

	want := result{Exit: 1, Stdout: "", Stderr: "source-drift: no Sources row for bs-9zz\nexit status 1\n"}
	require.Equal(t, want, got, "expected source-drift to stop on the key without a row")
	require.Empty(t, gh.seen(), "expected no request")
}

func TestDrift_failed_groups_are_named_and_the_others_still_report(t *testing.T) {
	t.Parallel()
	gh := newGitHub(t, map[string]response{
		styleCompare: {status: http.StatusForbidden, body: `{"message":"API rate limit exceeded"}`},
		uberCompare:  ahead(modified("style.md", "@@ -1 +1 @@\n-a\n+b")),
	})
	md := goMD(
		rule("guide", "G"),
		rule("wiki", "TC"),
		rule("defensive", "CU `go-defensive/SKILL.md:30`"),
		rule("channels", "U"),
	)

	got := runOn(t, md, gh.url)

	wantStdout := "channels: github.com/uber-go/guide style.md 1d60a91aa5e8 whole file\n"
	require.Equal(t, 1, got.Exit, "expected exit 1, got %#v", got)
	require.Equal(t, wantStdout, got.Stdout, "expected the group that was read to still report")
	want := []string{
		"exit status 1",
		"source-drift: github.com/cxuu/golang-skills skills/go-defensive/SKILL.md 91f0c2e (CU)",
		"source-drift: github.com/google/styleguide go/guide.md a9c5f82b1981 (G)",
		"source-drift: go.googlesource.com/wiki TestComments.md fe2268bb04c9 (TC)",
	}
	require.Equal(t, want, failedSources(got.Stderr), "expected each failed group named on stderr")
}

func TestDrift_a_source_that_cannot_be_checked_fails_the_run(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		cite    string
		compare response
		env     []string
	}{
		{"an unreachable API", "U", ahead(), []string{"SOURCE_DRIFT_GITHUB_API=http://127.0.0.1:1"}},
		{"a pin GitHub does not know", "U", response{status: http.StatusNotFound, body: `{"message":"Not Found"}`}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name+" is reported and exits 1", func(t *testing.T) {
			t.Parallel()
			gh := uber(t, tc.compare)

			got := runOn(t, goMD(rule("enum-start", tc.cite)), gh.url, tc.env...)

			require.Equal(t, 1, got.Exit, "expected exit 1, got %#v", got)
			require.Empty(t, got.Stdout, "expected nothing on stdout")
			want := []string{"exit status 1", "source-drift: github.com/uber-go/guide style.md 1d60a91aa5e8 (U)"}
			require.Equal(t, want, failedSources(got.Stderr), "expected the source named on stderr")
		})
	}
}

func TestDrift_a_googlesource_source_is_compared_through_git(t *testing.T) {
	t.Parallel()
	const comments = "# Go Wiki\n\n## Interfaces\n\nSmall.\n\n## Test Error Semantics\n\nOld.\n"
	base, pin := bareRepo(t, "wiki",
		map[string]string{"TestComments.md": comments, "CodeReviewComments.md": comments},
		map[string]string{"TestComments.md": strings.Replace(comments, "Old.", "New.", 1)},
	)
	md := strings.Replace(goMD(
		rule("err-test", `TC "Test Error Semantics"`),
		rule("interfaces", `TC "Interfaces"; CRC "Test Error Semantics"`),
	), "fe2268bb04c9", pin, 1)

	got := runOn(t, md, newGitHub(t, nil).url,
		"SOURCE_DRIFT_GIT_BASE="+base,
		"GIT_DIR="+filepath.Join(base, "elsewhere"),
	)

	want := flagged(`err-test: go.googlesource.com/wiki TestComments.md ` + pin + ` "Test Error Semantics"`)
	require.Equal(t, want, got, "expected source-drift to flag the section changed in the git repo")
}

func TestDrift_the_repositorys_go_md_has_a_dated_row_for_every_record(t *testing.T) {
	t.Parallel()
	gh := newGitHub(t, map[string]response{
		uberCompare:  ahead(),
		styleCompare: ahead(),
		"/repos/JetBrains/go-modern-guidelines/compare/155dc7c...HEAD": ahead(),
		"/repos/samber/cc-skills-golang/compare/d68d80a...HEAD":        ahead(),
		"/repos/cxuu/golang-skills/compare/91f0c2e...HEAD":             ahead(),
		"/repos/eduardo-sl/go-agent-skills/compare/e25b517...HEAD":     ahead(),
	})

	// No argument: the script takes the repository's languages/go.md. With no
	// git repo to clone its wiki sources fail, so the exit status is not checked.
	got := run(t, t.TempDir(), []string{
		"SOURCE_DRIFT_GITHUB_API=" + gh.url,
		"SOURCE_DRIFT_GIT_BASE=" + filepath.Join(t.TempDir(), "no-repos"),
	})

	want := map[string]string{
		"bs-n8et.93":       "2026-12-21",
		"bs-n8et.94":       "2026-12-21",
		"bs-n8et.72":       "2026-12-23",
		"bs-n8et.81":       "2026-12-23",
		"bs-n8et.68":       "2026-12-23",
		"bs-n8et.80":       "2026-12-23",
		"bs-xozy":          "2026-12-23",
		"bs-0o5":           "2026-12-11",
		"coordinator call": "2026-11-16",
		"bs-5rnf.9":        "2026-12-11",
		"bs-1d88":          "2026-12-09",
	}
	require.Equal(t, want, pinCells(got.Stdout, want), "expected each dated row listed, stderr:\n%s", got.Stderr)
	require.NotContains(t, got.Stderr, "no Sources row", "expected every cited key to have a row")
}
