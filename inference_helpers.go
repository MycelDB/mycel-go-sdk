package mycel

import (
	"context"
	"fmt"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
)

// OpaqueInferenceAuthorizationRevision is authenticated authorization evidence.
// Callers may retain it, but must not parse, synthesize, compare, or order it.
type OpaqueInferenceAuthorizationRevision struct {
	value []byte
}

func InferenceAttemptAuthorizationRevision(value *adminv1.InferenceAttempt) OpaqueInferenceAuthorizationRevision {
	if value == nil {
		return OpaqueInferenceAuthorizationRevision{}
	}
	return OpaqueInferenceAuthorizationRevision{value: append([]byte(nil), value.GetAuthorizationRevision()...)}
}

func (r OpaqueInferenceAuthorizationRevision) Bytes() []byte {
	return append([]byte(nil), r.value...)
}

func (r OpaqueInferenceAuthorizationRevision) IsZero() bool { return len(r.value) == 0 }

// OpaqueInferenceAttemptCursorToken is an opaque resumable-watch token.
// Callers may retain and return it, but must not parse or construct it.
type OpaqueInferenceAttemptCursorToken struct {
	value []byte
}

func InferenceAttemptCursorToken(value *adminv1.InferenceAttemptWatchCursor) OpaqueInferenceAttemptCursorToken {
	if value == nil {
		return OpaqueInferenceAttemptCursorToken{}
	}
	return OpaqueInferenceAttemptCursorToken{value: append([]byte(nil), value.GetToken()...)}
}

func (t OpaqueInferenceAttemptCursorToken) Bytes() []byte {
	return append([]byte(nil), t.value...)
}

func (t OpaqueInferenceAttemptCursorToken) IsZero() bool { return len(t.value) == 0 }

func IsInferenceAttemptTerminal(value *adminv1.InferenceAttempt) bool {
	if value == nil {
		return false
	}
	switch value.GetState() {
	case commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_SUCCEEDED,
		commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_FAILED,
		commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_CANCELLED,
		commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_AMBIGUOUS,
		commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_DENIED:
		return true
	default:
		return false
	}
}

// ListAllInferenceAttempts follows bounded server pagination until completion.
func (c *AdminClient) ListAllInferenceAttempts(ctx context.Context, request *adminv1.ListInferenceAttemptsRequest) ([]*adminv1.InferenceAttempt, error) {
	if c == nil || c.InferenceAttempts == nil {
		return nil, fmt.Errorf("inference attempt client is not configured")
	}
	if request == nil {
		request = &adminv1.ListInferenceAttemptsRequest{}
	} else {
		request = proto.Clone(request).(*adminv1.ListInferenceAttemptsRequest)
	}
	var items []*adminv1.InferenceAttempt
	for {
		response, err := c.InferenceAttempts.ListInferenceAttempts(ctx, request)
		if err != nil {
			return nil, err
		}
		items = append(items, response.GetAttempts()...)
		if response.GetNextPageToken() == "" {
			return items, nil
		}
		request.PageToken = response.GetNextPageToken()
	}
}
