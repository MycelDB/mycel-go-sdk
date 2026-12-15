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
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func (c *AdminClient) InspectRetrievalMaintenance(ctx context.Context, request *adminv1.InspectRetrievalMaintenanceRequest) (*adminv1.RetrievalMaintenanceStatus, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil {
		return nil, errors.New("retrieval maintenance scope is required")
	}
	response, err := c.RetrievalMaintenance.InspectRetrievalMaintenance(ctx, proto.Clone(request).(*adminv1.InspectRetrievalMaintenanceRequest))
	if err != nil {
		return nil, err
	}
	if response.GetStatus() == nil {
		return nil, errors.New("inspect retrieval maintenance response is missing status")
	}
	return response.GetStatus(), nil
}

func (c *AdminClient) ValidateRetrievalMaintenance(ctx context.Context, request *adminv1.ValidateRetrievalMaintenanceRequest) (*adminv1.ValidateRetrievalMaintenanceResponse, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil {
		return nil, errors.New("retrieval maintenance scope is required")
	}
	return c.RetrievalMaintenance.ValidateRetrievalMaintenance(ctx, proto.Clone(request).(*adminv1.ValidateRetrievalMaintenanceRequest))
}

func (c *AdminClient) StartRetrievalRebuild(ctx context.Context, request *adminv1.StartRetrievalRebuildRequest) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetIdempotencyKey()) == "" {
		return nil, errors.New("retrieval rebuild requires scope and idempotency key")
	}
	response, err := c.RetrievalMaintenance.StartRetrievalRebuild(ctx, proto.Clone(request).(*adminv1.StartRetrievalRebuildRequest))
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "rebuild")
}

func (c *AdminClient) StartRetrievalCompaction(ctx context.Context, request *adminv1.StartRetrievalCompactionRequest) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetIdempotencyKey()) == "" {
		return nil, errors.New("retrieval compaction requires scope and idempotency key")
	}
	response, err := c.RetrievalMaintenance.StartRetrievalCompaction(ctx, proto.Clone(request).(*adminv1.StartRetrievalCompactionRequest))
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "compaction")
}

func (c *AdminClient) StartManagedEmbeddingGeneration(ctx context.Context, request *adminv1.StartManagedEmbeddingGenerationRequest) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetEmbeddingDefinitionVersionId()) == "" || strings.TrimSpace(request.GetIdempotencyKey()) == "" {
		return nil, errors.New("managed embedding generation requires scope, definition version, and idempotency key")
	}
	response, err := c.RetrievalMaintenance.StartManagedEmbeddingGeneration(ctx, proto.Clone(request).(*adminv1.StartManagedEmbeddingGenerationRequest))
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "managed embedding generation")
}

func (c *AdminClient) StartEmbeddingBackfill(ctx context.Context, request *adminv1.StartEmbeddingBackfillRequest) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetEmbeddingDefinitionVersionId()) == "" || strings.TrimSpace(request.GetIdempotencyKey()) == "" {
		return nil, errors.New("embedding backfill requires scope, definition version, and idempotency key")
	}
	response, err := c.RetrievalMaintenance.StartEmbeddingBackfill(ctx, proto.Clone(request).(*adminv1.StartEmbeddingBackfillRequest))
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "embedding backfill")
}

func (c *AdminClient) StartRetrievalReconciliation(ctx context.Context, request *adminv1.StartRetrievalReconciliationRequest) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetIdempotencyKey()) == "" {
		return nil, errors.New("retrieval reconciliation requires scope and idempotency key")
	}
	response, err := c.RetrievalMaintenance.StartRetrievalReconciliation(ctx, proto.Clone(request).(*adminv1.StartRetrievalReconciliationRequest))
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "reconciliation")
}

func (c *AdminClient) RetryRetrievalMaintenance(ctx context.Context, scope *commonv1.ResourceScope, operationID string) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if scope == nil || strings.TrimSpace(operationID) == "" {
		return nil, errors.New("scope and operation id are required")
	}
	response, err := c.RetrievalMaintenance.RetryRetrievalMaintenanceOperation(ctx, &adminv1.RetryRetrievalMaintenanceOperationRequest{Scope: cloneScope(scope), OperationId: strings.TrimSpace(operationID)})
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "retry")
}

