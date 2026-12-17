// Package analyzer reports protobuf messages compared with testify's
// equality assertions, and cmp.Diff or cmp.Equal called without
// protocmp.Transform().
//
// Rule: languages/go.md test-protobuf (heading "Tooling"). Compare
// protobuf messages with cmp.Diff(want, got, protocmp.Transform()),
// because require.Equal misreports on messages.
package analyzer

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// Analyzer reports testify Equal-family calls with an argument holding
// a proto.Message, and cmp.Diff/cmp.Equal calls with no
// protocmp.Transform() among their options.
var Analyzer = &analysis.Analyzer{
	Name: "protocompare",
	Doc:  "reports protobuf messages compared without cmp.Diff(..., protocmp.Transform()) (languages/go.md test-protobuf)",
	Run:  run,
}

const (
	assertPkg   = "github.com/stretchr/testify/assert"
	requirePkg  = "github.com/stretchr/testify/require"
	cmpPkg      = "github.com/google/go-cmp/cmp"
	protocmpPkg = "google.golang.org/protobuf/testing/protocmp"
)

var equalFuncs = map[string]bool{
	"Equal": true, "Equalf": true, "NotEqual": true, "NotEqualf": true,
	"EqualValues": true, "EqualValuesf": true, "Exactly": true, "Exactlyf": true,
}

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
			if !ok || fn.Pkg() == nil {
				return true
			}
			switch path := fn.Pkg().Path(); {
			case (path == assertPkg || path == requirePkg) && equalFuncs[fn.Name()]:
				checkTestify(pass, call, fn)
			case path == cmpPkg && (fn.Name() == "Diff" || fn.Name() == "Equal"):
				checkCmp(pass, call, fn)
			}
			return true
		})
	}
	return nil, nil
}

func checkTestify(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func) {
	for _, arg := range call.Args {
		if holdsMessage(pass.TypesInfo.TypeOf(arg)) {
			pass.Reportf(call.Pos(), "%s.%s compares protobuf messages field by field, internal state included: use cmp.Diff(want, got, protocmp.Transform()) (test-protobuf)", fn.Pkg().Name(), fn.Name())
			return
		}
	}
}

// checkCmp reports a cmp call with no protocmp.Transform() option. An
// option list spread from a variable (opts...) is not judged, since the
// analyzer cannot see what it holds.
func checkCmp(pass *analysis.Pass, call *ast.CallExpr, fn *types.Func) {
	if call.Ellipsis.IsValid() {
		return
	}
	for _, arg := range call.Args[min(2, len(call.Args)):] {
		inner, ok := ast.Unparen(arg).(*ast.CallExpr)
		if !ok {
			continue
		}
		callee, ok := typeutil.Callee(pass.TypesInfo, inner).(*types.Func)
		if ok && callee.Pkg() != nil && callee.Pkg().Path() == protocmpPkg && callee.Name() == "Transform" {
			return
		}
	}
	pass.Reportf(call.Pos(), "cmp.%s without protocmp.Transform(): go-cmp is used only for protobuf messages, with cmp.Diff(want, got, protocmp.Transform()) (test-protobuf)", fn.Name())
}

// holdsMessage reports a type that is a proto.Message (has a
// ProtoReflect method), or a slice, array, map or pointer of one.
func holdsMessage(t types.Type) bool {
	for range 4 {
		if t == nil {
			return false
		}
		if obj, _, _ := types.LookupFieldOrMethod(t, true, nil, "ProtoReflect"); obj != nil {
			if _, ok := obj.(*types.Func); ok {
				return true
			}
		}
		switch u := t.Underlying().(type) {
		case *types.Slice:
			t = u.Elem()
		case *types.Array:
			t = u.Elem()
		case *types.Map:
			t = u.Elem()
		case *types.Pointer:
			t = u.Elem()
		default:
			return false
		}
	}
	return false
}
