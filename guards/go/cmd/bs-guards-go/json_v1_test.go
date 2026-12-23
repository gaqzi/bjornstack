package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert/yaml"
	"github.com/stretchr/testify/require"
)

// goFiles are module-root-relative paths the patterns are tried on;
// those starting with ../ are of another module in the workspace, as
// golangci-lint names them.
var goFiles = []string{
	"main.go",
	"main_test.go",
	"main.go.orig",
	"go.mod",
	"logo",
	"internal/server/reports.go",
	"internal/server/reports_test.go",
	"internal/server/notes.md",
	"internal/server/reports.go.orig",
	"internal/server/logo",
	"internal/server/sub/sub.go",
	"internal/serverx/x.go",
	"internal/board/board.go",
	"internal/board/move/move.go",
	"internal/boardroom/room.go",
	"x/internal/server/reports.go",
	"billing/billing.go",
	"a.b/c.go",
	"aXb/c.go",
	"lib/c++/x.go",
	"lib/cc/x.go",
	"lib/My-pkg_v2~x/x.go",
	"bee/bee.go",
	"internal/bee/bee.go",
	"../x.go",
	"../b/bee/bee.go",
	"../b/billing/billing.go",
}

// matched returns the files that any of exprs matches, in the order of
// files, or nil when none does.
func matched(t *testing.T, exprs, files []string) []string {
	t.Helper()
	var compiled []*regexp.Regexp
	for _, expr := range exprs {
		re, err := regexp.Compile(expr)
		require.NoError(t, err, "expected %q to compile", expr)
		compiled = append(compiled, re)
	}
	var out []string
	for _, file := range files {
		if slices.ContainsFunc(compiled, func(re *regexp.Regexp) bool { return re.MatchString(file) }) {
			out = append(out, file)
		}
	}
	return out
}

// v1Record is a record whose one entry, for encoding/json v1, has
// packages on line 2.
func v1Record(packages string) string {
	return "- old-form: encoding/json v1\n" +
		"  packages: " + packages + "\n" +
		"  why: v2 changes the wire output\n" +
		"  trigger: a full pass over the API\n" +
		"  review-by: 2099-01-01\n"
}

func TestJSONV1Paths_packages_patterns(t *testing.T) {
	everyGoFile := []string{
		"main.go",
		"main_test.go",
		"internal/server/reports.go",
		"internal/server/reports_test.go",
		"internal/server/sub/sub.go",
		"internal/serverx/x.go",
		"internal/board/board.go",
		"internal/board/move/move.go",
		"internal/boardroom/room.go",
		"x/internal/server/reports.go",
		"billing/billing.go",
		"a.b/c.go",
		"aXb/c.go",
		"lib/c++/x.go",
		"lib/cc/x.go",
		"lib/My-pkg_v2~x/x.go",
		"bee/bee.go",
		"internal/bee/bee.go",
	}
	server := []string{"internal/server/reports.go", "internal/server/reports_test.go"}
	serverAndBilling := []string{"internal/server/reports.go", "internal/server/reports_test.go", "billing/billing.go"}
	tests := []struct {
		name     string
		packages string
		want     []string
	}{
		{name: "a package path is that package alone, its tests included", packages: "internal/server", want: server},
		{name: "a leading ./ changes nothing", packages: "./internal/server", want: server},
		{
			name:     "a trailing /... takes the package and every one below it",
			packages: "internal/board/...",
			want:     []string{"internal/board/board.go", "internal/board/move/move.go"},
		},
		{
			name:     "a ... without a slash before it takes every path with that prefix",
			packages: "internal/board...",
			want:     []string{"internal/board/board.go", "internal/board/move/move.go", "internal/boardroom/room.go"},
		},
		{name: "a ... between elements stands for any of them", packages: "internal/.../sub", want: []string{"internal/server/sub/sub.go"}},
		{name: "a dot is the root package alone", packages: ".", want: []string{"main.go", "main_test.go"}},
		{name: "./... is the whole module", packages: "./...", want: everyGoFile},
		{name: "... is the whole module", packages: "...", want: everyGoFile},
		{name: "a leading ... matches in the module alone", packages: "./.../bee", want: []string{"internal/bee/bee.go"}},
		{name: "a leading ... may stand for nothing", packages: "...billing", want: []string{"billing/billing.go"}},
		{name: "a ... before .. matches nothing above the module", packages: ".....", want: nil},
		{name: "commas separate patterns and spaces are trimmed", packages: " internal/server ,  billing ", want: serverAndBilling},
		{name: "empty elements are skipped", packages: ",internal/server,, billing,", want: serverAndBilling},
		{name: "a dot in an element is literal", packages: "a.b", want: []string{"a.b/c.go"}},
		{name: "a plus in an element is literal", packages: "lib/c++", want: []string{"lib/c++/x.go"}},
		{name: "capitals, digits, -, _ and ~ are accepted", packages: "lib/My-pkg_v2~x", want: []string{"lib/My-pkg_v2~x/x.go"}},
		{name: "a pattern is anchored at the module root", packages: "server", want: nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := jsonV1Paths(v1Record(tt.packages))

			require.NoError(t, err, "expected jsonV1Paths to accept packages %q", tt.packages)
			require.Equal(t, tt.want, matched(t, paths, goFiles), "expected the files of packages %q", tt.packages)
		})
	}
}

