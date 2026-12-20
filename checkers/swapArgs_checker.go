package checkers

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/go-critic/go-critic/checkers/internal/astwalk"
	"github.com/go-critic/go-critic/linter"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "swapArgs"
	info.Tags = []string{linter.DiagnosticTag, linter.ExperimentalTag}
	info.Summary = "Detects two arguments whose names match the parameters in reverse order"
	info.Before = `setARGB(a, r, b, g)`
	info.After = `setARGB(a, r, g, b)`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		return astwalk.WalkerForFuncDecl(&swapArgsChecker{ctx: ctx}), nil
	})
}

type swapArgsChecker struct {
	astwalk.WalkHandler
	ctx *linter.CheckerContext
}

func (c *swapArgsChecker) VisitFuncDecl(decl *ast.FuncDecl) {
	info := c.ctx.TypesInfo
	for node := range ast.Preorder(decl.Body) {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) < 3 {
			continue
		}
		id, ok := call.Fun.(*ast.Ident)
		if !ok {
			continue
		}
		fn, ok := info.Uses[id].(*types.Func)
		if !ok || fn.Pkg() != c.ctx.Pkg || fn == info.Defs[decl.Name] {
			continue
		}
		sig := fn.Signature()
		if sig.Variadic() || sig.Params().Len() != len(call.Args) {
			continue
		}
		i, j, swapped := swappedParams(call.Args, sig.Params())
		if !swapped || c.calledBothWays(decl.Body, fn, call, i, j) {
			continue
		}
		c.ctx.Warn(call, "arguments %s and %s look swapped, expected %s and %s",
			call.Args[i], call.Args[j], sig.Params().At(i).Name(), sig.Params().At(j).Name())
	}
}

// Require exactly two mismatches and a matching name at every other position.
func swappedParams(args []ast.Expr, params *types.Tuple) (int, int, bool) {
	i, j := -1, -1
	for k, arg := range args {
		id, ok := arg.(*ast.Ident)
		name := params.At(k).Name()
		if !ok || name == "" || name == "_" {
			return 0, 0, false
		}
		if strings.EqualFold(id.Name, name) {
			continue
		}
		switch {
		case i == -1:
			i = k
		case j == -1:
			j = k
		default:
			return 0, 0, false
		}
	}
	return i, j, j >= 0 &&
		strings.EqualFold(args[i].(*ast.Ident).Name, params.At(j).Name()) &&
		strings.EqualFold(args[j].(*ast.Ident).Name, params.At(i).Name())
}

// A second call with the same variables in the opposite order suggests intent.
func (c *swapArgsChecker) calledBothWays(body *ast.BlockStmt, fn *types.Func, call *ast.CallExpr, i, j int) bool {
	uses := c.ctx.TypesInfo.Uses
	for node := range ast.Preorder(body) {
		other, ok := node.(*ast.CallExpr)
		if !ok || other == call || len(other.Args) != len(call.Args) {
			continue
		}
		id, ok := other.Fun.(*ast.Ident)
		if !ok || uses[id] != fn {
			continue
		}
		x, xok := other.Args[i].(*ast.Ident)
		y, yok := other.Args[j].(*ast.Ident)
		if xok && yok && uses[x] == uses[call.Args[j].(*ast.Ident)] && uses[y] == uses[call.Args[i].(*ast.Ident)] {
			return true
		}
	}
	return false
}
