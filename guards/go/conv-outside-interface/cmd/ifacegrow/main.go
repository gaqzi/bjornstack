// Command ifacegrow reports methods added to interfaces marked
// //bs:implemented-outside since a baseline tree, such as a checkout of
// the last release tag:
//
//	ifacegrow -baseline <dir> [-current <dir>] [packages]
//
// Packages are matched by their directory relative to each tree. It
// exits 1 when an interface grew.
package main

import (
	"flag"
	"fmt"
	"go/ast"
	"maps"
	"os"
	"path/filepath"
	"slices"

	"golang.org/x/tools/go/packages"

	"github.com/gaqzi/bjornstack/guards/go/conv-outside-interface/analyzer"
)

func main() {
	baseline := flag.String("baseline", "", "root of the baseline tree")
	current := flag.String("current", ".", "root of the current tree")
	flag.Parse()
	patterns := flag.Args()
	if len(patterns) == 0 {
		patterns = []string{"./..."}
	}
	if *baseline == "" {
		fmt.Fprintln(os.Stderr, "ifacegrow: -baseline is required")
		os.Exit(2)
	}
	old, err := load(*baseline, patterns)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ifacegrow:", err)
		os.Exit(2)
	}
	cur, err := load(*current, patterns)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ifacegrow:", err)
		os.Exit(2)
	}
	grew := false
	for _, rel := range slices.Sorted(maps.Keys(cur)) {
		for _, g := range grow(old[rel], cur[rel]) {
			grew = true
			fmt.Printf("%s: interface %s gained method %s; it is marked %s, so add a new interface instead (ifacegrow)\n", filepath.Join(*current, rel), g.Interface, g.Method, analyzer.Marker)
		}
	}
	if grew {
		os.Exit(1)
	}
}

// grow compares one package with its baseline, nil when the baseline
// has no package in that directory.
func grow(base, cur *packages.Package) []analyzer.Growth {
	if base == nil {
		return nil
	}
	return analyzer.Grown(base.Types, cur.Types, markedNames(cur))
}

// markedNames returns the interfaces of pkg whose doc holds the marker.
func markedNames(pkg *packages.Package) []string {
	var names []string
	for _, file := range pkg.Syntax {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if analyzer.IsMarked(ts.Doc) || (len(gen.Specs) == 1 && analyzer.IsMarked(gen.Doc)) {
					names = append(names, ts.Name.Name)
				}
			}
		}
	}
	return names
}

// load returns the packages under root, keyed by directory relative to
// root.
func load(root string, patterns []string) (map[string]*packages.Package, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedSyntax | packages.NeedTypes | packages.NeedFiles, Dir: abs}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}
	out := map[string]*packages.Package{}
	for _, p := range pkgs {
		if len(p.Errors) > 0 {
			return nil, fmt.Errorf("load %s: %v", p.PkgPath, p.Errors[0])
		}
		if len(p.GoFiles) == 0 {
			continue
		}
		rel, err := filepath.Rel(abs, filepath.Dir(p.GoFiles[0]))
		if err != nil {
			return nil, err
		}
		out[rel] = p
	}
	return out, nil
}
