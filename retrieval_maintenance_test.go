package mycel

import (
	"context"
	"errors"
	"testing"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type recordingRetrievalMaintenanceClient struct {
	adminv1.AdminRetrievalMaintenanceServiceClient
	inspectRequest    *adminv1.InspectRetrievalMaintenanceRequest
	generationRequest *adminv1.StartManagedEmbeddingGenerationRequest
	reconcileRequest  *adminv1.StartRetrievalReconciliationRequest
}

func (c *recordingRetrievalMaintenanceClient) InspectRetrievalMaintenance(_ context.Context, request *adminv1.InspectRetrievalMaintenanceRequest, _ ...grpc.CallOption) (*adminv1.InspectRetrievalMaintenanceResponse, error) {
	c.inspectRequest = request
	return &adminv1.InspectRetrievalMaintenanceResponse{Status: &adminv1.RetrievalMaintenanceStatus{}}, nil
}

func (c *recordingRetrievalMaintenanceClient) StartManagedEmbeddingGeneration(_ context.Context, request *adminv1.StartManagedEmbeddingGenerationRequest, _ ...grpc.CallOption) (*adminv1.StartManagedEmbeddingGenerationResponse, error) {
	c.generationRequest = request
	return &adminv1.StartManagedEmbeddingGenerationResponse{Operation: &commonv1.LongRunningOperation{OperationId: "generation-operation"}}, nil
}

func (c *recordingRetrievalMaintenanceClient) StartRetrievalReconciliation(_ context.Context, request *adminv1.StartRetrievalReconciliationRequest, _ ...grpc.CallOption) (*adminv1.StartRetrievalReconciliationResponse, error) {
	c.reconcileRequest = request
	return &adminv1.StartRetrievalReconciliationResponse{Operation: &commonv1.LongRunningOperation{OperationId: "reconcile-operation"}}, nil
}

func TestRetrievalMaintenanceHelpersPreserveExactScopeAndIdentities(t *testing.T) {
	recorder := &recordingRetrievalMaintenanceClient{}
	client := &AdminClient{RetrievalMaintenance: recorder}
	scope := &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}
	target := &adminv1.RetrievalMaintenanceTarget{IndexId: "index-1", IndexVersionId: "version-1"}

	if _, err := client.InspectRetrievalMaintenance(context.Background(), &adminv1.InspectRetrievalMaintenanceRequest{Scope: scope, Target: target}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.StartManagedEmbeddingGeneration(context.Background(), &adminv1.StartManagedEmbeddingGenerationRequest{Scope: scope, EmbeddingDefinitionVersionId: "definition-version-1", IdempotencyKey: "generation-key"}); err != nil {
		t.Fatal(err)
	}
	if _, err := client.StartRetrievalReconciliation(context.Background(), &adminv1.StartRetrievalReconciliationRequest{Scope: scope, Target: target, IdempotencyKey: "reconcile-key"}); err != nil {
		t.Fatal(err)
	}

	if recorder.inspectRequest.GetScope().GetSpaceId() != "space-1" || recorder.inspectRequest.GetScope().GetDomainId() != "domain-1" || recorder.inspectRequest.GetTarget().GetIndexVersionId() != "version-1" {
		t.Fatalf("unexpected inspect request: %+v", recorder.inspectRequest)
	}
	if recorder.generationRequest.GetEmbeddingDefinitionVersionId() != "definition-version-1" || recorder.generationRequest.GetIdempotencyKey() != "generation-key" {
		t.Fatalf("unexpected managed generation request: %+v", recorder.generationRequest)
	}
	if recorder.reconcileRequest.GetIdempotencyKey() != "reconcile-key" || recorder.reconcileRequest.GetTarget().GetIndexId() != "index-1" {
		t.Fatalf("unexpected reconciliation request: %+v", recorder.reconcileRequest)
	}
}

func TestRetrievalMaintenanceWatchRetriesOnlyTransientFailures(t *testing.T) {
	if !retryableWatchError(status.Error(codes.Unavailable, "temporary")) {
		t.Fatal("unavailable must be retryable")
	}
	if !retryableWatchError(status.Error(codes.DeadlineExceeded, "deadline")) {
		t.Fatal("deadline exceeded must be retryable")
	}
	if retryableWatchError(status.Error(codes.PermissionDenied, "denied")) {
		t.Fatal("permission denied must not be retried")
	}
	if retryableWatchError(errors.New("local validation")) {
		t.Fatal("local errors must not be retried")
	}
}
