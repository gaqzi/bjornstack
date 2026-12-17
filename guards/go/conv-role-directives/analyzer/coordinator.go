package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// CoordLogic checks catalog row c-coord-logic (languages/go.md
// coord-logic, under "Unit tests and coordinators"): a //bs:coordinator
// type's methods branch only on err != nil, err == nil or a bare ok,
// and hold no switch or loop. A type marked
// //bs:coordinator handles-failure may also branch on errors.Is and
// errors.As.
var CoordLogic = &analysis.Analyzer{
	Name:     "coordlogic",
	Doc:      "reports branches and loops in //bs:coordinator methods (c-coord-logic)",
	Run:      runCoordLogic,
	Requires: []*analysis.Analyzer{Roles},
}

// CoordGlobals checks catalog row c-coord-globals (languages/go.md
// coord-globals): a //bs:coordinator type's methods read no
// package-level var except Err* values and values of the metrics
// packages' types (flag -metrics, a comma-separated list of import
// paths).
var CoordGlobals = &analysis.Analyzer{
	Name:     "coordglobals",
	Doc:      "reports package-level vars read by //bs:coordinator methods (c-coord-globals)",
	Run:      runCoordGlobals,
	Requires: []*analysis.Analyzer{Roles},
}

var metricsPackages = "expvar,github.com/prometheus/client_golang/prometheus"

func init() {
	CoordGlobals.Flags.StringVar(&metricsPackages, "metrics", metricsPackages, "comma-separated import paths whose types a coordinator may read as globals")
}

// coordinatorMethods calls fn for each method declared on a
// coordinator type in the package's non-test files.
func coordinatorMethods(pass *analysis.Pass, fn func(decl *ast.FuncDecl, c Coordinator)) {
	coords := pass.ResultOf[Roles].(*RolesResult).Coordinators
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		for _, decl := range file.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || fd.Body == nil {
				continue
			}
			obj, ok := pass.TypesInfo.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			recv := obj.Signature().Recv().Type()
			if p, ok := recv.(*types.Pointer); ok {
				recv = p.Elem()
			}
			named, ok := recv.(*types.Named)
			if !ok {
				continue
			}
			if c, ok := coords[named.Obj()]; ok {
				fn(fd, c)
			}
		}
	}
}

func runCoordLogic(pass *analysis.Pass) (any, error) {
	coordinatorMethods(pass, func(fd *ast.FuncDecl, c Coordinator) {
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.IfStmt:
				if !allowedCondition(pass, n.Cond, c.HandlesFailure) {
					pass.Reportf(n.Pos(), "if in coordinator method %s branches on more than err or ok: extract the decision into a collaborator (coordlogic)", fd.Name.Name)
				}
			case *ast.SwitchStmt, *ast.TypeSwitchStmt:
				pass.Reportf(n.Pos(), "switch in coordinator method %s: extract the decision into a collaborator (coordlogic)", fd.Name.Name)
			case *ast.ForStmt, *ast.RangeStmt:
				pass.Reportf(n.Pos(), "loop in coordinator method %s: extract the transform into a collaborator (coordlogic)", fd.Name.Name)
			}
			return true
		})
	})
	return nil, nil
}

// allowedCondition reports whether cond is err != nil, err == nil, a
// bare ok or !ok, or, for a failure handler, errors.Is or errors.As.
func allowedCondition(pass *analysis.Pass, cond ast.Expr, handlesFailure bool) bool {
	cond = ast.Unparen(cond)
	if not, ok := cond.(*ast.UnaryExpr); ok && not.Op == token.NOT {
		cond = ast.Unparen(not.X)
	}
	switch cond := cond.(type) {
	case *ast.Ident:
		return cond.Name == "ok"
	case *ast.BinaryExpr:
		if cond.Op != token.NEQ && cond.Op != token.EQL {
			return false
		}
		return isNilVsError(pass, cond.X, cond.Y) || isNilVsError(pass, cond.Y, cond.X)
	case *ast.CallExpr:
		return handlesFailure && (isPkgFunc(pass, cond.Fun, "errors", "Is") || isPkgFunc(pass, cond.Fun, "errors", "As"))
	}
	return false
}

func isNilVsError(pass *analysis.Pass, a, b ast.Expr) bool {
	id, ok := ast.Unparen(b).(*ast.Ident)
	if !ok || id.Name != "nil" {
		return false
	}
	t := pass.TypesInfo.TypeOf(a)
	return t != nil && types.Identical(t, types.Universe.Lookup("error").Type())
}

func runCoordGlobals(pass *analysis.Pass) (any, error) {
	allowed := map[string]bool{}
	for _, path := range strings.Split(metricsPackages, ",") {
		allowed[strings.TrimSpace(path)] = true
	}
	coordinatorMethods(pass, func(fd *ast.FuncDecl, _ Coordinator) {
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			v, ok := pass.TypesInfo.Uses[id].(*types.Var)
			if !ok || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
				return true
			}
			if strings.HasPrefix(v.Name(), "Err") || strings.HasPrefix(v.Name(), "err") || allowed[typePackage(v.Type())] {
				return true
			}
			pass.Reportf(id.Pos(), "coordinator method %s reads package-level var %s.%s: inject it as a collaborator or argument (coordglobals)", fd.Name.Name, v.Pkg().Name(), v.Name())
			return true
		})
	})
	return nil, nil
}

// typePackage returns the import path of t's named type, pointers
// followed, or "" for an unnamed type.
func typePackage(t types.Type) string {
	if p, ok := t.(*types.Pointer); ok {
		t = p.Elem()
	}
	named, ok := t.(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return ""
	}
	return named.Obj().Pkg().Path()
}
