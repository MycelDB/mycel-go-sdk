package mycel

import (
	"math"
	"testing"

	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
)

func TestLexicalRankingOptionsValidateAndPreserveOmission(t *testing.T) {
	defaults, err := (LexicalRankingOptions{}).Proto()
	if err != nil {
		t.Fatal(err)
	}
	if defaults.GetAlgorithm() != commonv1.LexicalRankingAlgorithm_LEXICAL_RANKING_ALGORITHM_UNSPECIFIED || defaults.K1 != nil || defaults.B != nil {
		t.Fatalf("default ranking = %+v", defaults)
	}
	zeroB := 0.0
	configured, err := (LexicalRankingOptions{
		Algorithm: LexicalRankingBM25F,
		K1:        float64Pointer(1.4),
		B:         &zeroB,
		Fields: []LexicalFieldRankingOptions{
			{LexicalFieldID: "field-title", Weight: 2, B: &zeroB},
			{LexicalFieldID: "field-body", Weight: 1},
		},
	}).Proto()
	if err != nil {
		t.Fatal(err)
	}
	if configured.GetAlgorithm() != commonv1.LexicalRankingAlgorithm_LEXICAL_RANKING_ALGORITHM_BM25F || configured.B == nil || configured.GetB() != 0 || configured.GetFields()[0].B == nil || configured.GetFields()[0].GetB() != 0 {
		t.Fatalf("configured ranking = %+v", configured)
	}
	invalid := math.NaN()
	if _, err := (LexicalRankingOptions{K1: &invalid}).Proto(); err == nil {
		t.Fatal("NaN k1 was accepted")
	}
	if _, err := (LexicalRankingOptions{Algorithm: LexicalRankingBM25F, Fields: []LexicalFieldRankingOptions{{LexicalFieldID: "field-title", Weight: 0}}}).Proto(); err == nil {
		t.Fatal("all-zero BM25F weights were accepted")
	}
}

func TestLexicalMembershipValidatesStableIdentities(t *testing.T) {
	field := LexicalFieldConfigurationOptions{
		LexicalFieldID: "field-title", SourceFieldID: "source-title",
		IndexAnalyzerVersionID: "analyzer-index", SearchAnalyzerVersionID: "analyzer-search", EmitPositions: true,
	}
	membership, err := NewLexicalIndexMembership(LexicalDocumentProjectionOptions{
		ProjectionID: "projection-node", EntityKind: commonv1.EntityKind_ENTITY_KIND_NODE, Fields: []LexicalFieldConfigurationOptions{field},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(membership.GetLexicalProjections()) != 1 || membership.GetLexicalProjections()[0].GetFields()[0].GetLexicalFieldId() != "field-title" {
		t.Fatalf("membership = %+v", membership)
	}
	if _, err := NewLexicalIndexMembership(
		LexicalDocumentProjectionOptions{ProjectionID: "projection-a", EntityKind: commonv1.EntityKind_ENTITY_KIND_NODE, Fields: []LexicalFieldConfigurationOptions{field}},
		LexicalDocumentProjectionOptions{ProjectionID: "projection-b", EntityKind: commonv1.EntityKind_ENTITY_KIND_EDGE, Fields: []LexicalFieldConfigurationOptions{field}},
	); err == nil {
		t.Fatal("duplicate lexical field identity across projections was accepted")
	}
}

func TestLexicalExpressionBuildersValidateAndClone(t *testing.T) {
	term, err := LexicalTerm("graph")
	if err != nil {
		t.Fatal(err)
	}
	phrase, err := LexicalPhrase("graph memory")
	if err != nil {
		t.Fatal(err)
	}
	boolean, err := LexicalAnd(term, phrase)
	if err != nil {
		t.Fatal(err)
	}
	field, err := LexicalField("field-title", boolean)
	if err != nil {
		t.Fatal(err)
	}
	term.GetTerm().Value = "changed"
	children := field.GetField().GetChild().GetAndExpression().GetChildren()
	if len(children) != 2 || children[0].GetTerm().GetValue() != "graph" {
		t.Fatalf("expression builder retained mutable input: %+v", field)
	}
	if err := ValidateLexicalExpression(field); err != nil {
		t.Fatalf("ValidateLexicalExpression() error = %v", err)
	}
	if _, err := LexicalKeyword("", "value"); err == nil {
		t.Fatal("keyword without field id was accepted")
	}
	cycle := &commonv1.LexicalExpression{}
	cycle.Expression = &commonv1.LexicalExpression_NotExpression{NotExpression: &commonv1.LexicalNotExpression{Child: cycle}}
	if err := ValidateLexicalExpression(cycle); err == nil {
		t.Fatal("cyclic expression was accepted")
	}
}

func float64Pointer(value float64) *float64 { return &value }
