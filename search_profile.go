package mycel

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

const (
	MaximumProfileRetrievalPaths         uint64 = 32
	MaximumProfileTermExpansions         uint64 = 100_000
	MaximumProfilePostingsOrIndexEntries uint64 = 10_000_000
	MaximumProfileCandidatesExamined     uint64 = 1_000_000
	MaximumProfileVectorsScored          uint64 = 1_000_000
	MaximumProfileGraphStartNodes        uint64 = 100_000
	MaximumProfileNodesLoaded            uint64 = 1_000_000
	MaximumProfileEdgesLoaded            uint64 = 2_000_000
	MaximumProfileAdjacencyCalls         uint64 = 100_000
	MaximumProfileIntermediateRows       uint64 = 1_000_000
	MaximumProfileOutputRows             uint64 = 100_000
	MaximumProfileRetainedMemoryBytes    uint64 = 64 << 20
	MaximumProfileParallelWorkers        uint32 = 16
	MaximumProfileTraversalDepth         uint32 = 32
	MaximumProfileExecutionTime                 = 30 * time.Second
)

// RetrievalExecutionLimitOptions contains optional caller-lowered profile or
// composed-retrieval ceilings. Nil fields are omitted. Explicit zero is
// rejected because zero never means unbounded.
type RetrievalExecutionLimitOptions struct {
	MaximumRetrievalPaths         *uint64
	MaximumTermExpansions         *uint64
	MaximumPostingsOrIndexEntries *uint64
	MaximumCandidatesExamined     *uint64
	MaximumVectorsScored          *uint64
	MaximumGraphStartNodes        *uint64
	MaximumNodesLoaded            *uint64
	MaximumEdgesLoaded            *uint64
	MaximumAdjacencyCalls         *uint64
	MaximumIntermediateRows       *uint64
	MaximumOutputRows             *uint64
	MaximumRetainedMemoryBytes    *uint64
	MaximumParallelWorkers        *uint32
	MaximumTraversalDepth         *uint32
	MaximumExecutionTime          *time.Duration
}

