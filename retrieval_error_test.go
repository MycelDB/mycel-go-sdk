package mycel

import (
	"testing"

	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestParseStructuredErrorPreservesTypedPhase5Details(t *testing.T) {
	base := status.New(codes.ResourceExhausted, "bounded failure")
	withDetails, err := base.WithDetails(
		&errdetails.ErrorInfo{Domain: "myceldb.io", Reason: "COVERAGE_MEMORY_LIMIT_EXCEEDED"},
		&commonv1.MycelErrorDetail{
			Reason: "COVERAGE_MEMORY_LIMIT_EXCEEDED", RetryDisposition: commonv1.RetryDisposition_RETRY_DISPOSITION_OPERATOR_ACTION,
			ResourceType: "index", ResourceId: "index-1",
			Revision: &commonv1.DomainRevision{ConsistencyDomainId: "domain-1", Revision: 9007199254740993},
			Retrieval: &commonv1.RetrievalErrorDetail{
				IndexId: "index-1", RequestedCoverage: commonv1.IndexCoveragePolicy_INDEX_COVERAGE_POLICY_SNAPSHOT_COMPLETE,
				SearchableRevision: &commonv1.DomainRevision{ConsistencyDomainId: "domain-1", Revision: 9007199254740992},
			},
			Limit: &commonv1.LimitErrorDetail{LimitName: "maximum_working_memory_bytes", Requested: 9007199254740993, EffectiveLimit: 1024, Unit: "bytes"},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	parsed, ok := ParseStructuredError(withDetails.Err())
	if !ok {
		t.Fatal("structured error was not decoded")
	}
	if parsed.Reason != "COVERAGE_MEMORY_LIMIT_EXCEEDED" || parsed.Domain != "myceldb.io" || parsed.RetryDisposition != commonv1.RetryDisposition_RETRY_DISPOSITION_OPERATOR_ACTION || parsed.ResourceID != "index-1" {
		t.Fatalf("parsed=%+v", parsed)
	}
	if parsed.Revision == nil || parsed.Revision.Revision != "9007199254740993" || parsed.Retrieval.RequestedCoverage != commonv1.IndexCoveragePolicy_INDEX_COVERAGE_POLICY_SNAPSHOT_COMPLETE || parsed.Retrieval.SearchableRevision.Revision != "9007199254740992" || parsed.Limit.Requested != "9007199254740993" || parsed.Limit.EffectiveLimit != "1024" {
		t.Fatalf("typed details revision=%+v retrieval=%+v limit=%+v", parsed.Revision, parsed.Retrieval, parsed.Limit)
	}
}
