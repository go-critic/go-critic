package checkers

import (
	"go/ast"
	"go/types"
	"strings"
)

const regexpPackagePathsUsage = "comma-separated import paths of additional packages with regexp-compatible Compile and MustCompile functions"

func regexpPackagePaths(value string) map[string]bool {
	paths := map[string]bool{"regexp": true}
	for path := range strings.SplitSeq(value, ",") {
		if path = strings.TrimSpace(path); path != "" {
			paths[path] = true
		}
	}
	return paths
}

func isRegexpCompileCall(info *types.Info, call *ast.CallExpr, packages map[string]bool) bool {
	if len(call.Args) != 1 {
		return false
	}
	name := identOf(call.Fun)
	if name == nil || (name.Name != "Compile" && name.Name != "MustCompile") {
		return false
	}
	fn, ok := info.Uses[name].(*types.Func)
	return ok && fn.Pkg() != nil && fn.Signature().Recv() == nil && packages[fn.Pkg().Path()]
}
