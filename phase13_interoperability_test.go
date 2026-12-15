package mycel

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	statuspb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

type phase13InteropFixture struct {
	Contract     string `json:"contract"`
	Continuation struct {
		Scope struct {
			SpaceID  string `json:"spaceId"`
			DomainID string `json:"domainId"`
		} `json:"scope"`
		PageSize uint32 `json:"pageSize"`
		Token    []int  `json:"tokenBytes"`
		Expected struct {
			ScopePreserved            bool `json:"scopePreserved"`
			PageSizePreserved         bool `json:"pageSizePreserved"`
			TokenPreserved            bool `json:"tokenPreserved"`
			RetrievalOmitted          bool `json:"retrievalOmitted"`
			RetrievalRequestIDOmitted bool `json:"retrievalRequestIdOmitted"`
			ExecutionLimitsOmitted    bool `json:"executionLimitsOmitted"`
		} `json:"expected"`
	} `json:"continuation"`
	MaintenanceStorageEvidence struct {
		Scope struct {
			SpaceID  string `json:"spaceId"`
			DomainID string `json:"domainId"`
		} `json:"scope"`
		OperationID       string   `json:"operationId"`
		WatchCursor       []int    `json:"watchCursorBytes"`
		InventoryDigest   []int    `json:"inventoryDigestBytes"`
		Action            int32    `json:"action"`
		SelectedItemIDs   []string `json:"selectedItemIds"`
		PlanID            string   `json:"planId"`
		PlanDigest        []int    `json:"planDigestBytes"`
		ConfirmationToken []int    `json:"confirmationTokenBytes"`
		Apply             struct {
			IdempotencyKey      string `json:"idempotencyKey"`
			VerifiedBackupSetID string `json:"verifiedBackupSetId"`
			AcknowledgeExternal bool   `json:"acknowledgeExternalDataCannotBeRegenerated"`
		} `json:"apply"`
		Expected struct {
			WatchCursorPreserved       bool `json:"watchCursorPreserved"`
			InventoryDigestPreserved   bool `json:"inventoryDigestPreserved"`
			SelectedItemOrderPreserved bool `json:"selectedItemOrderPreserved"`
			PlanIDPreserved            bool `json:"planIdPreserved"`
			PlanDigestPreserved        bool `json:"planDigestPreserved"`
			ConfirmationTokenPreserved bool `json:"confirmationTokenPreserved"`
			EvidenceSynthesizedBySDK   bool `json:"evidenceSynthesizedBySdk"`
		} `json:"expected"`
	} `json:"maintenanceStorageEvidence"`
	StructuredError struct {
		GRPCCode   int32  `json:"grpcCode"`
		Message    string `json:"message"`
		StatusBody []int  `json:"statusDetailsBytes"`
		Expected   struct {
			Reason             string `json:"reason"`
			Domain             string `json:"domain"`
			RetryDisposition   int32  `json:"retryDisposition"`
			ResourceType       string `json:"resourceType"`
			ResourceID         string `json:"resourceId"`
			Revision           string `json:"revision"`
			RequestedCoverage  int32  `json:"requestedCoverage"`
			SearchableRevision string `json:"searchableRevision"`
			LimitName          string `json:"limitName"`
			Requested          string `json:"requested"`
			EffectiveLimit     string `json:"effectiveLimit"`
			Unit               string `json:"unit"`
		} `json:"expected"`
	} `json:"structuredError"`
}