func (o RetrievalExecutionLimitOptions) Proto() (*commonv1.RetrievalExecutionLimits, error) {
	for _, item := range []struct {
		name  string
		value *uint64
		max   uint64
	}{
		{"maximum retrieval paths", o.MaximumRetrievalPaths, MaximumProfileRetrievalPaths},
		{"maximum term expansions", o.MaximumTermExpansions, MaximumProfileTermExpansions},
		{"maximum postings or index entries", o.MaximumPostingsOrIndexEntries, MaximumProfilePostingsOrIndexEntries},
		{"maximum candidates examined", o.MaximumCandidatesExamined, MaximumProfileCandidatesExamined},
		{"maximum vectors scored", o.MaximumVectorsScored, MaximumProfileVectorsScored},
		{"maximum graph start nodes", o.MaximumGraphStartNodes, MaximumProfileGraphStartNodes},
		{"maximum nodes loaded", o.MaximumNodesLoaded, MaximumProfileNodesLoaded},
		{"maximum edges loaded", o.MaximumEdgesLoaded, MaximumProfileEdgesLoaded},
		{"maximum adjacency calls", o.MaximumAdjacencyCalls, MaximumProfileAdjacencyCalls},
		{"maximum intermediate rows", o.MaximumIntermediateRows, MaximumProfileIntermediateRows},
		{"maximum output rows", o.MaximumOutputRows, MaximumProfileOutputRows},
		{"maximum retained memory bytes", o.MaximumRetainedMemoryBytes, MaximumProfileRetainedMemoryBytes},
	} {
		if item.value != nil && (*item.value == 0 || *item.value > item.max) {
			return nil, fmt.Errorf("retrieval %s must be between 1 and %d", item.name, item.max)
		}
	}
	for _, item := range []struct {
		name  string
		value *uint32
		max   uint32
	}{{"maximum parallel workers", o.MaximumParallelWorkers, MaximumProfileParallelWorkers}, {"maximum traversal depth", o.MaximumTraversalDepth, MaximumProfileTraversalDepth}} {
		if item.value != nil && (*item.value == 0 || *item.value > item.max) {
			return nil, fmt.Errorf("retrieval %s must be between 1 and %d", item.name, item.max)
		}
	}
	out := &commonv1.RetrievalExecutionLimits{
		MaximumRetrievalPaths: cloneUint64(o.MaximumRetrievalPaths), MaximumTermExpansions: cloneUint64(o.MaximumTermExpansions),
		MaximumPostingsOrIndexEntries: cloneUint64(o.MaximumPostingsOrIndexEntries), MaximumCandidatesExamined: cloneUint64(o.MaximumCandidatesExamined),
		MaximumVectorsScored: cloneUint64(o.MaximumVectorsScored), MaximumGraphStartNodes: cloneUint64(o.MaximumGraphStartNodes),
		MaximumNodesLoaded: cloneUint64(o.MaximumNodesLoaded), MaximumEdgesLoaded: cloneUint64(o.MaximumEdgesLoaded),
		MaximumAdjacencyCalls: cloneUint64(o.MaximumAdjacencyCalls), MaximumIntermediateRows: cloneUint64(o.MaximumIntermediateRows),
		MaximumOutputRows: cloneUint64(o.MaximumOutputRows), MaximumRetainedMemoryBytes: cloneUint64(o.MaximumRetainedMemoryBytes),
		MaximumParallelWorkers: cloneUint32(o.MaximumParallelWorkers), MaximumTraversalDepth: cloneUint32(o.MaximumTraversalDepth),
	}
	if o.MaximumExecutionTime != nil {
		if *o.MaximumExecutionTime <= 0 || *o.MaximumExecutionTime > MaximumProfileExecutionTime {
			return nil, fmt.Errorf("retrieval maximum execution time must be between 1ns and %s", MaximumProfileExecutionTime)
		}
		out.MaximumExecutionTime = durationpb.New(*o.MaximumExecutionTime)
		if err := out.MaximumExecutionTime.CheckValid(); err != nil {
			return nil, fmt.Errorf("retrieval maximum execution time: %w", err)
		}
	}
	return out, nil
}

// SearchProfileParameters are strict execution-only values. They should not be
// included in logs, cache identities, cursor metadata, or diagnostics.
type SearchProfileParameters map[string]*clientv1.SearchProfileParameterValue

func SearchProfileParameter(value any) (*clientv1.SearchProfileParameterValue, error) {
	scalar, err := structpb.NewValue(value)
	if err != nil {
		return nil, err
	}
	return &clientv1.SearchProfileParameterValue{Value: &clientv1.SearchProfileParameterValue_ScalarOrStructured{ScalarOrStructured: scalar}}, nil
}

func SearchProfileTextParameter(value string) *clientv1.SearchProfileParameterValue {
	parameter, _ := SearchProfileParameter(value)
	return parameter
}

func SearchProfileVectorParameter(embeddingTypeID string, vector []float32) (*clientv1.SearchProfileParameterValue, error) {
	encoded, err := EncodeEmbeddingFloat32LE(vector)
	if err != nil {
		return nil, err
	}
	return SearchProfileVectorBytesParameter(embeddingTypeID, encoded)
}

func SearchProfileVectorBytesParameter(embeddingTypeID string, vectorFloat32LE []byte) (*clientv1.SearchProfileParameterValue, error) {
	embeddingTypeID = strings.TrimSpace(embeddingTypeID)
	if embeddingTypeID == "" {
		return nil, errors.New("search profile vector embedding type id is required")
	}
	if _, err := DecodeEmbeddingFloat32LE(vectorFloat32LE); err != nil {
		return nil, fmt.Errorf("search profile vector: %w", err)
	}
	return &clientv1.SearchProfileParameterValue{Value: &clientv1.SearchProfileParameterValue_TypedVector{TypedVector: &clientv1.TypedQueryVector{EmbeddingTypeId: embeddingTypeID, VectorFloat32Le: append([]byte(nil), vectorFloat32LE...)}}}, nil
}

