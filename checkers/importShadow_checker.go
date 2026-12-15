package checkers

import (
	"go/ast"
	"go/types"

	"github.com/go-critic/go-critic/checkers/internal/astwalk"
	"github.com/go-critic/go-critic/linter"
)

func init() {
	var info linter.CheckerInfo
	info.Name = "importShadow"
	info.Tags = []string{linter.StyleTag, linter.OpinionatedTag}
	info.Summary = "Detects when imported package names shadowed in the assignments"
	info.Before = `
// "path/filepath" is imported.
filepath := "foo.txt"`
	info.After = `
filename := "foo.txt"`

	collection.AddChecker(&info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
		ctx.Require.PkgObjects = true
		return &importShadowChecker{ctx: ctx}, nil
	})
}

type importShadowChecker struct {
	astwalk.WalkHandler
	ctx *linter.CheckerContext
}

func (c *importShadowChecker) WalkFile(f *ast.File) {
	if len(c.ctx.PkgObjects) == 0 {
		return
	}
	astwalk.WalkerForLocalDef(c, c.ctx.TypesInfo).WalkFile(f)
	ast.Inspect(f, func(node ast.Node) bool {
		if lit, ok := node.(*ast.FuncLit); ok {
			c.checkFields(lit.Type.Params)
			c.checkFields(lit.Type.Results)
		}
		return true
	})
}

func (c *importShadowChecker) checkFields(fields *ast.FieldList) {
	if fields == nil {
		return
	}
	for _, field := range fields.List {
		for _, id := range field.Names {
			c.checkName(id)
		}
	}
}

func (c *importShadowChecker) VisitLocalDef(def astwalk.Name, _ ast.Expr) {
	c.checkName(def.ID)
}

func (c *importShadowChecker) checkName(id *ast.Ident) {
	for pkgObj, name := range c.ctx.PkgObjects {
		if name == id.Name && name != "_" {
			c.warn(id, name, pkgObj.Imported())
		}
	}
}

func (c *importShadowChecker) warn(id ast.Node, importedName string, pkg *types.Package) {
	if isStdlibPkg(pkg) {
		c.ctx.Warn(id, "shadow of imported package '%s'", importedName)
	} else {
		c.ctx.Warn(id, "shadow of imported from '%s' package '%s'", pkg.Path(), importedName)
	}
}
