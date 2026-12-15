// Package analyzer reports an Error method declared on a value
// receiver.
//
// Convention v-pointer-identity (docs/guards/go-catalog.md,
// "Conventions that unlock guards"): error types implement Error() on
// a pointer receiver and are always returned as a pointer, so the
// errors.As target is always *T. It makes languages/go.md
// err-as-pointer (heading "Go pitfalls") checkable: once no error type
// has a value-receiver Error, a value target T does not implement
// error and go vet's errorsas (and testifylint's error-is-as for
// require.ErrorAs) reject errors.As(err, &v).
package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports `func (e T) Error() string` where T is an exported
// type and not a pointer. An unexported type is left alone: no caller
// outside its package can name it as an errors.As target.
var Analyzer = &analysis.Analyzer{
	Name: "pointeridentity",
	Doc:  "reports Error() string declared on a value receiver (v-pointer-identity, languages/go.md err-as-pointer)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !isErrorMethod(pass, fn) {
				continue
			}
			recv := pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)
			if _, isPtr := recv.(*types.Pointer); isPtr || !isExported(recv) {
				continue
			}
			name := types.TypeString(recv, types.RelativeTo(pass.Pkg))
			pass.Reportf(fn.Recv.Pos(), "Error() on value receiver %s: declare it on *%s so the errors.As target is always *%s (v-pointer-identity)", name, name, name)
		}
	}
	return nil, nil
}

// isExported reports a named type a caller outside the package can
// name as an errors.As target: an unexported type is no identity.
func isExported(t types.Type) bool {
	named, ok := t.(*types.Named)
	return ok && named.Obj().Exported()
}

// isErrorMethod reports a method named Error with no parameters and
// one string result.
func isErrorMethod(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) != 1 || fn.Name.Name != "Error" {
		return false
	}
	obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return false
	}
	sig := obj.Type().(*types.Signature)
	return sig.Params().Len() == 0 && sig.Results().Len() == 1 &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.String])
}
