package mycel

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

const (
	MaximumRetrievalPageSize                          = 10_000
	MaximumRetrievalPendingRevisionSpan        uint64 = 100_000
	MaximumRetrievalPendingExactVectors        uint64 = 200_000
	MaximumRetrievalFallbackPopulation         uint64 = 500_000
	MaximumRetrievalAuthoritativeBytes         uint64 = 2 * 1024 * 1024 * 1024
	MaximumRetrievalWorkingMemoryBytes         uint64 = 512 * 1024 * 1024
	MaximumRetrievalQueryLocalLexicalDocuments uint64 = 50_000
	MaximumRetrievalLexicalSourceBytes         uint64 = 256 * 1024 * 1024
	MaximumRetrievalLexicalFallbackDocuments   uint64 = 200_000
	MaximumRetrievalWait                              = 30 * time.Second
)

// CoverageBudgetOptions contains optional caller-lowered retrieval ceilings.
// Nil values are omitted and use daemon/policy defaults; explicit zero is
// rejected because zero never means unbounded.
type CoverageBudgetOptions struct {
	MaximumPendingRevisionSpan        *uint64
	MaximumPendingExactVectors        *uint64
	MaximumFullFallbackPopulation     *uint64
	MaximumAuthoritativeVectorBytes   *uint64
	MaximumWorkingMemoryBytes         *uint64
	MaximumQueryLocalLexicalDocuments *uint64
	MaximumLexicalSourceBytes         *uint64
	MaximumLexicalFallbackDocuments   *uint64
	MaximumWait                       *time.Duration
}

func (o CoverageBudgetOptions) Proto() (*commonv1.CoverageBudget, error) {
	for _, value := range []struct {
		name  string
		value *uint64
		max   uint64
	}{
		{"maximum pending revision span", o.MaximumPendingRevisionSpan, MaximumRetrievalPendingRevisionSpan},
		{"maximum pending exact vectors", o.MaximumPendingExactVectors, MaximumRetrievalPendingExactVectors},
		{"maximum full fallback population", o.MaximumFullFallbackPopulation, MaximumRetrievalFallbackPopulation},
		{"maximum authoritative vector bytes", o.MaximumAuthoritativeVectorBytes, MaximumRetrievalAuthoritativeBytes},
		{"maximum working memory bytes", o.MaximumWorkingMemoryBytes, MaximumRetrievalWorkingMemoryBytes},
		{"maximum query-local lexical documents", o.MaximumQueryLocalLexicalDocuments, MaximumRetrievalQueryLocalLexicalDocuments},
		{"maximum lexical source bytes", o.MaximumLexicalSourceBytes, MaximumRetrievalLexicalSourceBytes},
		{"maximum lexical fallback documents", o.MaximumLexicalFallbackDocuments, MaximumRetrievalLexicalFallbackDocuments},
	} {
		if value.value != nil && (*value.value == 0 || *value.value > value.max) {
			return nil, fmt.Errorf("retrieval %s must be between 1 and %d", value.name, value.max)
		}
	}
	if o.MaximumWait != nil && (*o.MaximumWait <= 0 || *o.MaximumWait > MaximumRetrievalWait) {
		return nil, fmt.Errorf("retrieval maximum wait must be between 1ns and %s", MaximumRetrievalWait)
	}
	out := &commonv1.CoverageBudget{
		MaximumPendingRevisionSpan:        cloneUint64(o.MaximumPendingRevisionSpan),
		MaximumPendingExactVectors:        cloneUint64(o.MaximumPendingExactVectors),
		MaximumFullFallbackPopulation:     cloneUint64(o.MaximumFullFallbackPopulation),
		MaximumAuthoritativeVectorBytes:   cloneUint64(o.MaximumAuthoritativeVectorBytes),
		MaximumWorkingMemoryBytes:         cloneUint64(o.MaximumWorkingMemoryBytes),
		MaximumQueryLocalLexicalDocuments: cloneUint64(o.MaximumQueryLocalLexicalDocuments),
		MaximumLexicalSourceBytes:         cloneUint64(o.MaximumLexicalSourceBytes),
		MaximumLexicalFallbackDocuments:   cloneUint64(o.MaximumLexicalFallbackDocuments),
	}
	if o.MaximumWait != nil {
		out.MaximumWait = durationpb.New(*o.MaximumWait)
		if err := out.MaximumWait.CheckValid(); err != nil {
			return nil, fmt.Errorf("retrieval maximum wait: %w", err)
		}
	}
	return out, nil
}

