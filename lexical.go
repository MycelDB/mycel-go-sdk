package mycel

import (
	"errors"
	"fmt"
	"math"
	"strings"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

type LexicalRankingAlgorithm string

const (
	LexicalRankingDefault LexicalRankingAlgorithm = ""
	LexicalRankingBM25    LexicalRankingAlgorithm = "BM25"
	LexicalRankingBM25F   LexicalRankingAlgorithm = "BM25F"
)

type LexicalFieldRankingOptions struct {
	LexicalFieldID string
	Weight         float64
	B              *float64
}

type LexicalRankingOptions struct {
	Algorithm LexicalRankingAlgorithm
	K1        *float64
	B         *float64
	Fields    []LexicalFieldRankingOptions
}

func (o LexicalRankingOptions) Proto() (*commonv1.LexicalRankingConfiguration, error) {
	out := &commonv1.LexicalRankingConfiguration{}
	switch o.Algorithm {
	case LexicalRankingDefault:
		out.Algorithm = commonv1.LexicalRankingAlgorithm_LEXICAL_RANKING_ALGORITHM_UNSPECIFIED
	case LexicalRankingBM25:
		out.Algorithm = commonv1.LexicalRankingAlgorithm_LEXICAL_RANKING_ALGORITHM_BM25
	case LexicalRankingBM25F:
		out.Algorithm = commonv1.LexicalRankingAlgorithm_LEXICAL_RANKING_ALGORITHM_BM25F
	default:
		return nil, fmt.Errorf("unsupported lexical ranking algorithm %q", o.Algorithm)
	}
	if o.K1 != nil {
		if math.IsNaN(*o.K1) || math.IsInf(*o.K1, 0) || *o.K1 <= 0 {
			return nil, errors.New("lexical ranking k1 must be finite and greater than zero")
		}
		out.K1 = cloneOptionalFloat64(o.K1)
	}
	if o.B != nil {
		if err := validateLexicalB(*o.B); err != nil {
			return nil, err
		}
		out.B = cloneOptionalFloat64(o.B)
	}
	if o.Algorithm != LexicalRankingBM25F && len(o.Fields) != 0 {
		return nil, errors.New("lexical field rankings require BM25F")
	}
	if o.Algorithm == LexicalRankingBM25F && len(o.Fields) == 0 {
		return nil, errors.New("BM25F requires at least one lexical field ranking")
	}
	seen := make(map[string]struct{}, len(o.Fields))
	positiveWeight := false
	out.Fields = make([]*commonv1.LexicalFieldRanking, 0, len(o.Fields))
	for _, field := range o.Fields {
		fieldID := strings.TrimSpace(field.LexicalFieldID)
		if fieldID == "" {
			return nil, errors.New("lexical field ranking requires lexical field id")
		}
		if _, duplicate := seen[fieldID]; duplicate {
			return nil, fmt.Errorf("duplicate lexical field ranking %q", fieldID)
		}
		seen[fieldID] = struct{}{}
		if math.IsNaN(field.Weight) || math.IsInf(field.Weight, 0) || field.Weight < 0 {
			return nil, errors.New("lexical field ranking weight must be finite and nonnegative")
		}
		positiveWeight = positiveWeight || field.Weight > 0
		mapped := &commonv1.LexicalFieldRanking{LexicalFieldId: fieldID, Weight: field.Weight}
		if field.B != nil {
			if err := validateLexicalB(*field.B); err != nil {
				return nil, err
			}
			mapped.B = cloneOptionalFloat64(field.B)
		}
		out.Fields = append(out.Fields, mapped)
	}
	if o.Algorithm == LexicalRankingBM25F && !positiveWeight {
		return nil, errors.New("BM25F requires at least one positive lexical field weight")
	}
	return out, nil
}

type LexicalIndexConfigurationOptions struct {
	DefaultRanking LexicalRankingOptions
}

func (o LexicalIndexConfigurationOptions) Proto() (*adminv1.LexicalIndexConfiguration, error) {
	ranking, err := o.DefaultRanking.Proto()
	if err != nil {
		return nil, err
	}
	return &adminv1.LexicalIndexConfiguration{DefaultRanking: ranking}, nil
}

type LexicalFieldConfigurationOptions struct {
	LexicalFieldID          string
	SourceFieldID           string
	IndexAnalyzerVersionID  string
	SearchAnalyzerVersionID string
	EmitPositions           bool
	EmitOffsets             bool
}

func (o LexicalFieldConfigurationOptions) Proto() (*adminv1.LexicalFieldConfiguration, error) {
	fieldID := strings.TrimSpace(o.LexicalFieldID)
	sourceFieldID := strings.TrimSpace(o.SourceFieldID)
	indexAnalyzerVersionID := strings.TrimSpace(o.IndexAnalyzerVersionID)
	searchAnalyzerVersionID := strings.TrimSpace(o.SearchAnalyzerVersionID)
	if fieldID == "" || sourceFieldID == "" || indexAnalyzerVersionID == "" || searchAnalyzerVersionID == "" {
		return nil, errors.New("lexical field configuration requires field, source, and analyzer version ids")
	}
	return &adminv1.LexicalFieldConfiguration{
		LexicalFieldId: fieldID, SourceFieldId: sourceFieldID,
		IndexAnalyzerVersionId: indexAnalyzerVersionID, SearchAnalyzerVersionId: searchAnalyzerVersionID,
		EmitPositions: o.EmitPositions, EmitOffsets: o.EmitOffsets,
	}, nil
}

type LexicalDocumentProjectionOptions struct {
	ProjectionID string
	EntityKind   commonv1.EntityKind
	Fields       []LexicalFieldConfigurationOptions
}

func (o LexicalDocumentProjectionOptions) Proto() (*adminv1.LexicalDocumentProjection, error) {
	projectionID := strings.TrimSpace(o.ProjectionID)
	if projectionID == "" {
		return nil, errors.New("lexical document projection requires projection id")
	}
	if o.EntityKind != commonv1.EntityKind_ENTITY_KIND_NODE && o.EntityKind != commonv1.EntityKind_ENTITY_KIND_EDGE {
		return nil, errors.New("lexical document projection requires node or edge entity kind")
	}
	if len(o.Fields) == 0 {
		return nil, errors.New("lexical document projection requires at least one field")
	}
	out := &adminv1.LexicalDocumentProjection{ProjectionId: projectionID, EntityKind: o.EntityKind, Fields: make([]*adminv1.LexicalFieldConfiguration, 0, len(o.Fields))}
	seen := make(map[string]struct{}, len(o.Fields))
	for _, field := range o.Fields {
		mapped, err := field.Proto()
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[mapped.GetLexicalFieldId()]; duplicate {
			return nil, fmt.Errorf("duplicate lexical field id %q", mapped.GetLexicalFieldId())
		}
		seen[mapped.GetLexicalFieldId()] = struct{}{}
		out.Fields = append(out.Fields, mapped)
	}
	return out, nil
}

func NewLexicalIndexMembership(projections ...LexicalDocumentProjectionOptions) (*adminv1.IndexMembershipDefinition, error) {
	if len(projections) == 0 {
		return nil, errors.New("lexical index membership requires at least one projection")
	}
	out := &adminv1.IndexMembershipDefinition{LexicalProjections: make([]*adminv1.LexicalDocumentProjection, 0, len(projections))}
	projectionIDs := make(map[string]struct{}, len(projections))
	fieldIDs := make(map[string]struct{})
	for _, projection := range projections {
		mapped, err := projection.Proto()
		if err != nil {
			return nil, err
		}
		if _, duplicate := projectionIDs[mapped.GetProjectionId()]; duplicate {
			return nil, fmt.Errorf("duplicate lexical projection id %q", mapped.GetProjectionId())
		}
		projectionIDs[mapped.GetProjectionId()] = struct{}{}
		for _, field := range mapped.GetFields() {
			if _, duplicate := fieldIDs[field.GetLexicalFieldId()]; duplicate {
				return nil, fmt.Errorf("duplicate lexical field id %q across projections", field.GetLexicalFieldId())
			}
			fieldIDs[field.GetLexicalFieldId()] = struct{}{}
		}
		out.LexicalProjections = append(out.LexicalProjections, mapped)
	}
	return out, nil
}

func LexicalTerm(value string) (*commonv1.LexicalExpression, error) {
	if strings.TrimSpace(value) == "" {
		return nil, errors.New("lexical term value is required")
	}
	return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_Term{Term: &commonv1.LexicalTermExpression{Value: value}}}, nil
}

