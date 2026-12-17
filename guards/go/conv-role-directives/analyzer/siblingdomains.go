package analyzer

import (
	"go/types"
	"strconv"

	"golang.org/x/tools/go/analysis"
)

// SiblingDomains checks catalog row a-sibling-domains
// (strategies/domain-first-packaging.md no-sibling-domain-imports) with
// the //bs:domain directive in place of a hand-kept list: a //bs:domain
// package imports no other //bs:domain package. The imported package's
// role arrives as a package fact.
var SiblingDomains = &analysis.Analyzer{
	Name:     "siblingdomains",
	Doc:      "reports a //bs:domain package importing another (a-sibling-domains via v-role-directives)",
	Run:      runSiblingDomains,
	Requires: []*analysis.Analyzer{Roles},
}

func runSiblingDomains(pass *analysis.Pass) (any, error) {
	if !packageRole(pass, pass.Pkg).Domain {
		return nil, nil
	}
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		for _, spec := range file.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			imported := importedPackage(pass, path)
			if imported != nil && packageRole(pass, imported).Domain {
				pass.Reportf(spec.Pos(), "domain package %s imports domain package %s: siblings never import each other (siblingdomains)", pass.Pkg.Name(), imported.Name())
			}
		}
	}
	return nil, nil
}

func importedPackage(pass *analysis.Pass, path string) *types.Package {
	for _, imp := range pass.Pkg.Imports() {
		if imp.Path() == path {
			return imp
		}
	}
	return nil
}