// RetrievalPolicyOptions keeps freshness, coverage, accuracy and partial-result
// decisions independent. Omitted accuracy is emitted as EXACT.
type RetrievalPolicyOptions struct {
	Freshness     commonv1.FreshnessPolicy
	Coverage      commonv1.IndexCoveragePolicy
	Accuracy      commonv1.AccuracyPolicy
	PartialResult commonv1.PartialResultPolicy
	Budget        *CoverageBudgetOptions
}

func (o RetrievalPolicyOptions) Proto() (*commonv1.RetrievalPolicy, error) {
	accuracy := o.Accuracy
	if accuracy == commonv1.AccuracyPolicy_ACCURACY_POLICY_UNSPECIFIED {
		accuracy = commonv1.AccuracyPolicy_ACCURACY_POLICY_EXACT
	}
	switch accuracy {
	case commonv1.AccuracyPolicy_ACCURACY_POLICY_EXACT,
		commonv1.AccuracyPolicy_ACCURACY_POLICY_APPROXIMATE,
		commonv1.AccuracyPolicy_ACCURACY_POLICY_AUTO:
	default:
		return nil, errors.New("retrieval accuracy must be EXACT, APPROXIMATE, or AUTO")
	}
	out := &commonv1.RetrievalPolicy{Freshness: o.Freshness, Coverage: o.Coverage, Accuracy: accuracy, PartialResults: o.PartialResult}
	if o.Budget != nil {
		budget, err := o.Budget.Proto()
		if err != nil {
			return nil, err
		}
		out.CoverageBudget = budget
	}
	return out, nil
}

// VectorPopulationOptions selects one logical population. Natural-language
// queries require exactly one embedding definition version.
type VectorPopulationOptions struct {
	IndexID                       string
	IndexVersionID                string
	EmbeddingDefinitionVersionIDs []string
	EligibleEntities              []*clientv1.RetrievalEntityRef
}

func (o VectorPopulationOptions) proto() (*clientv1.VectorPopulationSelector, error) {
	out := &clientv1.VectorPopulationSelector{IndexId: strings.TrimSpace(o.IndexID), IndexVersionId: strings.TrimSpace(o.IndexVersionID)}
	for _, id := range o.EmbeddingDefinitionVersionIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil, errors.New("embedding definition version ids must be non-empty")
		}
		out.EmbeddingDefinitionVersionIds = append(out.EmbeddingDefinitionVersionIds, id)
	}
	for index, entity := range o.EligibleEntities {
		if entity == nil || strings.TrimSpace(entity.GetEntityId()) == "" || entity.GetEntityKind() == commonv1.EntityKind_ENTITY_KIND_UNSPECIFIED {
			return nil, fmt.Errorf("eligible entity %d is invalid", index)
		}
		out.EligibleEntities = append(out.EligibleEntities, proto.Clone(entity).(*clientv1.RetrievalEntityRef))
	}
	if out.IndexId == "" && out.IndexVersionId == "" && len(out.EmbeddingDefinitionVersionIds) == 0 {
		return nil, errors.New("retrieval population requires an index or embedding definition version")
	}
	return out, nil
}

// VectorRetrievalOptions contains common vector execution options.
type VectorRetrievalOptions struct {
	Scope              *commonv1.ResourceScope
	ReadContext        *commonv1.ReadContext
	Population         VectorPopulationOptions
	Limit              uint32
	MinimumScore       *float64
	Policy             RetrievalPolicyOptions
	RetrievalRequestID string
	PageSize           uint32
}

