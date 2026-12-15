// Package analyzer reports wire input fields nobody validates and
// scrub functions that return a Join or a wrapped sentinel.
//
// Convention v-scrub-shape (docs/guards/go-catalog.md, "Conventions
// that unlock guards"): the function that turns a wire value into a
// domain value is named scrub<Type>, and the wire input type validates
// every field, by tag or in a Validate method; a field not acted on
// says so with validate:"-". It makes languages/go.md scrub-validate
// and scrub-collect (heading "Validation") checkable.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports, for each scrub<Type> function: a field of its
// input struct with no validate tag that the input's Validate method
// never reads; and a return of errors.Join, or of fmt.Errorf wrapping a
// package-level error variable with %w.
var Analyzer = &analysis.Analyzer{
	Name: "scrubshape",
	Doc:  "reports unvalidated wire input fields and scrub functions returning a Join or wrapped sentinel (v-scrub-shape, languages/go.md scrub-validate, scrub-collect)",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	validateReads := map[*types.TypeName]map[*types.Var]bool{}
	var scrubs []*ast.FuncDecl
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			if isScrub(fn) {
				scrubs = append(scrubs, fn)
			}
			if owner := validateOwner(pass, fn); owner != nil {
				validateReads[owner] = fieldsRead(pass, fn.Body)
			}
		}
	}

	checked := map[*types.TypeName]bool{}
	for _, fn := range scrubs {
		if in := inputType(pass, fn); in != nil && !checked[in.Obj()] {
			checked[in.Obj()] = true
			checkFields(pass, in, validateReads[in.Obj()])
		}
		checkReturns(pass, fn)
	}
	return nil, nil
}

// isScrub reports a function named scrub<Type>: scrub followed by an
// upper-case letter.
func isScrub(fn *ast.FuncDecl) bool {
	rest, ok := strings.CutPrefix(fn.Name.Name, "scrub")
	if !ok {
		rest, ok = strings.CutPrefix(fn.Name.Name, "Scrub")
	}
	return ok && rest != "" && unicode.IsUpper([]rune(rest)[0])
}

// inputType returns the named struct type of fn's first parameter,
// through one pointer.
func inputType(pass *analysis.Pass, fn *ast.FuncDecl) *types.Named {
	params := fn.Type.Params.List
	if len(params) == 0 {
		return nil
	}
	named, ok := deref(pass.TypesInfo.TypeOf(params[0].Type)).(*types.Named)
	if !ok || named.Obj().Pkg() != pass.Pkg {
		return nil
	}
	if _, ok := named.Underlying().(*types.Struct); !ok {
		return nil
	}
	return named
}

// validateOwner returns the type whose Validate method fn is.
func validateOwner(pass *analysis.Pass, fn *ast.FuncDecl) *types.TypeName {
	if fn.Recv == nil || fn.Name.Name != "Validate" {
		return nil
	}
	named, ok := deref(pass.TypesInfo.TypeOf(fn.Recv.List[0].Type)).(*types.Named)
	if !ok {
		return nil
	}
	return named.Obj()
}

// fieldsRead returns every struct field a body selects, x.Field.
func fieldsRead(pass *analysis.Pass, body *ast.BlockStmt) map[*types.Var]bool {
	read := map[*types.Var]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if s, ok := pass.TypesInfo.Selections[sel]; ok && s.Kind() == types.FieldVal {
				read[s.Obj().(*types.Var)] = true
			}
		}
		return true
	})
	return read
}

func checkFields(pass *analysis.Pass, in *types.Named, read map[*types.Var]bool) {
	st := in.Underlying().(*types.Struct)
	for i := range st.NumFields() {
		field := st.Field(i)
		if _, tagged := reflect.StructTag(st.Tag(i)).Lookup("validate"); tagged || read[field] {
			continue
		}
		pass.Reportf(field.Pos(), "field %s of wire input %s has no validate tag and %s.Validate never reads it: tag it, check it in Validate, or mark it validate:\"-\" (v-scrub-shape)",
			field.Name(), in.Obj().Name(), in.Obj().Name())
	}
}

// checkReturns reports a return of errors.Join, or of fmt.Errorf
// wrapping a package-level error variable with %w, in a scrub function.
func checkReturns(pass *analysis.Pass, fn *ast.FuncDecl) {
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		ret, ok := n.(*ast.ReturnStmt)
		if !ok {
			return true
		}
		for _, res := range ret.Results {
			call, ok := ast.Unparen(res).(*ast.CallExpr)
			if !ok {
				continue
			}
			switch calleeName(pass, call) {
			case "errors.Join":
				pass.Reportf(call.Pos(), "%s returns errors.Join: at the boundary return the package's rejection type, which holds the violations as data (v-scrub-shape)", fn.Name.Name)
			case "fmt.Errorf":
				if wrapsSentinel(pass, call) {
					pass.Reportf(call.Pos(), "%s returns a sentinel wrapped with %%w: at the boundary return the package's rejection type (v-scrub-shape)", fn.Name.Name)
				}
			}
		}
		return true
	})
}

func calleeName(pass *analysis.Pass, call *ast.CallExpr) string {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return ""
	}
	return fn.Pkg().Path() + "." + fn.Name()
}

// wrapsSentinel reports fmt.Errorf with a constant format holding %w
// and an argument that is a package-level variable of type error.
func wrapsSentinel(pass *analysis.Pass, call *ast.CallExpr) bool {
	if len(call.Args) < 2 {
		return false
	}
	format := pass.TypesInfo.Types[call.Args[0]].Value
	if format == nil || format.Kind() != constant.String {
		return false
	}
	f, err := strconv.Unquote(format.ExactString())
	if err != nil || !strings.Contains(f, "%w") {
		return false
	}
	for _, arg := range call.Args[1:] {
		if isPackageError(pass, arg) {
			return true
		}
	}
	return false
}

var errorType = types.Universe.Lookup("error").Type()

func isPackageError(pass *analysis.Pass, e ast.Expr) bool {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return false
	}
	v, ok := pass.TypesInfo.Uses[id].(*types.Var)
	return ok && !v.IsField() && v.Parent() == v.Pkg().Scope() && types.Identical(v.Type(), errorType)
}

func deref(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}
