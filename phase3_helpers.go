package mycel

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

// ResourceLifecycle is the typed lifecycle shared by Phase 3 catalog resources.
type ResourceLifecycle string

const (
	ResourceActive     ResourceLifecycle = "ACTIVE"
	ResourceDeprecated ResourceLifecycle = "DEPRECATED"
	ResourceRetired    ResourceLifecycle = "RETIRED"
	ResourceDeleted    ResourceLifecycle = "DELETED"
)

func ParseResourceLifecycle(value commonv1.ResourceLifecycle) (ResourceLifecycle, error) {
	switch value {
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_ACTIVE:
		return ResourceActive, nil
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_DEPRECATED:
		return ResourceDeprecated, nil
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_RETIRED:
		return ResourceRetired, nil
	case commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_DELETED:
		return ResourceDeleted, nil
	default:
		return "", fmt.Errorf("unsupported resource lifecycle %s", value.String())
	}
}

func EmbeddingDefinitionETag(value *adminv1.EmbeddingDefinition) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func EmbeddingDefinitionVersionETag(value *adminv1.EmbeddingDefinitionVersion) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func AnalyzerETag(value *adminv1.Analyzer) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func AnalyzerVersionETag(value *adminv1.AnalyzerVersion) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceEndpointETag(value *adminv1.InferenceEndpoint) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceModelETag(value *adminv1.InferenceCatalogModel) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceCapabilityETag(value *adminv1.InferenceCapability) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferencePriceDefinitionETag(value *adminv1.InferencePriceDefinition) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceCatalogVersionETag(value *adminv1.InferenceCatalogVersion) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceProfileETag(value *adminv1.InferenceProfile) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceProfileVersionETag(value *adminv1.InferenceProfileVersion) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceCredentialETag(value *adminv1.InferenceCredentialMetadata) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceCredentialGrantETag(value *adminv1.InferenceCredentialGrant) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceAuthorizationPolicyETag(value *adminv1.InferenceAuthorizationPolicy) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceBudgetPolicyETag(value *adminv1.InferenceBudgetPolicy) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

func InferenceBudgetPolicyVersionETag(value *adminv1.InferenceBudgetPolicyVersion) OpaqueETag {
	if value == nil {
		return OpaqueETag{}
	}
	return opaqueETagFromServer(value.GetEtag())
}

// EffectiveCapabilities is a complete/incomplete capability snapshot for UX
// gating. The daemon remains authoritative for every operation.
type EffectiveCapabilities struct {
	values   map[string]struct{}
	complete bool
	warnings []string
}

func EffectiveCapabilitiesFromResponse(value *commonv1.GetMyAccessResponse) EffectiveCapabilities {
	out := EffectiveCapabilities{values: map[string]struct{}{}}
	if value == nil {
		return out
	}
	out.complete = value.GetComplete()
	out.warnings = append([]string(nil), value.GetWarnings()...)
	for _, capability := range value.GetEffectiveCapabilities() {
		if normalized := strings.ToLower(strings.TrimSpace(capability)); normalized != "" {
			out.values[normalized] = struct{}{}
		}
	}
	return out
}

func (c EffectiveCapabilities) Has(capability string) bool {
	_, ok := c.values[strings.ToLower(strings.TrimSpace(capability))]
	return ok
}
func (c EffectiveCapabilities) Complete() bool     { return c.complete }
func (c EffectiveCapabilities) Warnings() []string { return append([]string(nil), c.warnings...) }

// SchemaPlanHandle preserves the opaque plan fingerprint and revision needed by
// ApplySchema without allowing callers to synthesize either value.
type SchemaPlanHandle struct {
	domainID     string
	planID       string
	fingerprint  []byte
	baseRevision *commonv1.DomainRevision
}

func SchemaPlanHandleFromProto(plan *adminv1.SchemaPlan) (SchemaPlanHandle, error) {
	if plan == nil || strings.TrimSpace(plan.GetDomainId()) == "" || strings.TrimSpace(plan.GetSchemaPlanId()) == "" || len(plan.GetStructuralFingerprint()) == 0 || plan.GetBaseRevision() == nil {
		return SchemaPlanHandle{}, errors.New("schema plan requires domain, plan id, fingerprint and base revision")
	}
	return SchemaPlanHandle{domainID: plan.GetDomainId(), planID: plan.GetSchemaPlanId(), fingerprint: append([]byte(nil), plan.GetStructuralFingerprint()...), baseRevision: proto.Clone(plan.GetBaseRevision()).(*commonv1.DomainRevision)}, nil
}