type SearchProfileExecutionOptions struct {
	Scope                  *commonv1.ResourceScope
	ReadContext            *commonv1.ReadContext
	SearchProfileID        string
	SearchProfileVersionID string
	Parameters             SearchProfileParameters
	RetrievalRequestID     string
	PageSize               uint32
	ExecutionLimits        *commonv1.RetrievalExecutionLimits
}

func NewSearchProfileRequest(options SearchProfileExecutionOptions) (*clientv1.ExecuteSearchProfileRequest, error) {
	if err := validateProfileScopeAndID(options.Scope, options.SearchProfileID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(options.RetrievalRequestID) == "" {
		return nil, errors.New("search profile retrieval request id is required")
	}
	if options.PageSize > MaximumRetrievalPageSize {
		return nil, fmt.Errorf("search profile page size cannot exceed %d", MaximumRetrievalPageSize)
	}
	if err := validateSearchProfileParameters(options.Parameters); err != nil {
		return nil, err
	}
	request := &clientv1.ExecuteSearchProfileRequest{Scope: proto.Clone(options.Scope).(*commonv1.ResourceScope), SearchProfileId: strings.TrimSpace(options.SearchProfileID), SearchProfileVersionId: strings.TrimSpace(options.SearchProfileVersionID), RetrievalRequestId: strings.TrimSpace(options.RetrievalRequestID), PageSize: options.PageSize}
	if options.ReadContext != nil {
		request.ReadContext = proto.Clone(options.ReadContext).(*commonv1.ReadContext)
	}
	if options.ExecutionLimits != nil {
		request.ExecutionLimits = proto.Clone(options.ExecutionLimits).(*commonv1.RetrievalExecutionLimits)
	}
	request.Parameters = cloneSearchProfileParameters(options.Parameters)
	return request, nil
}

func NewExplainSearchProfileRequest(options SearchProfileExecutionOptions) (*clientv1.ExplainSearchProfileRequest, error) {
	if err := validateProfileScopeAndID(options.Scope, options.SearchProfileID); err != nil {
		return nil, err
	}
	if err := validateSearchProfileParameters(options.Parameters); err != nil {
		return nil, err
	}
	request := &clientv1.ExplainSearchProfileRequest{Scope: proto.Clone(options.Scope).(*commonv1.ResourceScope), SearchProfileId: strings.TrimSpace(options.SearchProfileID), SearchProfileVersionId: strings.TrimSpace(options.SearchProfileVersionID), Parameters: cloneSearchProfileParameters(options.Parameters)}
	if options.ReadContext != nil {
		request.ReadContext = proto.Clone(options.ReadContext).(*commonv1.ReadContext)
	}
	if options.ExecutionLimits != nil {
		request.ExecutionLimits = proto.Clone(options.ExecutionLimits).(*commonv1.RetrievalExecutionLimits)
	}
	return request, nil
}

func validateProfileScopeAndID(scope *commonv1.ResourceScope, profileID string) error {
	if scope == nil || strings.TrimSpace(scope.GetSpaceId()) == "" || strings.TrimSpace(scope.GetDomainId()) == "" {
		return errors.New("search profile scope requires space and domain ids")
	}
	if strings.TrimSpace(profileID) == "" {
		return errors.New("search profile id is required")
	}
	return nil
}

func validateSearchProfileParameters(values SearchProfileParameters) error {
	for name, value := range values {
		if strings.TrimSpace(name) == "" || value == nil || value.GetValue() == nil {
			return errors.New("search profile parameter names and values are required")
		}
	}
	return nil
}

func cloneSearchProfileParameters(values SearchProfileParameters) map[string]*clientv1.SearchProfileParameterValue {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]*clientv1.SearchProfileParameterValue, len(values))
	for name, value := range values {
		out[name] = proto.Clone(value).(*clientv1.SearchProfileParameterValue)
	}
	return out
}

