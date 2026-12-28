package checkers

import (
	"go/token"
	"strings"
	"testing"

	"github.com/go-critic/go-critic/checkers/rulesdata"
	"github.com/go-critic/go-critic/linter"

	"github.com/google/go-cmp/cmp"
	"github.com/quasilyte/go-ruleguard/ruleguard"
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
