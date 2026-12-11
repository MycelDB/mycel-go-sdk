package mycel

import (
	"context"
	"errors"
	"strings"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

// CreateManagedInferenceEndpoint creates a replacement endpoint and its initial
// immutable catalog version.
func (c *AdminClient) CreateManagedInferenceEndpoint(ctx context.Context, request *adminv1.CreateInferenceEndpointRequest) (*adminv1.CreateInferenceEndpointResponse, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	if request == nil {
		return nil, errors.New("create inference endpoint request is required")
	}
	return c.InferenceCatalog.CreateInferenceEndpoint(ctx, proto.Clone(request).(*adminv1.CreateInferenceEndpointRequest))
}

func (c *AdminClient) CreateManagedInferenceModel(ctx context.Context, request *adminv1.CreateInferenceModelRequest) (*adminv1.CreateInferenceModelResponse, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	if request == nil {
		return nil, errors.New("create inference model request is required")
	}
	return c.InferenceCatalog.CreateInferenceModel(ctx, proto.Clone(request).(*adminv1.CreateInferenceModelRequest))
}

func (c *AdminClient) CreateManagedInferenceCapability(ctx context.Context, request *adminv1.CreateInferenceCapabilityRequest) (*adminv1.CreateInferenceCapabilityResponse, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	if request == nil {
		return nil, errors.New("create inference capability request is required")
	}
	return c.InferenceCatalog.CreateInferenceCapability(ctx, proto.Clone(request).(*adminv1.CreateInferenceCapabilityRequest))
}

func (c *AdminClient) CreateManagedInferencePriceDefinition(ctx context.Context, request *adminv1.CreateInferencePriceDefinitionRequest) (*adminv1.CreateInferencePriceDefinitionResponse, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	if request == nil {
		return nil, errors.New("create inference price definition request is required")
	}
	return c.InferenceCatalog.CreateInferencePriceDefinition(ctx, proto.Clone(request).(*adminv1.CreateInferencePriceDefinitionRequest))
}

func (c *AdminClient) GetManagedInferenceCatalogVersion(ctx context.Context, scope *commonv1.ResourceScope, versionID string) (*adminv1.InferenceCatalogVersion, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	versionID = strings.TrimSpace(versionID)
	if err := validateManagedInferenceCatalogScope(scope); err != nil {
		return nil, err
	}
	if versionID == "" {
		return nil, errors.New("inference catalog version id is required")
	}
	response, err := c.InferenceCatalog.GetInferenceCatalogVersion(ctx, &adminv1.GetInferenceCatalogVersionRequest{
		Scope:                     cloneResourceScope(scope),
		InferenceCatalogVersionId: versionID,
	})
	if err != nil {
		return nil, err
	}
	version := response.GetInferenceCatalogVersion()
	if version == nil || version.GetInferenceCatalogVersionId() != versionID || version.GetScope() == nil || !proto.Equal(version.GetScope(), scope) {
		return nil, errors.New("inference catalog version response did not include matching scoped metadata")
	}
	return version, nil
}

// CreateManagedInferenceCatalogVersion rejects caller-supplied optimistic
// evidence, reads the current root resource, and derives the precondition from
// that server response.
func (c *AdminClient) CreateManagedInferenceCatalogVersion(ctx context.Context, request *adminv1.CreateInferenceCatalogVersionRequest) (*adminv1.CreateInferenceCatalogVersionResponse, error) {
	if request == nil {
		return nil, errors.New("create inference catalog version request is required")
	}
	if request.GetResourcePrecondition() != nil {
		return nil, errors.New("inference catalog resource precondition is derived from current server metadata")
	}
	idempotencyKey := strings.TrimSpace(request.GetIdempotencyKey())
	if idempotencyKey == "" {
		return nil, errors.New("inference catalog version idempotency key is required")
	}
	current, err := c.getManagedInferenceCatalogResource(ctx, request.GetScope(), request.GetResourceKind(), request.GetResourceId())
	if err != nil {
		return nil, err
	}
	precondition := current.etag.Precondition()
	if precondition == nil {
		return nil, errors.New("inference catalog resource does not include an etag")
	}
	cloned := proto.Clone(request).(*adminv1.CreateInferenceCatalogVersionRequest)
	cloned.Scope = cloneResourceScope(current.scope)
	cloned.ResourceId = current.id
	cloned.ResourcePrecondition = precondition
	cloned.IdempotencyKey = idempotencyKey
	return c.InferenceCatalog.CreateInferenceCatalogVersion(ctx, cloned)
}

func (c *AdminClient) ActivateManagedInferenceCatalogVersion(ctx context.Context, request *adminv1.ActivateInferenceCatalogVersionRequest) (*adminv1.ActivateInferenceCatalogVersionResponse, error) {
	if request == nil {
		return nil, errors.New("activate inference catalog version request is required")
	}
	if request.GetPrecondition() != nil {
		return nil, errors.New("inference catalog version precondition is derived from current server metadata")
	}
	idempotencyKey := strings.TrimSpace(request.GetIdempotencyKey())
	if idempotencyKey == "" {
		return nil, errors.New("inference catalog activation idempotency key is required")
	}
	current, err := c.GetManagedInferenceCatalogVersion(ctx, request.GetScope(), request.GetInferenceCatalogVersionId())
	if err != nil {
		return nil, err
	}
	precondition := InferenceCatalogVersionETag(current).Precondition()
	if precondition == nil {
		return nil, errors.New("inference catalog version does not include an etag")
	}
	cloned := proto.Clone(request).(*adminv1.ActivateInferenceCatalogVersionRequest)
	cloned.Scope = cloneResourceScope(current.GetScope())
	cloned.InferenceCatalogVersionId = current.GetInferenceCatalogVersionId()
	cloned.Precondition = precondition
	cloned.IdempotencyKey = idempotencyKey
	return c.InferenceCatalog.ActivateInferenceCatalogVersion(ctx, cloned)
}

func (c *AdminClient) RetireManagedInferenceCatalogVersion(ctx context.Context, request *adminv1.RetireInferenceCatalogVersionRequest) (*adminv1.RetireInferenceCatalogVersionResponse, error) {
	if request == nil {
		return nil, errors.New("retire inference catalog version request is required")
	}
	if request.GetPrecondition() != nil {
		return nil, errors.New("inference catalog version precondition is derived from current server metadata")
	}
	idempotencyKey := strings.TrimSpace(request.GetIdempotencyKey())
	if idempotencyKey == "" {
		return nil, errors.New("inference catalog retirement idempotency key is required")
	}
	current, err := c.GetManagedInferenceCatalogVersion(ctx, request.GetScope(), request.GetInferenceCatalogVersionId())
	if err != nil {
		return nil, err
	}
	precondition := InferenceCatalogVersionETag(current).Precondition()
	if precondition == nil {
		return nil, errors.New("inference catalog version does not include an etag")
	}
	cloned := proto.Clone(request).(*adminv1.RetireInferenceCatalogVersionRequest)
	cloned.Scope = cloneResourceScope(current.GetScope())
	cloned.InferenceCatalogVersionId = current.GetInferenceCatalogVersionId()
	cloned.Precondition = precondition
	cloned.IdempotencyKey = idempotencyKey
	return c.InferenceCatalog.RetireInferenceCatalogVersion(ctx, cloned)
}

type managedInferenceCatalogResource struct {
	id    string
	scope *commonv1.ResourceScope
	etag  OpaqueETag
}

func (c *AdminClient) getManagedInferenceCatalogResource(ctx context.Context, scope *commonv1.ResourceScope, kind adminv1.InferenceCatalogResourceKind, resourceID string) (managedInferenceCatalogResource, error) {
	if c == nil || c.InferenceCatalog == nil {
		return managedInferenceCatalogResource{}, errors.New("inference catalog client is not configured")
	}
	if err := validateManagedInferenceCatalogScope(scope); err != nil {
		return managedInferenceCatalogResource{}, err
	}
	resourceID = strings.TrimSpace(resourceID)
	if resourceID == "" {
		return managedInferenceCatalogResource{}, errors.New("inference catalog resource id is required")
	}
	current := managedInferenceCatalogResource{id: resourceID, scope: scope}
	switch kind {
	case adminv1.InferenceCatalogResourceKind_INFERENCE_CATALOG_RESOURCE_KIND_ENDPOINT:
		response, err := c.InferenceCatalog.GetInferenceEndpoint(ctx, &adminv1.GetInferenceEndpointRequest{Scope: cloneResourceScope(scope), InferenceEndpointId: resourceID})
		if err != nil {
			return managedInferenceCatalogResource{}, err
		}
		resource := response.GetInferenceEndpoint()
		if resource == nil || resource.GetInferenceEndpointId() != resourceID || resource.GetScope() == nil || !proto.Equal(resource.GetScope(), scope) {
			return managedInferenceCatalogResource{}, errors.New("inference endpoint response did not include matching scoped metadata")
		}
		current.scope, current.etag = resource.GetScope(), InferenceEndpointETag(resource)
	case adminv1.InferenceCatalogResourceKind_INFERENCE_CATALOG_RESOURCE_KIND_MODEL:
		response, err := c.InferenceCatalog.GetInferenceModel(ctx, &adminv1.GetInferenceModelRequest{Scope: cloneResourceScope(scope), InferenceModelId: resourceID})
		if err != nil {
			return managedInferenceCatalogResource{}, err
		}
		resource := response.GetInferenceModel()
		if resource == nil || resource.GetInferenceModelId() != resourceID || resource.GetScope() == nil || !proto.Equal(resource.GetScope(), scope) {
			return managedInferenceCatalogResource{}, errors.New("inference model response did not include matching scoped metadata")
		}
		current.scope, current.etag = resource.GetScope(), InferenceModelETag(resource)
	case adminv1.InferenceCatalogResourceKind_INFERENCE_CATALOG_RESOURCE_KIND_CAPABILITY:
		response, err := c.InferenceCatalog.GetInferenceCapability(ctx, &adminv1.GetInferenceCapabilityRequest{Scope: cloneResourceScope(scope), InferenceCapabilityId: resourceID})
		if err != nil {
			return managedInferenceCatalogResource{}, err
		}
		resource := response.GetInferenceCapability()
		if resource == nil || resource.GetInferenceCapabilityId() != resourceID || resource.GetScope() == nil || !proto.Equal(resource.GetScope(), scope) {
			return managedInferenceCatalogResource{}, errors.New("inference capability response did not include matching scoped metadata")
		}
		current.scope, current.etag = resource.GetScope(), InferenceCapabilityETag(resource)
	case adminv1.InferenceCatalogResourceKind_INFERENCE_CATALOG_RESOURCE_KIND_PRICE_DEFINITION:
		response, err := c.InferenceCatalog.GetInferencePriceDefinition(ctx, &adminv1.GetInferencePriceDefinitionRequest{Scope: cloneResourceScope(scope), InferencePriceDefinitionId: resourceID})
		if err != nil {
			return managedInferenceCatalogResource{}, err
		}
		resource := response.GetInferencePriceDefinition()
		if resource == nil || resource.GetInferencePriceDefinitionId() != resourceID || resource.GetScope() == nil || !proto.Equal(resource.GetScope(), scope) {
			return managedInferenceCatalogResource{}, errors.New("inference price definition response did not include matching scoped metadata")
		}
		current.scope, current.etag = resource.GetScope(), InferencePriceDefinitionETag(resource)
	default:
		return managedInferenceCatalogResource{}, errors.New("unsupported inference catalog resource kind")
	}
	return current, nil
}

func validateManagedInferenceCatalogScope(scope *commonv1.ResourceScope) error {
	if scope == nil {
		return errors.New("inference catalog scope is required")
	}
	if strings.TrimSpace(scope.GetDomainId()) != "" && strings.TrimSpace(scope.GetSpaceId()) == "" {
		return errors.New("domain-scoped inference catalog resources require a space id")
	}
	return nil
}