func (c *AdminClient) GetRetrievalMaintenanceOperation(ctx context.Context, scope *commonv1.ResourceScope, operationID string) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if scope == nil || strings.TrimSpace(operationID) == "" {
		return nil, errors.New("scope and operation id are required")
	}
	response, err := c.RetrievalMaintenance.GetRetrievalMaintenanceOperation(ctx, &adminv1.GetRetrievalMaintenanceOperationRequest{Scope: cloneScope(scope), OperationId: strings.TrimSpace(operationID)})
	if err != nil {
		return nil, err
	}
	return requireMaintenanceOperation(response.GetOperation(), "get")
}

func (c *AdminClient) ListAllRetrievalMaintenanceOperations(ctx context.Context, request *adminv1.ListRetrievalMaintenanceOperationsRequest) ([]*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListRetrievalMaintenanceOperationsRequest{})
	return collectPhase3Pages(func(token string) ([]*commonv1.LongRunningOperation, string, error) {
		req := proto.Clone(base).(*adminv1.ListRetrievalMaintenanceOperationsRequest)
		req.PageToken = token
		response, err := c.RetrievalMaintenance.ListRetrievalMaintenanceOperations(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetOperations(), response.GetNextPageToken(), nil
	})
}

// RetrievalMaintenanceWatchOptions bounds transparent stream reconnection.
type RetrievalMaintenanceWatchOptions struct {
	MaximumReconnects int
}

// WatchRetrievalMaintenanceUntilTerminal resumes from opaque server cursors,
// rejects repeated cursors, and returns the terminal operation. The callback is
// invoked once per delivered event and may be nil.
func (c *AdminClient) WatchRetrievalMaintenanceUntilTerminal(ctx context.Context, scope *commonv1.ResourceScope, operationID string, cursor *OperationWatchCursor, options RetrievalMaintenanceWatchOptions, onEvent func(*adminv1.WatchRetrievalMaintenanceOperationResponse) error) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if scope == nil || operationID == "" {
		return nil, errors.New("scope and operation id are required")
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
		if !cursor.ExpiresAt().IsZero() && !time.Now().Before(cursor.ExpiresAt()) {
			return nil, errors.New("operation watch cursor has expired")
		}
		current = value
	}
	seen := map[string]struct{}{}
	reconnects := 0
	for {
		request := retrievalMaintenanceWatchRequest(scope, operationID, current)
		stream, err := c.RetrievalMaintenance.WatchRetrievalMaintenanceOperation(ctx, request)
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
				return nil, errors.New("maintenance watch event is missing an opaque cursor")
			}
			key := string(event.GetCursor().GetToken())
			if _, duplicate := seen[key]; duplicate {
				return nil, errors.New("maintenance watch returned a repeated cursor")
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

func (c *AdminClient) CancelRetrievalMaintenance(ctx context.Context, scope *commonv1.ResourceScope, operationID string) (*commonv1.LongRunningOperation, error) {
	if c == nil || c.RetrievalMaintenance == nil {
		return nil, errors.New("retrieval maintenance client is not configured")
	}
	if scope == nil || operationID == "" {
		return nil, errors.New("scope and operation id are required")
	}
	response, err := c.RetrievalMaintenance.CancelRetrievalMaintenanceOperation(ctx, &adminv1.CancelRetrievalMaintenanceOperationRequest{Scope: cloneScope(scope), OperationId: operationID})
	if err != nil {
		return nil, err
	}
	if response.GetOperation() == nil {
		return nil, fmt.Errorf("cancel retrieval maintenance response is missing operation")
	}
	return response.GetOperation(), nil
}

func retrievalMaintenanceWatchRequest(scope *commonv1.ResourceScope, operationID string, cursor *commonv1.OperationWatchCursor) *adminv1.WatchRetrievalMaintenanceOperationRequest {
	request := &adminv1.WatchRetrievalMaintenanceOperationRequest{Scope: cloneScope(scope), OperationId: operationID}
	if cursor != nil {
		request.Cursor = proto.Clone(cursor).(*commonv1.OperationWatchCursor)
	}
	return request
}

func requireMaintenanceOperation(operation *commonv1.LongRunningOperation, action string) (*commonv1.LongRunningOperation, error) {
	if operation == nil {
		return nil, fmt.Errorf("%s retrieval maintenance response is missing operation", action)
	}
	return operation, nil
}

func retryableWatchError(err error) bool {
	switch status.Code(err) {
	case codes.Unavailable, codes.DeadlineExceeded:
		return true
	default:
		return false
	}
}
