package checkers

import (
	"go/token"
	"strings"
	"testing"

	"github.com/go-critic/go-critic/checkers/rulesdata"
	"github.com/go-critic/go-critic/linter"

	"github.com/google/go-cmp/cmp"
	"github.com/quasilyte/go-ruleguard/ruleguard"
	"github.com/quasilyte/go-ruleguard/ruleguard/ir"
)

func TestEmbeddedRuleMetadata(t *testing.T) {
	// Loading all rules also verifies that the generated IR is valid,
	// independently of which checkers are instantiated in other tests.
	engine := ruleguard.NewEngine()
	engine.InferBuildContext()
	ctx := &ruleguard.LoadContext{Fset: token.NewFileSet()}
	if err := engine.LoadFromIR(ctx, "rules/rules.go", rulesdata.PrecompiledRules); err != nil {
		t.Fatal(err)
	}

	var want []*linter.CheckerInfo
	for _, g := range engine.LoadedGroups() {
		want = append(want, &linter.CheckerInfo{
			Name:              g.Name,
			Summary:           strings.TrimSpace(g.DocSummary),
			Before:            strings.TrimSpace(g.DocBefore),
			After:             strings.TrimSpace(g.DocAfter),
			Note:              strings.TrimSpace(g.DocNote),
			Tags:              g.DocTags,
			EmbeddedRuleguard: true,
			Collection:        collection,
		})
	}

	var got []*linter.CheckerInfo
	for _, info := range linter.GetCheckersInfo() {
		if info.EmbeddedRuleguard {
			got = append(got, info)
		}
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("embedded rule metadata mismatch (-want +got):\n%s", diff)
	}
}

func TestEmbeddedRulesLazy(t *testing.T) {
	rules := &ir.File{
		RuleGroups: []ir.RuleGroup{
			{Name: "good"},
			{Name: "alsoGood"},
			{
				Name: "bad",
				Rules: []ir.Rule{
					{CommentPatterns: []ir.PatternString{{Value: "["}}},
				},
			},
		},
	}
	constructors := make(map[string]func(*linter.CheckerContext) (linter.FileWalker, error))
	addChecker := func(info *linter.CheckerInfo, constructor func(*linter.CheckerContext) (linter.FileWalker, error)) {
		constructors[info.Name] = constructor
	}
	// The malformed group should not cause registration to fail.
	if err := registerEmbeddedRules(rules, addChecker); err != nil {
		t.Fatal(err)
	}
	if len(constructors) != len(rules.RuleGroups) {
		t.Fatalf("registered %d of %d groups", len(constructors), len(rules.RuleGroups))
	}
	ctx := &linter.CheckerContext{}
	walker, err := constructors["good"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	engine := walker.(*embeddedRuleguardChecker).engine
	groups := engine.LoadedGroups()
	if len(groups) != 1 || groups[0].Name != "good" {
		t.Fatalf("expected only group %q, got %v", "good", groups)
	}

	again, err := constructors["good"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if engine != again.(*embeddedRuleguardChecker).engine {
		t.Fatal("cached engine was not reused")
	}

	other, err := constructors["alsoGood"](ctx)
	if err != nil {
		t.Fatal(err)
	}
	if engine.BuildContext == nil || engine.BuildContext != other.(*embeddedRuleguardChecker).engine.BuildContext {
		t.Fatal("lazy engines must share the inferred build context")
	}
	if _, err := constructors["bad"](ctx); err == nil {
		t.Fatal("expected the malformed rule to fail when instantiated")
	}
}

func TestEmbeddedRulesBundleImport(t *testing.T) {
	rules := &ir.File{BundleImports: []ir.BundleImport{{PkgPath: "unused"}}}
	addChecker := func(*linter.CheckerInfo, func(*linter.CheckerContext) (linter.FileWalker, error)) {
		t.Fatal("must not register an incomplete set of rule groups")
	}
	if err := registerEmbeddedRules(rules, addChecker); err == nil {
		t.Fatal("expected bundle imports to be rejected")
	}
}

func BenchmarkInitEmbeddedRules(b *testing.B) {
	// The registry is process-wide and does not allow duplicate names.
	// Measure initialization up to registration, including the construction
	// of metadata and lazy checker constructors.
	addChecker := func(*linter.CheckerInfo, func(*linter.CheckerContext) (linter.FileWalker, error)) {}
	b.ReportAllocs()
	for b.Loop() {
		if err := registerEmbeddedRules(rulesdata.PrecompiledRules, addChecker); err != nil {
			b.Fatal(err)
		}
	}
}
