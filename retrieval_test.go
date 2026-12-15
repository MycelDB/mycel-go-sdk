package mycel

import (
	"context"
	"math"
	"testing"
	"time"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
)

type retrievalPagerFake struct {
	clientv1.RetrievalServiceClient
	requests  []*clientv1.ExecuteRetrievalRequest
	responses []*clientv1.ExecuteRetrievalResponse
}

func (f *retrievalPagerFake) ExecuteRetrieval(_ context.Context, request *clientv1.ExecuteRetrievalRequest, _ ...grpc.CallOption) (*clientv1.ExecuteRetrievalResponse, error) {
	f.requests = append(f.requests, request)
	response := f.responses[0]
	f.responses = f.responses[1:]
	return response, nil
}

func TestRetrievalPolicyAndCoverageBudgetRemainIndependent(t *testing.T) {
	pending := uint64(12)
	lexicalDocuments := uint64(500)
	lexicalBytes := uint64(1 << 20)
	lexicalFallback := uint64(1_000)
	wait := 250 * time.Millisecond
	policy, err := (RetrievalPolicyOptions{
		Freshness:     commonv1.FreshnessPolicy_FRESHNESS_POLICY_ALLOW_STALE,
		Coverage:      commonv1.IndexCoveragePolicy_INDEX_COVERAGE_POLICY_WAIT_FOR_INDEX,
		PartialResult: commonv1.PartialResultPolicy_PARTIAL_RESULT_POLICY_DISALLOW,
		Budget:        &CoverageBudgetOptions{MaximumPendingRevisionSpan: &pending, MaximumQueryLocalLexicalDocuments: &lexicalDocuments, MaximumLexicalSourceBytes: &lexicalBytes, MaximumLexicalFallbackDocuments: &lexicalFallback, MaximumWait: &wait},
	}).Proto()
	if err != nil {
		t.Fatal(err)
	}
	if policy.GetAccuracy() != commonv1.AccuracyPolicy_ACCURACY_POLICY_EXACT || policy.GetCoverage() != commonv1.IndexCoveragePolicy_INDEX_COVERAGE_POLICY_WAIT_FOR_INDEX || policy.GetFreshness() != commonv1.FreshnessPolicy_FRESHNESS_POLICY_ALLOW_STALE || policy.GetCoverageBudget().GetMaximumPendingRevisionSpan() != 12 || policy.GetCoverageBudget().GetMaximumQueryLocalLexicalDocuments() != 500 || policy.GetCoverageBudget().GetMaximumLexicalSourceBytes() != 1<<20 || policy.GetCoverageBudget().GetMaximumLexicalFallbackDocuments() != 1_000 {
		t.Fatalf("policy=%+v", policy)
	}
	for _, accuracy := range []commonv1.AccuracyPolicy{
		commonv1.AccuracyPolicy_ACCURACY_POLICY_APPROXIMATE,
		commonv1.AccuracyPolicy_ACCURACY_POLICY_AUTO,
	} {
		mapped, mapErr := (RetrievalPolicyOptions{Accuracy: accuracy}).Proto()
		if mapErr != nil || mapped.GetAccuracy() != accuracy {
			t.Fatalf("accuracy %s mapped to %+v: %v", accuracy, mapped, mapErr)
		}
	}
	_, err = (RetrievalPolicyOptions{Accuracy: commonv1.AccuracyPolicy(99)}).Proto()
	if err == nil {
		t.Fatal("unknown retrieval accuracy was accepted")
	}
	zero := uint64(0)
	_, err = (CoverageBudgetOptions{MaximumWorkingMemoryBytes: &zero}).Proto()
	if err == nil {
		t.Fatal("zero coverage budget was accepted")
	}
	over := MaximumRetrievalWorkingMemoryBytes + 1
	if _, err := (CoverageBudgetOptions{MaximumWorkingMemoryBytes: &over}).Proto(); err == nil {
		t.Fatal("coverage budget above the hard ceiling was accepted")
	}
	overLexical := MaximumRetrievalLexicalSourceBytes + 1
	if _, err := (CoverageBudgetOptions{MaximumLexicalSourceBytes: &overLexical}).Proto(); err == nil {
		t.Fatal("lexical coverage budget above the hard ceiling was accepted")
	}
	tooLong := MaximumRetrievalWait + time.Nanosecond
	if _, err := (CoverageBudgetOptions{MaximumWait: &tooLong}).Proto(); err == nil {
		t.Fatal("wait budget above the hard ceiling was accepted")
	}
}

func TestRetrievalRequestRejectsNonFiniteMinimumScore(t *testing.T) {
	raw, err := EncodeEmbeddingFloat32LE([]float32{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	nonFinite := math.NaN()
	_, err = NewTypedVectorRetrievalRequest(VectorRetrievalOptions{
		Scope:      &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"},
		Population: VectorPopulationOptions{EmbeddingDefinitionVersionIDs: []string{"definition-1"}},
		Limit:      2, MinimumScore: &nonFinite, RetrievalRequestID: "request-1",
	}, "type-1", raw)
	if err == nil {
		t.Fatal("non-finite minimum score was accepted")
	}
}

func TestNaturalLanguageRetrievalPagerDoesNotResendSensitiveInput(t *testing.T) {
	request, err := NewNaturalLanguageRetrievalRequest(VectorRetrievalOptions{
		Scope:      &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"},
		Population: VectorPopulationOptions{EmbeddingDefinitionVersionIDs: []string{"definition-1"}},
		Limit:      25, RetrievalRequestID: "request-1", PageSize: 10,
	}, "  private query text  ", "definition-1", "profile-1")
	if err != nil {
		t.Fatal(err)
	}
	fake := &retrievalPagerFake{responses: []*clientv1.ExecuteRetrievalResponse{
		{NextPage: &clientv1.RetrievalCursorEvidence{Token: []byte("token-1")}},
		{},
	}}
	pager, err := NewRetrievalPager(fake, request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pager.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := pager.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(fake.requests) != 2 || fake.requests[0].GetRetrieval().GetVector().GetQuery().GetText().GetQueryText() != "  private query text  " {
		t.Fatalf("first request=%+v", fake.requests)
	}
	if fake.requests[1].GetRetrieval() != nil || fake.requests[1].GetRetrievalRequestId() != "" || string(fake.requests[1].GetPageToken()) != "token-1" {
		t.Fatalf("continuation resent retrieval input: %+v", fake.requests[1])
	}
	if !pager.Done() {
		t.Fatal("pager did not finish")
	}
}

func TestRetrievalPagerRejectsRepeatedToken(t *testing.T) {
	raw, err := EncodeEmbeddingFloat32LE([]float32{1, 0})
	if err != nil {
		t.Fatal(err)
	}
	request, err := NewTypedVectorRetrievalRequest(VectorRetrievalOptions{Scope: &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, Population: VectorPopulationOptions{EmbeddingDefinitionVersionIDs: []string{"definition-1"}}, Limit: 2, RetrievalRequestID: "request-1"}, "type-1", raw)
	if err != nil {
		t.Fatal(err)
	}
	fake := &retrievalPagerFake{responses: []*clientv1.ExecuteRetrievalResponse{
		{NextPage: &clientv1.RetrievalCursorEvidence{Token: []byte("same")}},
		{NextPage: &clientv1.RetrievalCursorEvidence{Token: []byte("same")}},
	}}
	pager, err := NewRetrievalPager(fake, request)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pager.Next(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := pager.Next(context.Background()); err == nil {
		t.Fatal("repeated page token was accepted")
	}
}