func (h SchemaPlanHandle) ApplyRequest(idempotencyKey string) (*adminv1.ApplySchemaRequest, error) {
	if strings.TrimSpace(h.domainID) == "" || strings.TrimSpace(h.planID) == "" || len(h.fingerprint) == 0 || h.baseRevision == nil || strings.TrimSpace(idempotencyKey) == "" {
		return nil, errors.New("valid schema plan handle and idempotency key are required")
	}
	return &adminv1.ApplySchemaRequest{DomainId: h.domainID, SchemaPlanId: h.planID, ExpectedPlanFingerprint: append([]byte(nil), h.fingerprint...), ExpectedBaseRevision: proto.Clone(h.baseRevision).(*commonv1.DomainRevision), IdempotencyKey: strings.TrimSpace(idempotencyKey)}, nil
}

func NewValidateSchemaRequest(domainID, gwl string, baseRevision *commonv1.DomainRevision) (*adminv1.ValidateSchemaRequest, error) {
	if strings.TrimSpace(domainID) == "" || strings.TrimSpace(gwl) == "" {
		return nil, errors.New("domain id and schema source are required")
	}
	request := &adminv1.ValidateSchemaRequest{DomainId: strings.TrimSpace(domainID), Gwl: gwl}
	if baseRevision != nil {
		request.BaseRevision = proto.Clone(baseRevision).(*commonv1.DomainRevision)
	}
	return request, nil
}

func NewPlanSchemaRequest(domainID, gwl string, baseRevision *commonv1.DomainRevision) (*adminv1.PlanSchemaRequest, error) {
	if strings.TrimSpace(domainID) == "" || strings.TrimSpace(gwl) == "" {
		return nil, errors.New("domain id and schema source are required")
	}
	request := &adminv1.PlanSchemaRequest{DomainId: strings.TrimSpace(domainID), Gwl: gwl}
	if baseRevision != nil {
		request.BaseRevision = proto.Clone(baseRevision).(*commonv1.DomainRevision)
	}
	return request, nil
}

// CreateManagedInferenceCredential sends secret material only in the request and
// clears the SDK-owned request copy immediately after the RPC returns.
func (c *AdminClient) CreateManagedInferenceCredential(ctx context.Context, request *adminv1.CreateInferenceCredentialRequest, secret []byte) (*adminv1.CreateInferenceCredentialResponse, error) {
	if c == nil || c.ManagedCredentials == nil {
		return nil, errors.New("managed inference credential client is not configured")
	}
	if request == nil {
		return nil, errors.New("create inference credential request is required")
	}
	if len(request.GetSecretValue()) != 0 {
		return nil, errors.New("credential secret must be supplied through the write-only secret argument")
	}
	cloned := proto.Clone(request).(*adminv1.CreateInferenceCredentialRequest)
	cloned.SecretValue = append([]byte(nil), secret...)
	defer zeroBytes(cloned.SecretValue)
	return c.ManagedCredentials.CreateInferenceCredential(ctx, cloned)
}

func (c *AdminClient) GetManagedInferenceCredential(ctx context.Context, scope *commonv1.ResourceScope, credentialID string) (*adminv1.InferenceCredentialMetadata, error) {
	if c == nil || c.ManagedCredentials == nil {
		return nil, errors.New("managed inference credential client is not configured")
	}
	credentialID = strings.TrimSpace(credentialID)
	if scope == nil || credentialID == "" {
		return nil, errors.New("inference credential scope and id are required")
	}
	if strings.TrimSpace(scope.GetDomainId()) != "" && strings.TrimSpace(scope.GetSpaceId()) == "" {
		return nil, errors.New("domain-scoped inference credentials require a space id")
	}
	response, err := c.ManagedCredentials.GetInferenceCredentialMetadata(ctx, &adminv1.GetInferenceCredentialMetadataRequest{
		Scope:                 proto.Clone(scope).(*commonv1.ResourceScope),
		InferenceCredentialId: credentialID,
	})
	if err != nil {
		return nil, err
	}
	current := response.GetCredential()
	if current == nil || current.GetInferenceCredentialId() != credentialID || current.GetScope() == nil || !proto.Equal(current.GetScope(), scope) {
		return nil, errors.New("inference credential response did not include matching scoped metadata")
	}
	return current, nil
}

func (c *AdminClient) RotateManagedInferenceCredential(ctx context.Context, request *adminv1.RotateInferenceCredentialRequest, secret []byte) (*adminv1.RotateInferenceCredentialResponse, error) {
	if request == nil {
		return nil, errors.New("rotate inference credential request is required")
	}
	if len(request.GetSecretValue()) != 0 {
		return nil, errors.New("credential secret must be supplied through the write-only secret argument")
	}
	if request.GetPrecondition() != nil {
		return nil, errors.New("credential precondition is derived from current server metadata")
	}
	if len(secret) == 0 {
		return nil, errors.New("credential secret is required")
	}
	idempotencyKey := strings.TrimSpace(request.GetIdempotencyKey())
	if idempotencyKey == "" {
		return nil, errors.New("credential rotation idempotency key is required")
	}
	current, err := c.GetManagedInferenceCredential(ctx, request.GetScope(), request.GetInferenceCredentialId())
	if err != nil {
		return nil, err
	}
	precondition, err := managedInferenceCredentialPrecondition(current)
	if err != nil {
		return nil, err
	}
	cloned := proto.Clone(request).(*adminv1.RotateInferenceCredentialRequest)
	cloned.Scope = cloneResourceScope(current.GetScope())
	cloned.InferenceCredentialId = current.GetInferenceCredentialId()
	cloned.Precondition = precondition
	cloned.IdempotencyKey = idempotencyKey
	cloned.SecretValue = append([]byte(nil), secret...)
	defer zeroBytes(cloned.SecretValue)
	return c.ManagedCredentials.RotateInferenceCredential(ctx, cloned)
}