func TestPhase13InteroperabilityFixturePreservesContinuationAndStructuredErrors(t *testing.T) {
	fixture := loadPhase13InteropFixture(t)
	if fixture.Contract != "semantic-refactoring-phase13-sdk-interoperability-v1" {
		t.Fatalf("contract=%q", fixture.Contract)
	}
	token := fixtureBytes(t, fixture.Continuation.Token)
	request := &clientv1.ExecuteRetrievalRequest{
		Scope:              &commonv1.ResourceScope{SpaceId: fixture.Continuation.Scope.SpaceID, DomainId: fixture.Continuation.Scope.DomainID},
		Retrieval:          &clientv1.RetrievalSpec{Retrieval: &clientv1.RetrievalSpec_Vector{Vector: &clientv1.VectorRetrievalSpec{Query: &clientv1.VectorQueryInput{QueryInput: &clientv1.VectorQueryInput_Text{Text: &clientv1.NaturalLanguageVectorQuery{QueryText: "must-not-be-repeated", EmbeddingDefinitionVersionId: "definition-fixture"}}}, Limit: 2}}},
		RetrievalRequestId: "request-must-not-be-repeated",
		PageSize:           fixture.Continuation.PageSize,
		ExecutionLimits:    &commonv1.RetrievalExecutionLimits{},
	}
	fake := &retrievalPagerFake{responses: []*clientv1.ExecuteRetrievalResponse{{NextPage: &clientv1.RetrievalCursorEvidence{Token: token}}, {}}}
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
	if len(fake.requests) != 2 {
		t.Fatalf("requests=%d", len(fake.requests))
	}
	continuation := fake.requests[1]
	if continuation.GetScope().GetSpaceId() != fixture.Continuation.Scope.SpaceID || continuation.GetScope().GetDomainId() != fixture.Continuation.Scope.DomainID || continuation.GetPageSize() != fixture.Continuation.PageSize || !reflect.DeepEqual(continuation.GetPageToken(), token) || continuation.GetRetrieval() != nil || continuation.GetRetrievalRequestId() != "" || continuation.GetExecutionLimits() != nil {
		t.Fatalf("continuation=%+v", continuation)
	}

	evidence := fixture.MaintenanceStorageEvidence
	scope := &commonv1.ResourceScope{SpaceId: evidence.Scope.SpaceID, DomainId: evidence.Scope.DomainID}
	cursorBytes := fixtureBytes(t, evidence.WatchCursor)
	watchRequest := retrievalMaintenanceWatchRequest(scope, evidence.OperationID, &commonv1.OperationWatchCursor{Token: cursorBytes})
	inventoryDigest := fixtureBytes(t, evidence.InventoryDigest)
	planRequest := retrievalStoragePlanRequest(scope, adminv1.RetrievalStorageAction(evidence.Action), inventoryDigest, evidence.SelectedItemIDs)
	planDigest := fixtureBytes(t, evidence.PlanDigest)
	confirmationToken := fixtureBytes(t, evidence.ConfirmationToken)
	applyRequest := retrievalStorageApplyRequest(&adminv1.RetrievalStorageActionPlan{Scope: scope, PlanId: evidence.PlanID, PlanDigest: planDigest, ConfirmationToken: confirmationToken}, RetrievalStorageApplyOptions{IdempotencyKey: evidence.Apply.IdempotencyKey, VerifiedBackupSetID: evidence.Apply.VerifiedBackupSetID, AcknowledgeExternalDataCannotRegenerate: evidence.Apply.AcknowledgeExternal})
	if !evidence.Expected.WatchCursorPreserved || !reflect.DeepEqual(watchRequest.GetCursor().GetToken(), cursorBytes) || !evidence.Expected.InventoryDigestPreserved || !reflect.DeepEqual(planRequest.GetInventoryDigest(), inventoryDigest) || !evidence.Expected.SelectedItemOrderPreserved || !reflect.DeepEqual(planRequest.GetSelectedItemIds(), evidence.SelectedItemIDs) || !evidence.Expected.PlanIDPreserved || applyRequest.GetPlanId() != evidence.PlanID || !evidence.Expected.PlanDigestPreserved || !reflect.DeepEqual(applyRequest.GetPlanDigest(), planDigest) || !evidence.Expected.ConfirmationTokenPreserved || !reflect.DeepEqual(applyRequest.GetConfirmationToken(), confirmationToken) || evidence.Expected.EvidenceSynthesizedBySDK {
		t.Fatalf("maintenance/storage evidence was not preserved: watch=%+v plan=%+v apply=%+v", watchRequest, planRequest, applyRequest)
	}

	var rpcStatus statuspb.Status
	if err := proto.Unmarshal(fixtureBytes(t, fixture.StructuredError.StatusBody), &rpcStatus); err != nil {
		t.Fatal(err)
	}
	if rpcStatus.GetCode() != fixture.StructuredError.GRPCCode || rpcStatus.GetMessage() != fixture.StructuredError.Message {
		t.Fatalf("rpc status=%+v", &rpcStatus)
	}
	parsed, ok := ParseStructuredError(status.FromProto(&rpcStatus).Err())
	if !ok {
		t.Fatal("structured error was not decoded")
	}
	expected := fixture.StructuredError.Expected
	if parsed.Code != codes.Code(fixture.StructuredError.GRPCCode).String() || parsed.Reason != expected.Reason || parsed.Domain != expected.Domain || int32(parsed.RetryDisposition) != expected.RetryDisposition || parsed.ResourceType != expected.ResourceType || parsed.ResourceID != expected.ResourceID || parsed.Revision == nil || parsed.Revision.Revision != expected.Revision || parsed.Retrieval == nil || int32(parsed.Retrieval.RequestedCoverage) != expected.RequestedCoverage || parsed.Retrieval.SearchableRevision == nil || parsed.Retrieval.SearchableRevision.Revision != expected.SearchableRevision || parsed.Limit == nil || parsed.Limit.LimitName != expected.LimitName || parsed.Limit.Requested != expected.Requested || parsed.Limit.EffectiveLimit != expected.EffectiveLimit || parsed.Limit.Unit != expected.Unit {
		t.Fatalf("parsed=%+v", parsed)
	}
}

func loadPhase13InteropFixture(t *testing.T) phase13InteropFixture {
	t.Helper()
	raw, err := os.ReadFile("testdata/phase13_sdk_interoperability_v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture phase13InteropFixture
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	return fixture
}

func fixtureBytes(t *testing.T, values []int) []byte {
	t.Helper()
	out := make([]byte, len(values))
	for index, value := range values {
		if value < 0 || value > 255 {
			t.Fatalf("fixture byte %d=%d", index, value)
		}
		out[index] = byte(value)
	}
	return out
}
