package checkers

import (
	"go/ast"
	"go/constant"
	"go/token"

	"github.com/go-critic/go-critic/checkers/internal/astwalk"
	"github.com/go-critic/go-critic/linter"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "goosArch"
	info.Tags = []string{linter.DiagnosticTag, linter.ExperimentalTag}
	info.Summary = "Detects comparisons of runtime.GOOS and runtime.GOARCH against unknown values"
	info.Before = `if runtime.GOOS == "foobar" {}
if runtime.GOARCH == "amd32" {}`
	info.After = `if runtime.GOOS == "linux" {}
if runtime.GOARCH == "amd64" {}`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		return astwalk.WalkerForExpr(&goosArchChecker{ctx: ctx}), nil
	})
}

type goosArchChecker struct {
	astwalk.WalkHandler
	ctx *linter.CheckerContext
}

func (c *goosArchChecker) VisitExpr(expr ast.Expr) {
	binExpr, ok := expr.(*ast.BinaryExpr)
	if !ok {
		return
	}
	if binExpr.Op != token.EQL && binExpr.Op != token.NEQ {
		return
	}

	// Check both orientations: runtime.GOOS == "x" and "x" == runtime.GOOS.
	c.check(binExpr, binExpr.X, binExpr.Y)
	c.check(binExpr, binExpr.Y, binExpr.X)
}

func (c *goosArchChecker) check(cause *ast.BinaryExpr, runtimeSide, valueSide ast.Expr) {
	var known map[string]bool
	var kind string
	switch qualifiedName(runtimeSide) {
	case "runtime.GOOS":
		known, kind = knownGOOS, "GOOS"
	case "runtime.GOARCH":
		known, kind = knownGOARCH, "GOARCH"
	default:
		return
	}

	tv, ok := c.ctx.TypesInfo.Types[valueSide]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return
	}
	val := constant.StringVal(tv.Value)

	// Don't warn on empty string — could be a zero-value guard.
	if val == "" {
		return
	}

	if !known[val] {
		c.ctx.Warn(cause, "unknown %s value %q", kind, val)
	}
}