type SearchProfilePager struct {
	client  clientv1.RetrievalServiceClient
	first   *clientv1.ExecuteSearchProfileRequest
	next    []byte
	seen    map[string]struct{}
	started bool
	done    bool
}

func NewSearchProfilePager(client clientv1.RetrievalServiceClient, request *clientv1.ExecuteSearchProfileRequest) (*SearchProfilePager, error) {
	if client == nil || request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetSearchProfileId()) == "" || len(request.GetPageToken()) != 0 {
		return nil, errors.New("search profile pager requires a configured client and fresh request")
	}
	return &SearchProfilePager{client: client, first: proto.Clone(request).(*clientv1.ExecuteSearchProfileRequest), seen: map[string]struct{}{}}, nil
}

func (c *Client) NewSearchProfilePager(request *clientv1.ExecuteSearchProfileRequest) (*SearchProfilePager, error) {
	if c == nil || c.Retrieval == nil {
		return nil, errors.New("retrieval client is not configured")
	}
	return NewSearchProfilePager(c.Retrieval, request)
}

func (p *SearchProfilePager) Next(ctx context.Context) (*clientv1.ExecuteSearchProfileResponse, error) {
	if p == nil || p.client == nil {
		return nil, errors.New("search profile pager is not configured")
	}
	if p.done {
		return nil, errors.New("search profile pagination is complete")
	}
	firstCall := !p.started
	var request *clientv1.ExecuteSearchProfileRequest
	if firstCall {
		request = proto.Clone(p.first).(*clientv1.ExecuteSearchProfileRequest)
	} else {
		request = &clientv1.ExecuteSearchProfileRequest{Scope: proto.Clone(p.first.GetScope()).(*commonv1.ResourceScope), SearchProfileId: p.first.GetSearchProfileId(), SearchProfileVersionId: p.first.GetSearchProfileVersionId(), PageSize: p.first.GetPageSize(), PageToken: append([]byte(nil), p.next...)}
		if p.first.GetReadContext() != nil {
			request.ReadContext = proto.Clone(p.first.GetReadContext()).(*commonv1.ReadContext)
		}
	}
	response, err := p.client.ExecuteSearchProfile(ctx, request)
	if err != nil {
		return nil, err
	}
	p.started = true
	p.first.Parameters = nil
	p.first.RetrievalRequestId = ""
	p.first.ExecutionLimits = nil
	if next := response.GetNextPage(); next != nil && len(next.GetToken()) != 0 {
		key := string(next.GetToken())
		if _, exists := p.seen[key]; exists {
			p.done = true
			return nil, errors.New("search profile pagination returned a repeated page token")
		}
		p.seen[key] = struct{}{}
		p.next = append(p.next[:0], next.GetToken()...)
	} else {
		p.next = nil
		p.done = true
	}
	return response, nil
}

func (p *SearchProfilePager) Done() bool { return p == nil || p.done }

func (c *Client) ExplainSearchProfile(ctx context.Context, request *clientv1.ExplainSearchProfileRequest) (*clientv1.ExplainSearchProfileResponse, error) {
	if c == nil || c.Retrieval == nil {
		return nil, errors.New("retrieval client is not configured")
	}
	if request == nil {
		return nil, errors.New("explain search profile request is required")
	}
	return c.Retrieval.ExplainSearchProfile(ctx, proto.Clone(request).(*clientv1.ExplainSearchProfileRequest))
}

type ComposedRetrievalOptions struct {
	Scope              *commonv1.ResourceScope
	ReadContext        *commonv1.ReadContext
	Paths              []*clientv1.ComposedRetrievalPath
	GraphTraversals    []*clientv1.ComposedRetrievalGraphTraversal
	Projection         *clientv1.ComposedRetrievalProjection
	Fusion             *clientv1.ComposedRetrievalFusion
	Limit              uint32
	Policy             RetrievalPolicyOptions
	ExecutionLimits    *commonv1.RetrievalExecutionLimits
	RetrievalRequestID string
	PageSize           uint32
}

