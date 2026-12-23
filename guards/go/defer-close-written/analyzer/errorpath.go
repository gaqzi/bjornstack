package analyzer

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

// passingDiscards returns the _ = x.Close() statements of decl that may
// drop the error: each stands directly in an error branch that is only
// left by returning an error, and the same function uses the error of
// an x.Close() after that branch. Nothing in a deferred func literal
// passes.
func passingDiscards(pass *analysis.Pass, decl *ast.FuncDecl) map[ast.Stmt]bool {
	passing := map[ast.Stmt]bool{}
	ast.Inspect(decl, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.DeferStmt:
			_, deferredLiteral := ast.Unparen(n.Call.Fun).(*ast.FuncLit)
			return !deferredLiteral
		case *ast.FuncDecl:
			sig := pass.TypesInfo.Defs[n.Name].Type().(*types.Signature)
			addPassingDiscards(pass, n.Body, sig, passing)
		case *ast.FuncLit:
			sig := pass.TypesInfo.TypeOf(n).(*types.Signature)
			addPassingDiscards(pass, n.Body, sig, passing)
		}
		return true
	})
	return passing
}

// addPassingDiscards adds to passing the discards of one function. The
// error branches of a func literal in body belong to that literal.
func addPassingDiscards(pass *analysis.Pass, body *ast.BlockStmt, sig *types.Signature, passing map[ast.Stmt]bool) {
	closes := usedCloses(pass, body)
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if !isErrorBranch(pass, n) || !leftOnlyWithError(pass, n.Body, sig) {
				return true
			}
			for _, stmt := range n.Body.List {
				if obj := blankClosedObj(pass, stmt); obj != nil && usedAfter(closes[obj], n.End()) {
					passing[stmt] = true
				}
			}
		}
		return true
	})
}

// usedCloses returns, per variable x, where body calls x.Close() and
// uses its error, leaving out the calls inside an error branch.
func usedCloses(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object][]token.Pos {
	closes := map[types.Object][]token.Pos{}
	discarded := map[ast.Expr]bool{}
	errorBodies := map[*ast.BlockStmt]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ExprStmt:
			discarded[ast.Unparen(n.X)] = true
		case *ast.DeferStmt:
			discarded[n.Call] = true
		case *ast.GoStmt:
			discarded[n.Call] = true
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if isBlank(lhs) && len(n.Lhs) == len(n.Rhs) {
					discarded[ast.Unparen(n.Rhs[i])] = true
				}
			}
		case *ast.IfStmt:
			if isErrorBranch(pass, n) {
				errorBodies[n.Body] = true
			}
		case *ast.BlockStmt:
			return !errorBodies[n]
		case *ast.CallExpr:
			if obj := closedObj(pass, n); obj != nil && !discarded[n] {
				closes[obj] = append(closes[obj], n.Pos())
			}
		}
		return true
	})
	return closes
}

// isErrorBranch reports a condition <error variable> != nil.
func isErrorBranch(pass *analysis.Pass, stmt *ast.IfStmt) bool {
	cond, ok := stmt.Cond.(*ast.BinaryExpr)
	if !ok || cond.Op != token.NEQ || !pass.TypesInfo.Types[cond.Y].IsNil() {
		return false
	}
	obj := identObj(pass, cond.X)
	return obj != nil && isError(obj.Type())
}

// leftOnlyWithError reports a body that ends in a return, where every
// return returns an error and no break, continue or goto goes outside.
func leftOnlyWithError(pass *analysis.Pass, body *ast.BlockStmt, sig *types.Signature) bool {
	position := errorResult(sig)
	if position < 0 || len(body.List) == 0 {
		return false
	}
	_, endsInReturn := body.List[len(body.List)-1].(*ast.ReturnStmt)
	return endsInReturn && everyReturnHasError(pass, body, position, sig) && !jumpsOut(pass, body)
}

// everyReturnHasError reports that each return in body, func literals
// aside, has other than the literal nil at position, the error result
// of sig.
func everyReturnHasError(pass *analysis.Pass, body *ast.BlockStmt, position int, sig *types.Signature) bool {
	every := true
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			// return call() passes on every result of the call.
			if len(n.Results) == 0 || len(n.Results) == sig.Results().Len() && pass.TypesInfo.Types[n.Results[position]].IsNil() {
				every = false
			}
		}
		return true
	})
	return every
}

// jumpsOut reports a break, continue or goto in body whose target is
// outside body.
func jumpsOut(pass *analysis.Pass, body *ast.BlockStmt) bool {
	targetInside := map[*ast.BranchStmt]bool{}
	var branches []*ast.BranchStmt
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.ForStmt, *ast.RangeStmt:
			addBranches(targetInside, n, token.BREAK, token.CONTINUE)
		case *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
			addBranches(targetInside, n, token.BREAK)
		case *ast.BranchStmt:
			branches = append(branches, n)
		}
		return true
	})
	for _, branch := range branches {
		switch {
		case branch.Tok == token.FALLTHROUGH: // stays in its switch
		case branch.Label != nil:
			label := pass.TypesInfo.Uses[branch.Label].Pos()
			if label < body.Pos() || label > body.End() {
				return true
			}
		case !targetInside[branch]:
			return true
		}
	}
	return false
}

// addBranches adds to set the branches under n that are one of toks.
// jumpsOut reads it for unlabeled branches only.
func addBranches(set map[*ast.BranchStmt]bool, n ast.Node, toks ...token.Token) {
	ast.Inspect(n, func(n ast.Node) bool {
		if branch, ok := n.(*ast.BranchStmt); ok && slices.Contains(toks, branch.Tok) {
			set[branch] = true
		}
		return true
	})
}

// errorResult returns the position of the last error result of sig, or
// -1 when it has none.
func errorResult(sig *types.Signature) int {
	for i := sig.Results().Len() - 1; i >= 0; i-- {
		if isError(sig.Results().At(i).Type()) {
			return i
		}
	}
	return -1
}

func isError(t types.Type) bool {
	return types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface))
}

// blankClosedObj returns the variable x of a statement _ = x.Close(), or
// nil for any other statement.
func blankClosedObj(pass *analysis.Pass, stmt ast.Stmt) types.Object {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok {
		return nil
	}
	call, ok := blankCall(assign)
	if !ok {
		return nil
	}
	return closedObj(pass, call)
}

func usedAfter(uses []token.Pos, end token.Pos) bool {
	for _, pos := range uses {
		if pos > end {
			return true
		}
	}
	return false
}
