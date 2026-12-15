package analyzer

import (
	"go/types"
	"slices"
)

// Growth is a method a marked interface gained since the baseline.
type Growth struct {
	Interface string
	Method    string
}

// Grown checks catalog row c-iface-grow (languages/go.md iface-grow,
// under "Go pitfalls"): an interface marked //bs:implemented-outside
// never gains a method, since implementers in other modules would stop
// compiling. It returns each method of a marked interface in current
// that the interface of the same name in baseline lacks. An interface
// baseline does not have is new and passes.
func Grown(baseline, current *types.Package, marked []string) []Growth {
	var out []Growth
	for _, name := range marked {
		cur, ok := lookupInterface(current, name)
		if !ok {
			continue
		}
		old, ok := lookupInterface(baseline, name)
		if !ok {
			continue
		}
		var had []string
		for m := range old.Methods() {
			had = append(had, m.Name())
		}
		for m := range cur.Methods() {
			if !slices.Contains(had, m.Name()) {
				out = append(out, Growth{Interface: name, Method: m.Name()})
			}
		}
	}
	return out
}

func lookupInterface(pkg *types.Package, name string) (*types.Interface, bool) {
	tn, ok := pkg.Scope().Lookup(name).(*types.TypeName)
	if !ok {
		return nil, false
	}
	it, ok := tn.Type().Underlying().(*types.Interface)
	return it, ok
}
