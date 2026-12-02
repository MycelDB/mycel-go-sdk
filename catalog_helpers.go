package mycel

import (
	"context"
	"fmt"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
)

// OpaqueETag is an optimistic-concurrency token. Callers may retain and return
// it but must not parse, synthesize, compare, or order its contents.
type OpaqueETag struct {
	value []byte
}

func NewOpaqueETag(value []byte) OpaqueETag {
	return OpaqueETag{value: append([]byte(nil), value...)}
}

func (e OpaqueETag) Bytes() []byte { return append([]byte(nil), e.value...) }
func (e OpaqueETag) IsZero() bool  { return len(e.value) == 0 }

func (e OpaqueETag) Precondition() *commonv1.EtagPrecondition {
	if e.IsZero() {
		return nil
	}
	return &commonv1.EtagPrecondition{Etag: e.Bytes()}
}

func EmbeddingTypeETag(value *adminv1.EmbeddingType) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return NewOpaqueETag(value.GetEtag())
}

// EmbeddingTypeLifecycle is the typed public lifecycle used by catalog helpers.
type EmbeddingTypeLifecycle string

const (
	EmbeddingTypeActive     EmbeddingTypeLifecycle = "ACTIVE"
	EmbeddingTypeDeprecated EmbeddingTypeLifecycle = "DEPRECATED"
	EmbeddingTypeRetired    EmbeddingTypeLifecycle = "RETIRED"
	EmbeddingTypeDeleted    EmbeddingTypeLifecycle = "DELETED"
)

func ParseEmbeddingTypeLifecycle(value commonv1.ResourceLifecycle) (EmbeddingTypeLifecycle, error) {
	switch value {
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_ACTIVE:
		return EmbeddingTypeActive, nil
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_DEPRECATED:
		return EmbeddingTypeDeprecated, nil
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_RETIRED:
		return EmbeddingTypeRetired, nil
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_DELETED:
		return EmbeddingTypeDeleted, nil
	default:
		return "", fmt.Errorf("unsupported embedding type lifecycle %s", value.String())
	}
}

// ListAllEmbeddingTypes follows bounded server pagination until completion.
func (c *AdminClient) ListAllEmbeddingTypes(ctx context.Context, request *adminv1.ListEmbeddingTypesRequest) ([]*adminv1.EmbeddingType, error) {
	if c == nil || c.EmbeddingTypes == nil {
		return nil, fmt.Errorf("embedding type client is not configured")
	}
	if request == nil {
		request = &adminv1.ListEmbeddingTypesRequest{}
	} else {
		request = &adminv1.ListEmbeddingTypesRequest{PageSize: request.GetPageSize(), PageToken: request.GetPageToken(), Lifecycle: append([]commonv1.ResourceLifecycle(nil), request.GetLifecycle()...), IncludeDeleted: request.GetIncludeDeleted()}
	}
	var items []*adminv1.EmbeddingType
	for {
		response, err := c.EmbeddingTypes.ListEmbeddingTypes(ctx, request)
		if err != nil {
			return nil, err
		}
		items = append(items, response.GetEmbeddingTypes()...)
		if response.GetNextPageToken() == "" {
			return items, nil
		}
		request.PageToken = response.GetNextPageToken()
	}
}
