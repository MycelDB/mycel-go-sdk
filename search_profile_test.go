package mycel

import (
	"context"
	"math"
	"testing"
	"time"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
)

type searchProfilePagerFake struct {
	clientv1.RetrievalServiceClient
	requests  []*clientv1.ExecuteSearchProfileRequest
	responses []*clientv1.ExecuteSearchProfileResponse
}

func (f *searchProfilePagerFake) ExecuteSearchProfile(_ context.Context, request *clientv1.ExecuteSearchProfileRequest, _ ...grpc.CallOption) (*clientv1.ExecuteSearchProfileResponse, error) {
	f.requests = append(f.requests, request)
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response, nil
}

func TestSearchProfilePagerDoesNotResendRuntimeValues(t *testing.T) {
	limit := uint64(10)
	limits, err := (RetrievalExecutionLimitOptions{MaximumCandidatesExamined: &limit}).Proto()
	if err != nil {
		t.Fatal(err)
	}
	request, err := NewSearchProfileRequest(SearchProfileExecutionOptions{
		Scope: &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, SearchProfileID: "profile-1", SearchProfileVersionID: "version-1",
		Parameters: SearchProfileParameters{"query": SearchProfileTextParameter("private query")}, RetrievalRequestID: "request-1", PageSize: 5, ExecutionLimits: limits,
	})
	if err != nil {
		t.Fatal(err)
	}
	fake := &searchProfilePagerFake{responses: []*clientv1.ExecuteSearchProfileResponse{{NextPage: &clientv1.RetrievalCursorEvidence{Token: []byte("next")}}, {}}}
	pager, err := NewSearchProfilePager(fake, request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pager.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := pager.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(fake.requests) != 2 || fake.requests[0].GetParameters()["query"].GetScalarOrStructured().GetStringValue() != "private query" {
		t.Fatalf("first request=%+v", fake.requests)
	}
	continuation := fake.requests[1]
	if len(continuation.GetParameters()) != 0 || continuation.GetRetrievalRequestId() != "" || continuation.GetExecutionLimits() != nil || string(continuation.GetPageToken()) != "next" || continuation.GetSearchProfileId() != "profile-1" || continuation.GetSearchProfileVersionId() != "version-1" {
		t.Fatalf("continuation resent execution-only values: %+v", continuation)
	}
	if !pager.Done() {
		t.Fatal("pager did not finish")
	}
}

func TestSearchProfileGQLClauseUsesStructuralBindingsOnly(t *testing.T) {
	clause, err := SearchProfileGQLClause("n", "profile-1", "version-1", map[string]string{"query": "q", "top": "limit"}, "hit")
	if err != nil {
		t.Fatal(err)
	}
	want := "SEARCH n USING PROFILE 'profile-1' VERSION 'version-1' PARAMETERS {query: $q, top: $limit} AS hit"
	if clause != want {
		t.Fatalf("clause=%q want=%q", clause, want)
	}
	if _, err := SearchProfileGQLClause("n", "profile'bad", "", nil, "hit"); err == nil {
		t.Fatal("unsafe structural profile id was accepted")
	}
}

func TestSearchProfileRequestRejectsNilParameterValue(t *testing.T) {
	_, err := NewSearchProfileRequest(SearchProfileExecutionOptions{Scope: &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, SearchProfileID: "profile-1", Parameters: SearchProfileParameters{"query": nil}, RetrievalRequestID: "request-1"})
	if err == nil {
		t.Fatal("nil profile parameter was accepted")
	}
}

func TestRetrievalExecutionLimitsRejectZeroAndHardCeiling(t *testing.T) {
	zero := uint64(0)
	if _, err := (RetrievalExecutionLimitOptions{MaximumOutputRows: &zero}).Proto(); err == nil {
		t.Fatal("zero execution limit was accepted")
	}
	over := MaximumProfileEdgesLoaded + 1
	if _, err := (RetrievalExecutionLimitOptions{MaximumEdgesLoaded: &over}).Proto(); err == nil {
		t.Fatal("execution limit above hard ceiling was accepted")
	}
	tooLong := MaximumProfileExecutionTime + time.Nanosecond
	if _, err := (RetrievalExecutionLimitOptions{MaximumExecutionTime: &tooLong}).Proto(); err == nil {
		t.Fatal("execution time above hard ceiling was accepted")
	}
}

func TestComposedRequestNormalizesPolicyAndRRFConstant(t *testing.T) {
	path := &clientv1.ComposedRetrievalPath{PathId: "lexical", FailurePolicy: clientv1.ComposedRetrievalPathFailurePolicy_COMPOSED_RETRIEVAL_PATH_FAILURE_POLICY_REQUIRED, Retrieval: &clientv1.ComposedRetrievalPath_Lexical{Lexical: &clientv1.LexicalRetrievalSpec{Expression: &commonv1.LexicalExpression{Expression: &commonv1.LexicalExpression_Term{Term: &commonv1.LexicalTermExpression{Value: "raft"}}}, Population: &clientv1.LexicalPopulationSelector{IndexId: "index-1"}, Limit: 25}}}
	request, err := NewComposedRetrievalRequest(ComposedRetrievalOptions{Scope: &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, Paths: []*clientv1.ComposedRetrievalPath{path}, Projection: &clientv1.ComposedRetrievalProjection{Target: clientv1.ComposedRetrievalProjectionTarget_COMPOSED_RETRIEVAL_PROJECTION_TARGET_MATCHED_ENTITY, Deduplicate: true}, Fusion: &clientv1.ComposedRetrievalFusion{Algorithm: clientv1.ComposedRetrievalFusionAlgorithm_COMPOSED_RETRIEVAL_FUSION_ALGORITHM_WEIGHTED_RECIPROCAL_RANK, Inputs: []*clientv1.ComposedRetrievalFusionInput{{PathId: "lexical", Weight: 1}}}, Limit: 10, RetrievalRequestID: "request-1"})
	if err != nil {
		t.Fatal(err)
	}
	composed := request.GetRetrieval().GetComposed()
	if composed.GetFusion().GetReciprocalRankConstant() != 60 || composed.GetPolicy().GetAccuracy() != commonv1.AccuracyPolicy_ACCURACY_POLICY_EXACT || composed.GetPaths()[0].GetLexical().GetPolicy().GetAccuracy() != commonv1.AccuracyPolicy_ACCURACY_POLICY_EXACT {
		t.Fatalf("composed=%+v", composed)
	}
	_, err = NewComposedRetrievalRequest(ComposedRetrievalOptions{Scope: &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, Paths: []*clientv1.ComposedRetrievalPath{path}, Projection: composed.GetProjection(), Fusion: composed.GetFusion(), Limit: 10, RetrievalRequestID: "request-2", Policy: RetrievalPolicyOptions{Accuracy: commonv1.AccuracyPolicy_ACCURACY_POLICY_APPROXIMATE}})
	if err == nil {
		t.Fatal("approximate composed retrieval was accepted")
	}
}

func TestSearchProfileVectorParameterRejectsNonFiniteValues(t *testing.T) {
	if _, err := SearchProfileVectorParameter("type-1", []float32{1, float32(math.NaN())}); err == nil {
		t.Fatal("non-finite profile vector was accepted")
	}
	value, err := SearchProfileParameter(map[string]any{"filter": true})
	if err != nil || value.GetScalarOrStructured().GetStructValue().GetFields()["filter"].GetBoolValue() != true {
		t.Fatalf("value=%+v err=%v", value, err)
	}
}

type searchProfileAdminFake struct {
	adminv1.AdminSearchProfileServiceClient
	validateRequest *adminv1.ValidateSearchProfileVersionRequest
	activateRequest *adminv1.ActivateSearchProfileVersionRequest
}

func (f *searchProfileAdminFake) GetSearchProfileVersion(context.Context, *adminv1.GetSearchProfileVersionRequest, ...grpc.CallOption) (*adminv1.GetSearchProfileVersionResponse, error) {
	return &adminv1.GetSearchProfileVersionResponse{SearchProfileVersion: &adminv1.SearchProfileVersion{SearchProfileVersionId: "version-1", Etag: []byte("etag")}}, nil
}

func (f *searchProfileAdminFake) ValidateSearchProfileVersion(_ context.Context, request *adminv1.ValidateSearchProfileVersionRequest, _ ...grpc.CallOption) (*adminv1.ValidateSearchProfileVersionResponse, error) {
	f.validateRequest = request
	return &adminv1.ValidateSearchProfileVersionResponse{ValidationPlan: &adminv1.SearchProfileValidationPlan{ValidationPlanId: "plan-1", ValidationDigest: []byte("digest"), Valid: true}}, nil
}

func (f *searchProfileAdminFake) ActivateSearchProfileVersion(_ context.Context, request *adminv1.ActivateSearchProfileVersionRequest, _ ...grpc.CallOption) (*adminv1.ActivateSearchProfileVersionResponse, error) {
	f.activateRequest = request
	return &adminv1.ActivateSearchProfileVersionResponse{}, nil
}

func TestValidateAndActivateSearchProfilePinsValidationEvidence(t *testing.T) {
	fake := &searchProfileAdminFake{}
	client := &AdminClient{SearchProfiles: fake}
	_, err := client.ValidateAndActivateSearchProfileVersion(context.Background(), &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, "version-1", "idem-1")
	if err != nil {
		t.Fatal(err)
	}
	if string(fake.validateRequest.GetPrecondition().GetEtag()) != "etag" || string(fake.activateRequest.GetPrecondition().GetEtag()) != "etag" || fake.activateRequest.GetValidationPlanId() != "plan-1" || string(fake.activateRequest.GetValidationDigest()) != "digest" || fake.activateRequest.GetIdempotencyKey() != "idem-1" {
		t.Fatalf("validate=%+v activate=%+v", fake.validateRequest, fake.activateRequest)
	}
}
