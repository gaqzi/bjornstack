package infracheck_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/gaqzi/bjornstack/guards/go/conv-bb-real-infra/infracheck"
)

// mainFile is a TestMain file that starts Postgres through the
// testcontainers-go module, with its body replaced by an option.
func mainFile(options ...func(*mainConfig)) infracheck.File {
	cfg := mainConfig{
		imports: `"github.com/testcontainers/testcontainers-go/modules/postgres"`,
		body:    `ctr, _ := postgres.Run(ctx, "postgres:17"); _ = ctr`,
		extra:   "",
	}
	for _, opt := range options {
		opt(&cfg)
	}
	return infracheck.File{Name: "internal/test/orders/main_test.go", Src: []byte(`package orders_test

import (
	"context"
	"testing"

	` + cfg.imports + `
)

var ctx = context.Background()

func TestMain(m *testing.M) {
	` + cfg.body + `
	m.Run()
}
` + cfg.extra)}
}

type mainConfig struct {
	imports string
	body    string
	extra   string
}

func withImports(s string) func(*mainConfig) { return func(c *mainConfig) { c.imports = s } }
func withBody(s string) func(*mainConfig)    { return func(c *mainConfig) { c.body = s } }
func withExtra(s string) func(*mainConfig)   { return func(c *mainConfig) { c.extra = s } }

func otherFile(src string) infracheck.File {
	return infracheck.File{Name: "internal/test/orders/orders_test.go", Src: []byte(src)}
}

const noStart = "TestMain starts no infrastructure through testcontainers-go or its compose module (c-bb-infra-real, languages/go.md tool-bb-infra)"

func TestCheck_ATestMainStartingAContainerPasses(t *testing.T) {
	got := infracheck.Check([]infracheck.File{mainFile()})

	require.Empty(t, got, "expected a TestMain that starts Postgres to pass")
}

func TestCheck(t *testing.T) {
	tests := []struct {
		name  string
		files []infracheck.File
		want  []infracheck.Problem
	}{
		{
			name:  "the core package passes",
			files: []infracheck.File{mainFile(withImports(`tc "github.com/testcontainers/testcontainers-go"`), withBody(`_, _ = tc.Run(ctx, "redis:7")`))},
			want:  nil,
		},
		{
			name:  "the compose module passes",
			files: []infracheck.File{mainFile(withImports(`"github.com/testcontainers/testcontainers-go/modules/compose"`), withBody(`_, _ = compose.NewDockerCompose("compose.yml")`))},
			want:  nil,
		},
		{
			name: "a helper TestMain calls that starts the container passes",
			files: []infracheck.File{mainFile(
				withBody(`start()`),
				withExtra("\nfunc start() { startPostgres() }\n\nfunc startPostgres() { _, _ = postgres.Run(ctx, \"postgres:17\") }\n"),
			)},
			want: nil,
		},
		{
			name: "a helper in another file of the package counts",
			files: []infracheck.File{
				mainFile(withImports(`"os"`), withBody(`start(); _ = os.Args`)),
				otherFile("package orders_test\n\nimport \"github.com/testcontainers/testcontainers-go/modules/postgres\"\n\nfunc start() { _, _ = postgres.Run(ctx, \"postgres:17\") }\n"),
			},
			want: nil,
		},
		{
			name:  "a TestMain that starts nothing is reported at its line",
			files: []infracheck.File{mainFile(withImports(`"os"`), withBody(`_ = os.Args`))},
			want:  []infracheck.Problem{{"internal/test/orders/main_test.go", 12, noStart}},
		},
		{
			name: "a recursive helper that starts nothing is reported, not looped on",
			files: []infracheck.File{mainFile(
				withImports(`"os"`),
				withBody(`loop(); _ = os.Args`),
				withExtra("\nfunc loop() { loop() }\n"),
			)},
			want: []infracheck.Problem{{"internal/test/orders/main_test.go", 12, noStart}},
		},
		{
			name: "a testcontainers import used only outside TestMain's reach is reported",
			files: []infracheck.File{
				mainFile(withImports(`"os"`), withBody(`_ = os.Args`)),
				otherFile("package orders_test\n\nimport \"github.com/testcontainers/testcontainers-go/modules/postgres\"\n\nfunc unused() { _, _ = postgres.Run(ctx, \"postgres:17\") }\n"),
			},
			want: []infracheck.Problem{{"internal/test/orders/main_test.go", 12, noStart}},
		},
		{
			name:  "a package with no TestMain is reported",
			files: []infracheck.File{otherFile("package orders_test\n\nimport \"testing\"\n\nfunc TestOrders(t *testing.T) {}\n")},
			want:  []infracheck.Problem{{"internal/test/orders/orders_test.go", 0, "black-box test package has no TestMain; start its infrastructure there with testcontainers-go (c-bb-infra-real, languages/go.md bb-infra)"}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := infracheck.Check(tc.files)

			require.Equal(t, tc.want, got, "expected the problems to match")
		})
	}
}
