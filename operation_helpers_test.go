package mycel

import (
	"testing"

	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
)

func TestOperationWatchCursorRoundTripsOpaqueToken(t *testing.T) {
	cursor, err := OperationWatchCursorFromProto(&commonv1.OperationWatchCursor{OperationId: "op-1", EventSequence: ^uint64(0), Token: []byte{1, 2, 3}})
	if err != nil {
		t.Fatal(err)
	}
	if cursor.EventSequence() != "18446744073709551615" {
		t.Fatalf("event sequence=%q", cursor.EventSequence())
	}
	proto, err := cursor.Proto()
	if err != nil || string(proto.GetToken()) != string([]byte{1, 2, 3}) {
		t.Fatalf("cursor proto=%+v err=%v", proto, err)
	}
}

func TestOperationHelpersPreserveStringSafeRevision(t *testing.T) {
	operation := &commonv1.LongRunningOperation{
		State: commonv1.OperationState_OPERATION_STATE_SUCCEEDED,
		LogicalIntentRevision: &commonv1.DomainRevision{
			ConsistencyDomainId: "domain-1",
			Revision:            ^uint64(0),
		},
	}
	if !OperationIsTerminal(operation) {
		t.Fatal("succeeded operation is not terminal")
	}
	revision, ok, err := OperationIntentRevision(operation)
	if err != nil || !ok || revision.String() != "18446744073709551615" {
		t.Fatalf("revision=%q ok=%v err=%v", revision.String(), ok, err)
	}
}
