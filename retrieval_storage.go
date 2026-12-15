package mycel

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func (c *AdminClient) InspectRetrievalStorage(ctx context.Context, scope *commonv1.ResourceScope) (*adminv1.RetrievalStorageInspection, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	if !validResourceScope(scope) {
		return nil, errors.New("retrieval storage scope is required")
	}
	response, err := c.RetrievalStorage.InspectRetrievalStorage(ctx, &adminv1.InspectRetrievalStorageRequest{Scope: cloneScope(scope)})
	if err != nil {
		return nil, err
	}
	if response.GetInspection() == nil || len(response.GetInspection().GetInventoryDigest()) != 32 {
		return nil, errors.New("retrieval storage inspection is missing its inventory digest")
	}
	return proto.Clone(response.GetInspection()).(*adminv1.RetrievalStorageInspection), nil
}

// PlanRetrievalStorageAction performs no mutation. The plan is bound to the
// exact opaque inventory digest returned by InspectRetrievalStorage.
func (c *AdminClient) PlanRetrievalStorageAction(ctx context.Context, inspection *adminv1.RetrievalStorageInspection, action adminv1.RetrievalStorageAction, selectedItemIDs ...string) (*adminv1.RetrievalStorageActionPlan, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	if inspection == nil || !validResourceScope(inspection.GetScope()) || len(inspection.GetInventoryDigest()) != 32 {
		return nil, errors.New("a retrieval storage inspection with scope and inventory digest is required")
	}
	if action == adminv1.RetrievalStorageAction_RETRIEVAL_STORAGE_ACTION_UNSPECIFIED {
		return nil, errors.New("retrieval storage action is required")
	}
	selected, err := normalizeStorageItemIDs(selectedItemIDs)
	if err != nil {
		return nil, err
	}
	response, err := c.RetrievalStorage.PlanRetrievalStorageAction(ctx, retrievalStoragePlanRequest(inspection.GetScope(), action, inspection.GetInventoryDigest(), selected))
	if err != nil {
		return nil, err
	}
	plan := response.GetPlan()
	if plan == nil || !validResourceScope(plan.GetScope()) || strings.TrimSpace(plan.GetPlanId()) == "" || len(plan.GetInventoryDigest()) != 32 || len(plan.GetPlanDigest()) != 32 || len(plan.GetConfirmationToken()) == 0 {
		return nil, errors.New("retrieval storage plan is missing required opaque evidence")
	}
	return proto.Clone(plan).(*adminv1.RetrievalStorageActionPlan), nil
}

// RetrievalStorageApplyOptions requires callers to make destructive
// acknowledgements explicit. Opaque plan evidence is copied from the daemon
// plan and is never synthesized by this SDK.
type RetrievalStorageApplyOptions struct {
	IdempotencyKey                          string
	VerifiedBackupSetID                     string
	AcknowledgeExternalDataCannotRegenerate bool
}

func (c *AdminClient) ApplyRetrievalStorageAction(ctx context.Context, plan *adminv1.RetrievalStorageActionPlan, options RetrievalStorageApplyOptions) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	if plan == nil || !validResourceScope(plan.GetScope()) || strings.TrimSpace(plan.GetPlanId()) == "" || len(plan.GetPlanDigest()) != 32 || len(plan.GetConfirmationToken()) == 0 {
		return nil, errors.New("an exact retrieval storage plan is required")
	}
	if !plan.GetApplicable() {
		return nil, errors.New("retrieval storage plan is not applicable")
	}
	if strings.TrimSpace(options.IdempotencyKey) == "" {
		return nil, errors.New("retrieval storage apply requires an idempotency key")
	}
	requirements := plan.GetRequirements()
	if requirements.GetRequiresVerifiedBackup() && strings.TrimSpace(options.VerifiedBackupSetID) == "" {
		return nil, errors.New("retrieval storage plan requires a verified backup set id")
	}
	if requirements.GetRequiresExternalDataAcknowledgement() && !options.AcknowledgeExternalDataCannotRegenerate {
		return nil, errors.New("retrieval storage plan requires explicit external-data acknowledgement")
	}
	request := retrievalStorageApplyRequest(plan, options)
	response, err := c.RetrievalStorage.ApplyRetrievalStorageAction(ctx, request)
	if err != nil {
		return nil, err
	}
	return requireStorageOperation(response.GetOperation(), "apply")
}