func NewComposedRetrievalRequest(options ComposedRetrievalOptions) (*clientv1.ExecuteRetrievalRequest, error) {
	if options.Scope == nil || strings.TrimSpace(options.Scope.GetSpaceId()) == "" || strings.TrimSpace(options.Scope.GetDomainId()) == "" {
		return nil, errors.New("composed retrieval scope requires space and domain ids")
	}
	if len(options.Paths) == 0 || uint64(len(options.Paths)) > MaximumProfileRetrievalPaths || options.Limit == 0 || options.Limit > uint32(MaximumProfileOutputRows) {
		return nil, errors.New("composed retrieval requires bounded paths and result limit")
	}
	if strings.TrimSpace(options.RetrievalRequestID) == "" {
		return nil, errors.New("composed retrieval request id is required")
	}
	if options.PageSize > MaximumRetrievalPageSize || options.Projection == nil || options.Fusion == nil {
		return nil, errors.New("composed retrieval requires a bounded page size, projection, and fusion")
	}
	policy, err := options.Policy.Proto()
	if err != nil {
		return nil, err
	}
	if policy.GetAccuracy() == commonv1.AccuracyPolicy_ACCURACY_POLICY_APPROXIMATE {
		return nil, errors.New("composed retrieval production accuracy must be EXACT or AUTO")
	}
	seen := map[string]struct{}{}
	paths := make([]*clientv1.ComposedRetrievalPath, 0, len(options.Paths))
	for index, raw := range options.Paths {
		if raw == nil || strings.TrimSpace(raw.GetPathId()) == "" || raw.GetFailurePolicy() == clientv1.ComposedRetrievalPathFailurePolicy_COMPOSED_RETRIEVAL_PATH_FAILURE_POLICY_UNSPECIFIED || raw.GetRetrieval() == nil {
			return nil, fmt.Errorf("composed retrieval path %d is invalid", index)
		}
		pathID := strings.TrimSpace(raw.GetPathId())
		if _, exists := seen[pathID]; exists {
			return nil, fmt.Errorf("composed retrieval path id %q is duplicated", pathID)
		}
		seen[pathID] = struct{}{}
		path := proto.Clone(raw).(*clientv1.ComposedRetrievalPath)
		path.PathId = pathID
		if vector := path.GetVector(); vector != nil {
			vector.Policy = proto.Clone(policy).(*commonv1.RetrievalPolicy)
		}
		if lexical := path.GetLexical(); lexical != nil {
			lexical.Policy = proto.Clone(policy).(*commonv1.RetrievalPolicy)
		}
		paths = append(paths, path)
	}
	fusion := proto.Clone(options.Fusion).(*clientv1.ComposedRetrievalFusion)
	if fusion.GetAlgorithm() != clientv1.ComposedRetrievalFusionAlgorithm_COMPOSED_RETRIEVAL_FUSION_ALGORITHM_WEIGHTED_RECIPROCAL_RANK || len(fusion.GetInputs()) == 0 {
		return nil, errors.New("composed retrieval requires weighted reciprocal-rank fusion inputs")
	}
	if fusion.ReciprocalRankConstant == 0 {
		fusion.ReciprocalRankConstant = 60
	}
	fusionPaths := map[string]struct{}{}
	for _, input := range fusion.GetInputs() {
		if _, ok := seen[input.GetPathId()]; !ok || input.GetWeight() <= 0 || math.IsNaN(input.GetWeight()) || math.IsInf(input.GetWeight(), 0) {
			return nil, errors.New("composed retrieval fusion input is invalid")
		}
		if _, duplicate := fusionPaths[input.GetPathId()]; duplicate {
			return nil, errors.New("composed retrieval fusion paths must be unique")
		}
		fusionPaths[input.GetPathId()] = struct{}{}
	}
	spec := &clientv1.ComposedRetrievalSpec{Paths: paths, Projection: proto.Clone(options.Projection).(*clientv1.ComposedRetrievalProjection), Fusion: fusion, Limit: options.Limit, Policy: policy}
	for index, traversal := range options.GraphTraversals {
		if traversal == nil || strings.TrimSpace(traversal.GetTraversalId()) == "" {
			return nil, fmt.Errorf("composed graph traversal %d is invalid", index)
		}
		spec.GraphTraversals = append(spec.GraphTraversals, proto.Clone(traversal).(*clientv1.ComposedRetrievalGraphTraversal))
	}
	if options.ExecutionLimits != nil {
		spec.ExecutionLimits = proto.Clone(options.ExecutionLimits).(*commonv1.RetrievalExecutionLimits)
	}
	request := &clientv1.ExecuteRetrievalRequest{Scope: proto.Clone(options.Scope).(*commonv1.ResourceScope), Retrieval: &clientv1.RetrievalSpec{Retrieval: &clientv1.RetrievalSpec_Composed{Composed: spec}}, RetrievalRequestId: strings.TrimSpace(options.RetrievalRequestID), PageSize: options.PageSize}
	if options.ReadContext != nil {
		request.ReadContext = proto.Clone(options.ReadContext).(*commonv1.ReadContext)
	}
	if options.ExecutionLimits != nil {
		request.ExecutionLimits = proto.Clone(options.ExecutionLimits).(*commonv1.RetrievalExecutionLimits)
	}
	return request, nil
}

