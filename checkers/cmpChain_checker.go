package checkers

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/go-critic/go-critic/linter"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "cmpChain"
	info.Tags = []string{linter.DiagnosticTag, linter.ExperimentalTag}
	info.Summary = "Detects a mismatched field in a chain of equality comparisons"
	info.Before = `a.X == b.X && a.Y == b.Y && a.Z == b.Y`
	info.After = `a.X == b.X && a.Y == b.Y && a.Z == b.Z`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		return &cmpChainChecker{ctx: ctx}, nil
	})
}

type cmpChainChecker struct {
	ctx *linter.CheckerContext
}

func (c *cmpChainChecker) WalkFile(f *ast.File) {
	ast.PreorderStack(f, nil, func(n ast.Node, stack []ast.Node) bool {
		bin, ok := n.(*ast.BinaryExpr)
		if !ok || bin.Op != token.LAND {
			return true
		}
		// Check only the complete chain, including parenthesized parts.
		for i := len(stack) - 1; i >= 0; i-- {
			if _, ok := stack[i].(*ast.ParenExpr); ok {
				continue
			}
			if parent, ok := stack[i].(*ast.BinaryExpr); ok && parent.Op == token.LAND {
				return true
			}
			break
		}
		c.checkChain(bin)
		return true
	})
}

func (c *cmpChainChecker) checkChain(root *ast.BinaryExpr) {
	type group struct {
		firstMatch  string
		distinct    bool
		mismatches  int
		odd         *ast.BinaryExpr
		left, right string
	}
	// Keep unrelated pairs of receivers in the same condition separate.
	groups := make(map[[2]string]*group)
	var candidates []*group
	ast.Inspect(root, func(n ast.Node) bool {
		if _, ok := n.(*ast.ParenExpr); ok {
			return true
		}
		bin, ok := n.(*ast.BinaryExpr)
		if !ok || bin.Op != token.EQL {
			return ok && bin.Op == token.LAND
		}
		x, xok := ast.Unparen(bin.X).(*ast.SelectorExpr)
		y, yok := ast.Unparen(bin.Y).(*ast.SelectorExpr)
		if !xok || !yok || c.ctx.TypesInfo.Selections[x] == nil || c.ctx.TypesInfo.Selections[y] == nil {
			return false
		}
		a, b := cmpChainPath(x.X), cmpChainPath(y.X)
		if a == "" || b == "" || a == b {
			return false
		}
		key := [2]string{a, b}
		g := groups[key]
		if g == nil {
			g = &group{}
			groups[key] = g
		}
		switch {
		case x.Sel.Name != y.Sel.Name:
			g.mismatches++
			if g.mismatches == 1 {
				g.odd, g.left, g.right = bin, x.Sel.Name, y.Sel.Name
				candidates = append(candidates, g)
			}
		case g.firstMatch == "":
			g.firstMatch = x.Sel.Name
		case g.firstMatch != x.Sel.Name:
			g.distinct = true
		}
		return false
	})
	for _, g := range candidates {
		if g.distinct && g.mismatches == 1 && !relatedFields(g.left, g.right) {
			c.ctx.Warn(g.odd, "comparing %s with %s looks inconsistent with the other field comparisons", g.left, g.right)
		}
	}
}

// Restrict receivers to identifiers and field paths without calls or indexing.
func cmpChainPath(e ast.Expr) string {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		if base := cmpChainPath(e.X); base != "" {
			return base + "." + e.Sel.Name
		}
	}
	return ""
}

func relatedFields(a, b string) bool {
	if strings.HasPrefix(a, b) || strings.HasPrefix(b, a) {
		return true
	}
	// Adjacent ranges, for example, can intentionally compare End with Start.
	a, b = strings.ToLower(a), strings.ToLower(b)
	for _, pair := range [][2]string{
		{"min", "max"}, {"lo", "hi"}, {"low", "high"}, {"start", "end"},
		{"begin", "end"}, {"first", "last"}, {"from", "to"}, {"head", "tail"},
		{"left", "right"}, {"open", "close"}, {"src", "dst"},
	} {
		if (a == pair[0] && b == pair[1]) || (a == pair[1] && b == pair[0]) {
			return true
		}
	}
	return false
}