func (c *AdminClient) GetRetrievalStorageOperation(ctx context.Context, scope *commonv1.ResourceScope, operationID string) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	if !validResourceScope(scope) || strings.TrimSpace(operationID) == "" {
		return nil, errors.New("retrieval storage scope and operation id are required")
	}
	response, err := c.RetrievalStorage.GetRetrievalStorageOperation(ctx, &adminv1.GetRetrievalStorageOperationRequest{Scope: cloneScope(scope), OperationId: strings.TrimSpace(operationID)})
	if err != nil {
		return nil, err
	}
	return requireStorageOperation(response.GetOperation(), "get")
}

func (c *AdminClient) ListAllRetrievalStorageOperations(ctx context.Context, request *adminv1.ListRetrievalStorageOperationsRequest) ([]*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	if request == nil || !validResourceScope(request.GetScope()) {
		return nil, errors.New("retrieval storage operation scope is required")
	}
	base := proto.Clone(request).(*adminv1.ListRetrievalStorageOperationsRequest)
	return collectPhase3Pages(func(token string) ([]*commonv1.LongRunningOperation, string, error) {
		req := proto.Clone(base).(*adminv1.ListRetrievalStorageOperationsRequest)
		req.PageToken = token
		response, err := c.RetrievalStorage.ListRetrievalStorageOperations(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetOperations(), response.GetNextPageToken(), nil
	})
}

type RetrievalStorageWatchOptions struct {
	MaximumReconnects int
}

// WatchRetrievalStorageUntilTerminal reconnects only for transient transport
// failures and resumes exclusively from daemon-issued opaque cursors.
func (c *AdminClient) WatchRetrievalStorageUntilTerminal(ctx context.Context, scope *commonv1.ResourceScope, operationID string, cursor *OperationWatchCursor, options RetrievalStorageWatchOptions, onEvent func(*adminv1.WatchRetrievalStorageOperationResponse) error) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	operationID = strings.TrimSpace(operationID)
	if !validResourceScope(scope) || operationID == "" {
		return nil, errors.New("retrieval storage scope and operation id are required")
	}
	if options.MaximumReconnects < 0 {
		return nil, errors.New("maximum reconnects cannot be negative")
	}
	var current *commonv1.OperationWatchCursor
	if cursor != nil {
		value, err := cursor.Proto()
		if err != nil {
			return nil, err
		}
		if expires := cursor.ExpiresAt(); !expires.IsZero() && !time.Now().Before(expires) {
			return nil, errors.New("operation watch cursor has expired")
		}
		current = value
	}
	seen := map[string]struct{}{}
	reconnects := 0
	for {
		request := &adminv1.WatchRetrievalStorageOperationRequest{Scope: cloneScope(scope), OperationId: operationID}
		if current != nil {
			request.Cursor = proto.Clone(current).(*commonv1.OperationWatchCursor)
		}
		stream, err := c.RetrievalStorage.WatchRetrievalStorageOperation(ctx, request)
		if err != nil {
			if reconnects < options.MaximumReconnects && retryableWatchError(err) {
				reconnects++
				continue
			}
			return nil, err
		}
		for {
			event, recvErr := stream.Recv()
			if recvErr != nil {
				if reconnects < options.MaximumReconnects && (errors.Is(recvErr, io.EOF) || retryableWatchError(recvErr)) {
					reconnects++
					break
				}
				return nil, recvErr
			}
			if event.GetCursor() == nil || len(event.GetCursor().GetToken()) == 0 {
				return nil, errors.New("retrieval storage watch event is missing an opaque cursor")
			}
			key := string(event.GetCursor().GetToken())
			if _, duplicate := seen[key]; duplicate {
				return nil, errors.New("retrieval storage watch returned a repeated cursor")
			}
			seen[key] = struct{}{}
			current = proto.Clone(event.GetCursor()).(*commonv1.OperationWatchCursor)
			if onEvent != nil {
				if err := onEvent(event); err != nil {
					return nil, err
				}
			}
			if OperationIsTerminal(event.GetOperation()) {
				return event.GetOperation(), nil
			}
		}
	}
}

