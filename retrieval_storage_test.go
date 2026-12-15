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

type recordingRetrievalStorageClient struct {
	adminv1.AdminRetrievalStorageServiceClient
	inspectRequest *adminv1.InspectRetrievalStorageRequest
	planRequest    *adminv1.PlanRetrievalStorageActionRequest
	applyRequest   *adminv1.ApplyRetrievalStorageActionRequest
	inspection     *adminv1.RetrievalStorageInspection
	plan           *adminv1.RetrievalStorageActionPlan
}

func (c *recordingRetrievalStorageClient) InspectRetrievalStorage(_ context.Context, request *adminv1.InspectRetrievalStorageRequest, _ ...grpc.CallOption) (*adminv1.InspectRetrievalStorageResponse, error) {
	c.inspectRequest = request
	return &adminv1.InspectRetrievalStorageResponse{Inspection: c.inspection}, nil
}

func (c *recordingRetrievalStorageClient) PlanRetrievalStorageAction(_ context.Context, request *adminv1.PlanRetrievalStorageActionRequest, _ ...grpc.CallOption) (*adminv1.PlanRetrievalStorageActionResponse, error) {
	c.planRequest = request
	return &adminv1.PlanRetrievalStorageActionResponse{Plan: c.plan}, nil
}

func (c *recordingRetrievalStorageClient) ApplyRetrievalStorageAction(_ context.Context, request *adminv1.ApplyRetrievalStorageActionRequest, _ ...grpc.CallOption) (*adminv1.ApplyRetrievalStorageActionResponse, error) {
	c.applyRequest = request
	return &adminv1.ApplyRetrievalStorageActionResponse{Operation: &commonv1.LongRunningOperation{OperationId: "operation-1", State: commonv1.OperationState_OPERATION_STATE_RUNNING}}, nil
}

func TestRetrievalStorageHelpersCarryOpaqueEvidenceAndExplicitAcknowledgement(t *testing.T) {
	scope := &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}
	inventoryDigest := make([]byte, 32)
	inventoryDigest[0] = 1
	planDigest := make([]byte, 32)
	planDigest[0] = 2
	confirmation := []byte("opaque-confirmation")
	recorder := &recordingRetrievalStorageClient{
		inspection: &adminv1.RetrievalStorageInspection{Scope: scope, InventoryDigest: inventoryDigest},
		plan: &adminv1.RetrievalStorageActionPlan{
			PlanId:            "plan-1",
			Scope:             scope,
			Action:            adminv1.RetrievalStorageAction_RETRIEVAL_STORAGE_ACTION_RESET_AUTHORITATIVE_EMBEDDINGS,
			InventoryDigest:   inventoryDigest,
			PlanDigest:        planDigest,
			ConfirmationToken: confirmation,
			Applicable:        true,
			Requirements:      &adminv1.RetrievalStorageActionRequirements{RequiresVerifiedBackup: true, RequiresExternalDataAcknowledgement: true},
		},
	}
	client := &AdminClient{RetrievalStorage: recorder}
	inspection, err := client.InspectRetrievalStorage(context.Background(), scope)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := client.PlanRetrievalStorageAction(context.Background(), inspection, adminv1.RetrievalStorageAction_RETRIEVAL_STORAGE_ACTION_RESET_AUTHORITATIVE_EMBEDDINGS, "item-1", "item-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(recorder.planRequest.GetSelectedItemIds()) != 1 || recorder.planRequest.GetSelectedItemIds()[0] != "item-1" {
		t.Fatalf("unexpected selected items: %v", recorder.planRequest.GetSelectedItemIds())
	}
	if _, err := client.ApplyRetrievalStorageAction(context.Background(), plan, RetrievalStorageApplyOptions{IdempotencyKey: "apply-1", VerifiedBackupSetID: "backup-1"}); err == nil {
		t.Fatal("expected external-data acknowledgement requirement")
	}
	operation, err := client.ApplyRetrievalStorageAction(context.Background(), plan, RetrievalStorageApplyOptions{IdempotencyKey: "apply-1", VerifiedBackupSetID: "backup-1", AcknowledgeExternalDataCannotRegenerate: true})
	if err != nil {
		t.Fatal(err)
	}
	if operation.GetOperationId() != "operation-1" {
		t.Fatalf("unexpected operation: %+v", operation)
	}
	if recorder.applyRequest.GetPlanId() != "plan-1" || string(recorder.applyRequest.GetPlanDigest()) != string(planDigest) || string(recorder.applyRequest.GetConfirmationToken()) != string(confirmation) || !recorder.applyRequest.GetAcknowledgeExternalDataCannotBeRegenerated() {
		t.Fatalf("apply did not preserve opaque plan evidence: %+v", recorder.applyRequest)
	}
	if string(plan.GetConfirmationToken()) != string(confirmation) {
		t.Fatal("apply mutated the caller plan")
	}
}

func TestRetrievalStorageHelpersRejectUnsafeOrIncompletePlansBeforeRPC(t *testing.T) {
	recorder := &recordingRetrievalStorageClient{}
	client := &AdminClient{RetrievalStorage: recorder}
	scope := &commonv1.ResourceScope{SpaceId: "space", DomainId: "domain"}
	plan := &adminv1.RetrievalStorageActionPlan{PlanId: "plan", Scope: scope, PlanDigest: make([]byte, 32), ConfirmationToken: []byte("token"), Applicable: false}
	if _, err := client.ApplyRetrievalStorageAction(context.Background(), plan, RetrievalStorageApplyOptions{IdempotencyKey: "apply"}); err == nil {
		t.Fatal("expected non-applicable plan rejection")
	}
	plan.Applicable = true
	if _, err := client.ApplyRetrievalStorageAction(context.Background(), plan, RetrievalStorageApplyOptions{}); err == nil {
		t.Fatal("expected idempotency key rejection")
	}
	if recorder.applyRequest != nil {
		t.Fatal("unsafe plan reached transport")
	}
}

func TestStorageCompatibilityDetailPreservesTypedEvidence(t *testing.T) {
	want := &commonv1.StorageCompatibilityErrorDetail{PlanId: "plan-1", Action: "RESET_AUTHORITATIVE_EMBEDDINGS", RequiresVerifiedBackup: true}
	st := status.New(codes.FailedPrecondition, "backup required")
	withDetails, err := st.WithDetails(&commonv1.MycelErrorDetail{Reason: "STORAGE_BACKUP_REQUIRED", StorageCompatibility: want})
	if err != nil {
		t.Fatal(err)
	}
	got := StorageCompatibilityDetail(withDetails.Err())
	if got == nil || got.GetPlanId() != want.GetPlanId() || !got.GetRequiresVerifiedBackup() {
		t.Fatalf("typed storage detail=%+v", got)
	}
	if StorageCompatibilityDetail(errors.New("plain")) != nil {
		t.Fatal("plain error unexpectedly produced storage detail")
	}
}
