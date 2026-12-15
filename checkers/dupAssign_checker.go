package checkers

import (
	"go/ast"
	"go/token"

	"github.com/go-critic/go-critic/checkers/internal/astwalk"
	"github.com/go-critic/go-critic/linter"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "dupAssign"
	info.Tags = []string{linter.DiagnosticTag, linter.ExperimentalTag}
	info.Summary = "Detects repeated identifiers on the left side of an assignment"
	info.Before = `x, x = 1, 10`
	info.After = `x, y = 1, 10`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		return astwalk.WalkerForStmt(&dupAssignChecker{ctx: ctx}), nil
	})
}

type dupAssignChecker struct {
	astwalk.WalkHandler
	ctx *linter.CheckerContext
}

func (c *dupAssignChecker) VisitStmt(stmt ast.Stmt) {
	assign, ok := stmt.(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) < 2 {
		return
	}
	counts := make(map[string]int, len(assign.Lhs))
	for _, target := range assign.Lhs {
		ident, ok := ast.Unparen(target).(*ast.Ident)
		if !ok || ident.Name == "_" {
			continue
		}
		counts[ident.Name]++
		if counts[ident.Name] == 2 {
			c.ctx.Warn(ident, "assignment to %q is repeated", ident.Name)
		}
	}
}