func (c *AdminClient) CancelRetrievalStorageOperation(ctx context.Context, scope *commonv1.ResourceScope, operationID string) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalStorage == nil {
		return nil, errors.New("retrieval storage client is not configured")
	}
	if !validResourceScope(scope) || strings.TrimSpace(operationID) == "" {
		return nil, errors.New("retrieval storage scope and operation id are required")
	}
	response, err := c.RetrievalStorage.CancelRetrievalStorageOperation(ctx, &adminv1.CancelRetrievalStorageOperationRequest{Scope: cloneScope(scope), OperationId: strings.TrimSpace(operationID)})
	if err != nil {
		return nil, err
	}
	return requireStorageOperation(response.GetOperation(), "cancel")
}

func retrievalStoragePlanRequest(scope *commonv1.ResourceScope, action adminv1.RetrievalStorageAction, inventoryDigest []byte, selectedItemIDs []string) *adminv1.PlanRetrievalStorageActionRequest {
	return &adminv1.PlanRetrievalStorageActionRequest{Scope: cloneScope(scope), Action: action, InventoryDigest: append([]byte(nil), inventoryDigest...), SelectedItemIds: append([]string(nil), selectedItemIDs...)}
}

func retrievalStorageApplyRequest(plan *adminv1.RetrievalStorageActionPlan, options RetrievalStorageApplyOptions) *adminv1.ApplyRetrievalStorageActionRequest {
	return &adminv1.ApplyRetrievalStorageActionRequest{Scope: cloneScope(plan.GetScope()), PlanId: plan.GetPlanId(), PlanDigest: append([]byte(nil), plan.GetPlanDigest()...), ConfirmationToken: append([]byte(nil), plan.GetConfirmationToken()...), VerifiedBackupSetId: strings.TrimSpace(options.VerifiedBackupSetID), AcknowledgeExternalDataCannotBeRegenerated: options.AcknowledgeExternalDataCannotRegenerate, IdempotencyKey: strings.TrimSpace(options.IdempotencyKey)}
}

func requireStorageOperation(operation *commonv1.LongRunningOperation, action string) (*commonv1.LongRunningOperation, error) {
	if operation == nil {
		return nil, fmt.Errorf("%s retrieval storage response is missing operation", action)
	}
	return operation, nil
}

func validResourceScope(scope *commonv1.ResourceScope) bool {
	return scope != nil && strings.TrimSpace(scope.GetSpaceId()) != "" && strings.TrimSpace(scope.GetDomainId()) != ""
}

func normalizeStorageItemIDs(values []string) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			return nil, errors.New("selected retrieval storage item ids must not be empty")
		}
		if _, duplicate := seen[value]; duplicate {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out, nil
}

// StorageCompatibilityDetail returns the typed bounded storage evidence carried
// by a structured Mycel error, if present.
func StorageCompatibilityDetail(err error) *commonv1.StorageCompatibilityErrorDetail {
	if err == nil {
		return nil
	}
	st, ok := status.FromError(err)
	if !ok {
		return nil
	}
	for _, detail := range st.Details() {
		if value, ok := detail.(*commonv1.MycelErrorDetail); ok && value.GetStorageCompatibility() != nil {
			return proto.Clone(value.GetStorageCompatibility()).(*commonv1.StorageCompatibilityErrorDetail)
		}
	}
	return nil
}