func LexicalPhrase(value string) (*commonv1.LexicalExpression, error) {
	if strings.TrimSpace(value) == "" {
		return nil, errors.New("lexical phrase value is required")
	}
	return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_Phrase{Phrase: &commonv1.LexicalPhraseExpression{Value: value}}}, nil
}

func LexicalAnd(children ...*commonv1.LexicalExpression) (*commonv1.LexicalExpression, error) {
	return lexicalBoolean(true, children)
}

func LexicalOr(children ...*commonv1.LexicalExpression) (*commonv1.LexicalExpression, error) {
	return lexicalBoolean(false, children)
}

func LexicalNot(child *commonv1.LexicalExpression) (*commonv1.LexicalExpression, error) {
	if err := ValidateLexicalExpression(child); err != nil {
		return nil, err
	}
	return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_NotExpression{NotExpression: &commonv1.LexicalNotExpression{Child: cloneLexicalExpression(child)}}}, nil
}

func LexicalField(lexicalFieldID string, child *commonv1.LexicalExpression) (*commonv1.LexicalExpression, error) {
	lexicalFieldID = strings.TrimSpace(lexicalFieldID)
	if lexicalFieldID == "" {
		return nil, errors.New("lexical field id is required")
	}
	if err := ValidateLexicalExpression(child); err != nil {
		return nil, err
	}
	return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_Field{Field: &commonv1.LexicalFieldExpression{LexicalFieldId: lexicalFieldID, Child: cloneLexicalExpression(child)}}}, nil
}