// NewTypedVectorRetrievalRequest validates exact little-endian Float32 input
// and creates a vector-only request. No client fingerprint channel is exposed.
func NewTypedVectorRetrievalRequest(options VectorRetrievalOptions, embeddingTypeID string, vectorFloat32LE []byte) (*clientv1.ExecuteRetrievalRequest, error) {
	if strings.TrimSpace(embeddingTypeID) == "" {
		return nil, errors.New("embedding type id is required")
	}
	if _, err := DecodeEmbeddingFloat32LE(vectorFloat32LE); err != nil {
		return nil, fmt.Errorf("typed query vector: %w", err)
	}
	query := &clientv1.VectorQueryInput{QueryInput: &clientv1.VectorQueryInput_TypedVector{TypedVector: &clientv1.TypedQueryVector{EmbeddingTypeId: strings.TrimSpace(embeddingTypeID), VectorFloat32Le: append([]byte(nil), vectorFloat32LE...)}}}
	return buildVectorRetrievalRequest(options, query, false)
}

// NewNaturalLanguageRetrievalRequest creates a managed query-embedding request.
// The query text is sent only on the first RetrievalPager call.
func NewNaturalLanguageRetrievalRequest(options VectorRetrievalOptions, queryText, embeddingDefinitionVersionID, inferenceProfileVersionID string) (*clientv1.ExecuteRetrievalRequest, error) {
	embeddingDefinitionVersionID = strings.TrimSpace(embeddingDefinitionVersionID)
	inferenceProfileVersionID = strings.TrimSpace(inferenceProfileVersionID)
	if strings.TrimSpace(queryText) == "" || embeddingDefinitionVersionID == "" || inferenceProfileVersionID == "" {
		return nil, errors.New("query text, embedding definition version, and inference profile version are required")
	}
	if len(options.Population.EmbeddingDefinitionVersionIDs) != 1 || strings.TrimSpace(options.Population.EmbeddingDefinitionVersionIDs[0]) != embeddingDefinitionVersionID {
		return nil, errors.New("natural-language retrieval requires one matching population definition version")
	}
	query := &clientv1.VectorQueryInput{QueryInput: &clientv1.VectorQueryInput_Text{Text: &clientv1.NaturalLanguageVectorQuery{QueryText: queryText, EmbeddingDefinitionVersionId: embeddingDefinitionVersionID, InferenceProfileVersionId: inferenceProfileVersionID}}}
	return buildVectorRetrievalRequest(options, query, true)
}

func buildVectorRetrievalRequest(options VectorRetrievalOptions, query *clientv1.VectorQueryInput, natural bool) (*clientv1.ExecuteRetrievalRequest, error) {
	if options.Scope == nil || strings.TrimSpace(options.Scope.GetSpaceId()) == "" || strings.TrimSpace(options.Scope.GetDomainId()) == "" {
		return nil, errors.New("retrieval scope requires space and domain ids")
	}
	if options.Limit == 0 || options.Limit > 100_000 {
		return nil, errors.New("retrieval limit must be between 1 and 100000")
	}
	if strings.TrimSpace(options.RetrievalRequestID) == "" {
		return nil, errors.New("retrieval request id is required")
	}
	if options.MinimumScore != nil && (math.IsNaN(*options.MinimumScore) || math.IsInf(*options.MinimumScore, 0)) {
		return nil, errors.New("retrieval minimum score must be finite")
	}
	if options.PageSize > MaximumRetrievalPageSize {
		return nil, fmt.Errorf("retrieval page size cannot exceed %d", MaximumRetrievalPageSize)
	}
	population, err := options.Population.proto()
	if err != nil {
		return nil, err
	}
	if natural && len(population.GetEmbeddingDefinitionVersionIds()) != 1 {
		return nil, errors.New("natural-language retrieval requires exactly one embedding definition version")
	}
	policy, err := options.Policy.Proto()
	if err != nil {
		return nil, err
	}
	request := &clientv1.ExecuteRetrievalRequest{
		Scope: proto.Clone(options.Scope).(*commonv1.ResourceScope), RetrievalRequestId: strings.TrimSpace(options.RetrievalRequestID), PageSize: options.PageSize,
		Retrieval: &clientv1.RetrievalSpec{Retrieval: &clientv1.RetrievalSpec_Vector{Vector: &clientv1.VectorRetrievalSpec{Query: query, Population: population, Limit: options.Limit, MinimumScore: cloneFloat64(options.MinimumScore), Policy: policy}}},
	}
	if options.ReadContext != nil {
		request.ReadContext = proto.Clone(options.ReadContext).(*commonv1.ReadContext)
	}
	return request, nil
}

