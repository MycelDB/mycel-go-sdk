package mycel

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// DomainRevision is the SDK's opaque/string-safe representation of a committed
// consistency-domain transaction revision. It is never a Raft log index.
type DomainRevision struct {
	ConsistencyDomainID string
	value               string
}

func NewDomainRevision(consistencyDomainID, revision string) (DomainRevision, error) {
	consistencyDomainID = strings.TrimSpace(consistencyDomainID)
	revision = strings.TrimSpace(revision)
	parsed, err := strconv.ParseUint(revision, 10, 64)
	if consistencyDomainID == "" || err != nil || parsed == 0 {
		return DomainRevision{}, errors.New("domain revision requires a domain and nonzero unsigned decimal revision")
	}
	return DomainRevision{ConsistencyDomainID: consistencyDomainID, value: revision}, nil
}

func DomainRevisionFromProto(value *commonv1.DomainRevision) (DomainRevision, error) {
	if value == nil {
		return DomainRevision{}, errors.New("domain revision is required")
	}
	return NewDomainRevision(value.GetConsistencyDomainId(), strconv.FormatUint(value.GetRevision(), 10))
}

func (r DomainRevision) String() string { return r.value }

func (r DomainRevision) Proto() (*commonv1.DomainRevision, error) {
	parsed, err := strconv.ParseUint(r.value, 10, 64)
	if strings.TrimSpace(r.ConsistencyDomainID) == "" || err != nil || parsed == 0 {
		return nil, errors.New("invalid domain revision")
	}
	return &commonv1.DomainRevision{ConsistencyDomainId: r.ConsistencyDomainID, Revision: parsed}, nil
}

func LatestReadContext() *commonv1.ReadContext {
	return &commonv1.ReadContext{Selector: &commonv1.ReadContext_Latest{Latest: &emptypb.Empty{}}}
}

func ExactReadContext(revision DomainRevision) (*commonv1.ReadContext, error) {
	value, err := revision.Proto()
	if err != nil {
		return nil, err
	}
	return &commonv1.ReadContext{Selector: &commonv1.ReadContext_ExactRevision{ExactRevision: value}}, nil
}

func MinimumReadContext(revision DomainRevision) (*commonv1.ReadContext, error) {
	value, err := revision.Proto()
	if err != nil {
		return nil, err
	}
	return &commonv1.ReadContext{Selector: &commonv1.ReadContext_MinimumRevision{MinimumRevision: value}}, nil
}

func ReadOnlyTransactionContext(transactionID string) (*commonv1.ReadContext, error) {
	transactionID = strings.TrimSpace(transactionID)
	if transactionID == "" {
		return nil, errors.New("read-only transaction id is required")
	}
	return &commonv1.ReadContext{Selector: &commonv1.ReadContext_ReadOnlyTransactionId{ReadOnlyTransactionId: transactionID}}, nil
}

// OpaqueSecurityEvidence preserves server-authenticated authorization bytes
// without exposing construction, parsing, or ordering operations.
type OpaqueSecurityEvidence struct{ value []byte }

func SecurityEvidenceFromProto(evidence *commonv1.ReadSecurityEvidence) (OpaqueSecurityEvidence, bool) {
	if evidence == nil || len(evidence.GetAuthorizationRevision()) == 0 {
		return OpaqueSecurityEvidence{}, false
	}
	return OpaqueSecurityEvidence{value: append([]byte(nil), evidence.GetAuthorizationRevision()...)}, true
}

func (e OpaqueSecurityEvidence) Bytes() []byte { return append([]byte(nil), e.value...) }

