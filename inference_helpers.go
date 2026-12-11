package mycel

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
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

// InferenceAttemptWatchCursor is an opaque, resumable watch checkpoint. The
// sequence is represented as a decimal string for JavaScript-safe persistence.
type InferenceAttemptWatchCursor struct {
	sequence  string
	token     []byte
	expiresAt time.Time
}

func InferenceAttemptWatchCursorFromProto(cursor *adminv1.InferenceAttemptWatchCursor) (InferenceAttemptWatchCursor, error) {
	if cursor == nil || cursor.GetSequence() == 0 || len(cursor.GetToken()) == 0 {
		return InferenceAttemptWatchCursor{}, errors.New("inference attempt watch cursor requires a sequence and opaque token")
	}
	out := InferenceAttemptWatchCursor{sequence: strconv.FormatUint(cursor.GetSequence(), 10), token: append([]byte(nil), cursor.GetToken()...)}
	if cursor.GetExpireTime() != nil {
		out.expiresAt = cursor.GetExpireTime().AsTime()
	}
	return out, nil
}

func (c InferenceAttemptWatchCursor) Sequence() string     { return c.sequence }
func (c InferenceAttemptWatchCursor) ExpiresAt() time.Time { return c.expiresAt }
func (c InferenceAttemptWatchCursor) Proto() (*adminv1.InferenceAttemptWatchCursor, error) {
	sequence, err := strconv.ParseUint(c.sequence, 10, 64)
	if err != nil || sequence == 0 || len(c.token) == 0 {
		return nil, errors.New("invalid inference attempt watch cursor")
	}
	out := &adminv1.InferenceAttemptWatchCursor{Sequence: sequence, Token: append([]byte(nil), c.token...)}
	if !c.expiresAt.IsZero() {
		out.ExpireTime = timestamppb.New(c.expiresAt)
	}
	return out, nil
}

// ResumeInferenceAttemptWatchRequest clones a base request and installs an
// opaque cursor returned by the daemon.
func ResumeInferenceAttemptWatchRequest(base *adminv1.WatchInferenceAttemptsRequest, cursor InferenceAttemptWatchCursor) (*adminv1.WatchInferenceAttemptsRequest, error) {
	if base == nil {
		base = &adminv1.WatchInferenceAttemptsRequest{}
	}
	request := proto.Clone(base).(*adminv1.WatchInferenceAttemptsRequest)
	value, err := cursor.Proto()
	if err != nil {
		return nil, err
	}
	request.Cursor = value
	return request, nil
}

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
func (c InferenceAttemptWatchCursor) String() string {
	if strings.TrimSpace(c.sequence) == "" {
		return ""
	}
	return c.sequence
}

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
	seen := map[string]struct{}{}
	for {
		response, err := c.InferenceAttempts.ListInferenceAttempts(ctx, request)
		if err != nil {
			return nil, err
		}
		items = append(items, response.GetAttempts()...)
		next := response.GetNextPageToken()
		if next == "" {
			return items, nil
		}
		if _, exists := seen[next]; exists {
			return nil, fmt.Errorf("inference attempt pagination returned a repeated page token")
		}
		seen[next] = struct{}{}
		request.PageToken = next
	}
}
