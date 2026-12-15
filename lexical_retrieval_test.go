package mycel

import (
	"testing"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNewLexicalRetrievalAndExplainRequests(t *testing.T) {
	term, err := LexicalTerm("Graph")
	if err != nil {
		t.Fatal(err)
	}
	request, err := NewLexicalRetrievalRequest(LexicalRetrievalOptions{
		Scope: &commonv1.ResourceScope{SpaceId: "space", DomainId: "domain"}, Expression: term,
		Population: LexicalPopulationOptions{IndexVersionID: "index-version", ProjectionIDs: []string{"projection"}},
		Limit:      50, PageSize: 10, RetrievalRequestID: "request", Policy: RetrievalPolicyOptions{Coverage: commonv1.IndexCoveragePolicy_INDEX_COVERAGE_POLICY_SNAPSHOT_COMPLETE},
	})
	if err != nil {
		t.Fatal(err)
	}
	if request.GetRetrieval().GetLexical().GetExpression().GetTerm().GetValue() != "Graph" || request.GetRetrieval().GetLexical().GetPopulation().GetIndexVersionId() != "index-version" || request.GetRetrieval().GetLexical().GetPolicy().GetAccuracy() != commonv1.AccuracyPolicy_ACCURACY_POLICY_EXACT {
		t.Fatalf("request=%+v", request)
	}
	explain, err := NewLexicalExplainRequest(LexicalRetrievalOptions{Scope: request.Scope, Expression: term, Population: LexicalPopulationOptions{IndexVersionID: "index-version"}, Limit: 10})
	if err != nil || explain.GetRetrieval().GetLexical() == nil {
		t.Fatalf("explain=%+v err=%v", explain, err)
	}
}

func TestLexicalRetrievalReasonUsesStableStructuredReasons(t *testing.T) {
	value, err := status.New(codes.ResourceExhausted, "bounded lexical fallback").WithDetails(&errdetails.ErrorInfo{Domain: "myceldb.io", Reason: LexicalReasonFallbackDocumentLimitExceeded})
	if err != nil {
		t.Fatal(err)
	}
	if reason, ok := LexicalRetrievalReason(value.Err()); !ok || reason != LexicalReasonFallbackDocumentLimitExceeded {
		t.Fatalf("reason=%q ok=%v", reason, ok)
	}
	unrelated, err := status.New(codes.Internal, "unrelated").WithDetails(&errdetails.ErrorInfo{Domain: "myceldb.io", Reason: "UNRELATED"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := LexicalRetrievalReason(unrelated.Err()); ok {
		t.Fatal("unrelated structured reason classified as lexical")
	}
}

func TestLexicalEvidenceHelpersAreBoundedCopies(t *testing.T) {
	evidence := &clientv1.LexicalRetrievalEvidence{LexicalDocumentId: "document", MatchedLexicalFieldIds: []string{"field"}}
	mapped, ok := LexicalEvidence(&clientv1.RetrievalResult{LexicalEvidence: evidence})
	if !ok || mapped.GetLexicalDocumentId() != "document" {
		t.Fatalf("evidence=%+v ok=%v", mapped, ok)
	}
	mapped.MatchedLexicalFieldIds[0] = "changed"
	if evidence.GetMatchedLexicalFieldIds()[0] != "field" {
		t.Fatal("LexicalEvidence returned caller-owned storage")
	}
	paths := LexicalAccessPaths(&clientv1.ExecuteRetrievalResponse{ReadEvidence: &commonv1.RetrievalReadEvidence{AccessPaths: []*commonv1.RetrievalPathEvidence{{Kind: commonv1.RetrievalAccessPathKind_RETRIEVAL_ACCESS_PATH_KIND_VECTOR}, {Kind: commonv1.RetrievalAccessPathKind_RETRIEVAL_ACCESS_PATH_KIND_LEXICAL, PathId: "lexical"}}}})
	if len(paths) != 1 || paths[0].GetPathId() != "lexical" {
		t.Fatalf("paths=%+v", paths)
	}
}
