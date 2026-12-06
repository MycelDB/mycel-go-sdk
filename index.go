package mycel

import (
	"context"
	"errors"
	"fmt"
	"strings"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

const (
	MinimumHNSWMaximumConnections uint32 = 4
	MaximumHNSWMaximumConnections uint32 = 64
	DefaultHNSWMaximumConnections uint32 = 16
	MinimumHNSWConstructionEffort uint32 = 16
	MaximumHNSWConstructionEffort uint32 = 4_096
	DefaultHNSWConstructionEffort uint32 = 200
)

type HNSWConstructionOptions struct {
	MaximumConnections *uint32
	ConstructionEffort *uint32
}

func (o HNSWConstructionOptions) Proto() (*adminv1.HnswConstructionConfiguration, error) {
	maximumConnections := DefaultHNSWMaximumConnections
	if o.MaximumConnections != nil {
		maximumConnections = *o.MaximumConnections
	}
	constructionEffort := DefaultHNSWConstructionEffort
	if o.ConstructionEffort != nil {
		constructionEffort = *o.ConstructionEffort
	}
	if maximumConnections < MinimumHNSWMaximumConnections || maximumConnections > MaximumHNSWMaximumConnections {
		return nil, fmt.Errorf("HNSW maximum connections must be between %d and %d", MinimumHNSWMaximumConnections, MaximumHNSWMaximumConnections)
	}
	if constructionEffort < MinimumHNSWConstructionEffort || constructionEffort > MaximumHNSWConstructionEffort || constructionEffort < maximumConnections {
		return nil, fmt.Errorf("HNSW construction effort must be between %d and %d and at least maximum connections", MinimumHNSWConstructionEffort, MaximumHNSWConstructionEffort)
	}
	return &adminv1.HnswConstructionConfiguration{MaximumConnections: cloneOptionalUint32(o.MaximumConnections), ConstructionEffort: cloneOptionalUint32(o.ConstructionEffort)}, nil
}

func cloneOptionalUint32(value *uint32) *uint32 {
	if value == nil {
		return nil
	}
	copy := *value
	return &copy
}

func (c *AdminClient) ListAllIndexes(ctx context.Context, request *adminv1.ListIndexesRequest) ([]*adminv1.Index, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListIndexesRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.Index, string, error) {
		req := proto.Clone(base).(*adminv1.ListIndexesRequest)
		req.PageToken = token
		response, err := c.Indexes.ListIndexes(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetIndexes(), response.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllIndexVersions(ctx context.Context, request *adminv1.ListIndexVersionsRequest) ([]*adminv1.IndexVersion, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListIndexVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.IndexVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListIndexVersionsRequest)
		req.PageToken = token
		response, err := c.Indexes.ListIndexVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetIndexVersions(), response.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllIndexUsage(ctx context.Context, request *adminv1.ListIndexUsageRequest) ([]*commonv1.UsageReference, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListIndexUsageRequest{})
	return collectPhase3Pages(func(token string) ([]*commonv1.UsageReference, string, error) {
		req := proto.Clone(base).(*adminv1.ListIndexUsageRequest)
		req.PageToken = token
		response, err := c.Indexes.ListIndexUsage(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetUsage(), response.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllIndexGenerations(ctx context.Context, request *adminv1.ListIndexGenerationsRequest) ([]*adminv1.IndexGeneration, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListIndexGenerationsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.IndexGeneration, string, error) {
		req := proto.Clone(base).(*adminv1.ListIndexGenerationsRequest)
		req.PageToken = token
		response, err := c.Indexes.ListIndexGenerations(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetIndexGenerations(), response.GetNextPageToken(), nil
	})
}

// CreateIndexVersionWithCurrentPrecondition fetches the current parent and
// derives the opaque etag precondition inside the SDK.
func (c *AdminClient) CreateIndexVersionWithCurrentPrecondition(ctx context.Context, request *adminv1.CreateIndexVersionRequest) (*adminv1.CreateIndexVersionResponse, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	if request == nil || request.GetScope() == nil || strings.TrimSpace(request.GetIndexId()) == "" || strings.TrimSpace(request.GetIdempotencyKey()) == "" {
		return nil, errors.New("index version request requires scope, index id, and idempotency key")
	}
	current, err := c.Indexes.GetIndex(ctx, &adminv1.GetIndexRequest{Scope: proto.Clone(request.GetScope()).(*commonv1.ResourceScope), IndexId: request.GetIndexId()})
	if err != nil {
		return nil, err
	}
	if current.GetIndex() == nil || len(current.GetIndex().GetEtag()) == 0 {
		return nil, errors.New("index response is missing etag evidence")
	}
	req := proto.Clone(request).(*adminv1.CreateIndexVersionRequest)
	req.IndexPrecondition = &commonv1.EtagPrecondition{Etag: append([]byte(nil), current.GetIndex().GetEtag()...)}
	return c.Indexes.CreateIndexVersion(ctx, req)
}

func (c *AdminClient) ActivateIndexVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID, idempotencyKey string) (*adminv1.ActivateIndexVersionResponse, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	if scope == nil || strings.TrimSpace(versionID) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("activation requires scope, index version id, and idempotency key")
	}
	current, err := c.currentIndexVersion(ctx, scope, versionID)
	if err != nil {
		return nil, err
	}
	return c.Indexes.ActivateIndexVersion(ctx, &adminv1.ActivateIndexVersionRequest{Scope: cloneScope(scope), IndexVersionId: strings.TrimSpace(versionID), Precondition: etagPrecondition(current.GetEtag()), IdempotencyKey: strings.TrimSpace(idempotencyKey)})
}

func (c *AdminClient) DeprecateIndexVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID, reason, idempotencyKey string) (*adminv1.DeprecateIndexVersionResponse, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	if scope == nil || strings.TrimSpace(versionID) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("deprecation requires scope, index version id, and idempotency key")
	}
	current, err := c.currentIndexVersion(ctx, scope, versionID)
	if err != nil {
		return nil, err
	}
	return c.Indexes.DeprecateIndexVersion(ctx, &adminv1.DeprecateIndexVersionRequest{Scope: cloneScope(scope), IndexVersionId: strings.TrimSpace(versionID), Reason: strings.TrimSpace(reason), Precondition: etagPrecondition(current.GetEtag()), IdempotencyKey: strings.TrimSpace(idempotencyKey)})
}

func (c *AdminClient) ReactivateIndexVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID, idempotencyKey string) (*adminv1.ReactivateIndexVersionResponse, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	if scope == nil || strings.TrimSpace(versionID) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("reactivation requires scope, index version id, and idempotency key")
	}
	current, err := c.currentIndexVersion(ctx, scope, versionID)
	if err != nil {
		return nil, err
	}
	return c.Indexes.ReactivateIndexVersion(ctx, &adminv1.ReactivateIndexVersionRequest{Scope: cloneScope(scope), IndexVersionId: strings.TrimSpace(versionID), Precondition: etagPrecondition(current.GetEtag()), IdempotencyKey: strings.TrimSpace(idempotencyKey)})
}

