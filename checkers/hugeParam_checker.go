package checkers

import (
	"go/ast"
	"go/types"

	"github.com/go-critic/go-critic/checkers/internal/astwalk"
	"github.com/go-critic/go-critic/linter"

	"github.com/go-toolsmith/astcast"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "hugeParam"
	info.Tags = []string{linter.PerformanceTag}
	info.Params = linter.CheckerParams{
		"sizeThreshold": {
			Value: 80,
			Usage: "size in bytes that makes the warning trigger",
		},
	}
	info.Summary = "Detects params that incur excessive amount of copying"
	info.Before = `func f(x [1024]int) {}`
	info.After = `func f(x *[1024]int) {}`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		return astwalk.WalkerForFuncDecl(&hugeParamChecker{
			ctx:           ctx,
			sizeThreshold: int64(info.Params.Int("sizeThreshold")),
		}), nil
	})
}

type hugeParamChecker struct {
	astwalk.WalkHandler
	ctx *linter.CheckerContext

	sizeThreshold int64

	assertedPkg    *types.Package
	assertedIfaces []*types.Interface
}

func (c *hugeParamChecker) VisitFuncDecl(decl *ast.FuncDecl) {
	// TODO(quasilyte): maybe it's worthwhile to permit skipping
	// test files for this checker?
	if c.isImplementStringer(decl) || c.isAssertedInterfaceMethod(decl) {
		return
	}

	if decl.Recv != nil {
		c.checkParams(decl.Recv.List)
	}
	c.checkParams(decl.Type.Params.List)
}

// isImplementStringer check method signature is: String() string.
func (*hugeParamChecker) isImplementStringer(decl *ast.FuncDecl) bool {
	if decl.Recv != nil &&
		decl.Name.Name == "String" &&
		decl.Type != nil &&
		len(decl.Type.Params.List) == 0 &&
		decl.Type.Results != nil &&
		len(decl.Type.Results.List) == 1 &&
		astcast.ToIdent(decl.Type.Results.List[0].Type).Name == "string" {
		return true
	}

	return false
}

// isAssertedInterfaceMethod checks that decl is a method of an interface
// that is asserted in the package, like `var _ I = (*T)(nil)`.
func (c *hugeParamChecker) isAssertedInterfaceMethod(decl *ast.FuncDecl) bool {
	if decl.Recv == nil || len(decl.Recv.List) != 1 {
		return false
	}

	typ := c.ctx.TypeOf(decl.Recv.List[0].Type)
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}

	for _, iface := range c.assertedInterfaces() {
		if !types.Implements(typ, iface) && !types.Implements(types.NewPointer(typ), iface) {
			continue
		}
		for i := 0; i < iface.NumMethods(); i++ {
			if iface.Method(i).Name() == decl.Name.Name {
				return true
			}
		}
	}

	return false
}

func (c *hugeParamChecker) assertedInterfaces() []*types.Interface {
	if c.assertedPkg == c.ctx.Pkg {
		return c.assertedIfaces
	}

	c.assertedPkg = c.ctx.Pkg
	c.assertedIfaces = nil
	for id, obj := range c.ctx.TypesInfo.Defs {
		v, ok := obj.(*types.Var)
		if !ok || id.Name != "_" || v.Kind() != types.PackageVar {
			continue
		}
		if iface, ok := v.Type().Underlying().(*types.Interface); ok {
			c.assertedIfaces = append(c.assertedIfaces, iface)
		}
	}

	return c.assertedIfaces
}

func (c *hugeParamChecker) checkParams(params []*ast.Field) {
	for _, p := range params {
		for _, id := range p.Names {
			typ := c.ctx.TypeOf(id)
			size, ok := c.ctx.SizeOf(typ)
			if ok && size >= c.sizeThreshold {
				c.warn(id, size)
			}
		}
	}
}

func (c *hugeParamChecker) warn(cause *ast.Ident, size int64) {
	c.ctx.Warn(cause, "%s is heavy (%d bytes); consider passing it by pointer",
		cause, size)
}
