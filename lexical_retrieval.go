package mycel

import (
	"errors"
	"fmt"
	"math"
	"strings"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

const (
	LexicalReasonIndexCoverageUnavailable         = "INDEX_COVERAGE_UNAVAILABLE"
	LexicalReasonIndexNotReady                    = "INDEX_NOT_READY"
	LexicalReasonIndexVersionIncompatible         = "INDEX_VERSION_INCOMPATIBLE"
	LexicalReasonIndexWaitTimeout                 = "INDEX_WAIT_TIMEOUT"
	LexicalReasonSnapshotExpired                  = "SNAPSHOT_EXPIRED"
	LexicalReasonCursorExpired                    = "CURSOR_EXPIRED"
	LexicalReasonSecurityPopulationUnsupported    = "SECURITY_POPULATION_UNSUPPORTED"
	LexicalReasonAuthorizationChanged             = "AUTHORIZATION_CHANGED"
	LexicalReasonMissingDerivedData               = "MISSING_DERIVED_DATA"
	LexicalReasonPendingRevisionSpanLimitExceeded = "PENDING_REVISION_SPAN_LIMIT_EXCEEDED"
	LexicalReasonCoverageMemoryLimitExceeded      = "COVERAGE_MEMORY_LIMIT_EXCEEDED"
	LexicalReasonFallbackPopulationLimitExceeded  = "AUTHORIZED_FALLBACK_POPULATION_LIMIT_EXCEEDED"
	LexicalReasonCatchupDocumentLimitExceeded     = "LEXICAL_CATCHUP_DOCUMENT_LIMIT_EXCEEDED"
	LexicalReasonCatchupByteLimitExceeded         = "LEXICAL_CATCHUP_BYTE_LIMIT_EXCEEDED"
	LexicalReasonFallbackDocumentLimitExceeded    = "LEXICAL_FALLBACK_DOCUMENT_LIMIT_EXCEEDED"
	LexicalReasonQueryResourceLimitExceeded       = "QUERY_RESOURCE_LIMIT_EXCEEDED"
)

type LexicalPopulationOptions struct {
	IndexID          string
	IndexVersionID   string
	ProjectionIDs    []string
	EligibleEntities []*clientv1.RetrievalEntityRef
}

func (o LexicalPopulationOptions) proto() (*clientv1.LexicalPopulationSelector, error) {
	out := &clientv1.LexicalPopulationSelector{IndexId: strings.TrimSpace(o.IndexID), IndexVersionId: strings.TrimSpace(o.IndexVersionID)}
	if out.IndexId == "" && out.IndexVersionId == "" {
		return nil, errors.New("lexical retrieval population requires index id or index version id")
	}
	seen := make(map[string]struct{}, len(o.ProjectionIDs))
	for _, id := range o.ProjectionIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			return nil, errors.New("lexical projection ids must be non-empty")
		}
		if _, duplicate := seen[id]; duplicate {
			return nil, fmt.Errorf("duplicate lexical projection id %q", id)
		}
		seen[id] = struct{}{}
		out.ProjectionIds = append(out.ProjectionIds, id)
	}
	for index, entity := range o.EligibleEntities {
		if entity == nil || strings.TrimSpace(entity.GetEntityId()) == "" || entity.GetEntityKind() == commonv1.EntityKind_ENTITY_KIND_UNSPECIFIED {
			return nil, fmt.Errorf("eligible entity %d is invalid", index)
		}
		out.EligibleEntities = append(out.EligibleEntities, proto.Clone(entity).(*clientv1.RetrievalEntityRef))
	}
	return out, nil
}

type LexicalRetrievalOptions struct {
	Scope              *commonv1.ResourceScope
	ReadContext        *commonv1.ReadContext
	Population         LexicalPopulationOptions
	Expression         *commonv1.LexicalExpression
	Ranking            LexicalRankingOptions
	Limit              uint32
	MinimumScore       *float64
	Policy             RetrievalPolicyOptions
	RetrievalRequestID string
	PageSize           uint32
}

