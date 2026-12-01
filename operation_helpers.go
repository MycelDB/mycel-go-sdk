package mycel

import (
	"errors"
	"strconv"
	"strings"
	"time"

	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// OperationWatchCursor is an opaque resumable cursor. EventSequence is kept as
// a decimal string so callers can bridge it through JavaScript without loss.
type OperationWatchCursor struct {
	operationID   string
	eventSequence string
	token         []byte
	expiresAt     time.Time
}

func OperationWatchCursorFromProto(cursor *commonv1.OperationWatchCursor) (OperationWatchCursor, error) {
	if cursor == nil || strings.TrimSpace(cursor.GetOperationId()) == "" || len(cursor.GetToken()) == 0 {
		return OperationWatchCursor{}, errors.New("operation watch cursor requires an operation id and opaque token")
	}
	out := OperationWatchCursor{operationID: cursor.GetOperationId(), eventSequence: strconv.FormatUint(cursor.GetEventSequence(), 10), token: append([]byte(nil), cursor.GetToken()...)}
	if cursor.GetExpireTime() != nil {
		out.expiresAt = cursor.GetExpireTime().AsTime()
	}
	return out, nil
}

func (c OperationWatchCursor) OperationID() string   { return c.operationID }
func (c OperationWatchCursor) EventSequence() string { return c.eventSequence }
func (c OperationWatchCursor) ExpiresAt() time.Time  { return c.expiresAt }
func (c OperationWatchCursor) Proto() (*commonv1.OperationWatchCursor, error) {
	sequence, err := strconv.ParseUint(c.eventSequence, 10, 64)
	if strings.TrimSpace(c.operationID) == "" || len(c.token) == 0 || err != nil {
		return nil, errors.New("invalid operation watch cursor")
	}
	out := &commonv1.OperationWatchCursor{OperationId: c.operationID, EventSequence: sequence, Token: append([]byte(nil), c.token...)}
	if !c.expiresAt.IsZero() {
		out.ExpireTime = timestamppb.New(c.expiresAt)
	}
	return out, nil
}

// OperationIsTerminal reports whether a common long-running operation has
// reached a final state.
func OperationIsTerminal(operation *commonv1.LongRunningOperation) bool {
	if operation == nil {
		return false
	}
	switch operation.GetState() {
	case commonv1.OperationState_OPERATION_STATE_SUCCEEDED,
		commonv1.OperationState_OPERATION_STATE_FAILED,
		commonv1.OperationState_OPERATION_STATE_CANCELLED:
		return true
	default:
		return false
	}
}

// OperationIntentRevision returns the operation's logical domain revision in
// the SDK's string-safe representation.
func OperationIntentRevision(operation *commonv1.LongRunningOperation) (DomainRevision, bool, error) {
	if operation == nil {
		return DomainRevision{}, false, errors.New("operation is required")
	}
	if operation.GetLogicalIntentRevision() == nil {
		return DomainRevision{}, false, nil
	}
	revision, err := DomainRevisionFromProto(operation.GetLogicalIntentRevision())
	return revision, err == nil, err
}
