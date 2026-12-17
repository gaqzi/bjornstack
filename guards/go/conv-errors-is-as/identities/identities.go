// Package identities finds exported error identities that no caller
// handles.
//
// Rule: languages/go.md err-identity (heading "Errors"): a failure
// gets an identity only when a caller handles it differently. Under
// go.md err-compare (heading "Go pitfalls") a caller tells identities
// apart only through errors.Is, errors.As and errors.AsType, so an
// exported Err* sentinel or *Error type that no such call outside a
// test names has no caller that handles it. Catalog row
// c-err-identity, convention v-errors-is-as.
package identities

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

// Finding is one identity no caller handles.
type Finding struct {
	Pos     token.Position
	Message string
}

func (f Finding) String() string {
	return fmt.Sprintf("%s: %s", f.Pos, f.Message)
}

// Load loads the packages that patterns match, relative to dir, with
// syntax and types. Test files are left out: err-identity says a test
// that wants to tell failures apart is not a reason for an identity.
func Load(dir string, patterns ...string) ([]*packages.Package, error) {
	cfg := &packages.Config{
		Dir:  dir,
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo,
	}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, fmt.Errorf("load %v: %v", patterns, err)
	}
	var errs []string
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, e := range p.Errors {
			errs = append(errs, e.Error())
		}
	})
	if len(errs) > 0 {
		return nil, fmt.Errorf("load %v: %s", patterns, strings.Join(errs, "; "))
	}
	return pkgs, nil
}

// Unhandled returns the exported identities declared in pkgs that no
// errors.Is, errors.As or errors.AsType call in pkgs names, sorted by
// position. An identity is a package-level var named Err* whose type
// implements error, or a type named *Error that implements error
// itself or through its pointer.
func Unhandled(pkgs []*packages.Package) []Finding {
	handled := map[string]bool{}
	for _, p := range pkgs {
		for _, f := range p.Syntax {
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if key := handledIdentity(p.TypesInfo, call); key != "" {
						handled[key] = true
					}
				}
				return true
			})
		}
	}

	var found []Finding
	for _, p := range pkgs {
		scope := p.Types.Scope()
		for _, name := range scope.Names() {
			obj := scope.Lookup(name)
			if !isIdentity(obj) || handled[key(obj)] {
				continue
			}
			found = append(found, Finding{
				Pos: p.Fset.Position(obj.Pos()),
				Message: fmt.Sprintf("%s.%s is an error identity that no errors.Is, errors.As or errors.AsType outside tests names; return it inline or handle it (err-identity)",
					p.Types.Name(), name),
			})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i].Pos, found[j].Pos
		if a.Filename != b.Filename {
			return a.Filename < b.Filename
		}
		return a.Line < b.Line
	})
	return found
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

func isIdentity(obj types.Object) bool {
	if !obj.Exported() {
		return false
	}
	switch obj := obj.(type) {
	case *types.Var:
		return strings.HasPrefix(obj.Name(), "Err") && types.Implements(obj.Type(), errorType)
	case *types.TypeName:
		if !strings.HasSuffix(obj.Name(), "Error") || types.IsInterface(obj.Type()) {
			return false
		}
		return types.Implements(obj.Type(), errorType) || types.Implements(types.NewPointer(obj.Type()), errorType)
	}
	return false
}

// handledIdentity returns the key of the identity an errors.Is,
// errors.As or errors.AsType call names, or "" for any other call.
func handledIdentity(info *types.Info, call *ast.CallExpr) string {
	fn := callee(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "errors" {
		return ""
	}
	switch fn.Name() {
	case "Is":
		if len(call.Args) == 2 {
			if obj := referenced(info, call.Args[1]); obj != nil {
				return key(obj)
			}
		}
	case "As":
		if len(call.Args) == 2 {
			return typeKey(info.TypeOf(call.Args[1]))
		}
	case "AsType":
		if tuple, ok := info.TypeOf(call).(*types.Tuple); ok && tuple.Len() > 0 {
			return typeKey(tuple.At(0).Type())
		}
	}
	return ""
}

func callee(info *types.Info, call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	var id *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	default:
		return nil
	}
	fn, _ := info.Uses[id].(*types.Func)
	return fn
}

func referenced(info *types.Info, expr ast.Expr) types.Object {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return info.Uses[e]
	case *ast.SelectorExpr:
		return info.Uses[e.Sel]
	}
	return nil
}

// typeKey strips pointers from an errors.As target or an AsType
// result and returns the key of the named type underneath.
func typeKey(t types.Type) string {
	for {
		ptr, ok := t.(*types.Pointer)
		if !ok {
			break
		}
		t = ptr.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok {
		return ""
	}
	return key(named.Obj())
}

func key(obj types.Object) string {
	if obj.Pkg() == nil {
		return obj.Name()
	}
	return obj.Pkg().Path() + "." + obj.Name()
}