func (c *AdminClient) ListAllSearchProfiles(ctx context.Context, request *adminv1.ListSearchProfilesRequest) ([]*adminv1.SearchProfile, error) {
	if c == nil || c.SearchProfiles == nil {
		return nil, errors.New("search profile admin client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListSearchProfilesRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.SearchProfile, string, error) {
		req := proto.Clone(base).(*adminv1.ListSearchProfilesRequest)
		req.PageToken = token
		response, err := c.SearchProfiles.ListSearchProfiles(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetSearchProfiles(), response.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllSearchProfileVersions(ctx context.Context, request *adminv1.ListSearchProfileVersionsRequest) ([]*adminv1.SearchProfileVersion, error) {
	if c == nil || c.SearchProfiles == nil {
		return nil, errors.New("search profile admin client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListSearchProfileVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.SearchProfileVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListSearchProfileVersionsRequest)
		req.PageToken = token
		response, err := c.SearchProfiles.ListSearchProfileVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetSearchProfileVersions(), response.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllSearchProfileUsage(ctx context.Context, request *adminv1.ListSearchProfileUsageRequest) ([]*commonv1.UsageReference, error) {
	if c == nil || c.SearchProfiles == nil {
		return nil, errors.New("search profile admin client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListSearchProfileUsageRequest{})
	return collectPhase3Pages(func(token string) ([]*commonv1.UsageReference, string, error) {
		req := proto.Clone(base).(*adminv1.ListSearchProfileUsageRequest)
		req.PageToken = token
		response, err := c.SearchProfiles.ListSearchProfileUsage(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetUsage(), response.GetNextPageToken(), nil
	})
}

// CreateSearchProfileVersionWithCurrentPrecondition fetches the parent profile
// and derives its opaque etag precondition without exposing etag construction.
func (c *AdminClient) CreateSearchProfileVersionWithCurrentPrecondition(ctx context.Context, request *adminv1.CreateSearchProfileVersionRequest) (*adminv1.CreateSearchProfileVersionResponse, error) {
	if c == nil || c.SearchProfiles == nil || request == nil {
		return nil, errors.New("search profile admin client and request are required")
	}
	req := proto.Clone(request).(*adminv1.CreateSearchProfileVersionRequest)
	if req.GetScope() == nil || strings.TrimSpace(req.GetSearchProfileId()) == "" {
		return nil, errors.New("search profile scope and id are required")
	}
	profile, err := c.SearchProfiles.GetSearchProfile(ctx, &adminv1.GetSearchProfileRequest{Scope: proto.Clone(req.GetScope()).(*commonv1.ResourceScope), SearchProfileId: req.GetSearchProfileId()})
	if err != nil {
		return nil, err
	}
	req.ProfilePrecondition = &commonv1.EtagPrecondition{Etag: append([]byte(nil), profile.GetSearchProfile().GetEtag()...)}
	return c.SearchProfiles.CreateSearchProfileVersion(ctx, req)
}

// ValidateAndActivateSearchProfileVersion performs side-effect-free validation,
// then activates using exactly the returned plan identity and digest.
// SearchProfileGQLClause builds the typed profile-search clause. Structural
// identifiers are validated separately from runtime parameter values.
func SearchProfileGQLClause(alias, profileID, versionID string, bindings map[string]string, hit string) (string, error) {
	if !gqlProfileIdentifier(alias) || !gqlProfileIdentifier(hit) || len(bindings) == 0 || strings.TrimSpace(profileID) == "" || strings.ContainsAny(profileID, "'\\\n\r") || strings.ContainsAny(versionID, "'\\\n\r") {
		return "", errors.New("search profile GQL structural identity is invalid")
	}
	names := make([]string, 0, len(bindings))
	for name, parameter := range bindings {
		if !gqlProfileIdentifier(name) || !gqlProfileIdentifier(parameter) {
			return "", errors.New("search profile GQL parameter binding is invalid")
		}
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, name+": $"+bindings[name])
	}
	clause := "SEARCH " + alias + " USING PROFILE '" + strings.TrimSpace(profileID) + "'"
	if strings.TrimSpace(versionID) != "" {
		clause += " VERSION '" + strings.TrimSpace(versionID) + "'"
	}
	clause += " PARAMETERS {" + strings.Join(parts, ", ") + "} AS " + hit
	return clause, nil
}

func gqlProfileIdentifier(value string) bool {
	if value != strings.TrimSpace(value) || value == "" {
		return false
	}
	for index, r := range value {
		if !(r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || index > 0 && r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

func (c *AdminClient) ValidateAndActivateSearchProfileVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID, idempotencyKey string) (*adminv1.ActivateSearchProfileVersionResponse, error) {
	if c == nil || c.SearchProfiles == nil || scope == nil || strings.TrimSpace(versionID) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("search profile admin client, scope, version id, and idempotency key are required")
	}
	get, err := c.SearchProfiles.GetSearchProfileVersion(ctx, &adminv1.GetSearchProfileVersionRequest{Scope: proto.Clone(scope).(*commonv1.ResourceScope), SearchProfileVersionId: strings.TrimSpace(versionID)})
	if err != nil {
		return nil, err
	}
	etag := append([]byte(nil), get.GetSearchProfileVersion().GetEtag()...)
	validation, err := c.SearchProfiles.ValidateSearchProfileVersion(ctx, &adminv1.ValidateSearchProfileVersionRequest{Scope: proto.Clone(scope).(*commonv1.ResourceScope), SearchProfileVersionId: strings.TrimSpace(versionID), Precondition: &commonv1.EtagPrecondition{Etag: etag}})
	if err != nil {
		return nil, err
	}
	plan := validation.GetValidationPlan()
	if plan == nil || !plan.GetValid() {
		return nil, errors.New("search profile validation plan is not valid")
	}
	return c.SearchProfiles.ActivateSearchProfileVersion(ctx, &adminv1.ActivateSearchProfileVersionRequest{Scope: proto.Clone(scope).(*commonv1.ResourceScope), SearchProfileVersionId: strings.TrimSpace(versionID), Precondition: &commonv1.EtagPrecondition{Etag: etag}, ValidationPlanId: plan.GetValidationPlanId(), ValidationDigest: append([]byte(nil), plan.GetValidationDigest()...), IdempotencyKey: strings.TrimSpace(idempotencyKey)})
}
