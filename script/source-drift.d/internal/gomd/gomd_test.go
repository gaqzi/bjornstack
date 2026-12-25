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

	got := gomd.Sources(md)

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
	require.Equal(t, want, got, "expected Sources to give the rows of the Sources section only")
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

func TestTable_Cites_an_unreadable_cite_of_a_fetched_key_is_an_error(t *testing.T) {
	table := gomd.Table{"U": fetchedRow("U")}

	fetched, listed, err := table.Cites("U chapter 3")

	require.Error(t, err, "expected Cites to refuse it, got fetched %#v and listed %#v", fetched, listed)
}