// OpaqueAuthorizationRevision returns a transport-safe diagnostic encoding.
// Prefer SecurityEvidenceFromProto when evidence must be retransmitted.
func OpaqueAuthorizationRevision(evidence *commonv1.ReadSecurityEvidence) string {
	if evidence == nil || len(evidence.GetAuthorizationRevision()) == 0 {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(evidence.GetAuthorizationRevision())
}

type StructuredDomainRevision struct {
	ConsistencyDomainID string
	Revision            string
}

type StructuredRetrievalErrorDetail struct {
	RequestedCoverage  commonv1.IndexCoveragePolicy
	RequestedAccuracy  commonv1.AccuracyPolicy
	IndexID            string
	IndexVersionID     string
	RequestedRevision  *StructuredDomainRevision
	SearchableRevision *StructuredDomainRevision
	DurableRevision    *StructuredDomainRevision
	AttemptedFallback  commonv1.RetrievalFallback
}

type StructuredLimitErrorDetail struct {
	LimitName      string
	Requested      string
	EffectiveLimit string
	Unit           string
}

type StructuredInferenceErrorDetail struct {
	InferenceProfileVersionID    string
	InferenceAttemptID           string
	EndpointVersionID            string
	ModelVersionID               string
	ProviderEffectMayHaveStarted bool
}

// StructuredError is the stable expected-error shape used by SDK callers.
// Numeric revision and limit evidence is projected as decimal strings so it is
// safe to forward through JavaScript or JSON without precision loss.
type StructuredError struct {
	Code             string
	Reason           string
	Domain           string
	RetryDisposition commonv1.RetryDisposition
	Metadata         map[string]string
	Revision         *StructuredDomainRevision
	ResourceType     string
	ResourceID       string
	Retrieval        *StructuredRetrievalErrorDetail
	Limit            *StructuredLimitErrorDetail
	Inference        *StructuredInferenceErrorDetail
}

func ParseStructuredError(err error) (StructuredError, bool) {
	st, ok := status.FromError(err)
	if !ok {
		return StructuredError{}, false
	}
	out := StructuredError{Code: st.Code().String()}
	for _, detail := range st.Details() {
		switch value := detail.(type) {
		case *errdetails.ErrorInfo:
			out.Reason = value.GetReason()
			out.Domain = value.GetDomain()
			out.Metadata = value.GetMetadata()
		case *commonv1.MycelErrorDetail:
			if out.Reason == "" {
				out.Reason = value.GetReason()
			}
			out.RetryDisposition = value.GetRetryDisposition()
			if out.Metadata == nil {
				out.Metadata = value.GetMetadata()
			}
			out.ResourceType = value.GetResourceType()
			out.ResourceID = value.GetResourceId()
			out.Revision = structuredDomainRevision(value.GetRevision())
			if detail := value.GetRetrieval(); detail != nil {
				out.Retrieval = &StructuredRetrievalErrorDetail{
					RequestedCoverage:  detail.GetRequestedCoverage(),
					RequestedAccuracy:  detail.GetRequestedAccuracy(),
					IndexID:            detail.GetIndexId(),
					IndexVersionID:     detail.GetIndexVersionId(),
					RequestedRevision:  structuredDomainRevision(detail.GetRequestedRevision()),
					SearchableRevision: structuredDomainRevision(detail.GetSearchableRevision()),
					DurableRevision:    structuredDomainRevision(detail.GetDurableRevision()),
					AttemptedFallback:  detail.GetAttemptedFallback(),
				}
			}
			if detail := value.GetLimit(); detail != nil {
				out.Limit = &StructuredLimitErrorDetail{
					LimitName:      detail.GetLimitName(),
					Requested:      strconv.FormatUint(detail.GetRequested(), 10),
					EffectiveLimit: strconv.FormatUint(detail.GetEffectiveLimit(), 10),
					Unit:           detail.GetUnit(),
				}
			}
			if detail := value.GetInference(); detail != nil {
				out.Inference = &StructuredInferenceErrorDetail{
					InferenceProfileVersionID:    detail.GetInferenceProfileVersionId(),
					InferenceAttemptID:           detail.GetInferenceAttemptId(),
					EndpointVersionID:            detail.GetEndpointVersionId(),
					ModelVersionID:               detail.GetModelVersionId(),
					ProviderEffectMayHaveStarted: detail.GetProviderEffectMayHaveStarted(),
				}
			}
		}
	}
	return out, out.Reason != ""
}

func structuredDomainRevision(value *commonv1.DomainRevision) *StructuredDomainRevision {
	if value == nil {
		return nil
	}
	return &StructuredDomainRevision{
		ConsistencyDomainID: value.GetConsistencyDomainId(),
		Revision:            strconv.FormatUint(value.GetRevision(), 10),
	}
}

func (c *Client) GetServerCompatibility(ctx context.Context) (*commonv1.ServerCompatibility, error) {
	if c == nil || c.Auth == nil {
		return nil, fmt.Errorf("auth client is not configured")
	}
	callCtx, cancel := c.AuthCallContext(ctx)
	defer cancel()
	response, err := c.Auth.GetServerCompatibility(callCtx, &commonv1.GetServerCompatibilityRequest{})
	if err != nil {
		return nil, err
	}
	if response.GetCompatibility() == nil {
		return nil, errors.New("server compatibility response is missing")
	}
	return response.GetCompatibility(), nil
}
