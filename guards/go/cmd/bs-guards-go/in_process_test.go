package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	// clientGoMod requires an infrastructure client, replaced by ./dep, so
	// that bb-real-infra has something to start.
	clientGoMod = bareGoMod + "\nrequire github.com/redis/go-redis/v9 v9.0.0\n\nreplace github.com/redis/go-redis/v9 => ./dep\n"

	noTestMain     = "// The cases are in the unit tests.\n\npackage test_test\n"
	noTestMainLine = "internal/test/doc_test.go: black-box test package has no TestMain; start its infrastructure there with testcontainers-go (c-bb-infra-real, languages/go.md bb-infra)"
)

func TestLoadingFindings_a_package_that_does_not_type_check_is_an_error(t *testing.T) {
	tests := []struct {
		name     string
		findings func(wholeModule) ([]string, error)
	}{
		{name: "compliance-names cannot look", findings: complianceNamesFindings},
		{name: "errors-is-as cannot look", findings: errorsIsAsFindings},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProject(t, dir, bareGoMod, map[string]string{
				"tiny.go": "package tiny\n\nfunc Count() int { return \"one\" }\n",
			})
			tidyEnv(t, dir, "")

			got, err := tt.findings(wholeModule{root: dir, patterns: []string{"./..."}})

			require.ErrorContains(t, err, "tiny.go:3", "expected the error to say where the package does not type-check")
			require.Nil(t, got, "expected no findings from a package that does not load")
		})
	}
}

func TestFindings_of_a_module_entered_through_a_symlink(t *testing.T) {
	tests := []struct {
		name     string
		findings func(wholeModule) ([]string, error)
		want     []string
	}{
		{
			name:     "bb-real-infra looks through it",
			findings: bbRealInfraFindings,
			want:     []string{noTestMainLine},
		},
		{
			name:     "agreed-deviation looks through it",
			findings: agreedDeviationStepFindings,
			want:     []string{"status.go:2: " + noAgreementMsg},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProject(t, dir, clientGoMod, map[string]string{
				"internal/test/doc_test.go": noTestMain,
				"status.go":                 goFile("//nolint:enumstart // zero is the unset state"),
			})
			link := filepath.Join(t.TempDir(), "link")
			require.NoError(t, os.Symlink(dir, link), "expected to link to the module")
			t.Chdir(link)
			module, _, err := wholeModuleOf([]string{"./..."})
			require.NoError(t, err, "expected the module of the linked directory")

			got, err := tt.findings(module)

			require.NoError(t, err, "expected the findings of the linked module")
			require.Equal(t, tt.want, got, "expected the findings with paths from the module root")
		})
	}
}

// vendorProject writes a module that vendors its client and has one thing
// for each of the four guards to report. The replaced directory is then
// removed, so that only vendor/ can supply the client.
func vendorProject(t *testing.T, dir string) {
	t.Helper()

	writeProject(t, dir, clientGoMod, map[string]string{
		"dep/go.mod":                 "module github.com/redis/go-redis/v9\n\ngo 1.27\n",
		"dep/redis.go":               "package redis\n",
		"client.go":                  "package tiny\n\nimport _ \"github.com/redis/go-redis/v9\"\n",
		"internal/test/doc_test.go":  noTestMain,
		".bjornstack/conventions.md": "- old-form: encoding/json v1\n  why: v2 changes wire output\n",
		"store/store.go": `package store

import "errors"

var ErrLost = errors.New("lost")

type Store interface{ Get() (int, error) }

type Mem struct{}

func (Mem) Get() (int, error) { return 1, nil }

type Disk struct{}

func (Disk) Get() (int, error) { return 0, ErrLost }
`,
	})
	cmd := exec.Command("go", "mod", "vendor")
	cmd.Env = tidyEnv(t, dir, "")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "expected go mod vendor to succeed: %s", out)
	require.FileExists(t, filepath.Join(dir, "vendor/github.com/redis/go-redis/v9/redis.go"), "expected the client to be vendored")
	require.NoError(t, os.RemoveAll(filepath.Join(dir, "dep")), "expected to remove the replaced directory")
}

func TestFindings_of_a_module_that_vendors_its_dependencies(t *testing.T) {
	tests := []struct {
		name     string
		findings func(wholeModule) ([]string, error)
		want     []string
	}{
		{
			name:     "bb-real-infra reports the package without TestMain",
			findings: bbRealInfraFindings,
			want:     []string{noTestMainLine},
		},
		{
			name:     "compliance-names reports the interface without a suite",
			findings: complianceNamesFindings,
			want:     []string{"store/store.go:7:6: store.Store has 2 implementations (store.Disk, store.Mem) but no storetest.StoreTest (compliance-suite)"},
		},
		{
			name:     "errors-is-as reports the identity nothing handles",
			findings: errorsIsAsFindings,
			want:     []string{"store/store.go:5:5: store.ErrLost is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)"},
		},
		{
			name: "conventions-record reports the fields the entry lacks",
			findings: func(module wholeModule) ([]string, error) {
				return conventionsRecordFindings(module, time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC))
			},
			want: []string{
				".bjornstack/conventions.md:1: old-form entry has no packages field (c-old-forms-review, strategies/recorded-old-forms.md)",
				".bjornstack/conventions.md:1: old-form entry has no trigger field (c-old-forms-review, strategies/recorded-old-forms.md)",
				".bjornstack/conventions.md:1: old-form entry has no review-by field (c-old-forms-review, strategies/recorded-old-forms.md)",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			vendorProject(t, dir)

			got, err := tt.findings(wholeModule{root: dir, patterns: []string{"./..."}})

			require.NoError(t, err, "expected the findings of a module that vendors")
			require.Equal(t, tt.want, got, "expected the findings with paths from the module root")
		})
	}
}

// conventionsRecordStep is the Findings of the conventions-record step
// that planSteps plans for a run started at now.
func conventionsRecordStep(t *testing.T, now time.Time) func(wholeModule) ([]string, error) {
	t.Helper()

	steps := planSteps(projectFacts{HasConventionsRecord: true}, wholeModule{}, nil, now)
	i := slices.IndexFunc(steps, func(s stepSpec) bool { return s.Name == "conventions-record" })
	require.GreaterOrEqual(t, i, 0, "expected planSteps to plan conventions-record")
	return steps[i].Findings
}

func TestConventionsRecordStep_judges_a_review_date_by_the_day_of_the_run(t *testing.T) {
	const entry = "- old-form: encoding/json v1\n  packages: store\n  why: v2 changes wire output\n  trigger: a full pass over the API\n  review-by: "
	tests := []struct {
		name     string
		reviewBy string
		want     []string
	}{
		{
			name:     "the day before the run is overdue",
			reviewBy: "2026-05-31",
			want:     []string{".bjornstack/conventions.md:5: old-form \"encoding/json v1\" was due for review on 2026-05-31; review it, then move the date or migrate and remove the entry (c-old-forms-review, strategies/recorded-old-forms.md)"},
		},
		{
			name:     "the day of the run is not overdue",
			reviewBy: "2026-06-01",
			want:     nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeProject(t, dir, bareGoMod, map[string]string{".bjornstack/conventions.md": entry + tt.reviewBy + "\n"})
			findings := conventionsRecordStep(t, time.Date(2026, 6, 1, 23, 30, 0, 0, time.UTC))

			got, err := findings(wholeModule{root: dir, patterns: []string{"./..."}})

			require.NoError(t, err, "expected the findings of the record")
			require.Equal(t, tt.want, got, "expected the findings for review-by %s", tt.reviewBy)
		})
	}
}
