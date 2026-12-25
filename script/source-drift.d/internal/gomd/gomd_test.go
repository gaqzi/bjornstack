package gomd_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/script/source-drift/internal/gomd"
)

func TestRules(t *testing.T) {
	md := "# Go\n\n" +
		"**wrapped.** A rule.\nSource: EG; U\n\"Start Enums\nat One\".\nDiffers: we do otherwise.\nRows: A 1.\n\n" +
		"**unsourced.** A rule.\nRows: A 2.\n\n" +
		"**plain.** A rule over\ntwo lines.\nSource: D:2-3.\nRows: A 3.\n"

	got := gomd.Rules(md)

	want := []gomd.Rule{
		{ID: "wrapped", Source: `EG; U "Start Enums at One"`, Differs: true},
		{ID: "plain", Source: "D:2-3", Differs: false},
	}
	require.Equal(t, want, got, "expected Rules to give the rules that name a source")
}

func TestSources(t *testing.T) {
	md := "## Other\n\n| Key | Source | Pin |\n|---|---|---|\n| X | not a source | read 2026-01-01 |\n\n" +
		"## Sources\n\nSource keys:\n\n| Key | Source | Pin |\n|---|---|---|\n" +
		"| P0 | Briefs | briefkasten `b4bc5df`, read 2026-11-03 |\n" +
		"| RN21-RN27 | Release notes | read 2026-11-16 |\n" +
		"| TC, CRC | Go Wiki | `go.googlesource.com/wiki` `fe2268bb04c9`, read 2026-11-16 |\n\n" +
		"## Appendix\n\n| Key | Source | Pin |\n|---|---|---|\n| Y | not a source | read 2026-01-01 |\n"

	got, err := gomd.Sources(md)

	p0 := gomd.Row{KeyCell: "P0", PinCell: "briefkasten `b4bc5df`, read 2026-11-03", Repo: "", Pin: ""}
	rn := gomd.Row{KeyCell: "RN21-RN27", PinCell: "read 2026-11-16", Repo: "", Pin: ""}
	wiki := gomd.Row{
		KeyCell: "TC, CRC",
		PinCell: "`go.googlesource.com/wiki` `fe2268bb04c9`, read 2026-11-16",
		Repo:    "go.googlesource.com/wiki",
		Pin:     "fe2268bb04c9",
	}
	want := gomd.Table{
		"P0":   p0,
		"RN21": rn, "RN22": rn, "RN23": rn, "RN24": rn, "RN25": rn, "RN26": rn, "RN27": rn,
		"TC": wiki, "CRC": wiki,
	}
	require.NoError(t, err, "expected Sources to read the table")
	require.Equal(t, want, got, "expected Sources to give the rows of the Sources section only")
}

// sourcesPinning is a go.md whose only Sources row, RQ7, pins repo.
func sourcesPinning(repo string) string {
	return "## Sources\n\n| Key | Source | Pin |\n|---|---|---|\n| RQ7 | a source | `" + repo + "` `abc1234` |\n"
}

func TestSources_a_repo_with_punctuation_in_its_names_is_fetched(t *testing.T) {
	repo := "github.com/o-1.x/.go..guide_"

	got, err := gomd.Sources(sourcesPinning(repo))

	require.NoError(t, err, "expected Sources to accept the repo")
	require.Equal(t, repo, got["RQ7"].Repo, "expected Sources to fetch RQ7 from the repo")
}

func TestSources_a_repo_that_could_change_the_request_is_an_error(t *testing.T) {
	cases := []struct {
		name string
		repo string
	}{
		{name: "it climbs out of the repository", repo: "github.com/o/r/../../../user"},
		{name: "it holds a fragment", repo: "github.com/o/r#x"},
		{name: "it holds a query", repo: "github.com/o/r?x"},
		{name: "its name is two dots", repo: "go.googlesource.com/.."},
		{name: "its owner is one dot", repo: "github.com/./r"},
		{name: "it has three segments after the host", repo: "github.com/o/r/x"},
		{name: "its host has a port", repo: "github.com:8080/o/r"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := gomd.Sources(sourcesPinning(tc.repo))

			require.ErrorContains(t, err, "RQ7", "expected Sources pinning %s to name the row, got %#v", tc.repo, got)
		})
	}
}

func FuzzSources(f *testing.F) {
	for _, repo := range []string{"github.com/uber-go/guide", "go.googlesource.com/wiki", "github.com/o/r/..", "github.com/o/r#x"} {
		f.Add(repo)
	}
	f.Fuzz(func(t *testing.T, repo string) {
		table, err := gomd.Sources(sourcesPinning(repo))

		assertReposStayInPlace(t, table, err)
	})
}

// assertReposStayInPlace fails for a repo of an accepted table that would not
// stay the path of a URL as written.
func assertReposStayInPlace(t *testing.T, table gomd.Table, err error) {
	t.Helper()
	if err != nil {
		return
	}
	for key, row := range table {
		if row.Repo == "" {
			continue
		}
		for segment := range strings.SplitSeq(row.Repo, "/") {
			require.NotContains(t, []string{"", ".", ".."}, segment,
				"expected Sources to refuse %s for its repo %q", key, row.Repo)
			require.False(t, strings.ContainsAny(segment, "#?%\\"),
				"expected Sources to refuse %s for its repo %q", key, row.Repo)
		}
	}
}

