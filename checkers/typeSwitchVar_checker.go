package checkers

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/go-critic/go-critic/checkers/internal/astwalk"
	"github.com/go-critic/go-critic/checkers/internal/lintutil"
	"github.com/go-critic/go-critic/linter"

	"github.com/go-toolsmith/astequal"
	"github.com/go-toolsmith/astp"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "typeSwitchVar"
	info.Tags = []string{linter.StyleTag}
	info.Summary = "Detects type switches that can benefit from type guard clause with variable"
	info.Before = `
switch v.(type) {
case int:
	return v.(int)
case point:
	return v.(point).x + v.(point).y
default:
	return 0
}`
	info.After = `
switch v := v.(type) {
case int:
	return v
case point:
	return v.x + v.y
default:
	return 0
}`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		return astwalk.WalkerForStmt(&typeSwitchVarChecker{ctx: ctx}), nil
	})
}

type typeSwitchVarChecker struct {
	astwalk.WalkHandler
	ctx   *linter.CheckerContext
	count int
}

func (c *typeSwitchVarChecker) VisitStmt(stmt ast.Stmt) {
	if stmt, ok := stmt.(*ast.TypeSwitchStmt); ok {
		c.count = 0
		c.checkTypeSwitch(stmt)
	}
}

func (c *typeSwitchVarChecker) checkTypeSwitch(root *ast.TypeSwitchStmt) {
	var expr ast.Expr
	var guard *ast.Ident
	switch assign := root.Assign.(type) {
	case *ast.AssignStmt:
		guard = assign.Lhs[0].(*ast.Ident)
		expr = ast.Unparen(assign.Rhs[0].(*ast.TypeAssertExpr).X)
		// Re-evaluating a call, field or index may yield a different value.
		if !astp.IsIdent(expr) {
			return
		}
	case *ast.ExprStmt:
		expr = assign.X.(*ast.TypeAssertExpr).X
	}
	object := c.ctx.TypesInfo.ObjectOf(identOf(expr))
	if object == nil {
		return // Give up: can't handle shadowing without object
	}

	for _, clause := range root.Body.List {
		clause := clause.(*ast.CaseClause)
		// Multiple types in a list mean that assert.X will have
		// a type of interface{} inside clause body.
		// We are looking for precise type case.
		if len(clause.List) != 1 {
			continue
		}
		if guard != nil {
			if c.canUseGuard(clause, object) {
				c.count++
			}
			continue
		}
		// Create artificial node just for matching.
		assert1 := ast.TypeAssertExpr{X: expr, Type: clause.List[0]}
		for _, stmt := range clause.Body {
			assert2 := lintutil.FindNode(stmt, nil, func(x ast.Node) bool {
				return astequal.Node(&assert1, x)
			})
			if object == c.ctx.TypesInfo.ObjectOf(identOf(assert2)) {
				c.count++
				break
			}
		}
	}
	if c.count > 0 {
		c.warn(root, guard)
	}
}

func (c *typeSwitchVarChecker) canUseGuard(clause *ast.CaseClause, source types.Object) bool {
	info := c.ctx.TypesInfo
	guard := info.Implicits[clause]
	scope := info.Scopes[clause]
	if guard == nil || scope == nil || !info.Types[clause.List[0]].IsType() {
		return false
	}

	match := lintutil.FindNode(clause, func(n ast.Node) bool {
		return !astp.IsFuncLit(n)
	}, func(n ast.Node) bool {
		a, ok := n.(*ast.TypeAssertExpr)
		if !ok || a.Type == nil {
			return false
		}
		id, ok := ast.Unparen(a.X).(*ast.Ident)
		// A comma-ok assertion has a tuple type, not the guard's type.
		if !ok || info.ObjectOf(id) != source || !types.Identical(info.TypeOf(a), guard.Type()) {
			return false
		}
		_, visible := scope.Innermost(a.Pos()).LookupParent(guard.Name(), a.Pos())
		return visible == guard
	})
	if match == nil {
		return false
	}

	// A write anywhere in the case can reach the assertion through a loop.
	modified := func(x ast.Expr) bool {
		for {
			switch e := ast.Unparen(x).(type) {
			case *ast.Ident:
				obj := info.ObjectOf(e)
				return obj == source || obj == guard
			case *ast.SelectorExpr:
				x = e.X
			case *ast.IndexExpr:
				x = e.X
			default:
				return false
			}
		}
	}
	for n := range ast.Preorder(clause) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				if modified(lhs) {
					return false
				}
			}
		case *ast.RangeStmt:
			if modified(n.Key) || modified(n.Value) {
				return false
			}
		case *ast.IncDecStmt:
			if modified(n.X) {
				return false
			}
		case *ast.UnaryExpr:
			if n.Op == token.AND && modified(n.X) {
				return false
			}
		}
	}
	return true
}

func (c *typeSwitchVarChecker) warn(n ast.Node, guard *ast.Ident) {
	msg := "case"
	if c.count > 1 {
		msg = "cases"
	}
	if guard != nil {
		c.ctx.Warn(n, "%d "+msg+" can use %s instead of a type assertion", c.count, guard)
		return
	}
	c.ctx.Warn(n, "%d "+msg+" can benefit from type switch with assignment", c.count)
}