// RetrievalPager retains opaque continuation state and rejects repeated tokens.
// Continuation requests do not resend query text or typed vector bytes.
type RetrievalPager struct {
	client  clientv1.RetrievalServiceClient
	first   *clientv1.ExecuteRetrievalRequest
	next    []byte
	seen    map[string]struct{}
	started bool
	done    bool
}

func NewRetrievalPager(client clientv1.RetrievalServiceClient, request *clientv1.ExecuteRetrievalRequest) (*RetrievalPager, error) {
	if client == nil || request == nil || request.GetScope() == nil || request.GetRetrieval() == nil || len(request.GetPageToken()) != 0 {
		return nil, errors.New("retrieval pager requires a configured client and fresh retrieval request")
	}
	return &RetrievalPager{client: client, first: proto.Clone(request).(*clientv1.ExecuteRetrievalRequest), seen: map[string]struct{}{}}, nil
}

func (c *Client) NewRetrievalPager(request *clientv1.ExecuteRetrievalRequest) (*RetrievalPager, error) {
	if c == nil || c.Retrieval == nil {
		return nil, errors.New("retrieval client is not configured")
	}
	return NewRetrievalPager(c.Retrieval, request)
}

func (p *RetrievalPager) Next(ctx context.Context) (*clientv1.ExecuteRetrievalResponse, error) {
	if p == nil || p.client == nil {
		return nil, errors.New("retrieval pager is not configured")
	}
	if p.done {
		return nil, errors.New("retrieval pagination is complete")
	}
	firstCall := !p.started
	var request *clientv1.ExecuteRetrievalRequest
	if firstCall {
		request = proto.Clone(p.first).(*clientv1.ExecuteRetrievalRequest)
	} else {
		request = &clientv1.ExecuteRetrievalRequest{Scope: proto.Clone(p.first.GetScope()).(*commonv1.ResourceScope), PageSize: p.first.GetPageSize(), PageToken: append([]byte(nil), p.next...)}
		if p.first.GetReadContext() != nil {
			request.ReadContext = proto.Clone(p.first.GetReadContext()).(*commonv1.ReadContext)
		}
	}
	response, err := p.client.ExecuteRetrieval(ctx, request)
	if err != nil {
		return nil, err
	}
	if firstCall {
		p.started = true
	}
	p.first.Retrieval = nil
	p.first.RetrievalRequestId = ""
	if next := response.GetNextPage(); next != nil && len(next.GetToken()) != 0 {
		key := string(next.GetToken())
		if _, exists := p.seen[key]; exists {
			p.done = true
			return nil, errors.New("retrieval pagination returned a repeated page token")
		}
		p.seen[key] = struct{}{}
		p.next = append(p.next[:0], next.GetToken()...)
	} else {
		p.next = nil
		p.done = true
	}
	return response, nil
}

func (p *RetrievalPager) Done() bool { return p == nil || p.done }

func (c *Client) ExplainRetrieval(ctx context.Context, request *clientv1.ExplainRetrievalRequest) (*clientv1.ExplainRetrievalResponse, error) {
	if c == nil || c.Retrieval == nil {
		return nil, errors.New("retrieval client is not configured")
	}
	if request == nil {
		return nil, errors.New("explain retrieval request is required")
	}
	return c.Retrieval.ExplainRetrieval(ctx, proto.Clone(request).(*clientv1.ExplainRetrievalRequest))
}

func cloneUint64(value *uint64) *uint64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func cloneFloat64(value *float64) *float64 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}