func LexicalKeyword(lexicalFieldID, value string) (*commonv1.LexicalExpression, error) {
	lexicalFieldID = strings.TrimSpace(lexicalFieldID)
	if lexicalFieldID == "" || strings.TrimSpace(value) == "" {
		return nil, errors.New("lexical keyword requires field id and value")
	}
	return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_Keyword{Keyword: &commonv1.LexicalKeywordExpression{LexicalFieldId: lexicalFieldID, Value: value}}}, nil
}

func ValidateLexicalExpression(expression *commonv1.LexicalExpression) error {
	return validateLexicalExpression(expression, make(map[*commonv1.LexicalExpression]bool))
}

func validateLexicalExpression(expression *commonv1.LexicalExpression, visiting map[*commonv1.LexicalExpression]bool) error {
	if expression == nil {
		return errors.New("lexical expression is required")
	}
	if visiting[expression] {
		return errors.New("lexical expression contains a cycle")
	}
	visiting[expression] = true
	defer delete(visiting, expression)
	switch value := expression.GetExpression().(type) {
	case *commonv1.LexicalExpression_Term:
		if value.Term == nil || strings.TrimSpace(value.Term.GetValue()) == "" {
			return errors.New("lexical term value is required")
		}
	case *commonv1.LexicalExpression_Phrase:
		if value.Phrase == nil || strings.TrimSpace(value.Phrase.GetValue()) == "" {
			return errors.New("lexical phrase value is required")
		}
	case *commonv1.LexicalExpression_AndExpression:
		if value.AndExpression == nil || len(value.AndExpression.GetChildren()) < 2 {
			return errors.New("lexical AND requires at least two children")
		}
		for _, child := range value.AndExpression.GetChildren() {
			if err := validateLexicalExpression(child, visiting); err != nil {
				return err
			}
		}
	case *commonv1.LexicalExpression_OrExpression:
		if value.OrExpression == nil || len(value.OrExpression.GetChildren()) < 2 {
			return errors.New("lexical OR requires at least two children")
		}
		for _, child := range value.OrExpression.GetChildren() {
			if err := validateLexicalExpression(child, visiting); err != nil {
				return err
			}
		}
	case *commonv1.LexicalExpression_NotExpression:
		if value.NotExpression == nil {
			return errors.New("lexical NOT child is required")
		}
		return validateLexicalExpression(value.NotExpression.GetChild(), visiting)
	case *commonv1.LexicalExpression_Field:
		if value.Field == nil || strings.TrimSpace(value.Field.GetLexicalFieldId()) == "" {
			return errors.New("lexical field id is required")
		}
		return validateLexicalExpression(value.Field.GetChild(), visiting)
	case *commonv1.LexicalExpression_Keyword:
		if value.Keyword == nil || strings.TrimSpace(value.Keyword.GetLexicalFieldId()) == "" || strings.TrimSpace(value.Keyword.GetValue()) == "" {
			return errors.New("lexical keyword requires field id and value")
		}
	default:
		return errors.New("lexical expression kind is required")
	}
	return nil
}

func lexicalBoolean(and bool, children []*commonv1.LexicalExpression) (*commonv1.LexicalExpression, error) {
	if len(children) < 2 {
		return nil, errors.New("lexical boolean expression requires at least two children")
	}
	cloned := make([]*commonv1.LexicalExpression, 0, len(children))
	for _, child := range children {
		if err := ValidateLexicalExpression(child); err != nil {
			return nil, err
		}
		cloned = append(cloned, cloneLexicalExpression(child))
	}
	boolean := &commonv1.LexicalBooleanExpression{Children: cloned}
	if and {
		return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_AndExpression{AndExpression: boolean}}, nil
	}
	return &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_OrExpression{OrExpression: boolean}}, nil
}

func cloneLexicalExpression(value *commonv1.LexicalExpression) *commonv1.LexicalExpression {
	return proto.Clone(value).(*commonv1.LexicalExpression)
}

func validateLexicalB(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 1 {
		return errors.New("lexical ranking b must be finite and between zero and one")
	}
	return nil
}

func cloneOptionalFloat64(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
