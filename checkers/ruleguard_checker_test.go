package checkers

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-critic/go-critic/linter"
)

func TestRuleguardLoadsRulesOnce(t *testing.T) {
	rules := filepath.Join(t.TempDir(), "rules.go")
	src := `package gorules

import "github.com/quasilyte/go-ruleguard/dsl"

func selfAssign(m dsl.Matcher) {
	m.Match("$x = $x").Report("self-assignment of $x")
}
`
	if err := os.WriteFile(rules, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}

	var info *linter.CheckerInfo
	for _, x := range linter.GetCheckersInfo() {
		if x.Name == "ruleguard" {
			info = x
		}
	}
	setParam := func(name string, value interface{}) {
		old := info.Params[name].Value
		info.Params[name].Value = value
		t.Cleanup(func() { info.Params[name].Value = old })
	}
	setParam("rules", rules)
	setParam("failOn", "all")

	countWarnings := func(pkgName string) int {
		t.Helper()
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, pkgName+".go", "package "+pkgName+"\nfunc f(x int) { x = x }", 0)
		if err != nil {
			t.Fatal(err)
		}
		typesInfo := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{},
			Defs:  map[*ast.Ident]types.Object{},
			Uses:  map[*ast.Ident]types.Object{},
		}
		conf := types.Config{}
		pkg, err := conf.Check(pkgName, fset, []*ast.File{f}, typesInfo)
		if err != nil {
			t.Fatal(err)
		}
		ctx := linter.NewContext(fset, types.SizesFor("gc", "amd64"))
		ctx.SetPackageInfo(typesInfo, pkg)
		c, err := linter.NewChecker(ctx, info)
		if err != nil {
			t.Fatal(err)
		}
		return len(c.Check(f))
	}

	if n := countWarnings("first"); n != 1 {
		t.Errorf("first package: got %d warnings, want 1", n)
	}

	setParam("disable", "selfAssign")
	if n := countWarnings("disabled"); n != 0 {
		t.Errorf("disabled group: got %d warnings, want 0", n)
	}
	setParam("disable", "")

	// Without the file, a second load would fail.
	if err := os.Remove(rules); err != nil {
		t.Fatal(err)
	}
	if n := countWarnings("second"); n != 1 {
		t.Errorf("second package: got %d warnings, want 1", n)
	}
}