func TestJSONV1Paths_record_entries(t *testing.T) {
	tests := []struct {
		name   string
		record string
		want   []string
	}{
		{
			name:   "an entry past its review-by date still counts",
			record: "- old-form: encoding/json v1\n  packages: billing\n  review-by: 2000-01-01\n",
			want:   []string{"billing/billing.go"},
		},
		{
			name:   "every entry for the subject counts",
			record: v1Record("billing") + "\n" + v1Record("."),
			want:   []string{"main.go", "main_test.go", "billing/billing.go"},
		},
		{
			name:   "an empty packages field names nothing",
			record: "- old-form: encoding/json v1\n  packages:\n",
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paths, err := jsonV1Paths(tt.record)

			require.NoError(t, err, "expected jsonV1Paths to accept the record %q", tt.record)
			require.Equal(t, tt.want, matched(t, paths, goFiles), "expected the files the record %q names", tt.record)
		})
	}
}

func TestJSONV1Paths_rejected_patterns(t *testing.T) {
	tests := []struct {
		name     string
		packages string
		quoted   string
	}{
		{name: "an absolute pattern", packages: "/internal/server", quoted: `"/internal/server"`},
		{name: "a leading .. element", packages: "../other", quoted: `"../other"`},
		{name: "a .. element inside", packages: "internal/../server", quoted: `"internal/../server"`},
		{name: "a .. element at the end", packages: "internal/..", quoted: `"internal/.."`},
		{name: "a bad pattern after a good one", packages: "internal/server, ../x", quoted: `"../x"`},
		{name: "a space", packages: "internal/the server", quoted: `"internal/the server"`},
		{name: "a quote", packages: "internal/server'", quoted: `"internal/server'"`},
		{name: "a colon", packages: "internal/server:x", quoted: `"internal/server:x"`},
		{name: "a glob star", packages: "internal/*", quoted: `"internal/*"`},
		{name: "a brace", packages: "internal/{a}", quoted: `"internal/{a}"`},
		{name: "a letter outside ASCII", packages: "internal/söder", quoted: `"internal/söder"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := jsonV1Paths("# Conventions\n\n" + v1Record(tt.packages))

			require.ErrorContains(t, err, tt.quoted, "expected jsonV1Paths to quote the pattern of %q", tt.packages)
			require.Regexp(t, "^4: ", err.Error(), "expected the error to start with the packages field's line")
		})
	}
}

type exclusionRule struct {
	Path    string   `yaml:"path"`
	Linters []string `yaml:"linters"`
	Text    string   `yaml:"text"`
}

// exclusionRules returns config's linters.exclusions.rules.
func exclusionRules(t *testing.T, config []byte) []exclusionRule {
	t.Helper()
	var parsed struct {
		Linters struct {
			Exclusions struct {
				Rules []exclusionRule `yaml:"rules"`
			} `yaml:"exclusions"`
		} `yaml:"linters"`
	}
	require.NoError(t, yaml.Unmarshal(config, &parsed), "expected the config to be YAML")
	return parsed.Linters.Exclusions.Rules
}

// depguardRules returns the rules of config that exclude depguard's
// findings alone.
func depguardRules(t *testing.T, config []byte) []exclusionRule {
	t.Helper()
	return slices.DeleteFunc(exclusionRules(t, config), func(r exclusionRule) bool {
		return !slices.Equal(r.Linters, []string{"depguard"})
	})
}

// exemptedFiles returns the files whose depguard findings config
// excludes by path.
func exemptedFiles(t *testing.T, config []byte, files []string) []string {
	t.Helper()
	var paths []string
	for _, rule := range depguardRules(t, config) {
		paths = append(paths, rule.Path)
	}
	return matched(t, paths, files)
}

// withoutDepguardText blanks the text of the depguard rules, which the
// message tests check by what it matches.
func withoutDepguardText(rules []exclusionRule) []exclusionRule {
	for i := range rules {
		if slices.Equal(rules[i].Linters, []string{"depguard"}) {
			rules[i].Text = ""
		}
	}
	return rules
}

const smallConfig = `version: "2"
linters:
  default: none
  exclusions:
    rules:
      - path: (^|/)testsetup/a/
        linters: [revive]
        text: 'exported method'

issues:
  max-same-issues: 0
`

func TestExemptJSONV1_each_path_adds_one_depguard_rule(t *testing.T) {
	paths := []string{`^internal/server/[^/]*\.go$`, `^lib/c\+\+/[^/]*\.go$`}

	got, err := exemptJSONV1([]byte(smallConfig), paths)

	require.NoError(t, err, "expected exemptJSONV1 to add the rules")
	require.ElementsMatch(t, []exclusionRule{
		{Path: "(^|/)testsetup/a/", Linters: []string{"revive"}, Text: "exported method"},
		{Path: `^internal/server/[^/]*\.go$`, Linters: []string{"depguard"}, Text: ""},
		{Path: `^lib/c\+\+/[^/]*\.go$`, Linters: []string{"depguard"}, Text: ""},
	}, withoutDepguardText(exclusionRules(t, got)), "expected the config's rule and one depguard rule per path")
	require.Contains(t, string(got), "issues:\n  max-same-issues: 0\n", "expected the rest of the config to stay")
}

func TestExemptJSONV1_the_added_rules_text(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    bool
	}{
		{
			name:    "encoding/json from new-stdlib is excluded",
			message: "import 'encoding/json' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib)",
			want:    true,
		},
		{
			name:    "google's uuid stays reported",
			message: "import 'github.com/google/uuid' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib)",
			want:    false,
		},
		{
			name:    "gofrs' uuid stays reported",
			message: "import 'github.com/gofrs/uuid/v5' is not allowed from list 'new-stdlib': use the stdlib uuid package (go.md new-stdlib)",
			want:    false,
		},
		{
			name:    "encoding/json from another list stays reported",
			message: "import 'encoding/json' is not allowed from list 'own-rule': the project's own rule",
			want:    false,
		},
		{
			name:    "a finding that only quotes the excluded one stays reported",
			message: "import 'example.com/x' is not allowed from list 'own-rule': unlike import 'encoding/json' is not allowed from list 'new-stdlib'",
			want:    false,
		},
		{
			name:    "another package below encoding/json stays reported",
			message: "import 'encoding/json/jsontext' is not allowed from list 'new-stdlib': use encoding/json/v2 (go.md new-stdlib)",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := exemptJSONV1(embeddedConfig, []string{`^billing/[^/]*\.go$`})
			require.NoError(t, err, "expected exemptJSONV1 to add a rule to the embedded config")
			rules := depguardRules(t, config)
			require.Len(t, rules, 1, "expected one depguard rule")

			got := matched(t, []string{rules[0].Text}, []string{tt.message})

			require.Equal(t, tt.want, len(got) == 1, "expected whether the rule's text %q matches %q", rules[0].Text, tt.message)
		})
	}
}

func TestExemptJSONV1_without_paths_the_config_is_unchanged(t *testing.T) {
	tests := []struct {
		name   string
		config string
	}{
		{name: "a config with exclusion rules", config: smallConfig},
		{name: "a config without exclusion rules", config: "linters:\n  default: none\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := exemptJSONV1([]byte(tt.config), nil)

			require.NoError(t, err, "expected exemptJSONV1 with no paths to succeed")
			require.Equal(t, tt.config, string(got), "expected the config as it was")
		})
	}
}

func TestExemptJSONV1_with_paths_a_config_without_exclusion_rules_fails(t *testing.T) {
	tests := []struct {
		name   string
		config string
	}{
		{name: "no exclusions", config: "linters:\n  default: none\n"},
		{name: "exclusions without rules", config: "linters:\n  exclusions:\n    generated: lax\n"},
		{name: "a rules list elsewhere", config: "linters:\n  settings:\n    revive:\n      rules:\n        - name: exported\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := exemptJSONV1([]byte(tt.config), []string{`^billing/[^/]*\.go$`})

			require.Error(t, err, "expected exemptJSONV1 to fail on %q", tt.config)
		})
	}
}

const shopGoMod = "module example.com/shop\n\ngo 1.27\n"

func TestEmbeddedFor_the_conventions_record_beside_the_go_mod(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		dir   string
		want  []string
	}{
		{
			name:  "the record beside the go.mod is read",
			files: map[string]string{"go.mod": shopGoMod, ".bjornstack/conventions.md": v1Record("billing")},
			dir:   ".",
			want:  []string{"billing/billing.go"},
		},
		{
			name: "from a subdirectory the same record is read",
			files: map[string]string{
				"go.mod":                     shopGoMod,
				".bjornstack/conventions.md": v1Record("billing"),
				"internal/server/server.go":  "package server\n",
			},
			dir:  "internal/server",
			want: []string{"billing/billing.go"},
		},
		{
			name: "a record beside an outer go.mod is not read",
			files: map[string]string{
				"go.mod":                     shopGoMod,
				".bjornstack/conventions.md": v1Record("billing"),
				"tools/go.mod":               "module example.com/shop/tools\n",
			},
			dir:  "tools",
			want: nil,
		},
		{
			name: "a record that is not beside the go.mod is not read",
			files: map[string]string{
				"go.mod":                              shopGoMod,
				"internal/.bjornstack/conventions.md": v1Record("billing"),
			},
			dir:  "internal",
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, tt.files)

			config, _, err := embeddedFor(filepath.Join(root, tt.dir))

			require.NoError(t, err, "expected embeddedFor to fill the config")
			require.Equal(t, tt.want, exemptedFiles(t, config, goFiles), "expected the files the record exempts")
			require.NotContains(t, string(config), guardsModule, "expected the config filled with the project's module")
		})
	}
}

func TestEmbeddedFor_nothing_to_exempt_leaves_the_config_as_filled(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{name: "no record", files: map[string]string{"go.mod": shopGoMod}},
		{
			name: "a record with no old form",
			files: map[string]string{
				"go.mod":                     shopGoMod,
				".bjornstack/conventions.md": "- deviation: enum-zero-unset\n  packages: .\n",
			},
		},
	}
	want := string(fillModule(embeddedConfig, "example.com/shop"))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, tt.files)

			config, _, err := embeddedFor(root)

			require.NoError(t, err, "expected embeddedFor to fill the config")
			require.Equal(t, want, string(config), "expected the embedded config with only the module filled")
		})
	}
}

func TestEmbeddedFor_a_bad_conventions_record_is_named_in_the_error(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		after string
	}{
		{
			name:  "a record that cannot be read is named",
			files: map[string]string{"go.mod": shopGoMod, ".bjornstack/conventions.md/keep": ""},
			after: "",
		},
		{
			name:  "a bad pattern is named with the record and the line",
			files: map[string]string{"go.mod": shopGoMod, ".bjornstack/conventions.md": v1Record("../x")},
			after: ":2: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, tt.files)

			_, _, err := embeddedFor(root)

			require.ErrorContains(t, err, filepath.Join(root, ".bjornstack", "conventions.md")+tt.after, "expected embeddedFor to name the record")
		})
	}
}

func TestEmbeddedFor_a_go_work_root_reads_no_record(t *testing.T) {
	tests := []struct {
		name   string
		record string
	}{
		{name: "a bad pattern is no error", record: v1Record("../x")},
		{name: "an entry exempts nothing", record: v1Record("./...")},
	}
	t.Setenv("GOWORK", "")
	want := string(belowAnyDirectory(embeddedConfig))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := writeTree(t, map[string]string{
				"go.work":                    "go 1.27\n\nuse ./shop\n",
				"shop/go.mod":                shopGoMod,
				".bjornstack/conventions.md": tt.record,
			})

			config, _, err := embeddedFor(root)

			require.NoError(t, err, "expected embeddedFor not to read the record")
			require.Equal(t, want, string(config), "expected the config of a go.work root")
		})
	}
}

func TestEmbeddedConfig_exempts_no_billing_folder(t *testing.T) {
	require.NotContains(t, string(embeddedConfig), "billing", "expected no billing line in the embedded config")
}

// chdirProject writes files as writeTree does and makes their root the
// working directory, with GUARDS_CONFIG as given.
func chdirProject(t *testing.T, guardsConfig string, files map[string]string) {
	t.Helper()
	t.Setenv("GUARDS_CONFIG", guardsConfig)
	t.Chdir(writeTree(t, files))
}

func TestRunCheck_a_bad_pattern_in_the_record_stops_check_before_any_tool(t *testing.T) {
	bin := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(bin, "golangci-lint"), []byte("#!/bin/sh\n"), 0o755), "expected to write a golangci-lint")
	t.Setenv("PATH", bin)
	chdirProject(t, "", map[string]string{"go.mod": shopGoMod, ".bjornstack/conventions.md": v1Record("internal/server, ../other")})
	var stdout, stderr bytes.Buffer

	code := runCheck(nil, &stdout, &stderr)

	require.Equal(t, 2, code, "expected check to exit 2; stderr: %s", stderr.String())
	require.Empty(t, stdout.String(), "expected no tool to run")
	require.Contains(t, stderr.String(), filepath.Join(".bjornstack", "conventions.md")+":2: ", "expected the record and the line on stderr")
}

func TestConfigFile_with_GUARDS_CONFIG_set_the_record_is_not_read(t *testing.T) {
	chdirProject(t, "own.yml", map[string]string{"go.mod": shopGoMod, ".bjornstack/conventions.md": v1Record("../x")})

	path, _, _, err := configFile()

	require.NoError(t, err, "expected configFile not to read the record")
	require.Equal(t, "own.yml", path, "expected the config GUARDS_CONFIG names")
}

func TestRunCheck_help_says_when_the_record_is_read(t *testing.T) {
	tests := []struct {
		name     string
		sentence string
	}{
		{
			name: "the record beside the go.mod is read",
			sentence: "With the embedded config, .bjornstack/conventions.md beside that go.mod is read: " +
				`an "- old-form: encoding/json v1" entry stops new-stdlib reporting encoding/json ` +
				"in the packages its packages field names, as patterns relative to the module root, " +
				`separated by commas (a/b, a/b/..., ".", ./...).`,
		},
		{
			name:     "GUARDS_CONFIG or a go.work root leaves the record unread",
			sentence: "The record is not read with GUARDS_CONFIG set, or at a go.work root with no go.mod.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := runCheck([]string{"-h"}, &stdout, &stderr)

			require.Equal(t, 0, code, "expected check -h to exit 0")
			require.Contains(t, strings.Join(strings.Fields(stdout.String()), " "), tt.sentence, "expected check -h to say it")
		})
	}
}