func NewLexicalRetrievalRequest(options LexicalRetrievalOptions) (*clientv1.ExecuteRetrievalRequest, error) {
	if options.Scope == nil || strings.TrimSpace(options.Scope.GetSpaceId()) == "" || strings.TrimSpace(options.Scope.GetDomainId()) == "" {
		return nil, errors.New("retrieval scope requires space and domain ids")
	}
	if err := ValidateLexicalExpression(options.Expression); err != nil {
		return nil, err
	}
	if options.Limit == 0 || options.Limit > 100_000 {
		return nil, errors.New("lexical retrieval limit must be between 1 and 100000")
	}
	if strings.TrimSpace(options.RetrievalRequestID) == "" {
		return nil, errors.New("retrieval request id is required")
	}
	if options.MinimumScore != nil && (math.IsNaN(*options.MinimumScore) || math.IsInf(*options.MinimumScore, 0)) {
		return nil, errors.New("lexical minimum score must be finite")
	}
	if options.PageSize > MaximumRetrievalPageSize {
		return nil, fmt.Errorf("retrieval page size cannot exceed %d", MaximumRetrievalPageSize)
	}
	population, err := options.Population.proto()
	if err != nil {
		return nil, err
	}
	ranking, err := options.Ranking.Proto()
	if err != nil {
		return nil, err
	}
	policy, err := options.Policy.Proto()
	if err != nil {
		return nil, err
	}
	if policy.GetAccuracy() == commonv1.AccuracyPolicy_ACCURACY_POLICY_APPROXIMATE {
		return nil, errors.New("lexical retrieval does not support approximate accuracy")
	}
	request := &clientv1.ExecuteRetrievalRequest{
		Scope: proto.Clone(options.Scope).(*commonv1.ResourceScope), RetrievalRequestId: strings.TrimSpace(options.RetrievalRequestID), PageSize: options.PageSize,
		Retrieval: &clientv1.RetrievalSpec{Retrieval: &clientv1.RetrievalSpec_Lexical{Lexical: &clientv1.LexicalRetrievalSpec{
			Expression: cloneLexicalExpression(options.Expression), Population: population, Ranking: ranking, Limit: options.Limit,
			MinimumScore: cloneFloat64(options.MinimumScore), Policy: policy,
		}}},
	}
	if options.ReadContext != nil {
		request.ReadContext = proto.Clone(options.ReadContext).(*commonv1.ReadContext)
	}
	return request, nil
}

func NewLexicalExplainRequest(options LexicalRetrievalOptions) (*clientv1.ExplainRetrievalRequest, error) {
	copy := options
	if strings.TrimSpace(copy.RetrievalRequestID) == "" {
		copy.RetrievalRequestID = "explain-validation-only"
	}
	request, err := NewLexicalRetrievalRequest(copy)
	if err != nil {
		return nil, err
	}
	return &clientv1.ExplainRetrievalRequest{Scope: request.Scope, ReadContext: request.ReadContext, Retrieval: request.Retrieval}, nil
}

func LexicalEvidence(result *clientv1.RetrievalResult) (*clientv1.LexicalRetrievalEvidence, bool) {
	if result == nil || result.GetLexicalEvidence() == nil {
		return nil, false
	}
	return proto.Clone(result.GetLexicalEvidence()).(*clientv1.LexicalRetrievalEvidence), true
}

func LexicalRetrievalReason(err error) (string, bool) {
	structured, ok := ParseStructuredError(err)
	if !ok {
		return "", false
	}
	switch structured.Reason {
	case LexicalReasonIndexCoverageUnavailable,
		LexicalReasonIndexNotReady,
		LexicalReasonIndexVersionIncompatible,
		LexicalReasonIndexWaitTimeout,
		LexicalReasonSnapshotExpired,
		LexicalReasonCursorExpired,
		LexicalReasonSecurityPopulationUnsupported,
		LexicalReasonAuthorizationChanged,
		LexicalReasonMissingDerivedData,
		LexicalReasonPendingRevisionSpanLimitExceeded,
		LexicalReasonCoverageMemoryLimitExceeded,
		LexicalReasonFallbackPopulationLimitExceeded,
		LexicalReasonCatchupDocumentLimitExceeded,
		LexicalReasonCatchupByteLimitExceeded,
		LexicalReasonFallbackDocumentLimitExceeded,
		LexicalReasonQueryResourceLimitExceeded:
		return structured.Reason, true
	default:
		return "", false
	}
}

func LexicalAccessPaths(response *clientv1.ExecuteRetrievalResponse) []*commonv1.RetrievalPathEvidence {
	if response == nil || response.GetReadEvidence() == nil {
		return nil
	}
	out := make([]*commonv1.RetrievalPathEvidence, 0)
	for _, path := range response.GetReadEvidence().GetAccessPaths() {
		if path.GetKind() == commonv1.RetrievalAccessPathKind_RETRIEVAL_ACCESS_PATH_KIND_LEXICAL {
			out = append(out, proto.Clone(path).(*commonv1.RetrievalPathEvidence))
		}
	}
	return out
}