func fetchedRow(keys string) gomd.Row {
	return gomd.Row{KeyCell: keys, PinCell: "`github.com/o/r` `abc1234`", Repo: "github.com/o/r", Pin: "abc1234"}
}

func listedRow(keys string) gomd.Row {
	return gomd.Row{KeyCell: keys, PinCell: "read 2026-11-16", Repo: "", Pin: ""}
}

func TestTable_Cites(t *testing.T) {
	table := gomd.Table{
		"G": fetchedRow("G, D, BP"), "D": fetchedRow("G, D, BP"), "BP": fetchedRow("G, D, BP"),
		"U": fetchedRow("U"), "JB": fetchedRow("JB"),
		"T": fetchedRow("T"), "TF": fetchedRow("TF"), "EH": fetchedRow("EH"), "CX": fetchedRow("CX"),
		"PL": fetchedRow("PL"), "SI": fetchedRow("SI"), "SF": fetchedRow("SF"),
		"CU": fetchedRow("CU"), "ES": fetchedRow("ES"),
	}
	whole := func(key, path string) []gomd.Cite {
		return []gomd.Cite{{Key: key, Path: path, Start: 0, End: 0, Heading: ""}}
	}
	cases := []struct {
		name   string
		source string
		want   []gomd.Cite
	}{
		{
			name:   "keys joined by commas and 'and' each cite their whole file",
			source: "G, D and BP",
			want: []gomd.Cite{
				{Key: "G", Path: "go/guide.md", Start: 0, End: 0, Heading: ""},
				{Key: "D", Path: "go/decisions.md", Start: 0, End: 0, Heading: ""},
				{Key: "BP", Path: "go/best-practices.md", Start: 0, End: 0, Heading: ""},
			},
		},
		{
			name:   "each heading listed after a key is its own cite",
			source: `U "Linting", "Lint Runners"`,
			want: []gomd.Cite{
				{Key: "U", Path: "style.md", Start: 0, End: 0, Heading: "Linting"},
				{Key: "U", Path: "style.md", Start: 0, End: 0, Heading: "Lint Runners"},
			},
		},
		{
			name:   "guideline names after guidelines.json add no cite of their own",
			source: "JB `guidelines.json` `json_v2`, `atomic_types`, `SKILL.md:50-52`",
			want: []gomd.Cite{
				{Key: "JB", Path: "internal/guidelines/guidelines.json", Start: 0, End: 0, Heading: ""},
				{Key: "JB", Path: "plugin/skills/use-modern-go/SKILL.md", Start: 50, End: 52, Heading: ""},
			},
		},
		{
			name:   "JB README.md is at the repository's root",
			source: "JB `README.md`",
			want:   whole("JB", "README.md"),
		},
		{
			name:   "T is the testing skill",
			source: "T `SKILL.md`",
			want:   whole("T", "skills/golang-testing/SKILL.md"),
		},
		{
			name:   "T eval is the testing skill's evals",
			source: "T eval 11",
			want:   whole("T", "skills/golang-testing/evals/evals.json"),
		},
		{
			name:   "TF is the testify skill",
			source: "TF `SKILL.md`",
			want:   whole("TF", "skills/golang-stretchr-testify/SKILL.md"),
		},
		{
			name:   "EH is the error handling skill",
			source: "EH `SKILL.md`",
			want:   whole("EH", "skills/golang-error-handling/SKILL.md"),
		},
		{
			name:   "CX is the context skill",
			source: "CX `SKILL.md`",
			want:   whole("CX", "skills/golang-context/SKILL.md"),
		},
		{
			name:   "PL is the project layout skill",
			source: "PL `SKILL.md`",
			want:   whole("PL", "skills/golang-project-layout/SKILL.md"),
		},
		{
			name:   "SI is the structs and interfaces skill",
			source: "SI `SKILL.md`",
			want:   whole("SI", "skills/golang-structs-interfaces/SKILL.md"),
		},
		{
			name:   "SF is the safety skill",
			source: "SF `SKILL.md`",
			want:   whole("SF", "skills/golang-safety/SKILL.md"),
		},
		{
			name:   "CU paths are below skills",
			source: "CU `go-defensive/SKILL.md`",
			want:   whole("CU", "skills/go-defensive/SKILL.md"),
		},
		{
			name:   "a name holding dots is no dot segment",
			source: "CU `..go/a..b/.notes..md`",
			want:   whole("CU", "skills/..go/a..b/.notes..md"),
		},
		{
			name:   "ES test quality is in the testing group",
			source: "ES `go-test-quality/SKILL.md`",
			want:   whole("ES", "skills/(testing)/go-test-quality/SKILL.md"),
		},
		{
			name:   "ES context is in the code quality group",
			source: "ES `go-context/SKILL.md`",
			want:   whole("ES", "skills/(code-quality)/go-context/SKILL.md"),
		},
		{
			name:   "ES error handling is in the code quality group",
			source: "ES `go-error-handling/SKILL.md`",
			want:   whole("ES", "skills/(code-quality)/go-error-handling/SKILL.md"),
		},
		{
			name:   "a single line is its first and last",
			source: "U `style.md:9`",
			want:   []gomd.Cite{{Key: "U", Path: "style.md", Start: 9, End: 9, Heading: ""}},
		},
		{
			name:   "a bare line number reuses the path before it",
			source: "U `style.md:5`, `:9`",
			want: []gomd.Cite{
				{Key: "U", Path: "style.md", Start: 5, End: 5, Heading: ""},
				{Key: "U", Path: "style.md", Start: 9, End: 9, Heading: ""},
			},
		},
		{
			name:   "a heading may hold backticks and quotes",
			source: "U \"Use `\"time\"` to handle time\"",
			want:   []gomd.Cite{{Key: "U", Path: "style.md", Start: 0, End: 0, Heading: "Use `\"time\"` to handle time"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, listed, err := table.Cites(tc.source)

			require.NoError(t, err, "expected Cites(%q) to read the line", tc.source)
			require.Empty(t, listed, "expected Cites(%q) to list nothing", tc.source)
			require.Equal(t, tc.want, got, "expected Cites(%q)'s cites", tc.source)
		})
	}
}

func TestTable_Cites_records_list_each_row_once(t *testing.T) {
	table := gomd.Table{
		"owner comment":    listedRow("owner comment, owner ruling"),
		"owner ruling":     listedRow("owner comment, owner ruling"),
		"bs-n8et.68":       listedRow("bs-n8et.68, bs-n8et.81"),
		"bs-n8et.81":       listedRow("bs-n8et.68, bs-n8et.81"),
		"RN25":             listedRow("RN21-RN27"),
		"RN27":             listedRow("RN21-RN27"),
		"coordinator call": listedRow("coordinator call"),
	}

	fetched, got, err := table.Cites("owner rulings S-4 and S-5; owner comment 2026-09-08 09:04; owner, bs-n8et.68, bs-n8et.81; RN25; RN27; coordinator call 2026-11-16")

	slices.SortFunc(got, func(a, b gomd.Row) int { return strings.Compare(a.KeyCell, b.KeyCell) })
	want := []gomd.Row{
		listedRow("RN21-RN27"),
		listedRow("bs-n8et.68, bs-n8et.81"),
		listedRow("coordinator call"),
		listedRow("owner comment, owner ruling"),
	}
	require.NoError(t, err, "expected Cites to read the line")
	require.Empty(t, fetched, "expected Cites to fetch nothing for records")
	require.Equal(t, want, got, "expected Cites to list each row once")
}

func TestTable_Cites_a_cite_that_cannot_be_followed_is_an_error(t *testing.T) {
	table := gomd.Table{"U": fetchedRow("U"), "T": fetchedRow("T"), "CU": fetchedRow("CU"), "ES": fetchedRow("ES")}
	cases := []struct {
		name   string
		source string
	}{
		{name: "a form no cite has", source: "U chapter 3"},
		{name: "a path climbing out of a skill", source: "T `../../x.md`"},
		{name: "a path climbing from further down", source: "CU `a/../../x.md:5`"},
		{name: "a path ending in two dots", source: "CU `a/..`"},
		{name: "a path with a one dot segment", source: "CU `./x.md`"},
		{name: "a path from the root", source: "CU `/x.md`"},
		{name: "a path climbing out of a grouped skill", source: "ES `go-context/../../x.md`"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fetched, listed, err := table.Cites(tc.source)

			require.Error(t, err, "expected Cites(%q) to refuse it, got fetched %#v and listed %#v", tc.source, fetched, listed)
		})
	}
}

func FuzzTable_Cites(f *testing.F) {
	table := gomd.Table{"T": fetchedRow("T"), "CU": fetchedRow("CU"), "ES": fetchedRow("ES")}
	for _, source := range []string{"T `SKILL.md:5-9`", "CU `a/../x.md`", "ES `go-context/SKILL.md`", "T eval 11", ""} {
		f.Add(source)
	}
	f.Fuzz(func(t *testing.T, source string) {
		fetched, _, err := table.Cites(source)

		assertPathsStayBelow(t, fetched, err)
	})
}

// assertPathsStayBelow fails for a cite of a read Source line whose path could
// leave the directory it is under.
func assertPathsStayBelow(t *testing.T, cites []gomd.Cite, err error) {
	t.Helper()
	if err != nil {
		return
	}
	for _, cite := range cites {
		segments := strings.Split(cite.Path, "/")
		require.False(t, strings.HasPrefix(cite.Path, "/"), "expected Cites to refuse the path %q", cite.Path)
		require.NotContains(t, segments, ".", "expected Cites to refuse the path %q", cite.Path)
		require.NotContains(t, segments, "..", "expected Cites to refuse the path %q", cite.Path)
	}
}
