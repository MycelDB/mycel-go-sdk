package mycel

import (
	"context"
	"errors"
	"reflect"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

func collectPhase3Pages[T any](fetch func(string) ([]*T, string, error)) ([]*T, error) {
	var items []*T
	token := ""
	seen := map[string]struct{}{}
	for {
		page, next, err := fetch(token)
		if err != nil {
			return nil, err
		}
		items = append(items, page...)
		if next == "" {
			return items, nil
		}
		if _, exists := seen[next]; exists {
			return nil, errors.New("pagination returned a repeated page token")
		}
		seen[next] = struct{}{}
		token = next
	}
}

func cloneRequest[T proto.Message](request T, fallback T) T {
	if reflect.ValueOf(request).IsNil() {
		return fallback
	}
	return proto.Clone(request).(T)
}

func (c *AdminClient) ListAllEmbeddingTypeUsageClaims(ctx context.Context, request *adminv1.ListEmbeddingTypeUsageClaimsRequest) ([]*adminv1.EmbeddingTypeUsageClaim, error) {
	if c == nil || c.EmbeddingTypes == nil {
		return nil, errors.New("embedding type client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListEmbeddingTypeUsageClaimsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.EmbeddingTypeUsageClaim, string, error) {
		req := proto.Clone(base).(*adminv1.ListEmbeddingTypeUsageClaimsRequest)
		req.PageToken = token
		res, err := c.EmbeddingTypes.ListEmbeddingTypeUsageClaims(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetUsageClaims(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllEmbeddingDefinitions(ctx context.Context, request *adminv1.ListEmbeddingDefinitionsRequest) ([]*adminv1.EmbeddingDefinition, error) {
	if c == nil || c.EmbeddingDefinitions == nil {
		return nil, errors.New("embedding definition client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListEmbeddingDefinitionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.EmbeddingDefinition, string, error) {
		req := proto.Clone(base).(*adminv1.ListEmbeddingDefinitionsRequest)
		req.PageToken = token
		res, err := c.EmbeddingDefinitions.ListEmbeddingDefinitions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetEmbeddingDefinitions(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllEmbeddingDefinitionVersions(ctx context.Context, request *adminv1.ListEmbeddingDefinitionVersionsRequest) ([]*adminv1.EmbeddingDefinitionVersion, error) {
	if c == nil || c.EmbeddingDefinitions == nil {
		return nil, errors.New("embedding definition client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListEmbeddingDefinitionVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.EmbeddingDefinitionVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListEmbeddingDefinitionVersionsRequest)
		req.PageToken = token
		res, err := c.EmbeddingDefinitions.ListEmbeddingDefinitionVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetEmbeddingDefinitionVersions(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllEmbeddingDefinitionUsage(ctx context.Context, request *adminv1.ListEmbeddingDefinitionUsageRequest) ([]*commonv1.UsageReference, error) {
	if c == nil || c.EmbeddingDefinitions == nil {
		return nil, errors.New("embedding definition client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListEmbeddingDefinitionUsageRequest{})
	return collectPhase3Pages(func(token string) ([]*commonv1.UsageReference, string, error) {
		req := proto.Clone(base).(*adminv1.ListEmbeddingDefinitionUsageRequest)
		req.PageToken = token
		res, err := c.EmbeddingDefinitions.ListEmbeddingDefinitionUsage(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetUsage(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllAnalyzers(ctx context.Context, request *adminv1.ListAnalyzersRequest) ([]*adminv1.Analyzer, error) {
	if c == nil || c.Analyzers == nil {
		return nil, errors.New("analyzer client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListAnalyzersRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.Analyzer, string, error) {
		req := proto.Clone(base).(*adminv1.ListAnalyzersRequest)
		req.PageToken = token
		res, err := c.Analyzers.ListAnalyzers(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetAnalyzers(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllAnalyzerVersions(ctx context.Context, request *adminv1.ListAnalyzerVersionsRequest) ([]*adminv1.AnalyzerVersion, error) {
	if c == nil || c.Analyzers == nil {
		return nil, errors.New("analyzer client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListAnalyzerVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.AnalyzerVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListAnalyzerVersionsRequest)
		req.PageToken = token
		res, err := c.Analyzers.ListAnalyzerVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetAnalyzerVersions(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllAnalyzerUsage(ctx context.Context, request *adminv1.ListAnalyzerUsageRequest) ([]*commonv1.UsageReference, error) {
	if c == nil || c.Analyzers == nil {
		return nil, errors.New("analyzer client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListAnalyzerUsageRequest{})
	return collectPhase3Pages(func(token string) ([]*commonv1.UsageReference, string, error) {
		req := proto.Clone(base).(*adminv1.ListAnalyzerUsageRequest)
		req.PageToken = token
		res, err := c.Analyzers.ListAnalyzerUsage(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetUsage(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceEndpoints(ctx context.Context, request *adminv1.ListInferenceEndpointsRequest) ([]*adminv1.InferenceEndpoint, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceEndpointsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceEndpoint, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceEndpointsRequest)
		req.PageToken = token
		res, err := c.InferenceCatalog.ListInferenceEndpoints(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceEndpoints(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceModels(ctx context.Context, request *adminv1.ListInferenceModelsRequest) ([]*adminv1.InferenceCatalogModel, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceModelsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceCatalogModel, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceModelsRequest)
		req.PageToken = token
		res, err := c.InferenceCatalog.ListInferenceModels(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceModels(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceCapabilities(ctx context.Context, request *adminv1.ListInferenceCapabilitiesRequest) ([]*adminv1.InferenceCapability, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceCapabilitiesRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceCapability, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceCapabilitiesRequest)
		req.PageToken = token
		res, err := c.InferenceCatalog.ListInferenceCapabilities(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceCapabilities(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferencePriceDefinitions(ctx context.Context, request *adminv1.ListInferencePriceDefinitionsRequest) ([]*adminv1.InferencePriceDefinition, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferencePriceDefinitionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferencePriceDefinition, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferencePriceDefinitionsRequest)
		req.PageToken = token
		res, err := c.InferenceCatalog.ListInferencePriceDefinitions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferencePriceDefinitions(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceCatalogVersions(ctx context.Context, request *adminv1.ListInferenceCatalogVersionsRequest) ([]*adminv1.InferenceCatalogVersion, error) {
	if c == nil || c.InferenceCatalog == nil {
		return nil, errors.New("inference catalog client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceCatalogVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceCatalogVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceCatalogVersionsRequest)
		req.PageToken = token
		res, err := c.InferenceCatalog.ListInferenceCatalogVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceCatalogVersions(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllManagedInferenceProfiles(ctx context.Context, request *adminv1.ListInferenceProfilesRequest) ([]*adminv1.InferenceProfile, error) {
	if c == nil || c.ManagedProfiles == nil {
		return nil, errors.New("managed inference profile client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceProfilesRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceProfile, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceProfilesRequest)
		req.PageToken = token
		res, err := c.ManagedProfiles.ListInferenceProfiles(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceProfiles(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllManagedInferenceProfileVersions(ctx context.Context, request *adminv1.ListInferenceProfileVersionsRequest) ([]*adminv1.InferenceProfileVersion, error) {
	if c == nil || c.ManagedProfiles == nil {
		return nil, errors.New("managed inference profile client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceProfileVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceProfileVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceProfileVersionsRequest)
		req.PageToken = token
		res, err := c.ManagedProfiles.ListInferenceProfileVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceProfileVersions(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllManagedInferenceCredentials(ctx context.Context, request *adminv1.ListInferenceCredentialsRequest) ([]*adminv1.InferenceCredentialMetadata, error) {
	if c == nil || c.ManagedCredentials == nil {
		return nil, errors.New("managed inference credential client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceCredentialsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceCredentialMetadata, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceCredentialsRequest)
		req.PageToken = token
		res, err := c.ManagedCredentials.ListInferenceCredentials(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetCredentials(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceCredentialGrants(ctx context.Context, request *adminv1.ListInferenceCredentialGrantsRequest) ([]*adminv1.InferenceCredentialGrant, error) {
	if c == nil || c.InferenceAuthorization == nil {
		return nil, errors.New("inference authorization client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceCredentialGrantsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceCredentialGrant, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceCredentialGrantsRequest)
		req.PageToken = token
		res, err := c.InferenceAuthorization.ListInferenceCredentialGrants(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetGrants(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceAuthorizationPolicies(ctx context.Context, request *adminv1.ListInferenceAuthorizationPoliciesRequest) ([]*adminv1.InferenceAuthorizationPolicy, error) {
	if c == nil || c.InferenceAuthorization == nil {
		return nil, errors.New("inference authorization client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceAuthorizationPoliciesRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceAuthorizationPolicy, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceAuthorizationPoliciesRequest)
		req.PageToken = token
		res, err := c.InferenceAuthorization.ListInferenceAuthorizationPolicies(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetPolicies(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceBudgetPolicies(ctx context.Context, request *adminv1.ListInferenceBudgetPoliciesRequest) ([]*adminv1.InferenceBudgetPolicy, error) {
	if c == nil || c.InferenceBudgets == nil {
		return nil, errors.New("inference budget client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceBudgetPoliciesRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceBudgetPolicy, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceBudgetPoliciesRequest)
		req.PageToken = token
		res, err := c.InferenceBudgets.ListInferenceBudgetPolicies(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceBudgetPolicies(), res.GetNextPageToken(), nil
	})
}

func (c *AdminClient) ListAllInferenceBudgetPolicyVersions(ctx context.Context, request *adminv1.ListInferenceBudgetPolicyVersionsRequest) ([]*adminv1.InferenceBudgetPolicyVersion, error) {
	if c == nil || c.InferenceBudgets == nil {
		return nil, errors.New("inference budget client is not configured")
	}
	base := cloneRequest(request, &adminv1.ListInferenceBudgetPolicyVersionsRequest{})
	return collectPhase3Pages(func(token string) ([]*adminv1.InferenceBudgetPolicyVersion, string, error) {
		req := proto.Clone(base).(*adminv1.ListInferenceBudgetPolicyVersionsRequest)
		req.PageToken = token
		res, err := c.InferenceBudgets.ListInferenceBudgetPolicyVersions(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return res.GetInferenceBudgetPolicyVersions(), res.GetNextPageToken(), nil
	})
}