func (c *AdminClient) SetManagedInferenceCredentialStatus(ctx context.Context, request *adminv1.SetInferenceCredentialStatusRequest) (*adminv1.SetInferenceCredentialStatusResponse, error) {
	if request == nil {
		return nil, errors.New("set inference credential status request is required")
	}
	if request.GetPrecondition() != nil {
		return nil, errors.New("credential precondition is derived from current server metadata")
	}
	switch request.GetStatus() {
	case commonv1.InferenceCredentialStatus_INFERENCE_CREDENTIAL_STATUS_ACTIVE,
		commonv1.InferenceCredentialStatus_INFERENCE_CREDENTIAL_STATUS_DISABLED,
		commonv1.InferenceCredentialStatus_INFERENCE_CREDENTIAL_STATUS_REVOKED:
	default:
		return nil, errors.New("unsupported inference credential status")
	}
	reason := strings.TrimSpace(request.GetReason())
	if utf8.RuneCountInString(reason) > 512 {
		return nil, errors.New("inference credential status reason must not exceed 512 characters")
	}
	if request.GetStatus() == commonv1.InferenceCredentialStatus_INFERENCE_CREDENTIAL_STATUS_REVOKED && reason == "" {
		return nil, errors.New("inference credential revocation reason is required")
	}
	idempotencyKey := strings.TrimSpace(request.GetIdempotencyKey())
	if idempotencyKey == "" {
		return nil, errors.New("credential status idempotency key is required")
	}
	current, err := c.GetManagedInferenceCredential(ctx, request.GetScope(), request.GetInferenceCredentialId())
	if err != nil {
		return nil, err
	}
	precondition, err := managedInferenceCredentialPrecondition(current)
	if err != nil {
		return nil, err
	}
	cloned := proto.Clone(request).(*adminv1.SetInferenceCredentialStatusRequest)
	cloned.Scope = cloneResourceScope(current.GetScope())
	cloned.InferenceCredentialId = current.GetInferenceCredentialId()
	cloned.Reason = reason
	cloned.Precondition = precondition
	cloned.IdempotencyKey = idempotencyKey
	return c.ManagedCredentials.SetInferenceCredentialStatus(ctx, cloned)
}

func (c *AdminClient) DeleteManagedInferenceCredential(ctx context.Context, request *adminv1.DeleteInferenceCredentialRequest) (*adminv1.DeleteInferenceCredentialResponse, error) {
	if request == nil {
		return nil, errors.New("delete inference credential request is required")
	}
	if request.GetPrecondition() != nil {
		return nil, errors.New("credential precondition is derived from current server metadata")
	}
	idempotencyKey := strings.TrimSpace(request.GetIdempotencyKey())
	if idempotencyKey == "" {
		return nil, errors.New("credential deletion idempotency key is required")
	}
	current, err := c.GetManagedInferenceCredential(ctx, request.GetScope(), request.GetInferenceCredentialId())
	if err != nil {
		return nil, err
	}
	precondition, err := managedInferenceCredentialPrecondition(current)
	if err != nil {
		return nil, err
	}
	cloned := proto.Clone(request).(*adminv1.DeleteInferenceCredentialRequest)
	cloned.Scope = cloneResourceScope(current.GetScope())
	cloned.InferenceCredentialId = current.GetInferenceCredentialId()
	cloned.Precondition = precondition
	cloned.IdempotencyKey = idempotencyKey
	response, err := c.ManagedCredentials.DeleteInferenceCredential(ctx, cloned)
	if err != nil {
		return nil, err
	}
	if response.GetInferenceCredentialId() != current.GetInferenceCredentialId() || response.GetDeleteTime() == nil {
		return nil, errors.New("delete inference credential response did not include matching identity and delete time")
	}
	return response, nil
}

func managedInferenceCredentialPrecondition(current *adminv1.InferenceCredentialMetadata) (*commonv1.EtagPrecondition, error) {
	precondition := InferenceCredentialETag(current).Precondition()
	if precondition == nil {
		return nil, errors.New("inference credential metadata does not include an etag")
	}
	return precondition, nil
}

func cloneResourceScope(scope *commonv1.ResourceScope) *commonv1.ResourceScope {
	if scope == nil {
		return nil
	}
	return proto.Clone(scope).(*commonv1.ResourceScope)
}

func zeroBytes(value []byte) {
	for index := range value {
		value[index] = 0
	}
}
