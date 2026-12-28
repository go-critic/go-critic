package checkers

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/token"
	"os"
	"sync"

	"github.com/go-critic/go-critic/checkers/rulesdata"
	"github.com/go-critic/go-critic/linter"

	"github.com/quasilyte/go-ruleguard/ruleguard"
	"github.com/quasilyte/go-ruleguard/ruleguard/ir"
)

//go:generate go run ./rules/precompile.go -rules ./rules/rules.go -o ./rulesdata/rulesdata.go

// cachedEngine holds a pre-initialized ruleguard engine for a specific rule group.
// The engine is created once and reused for all checker instances.
type cachedEngine struct {
	engine *ruleguard.Engine
	once   sync.Once
	err    error

	// Configuration needed to create the engine
	fset         *token.FileSet
	buildContext *build.Context
	rules        *ir.File
	groupName    string
	debug        bool
}

func (ce *cachedEngine) get() (*ruleguard.Engine, error) {
	ce.once.Do(func() {
		parseContext := &ruleguard.LoadContext{
			Fset: ce.fset,
			GroupFilter: func(gr *ruleguard.GoRuleGroup) bool {
				return gr.Name == ce.groupName
			},
			DebugImports: ce.debug,
			DebugPrint: func(s string) {
				fmt.Println("debug:", s)
			},
		}
		engine := ruleguard.NewEngine()
		engine.BuildContext = ce.buildContext
		ce.err = engine.LoadFromIR(parseContext, "rules/rules.go", ce.rules)
		if ce.err == nil {
			ce.engine = engine
		}
	})
	return ce.engine, ce.err
}

// InitEmbeddedRules registers the embedded rule groups as checkers.
// Each group's rules are loaded when its checker is first instantiated.
func InitEmbeddedRules() error {
	return registerEmbeddedRules(rulesdata.PrecompiledRules, collection.AddChecker)
}

// registerEmbeddedRules keeps registration separate from the process-wide
// collection so tests and benchmarks can register an isolated set of rules.
func registerEmbeddedRules(rules *ir.File, addChecker func(*linter.CheckerInfo, func(*linter.CheckerContext) (linter.FileWalker, error))) error {
	// Bundle imports would contain additional groups not present in the IR.
	if len(rules.BundleImports) != 0 {
		return errors.New("embedded ruleguard rules must not import bundles")
	}

	fset := token.NewFileSet()
	ruleguardDebug := os.Getenv("GOCRITIC_RULEGUARD_DEBUG") != ""

	// Infer the build context once for all of the lazy engines.
	rootEngine := ruleguard.NewEngine()
	rootEngine.InferBuildContext()
	buildContext := rootEngine.BuildContext

	// The precompiled IR already contains the checker metadata, so there
	// is no need to load the rules just to discover their groups.
	// For every rules group we create a cached engine holder.
	// The engine will be created lazily on first use and then reused.
	for i := range rules.RuleGroups {
		g := &rules.RuleGroups[i]
		info := &linter.CheckerInfo{
			Name:    g.Name,
			Summary: g.DocSummary,
			Before:  g.DocBefore,
			After:   g.DocAfter,
			Note:    g.DocNote,
			Tags:    g.DocTags,

			EmbeddedRuleguard: true,
		}

		// Create a cached engine for this rule group
		cache := &cachedEngine{
			fset:         fset,
			buildContext: buildContext,
			rules:        rules,
			groupName:    g.Name,
			debug:        ruleguardDebug,
		}

		addChecker(info, func(ctx *linter.CheckerContext) (linter.FileWalker, error) {
			engine, err := cache.get()
			if err != nil {
				return nil, err
			}
			c := &embeddedRuleguardChecker{
				ctx:    ctx,
				engine: engine,
			}
			return c, nil
		})
	}

	return nil
}

type embeddedRuleguardChecker struct {
	ctx    *linter.CheckerContext
	engine *ruleguard.Engine
}

func (c *embeddedRuleguardChecker) WalkFile(f *ast.File) {
	runRuleguardEngine(c.ctx, f, c.engine, &ruleguard.RunContext{
		Pkg:         c.ctx.Pkg,
		Types:       c.ctx.TypesInfo,
		Sizes:       c.ctx.SizesInfo,
		GoVersion:   ruleguard.GoVersion(c.ctx.GoVersion),
		Fset:        c.ctx.FileSet,
		TruncateLen: 100,
	})
}