func (c *AdminClient) RetireIndexVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID, idempotencyKey string) (*adminv1.RetireIndexVersionResponse, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	if scope == nil || strings.TrimSpace(versionID) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("retirement requires scope, index version id, and idempotency key")
	}
	current, err := c.currentIndexVersion(ctx, scope, versionID)
	if err != nil {
		return nil, err
	}
	return c.Indexes.RetireIndexVersion(ctx, &adminv1.RetireIndexVersionRequest{Scope: cloneScope(scope), IndexVersionId: strings.TrimSpace(versionID), Precondition: etagPrecondition(current.GetEtag()), IdempotencyKey: strings.TrimSpace(idempotencyKey)})
}

func (c *AdminClient) DeleteIndex(ctx context.Context, scope *commonv1.ResourceScope, indexID, idempotencyKey string) (*adminv1.DeleteIndexResponse, error) {
	if c == nil || c.Indexes == nil {
		return nil, errors.New("index client is not configured")
	}
	if scope == nil || strings.TrimSpace(indexID) == "" || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("deletion requires scope, index id, and idempotency key")
	}
	current, err := c.Indexes.GetIndex(ctx, &adminv1.GetIndexRequest{Scope: cloneScope(scope), IndexId: strings.TrimSpace(indexID)})
	if err != nil {
		return nil, err
	}
	if current.GetIndex() == nil || len(current.GetIndex().GetEtag()) == 0 {
		return nil, errors.New("index response is missing etag evidence")
	}
	return c.Indexes.DeleteIndex(ctx, &adminv1.DeleteIndexRequest{Scope: cloneScope(scope), IndexId: strings.TrimSpace(indexID), Precondition: etagPrecondition(current.GetIndex().GetEtag()), IdempotencyKey: strings.TrimSpace(idempotencyKey)})
}

func (c *AdminClient) currentIndexVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID string) (*adminv1.IndexVersion, error) {
	if scope == nil || strings.TrimSpace(versionID) == "" {
		return nil, errors.New("scope and index version id are required")
	}
	response, err := c.Indexes.GetIndexVersion(ctx, &adminv1.GetIndexVersionRequest{Scope: cloneScope(scope), IndexVersionId: strings.TrimSpace(versionID)})
	if err != nil {
		return nil, err
	}
	if response.GetIndexVersion() == nil || len(response.GetIndexVersion().GetEtag()) == 0 {
		return nil, errors.New("index version response is missing etag evidence")
	}
	return response.GetIndexVersion(), nil
}

func cloneScope(scope *commonv1.ResourceScope) *commonv1.ResourceScope {
	if scope == nil {
		return nil
	}
	return proto.Clone(scope).(*commonv1.ResourceScope)
}

func etagPrecondition(etag []byte) *commonv1.EtagPrecondition {
	return &commonv1.EtagPrecondition{Etag: append([]byte(nil), etag...)}
}
