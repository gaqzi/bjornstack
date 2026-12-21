package analyzer_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gaqzi/bjornstack/guards/go/conv-outside-interface/analyzer"
)

func TestIfaceConsumer(t *testing.T) {
	analysistest.Run(t, filepath.Join("..", ".."), analyzer.IfaceConsumer, "./conv-outside-interface/analyzer/testdata/mod/...")
}

func TestGrown(t *testing.T) {
	const baseline = `package sink
type Sink interface { Write(id string) error }
type Plain interface { Get() }
`
	tests := []struct {
		name    string
		current string
		marked  []string
		want    []analyzer.Growth
	}{
		{
			name:    "an unchanged marked interface passes",
			current: baseline,
			marked:  []string{"Sink"},
			want:    nil,
		},
		{
			name: "a marked interface that gained a method fails",
			current: `package sink
type Sink interface { Write(id string) error; Flush() error }
type Plain interface { Get() }
`,
			marked: []string{"Sink"},
			want:   []analyzer.Growth{{Interface: "Sink", Method: "Flush"}},
		},
		{
			name: "an unmarked interface may grow",
			current: `package sink
type Sink interface { Write(id string) error }
type Plain interface { Get(); Put() }
`,
			marked: []string{"Sink"},
			want:   nil,
		},
		{
			name: "a marked interface new since the baseline passes",
			current: baseline + `type Fresh interface { New() }
`,
			marked: []string{"Sink", "Fresh"},
			want:   nil,
		},
		{
			name: "a removed method is not growth",
			current: `package sink
type Sink interface{}
type Plain interface { Get() }
`,
			marked: []string{"Sink"},
			want:   nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := analyzer.Grown(check(t, baseline), check(t, tc.current), tc.marked)

			requireGrowth(t, tc.want, got)
		})
	}
}

func check(t *testing.T, src string) *types.Package {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "sink.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := (&types.Config{Importer: importer.Default()}).Check("sink", fset, []*ast.File{f}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return pkg
}

func requireGrowth(t *testing.T, want, got []analyzer.Growth) {
	t.Helper()
	if !slices.Equal(want, got) {
		t.Fatalf("expected growth %v, got %v", want, got)
	}
}
