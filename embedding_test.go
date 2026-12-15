package mycel

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"testing"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestEmbeddingFloat32HelpersPreserveExactBytes(t *testing.T) {
	values := []float32{math.Float32frombits(0x80000000), math.Float32frombits(1), 1.25}
	raw, err := EncodeEmbeddingFloat32LE(values)
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{0, 0, 0, 128, 1, 0, 0, 0, 0, 0, 160, 63}
	if !bytes.Equal(raw, want) {
		t.Fatalf("raw=%x want=%x", raw, want)
	}
	decoded, err := DecodeEmbeddingFloat32LE(raw)
	if err != nil {
		t.Fatal(err)
	}
	for index := range values {
		if math.Float32bits(decoded[index]) != math.Float32bits(values[index]) {
			t.Fatalf("component %d bits=%08x want=%08x", index, math.Float32bits(decoded[index]), math.Float32bits(values[index]))
		}
	}
	if _, err := EncodeEmbeddingFloat64LE([]float64{math.MaxFloat64}); err == nil {
		t.Fatal("Float32 overflow was accepted")
	}
}

func TestEmbeddingCanonicalDigestAndPreparedUploadAreStable(t *testing.T) {
	setID := "58e07a1e-b944-4eb0-8293-a106e0be29ad"
	left := embeddingVector(t, "34bfc60c-a31a-4a9b-b618-ddf12d08bc48", "left", []float32{math.Float32frombits(0x80000000), 1})
	right := embeddingVector(t, "5922477c-e666-42e9-a799-d1cc5f73aa71", "right", []float32{2, math.Float32frombits(1)})
	first, err := CanonicalEmbeddingBatchDigest(setID, []*clientv1.EmbeddingVectorInput{left, right})
	if err != nil {
		t.Fatal(err)
	}
	second, err := CanonicalEmbeddingBatchDigest(setID, []*clientv1.EmbeddingVectorInput{right, left})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("request ordering changed digest: %x != %x", first, second)
	}
	if got := fmt.Sprintf("%x", first); got != "92d037969a47bf3175a7fdc6cf6dc12357da07535d2d3cad9268fc5fa7b2b673" {
		t.Fatalf("cross-SDK digest=%s", got)
	}
	batches, err := PrepareEmbeddingUploadBatches(setID, "persisted-upload-1", []*clientv1.EmbeddingVectorInput{left, right}, 1)
	if err != nil {
		t.Fatal(err)
	}
	replayed, err := PrepareEmbeddingUploadBatches(setID, "persisted-upload-1", []*clientv1.EmbeddingVectorInput{left, right}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(batches) != 2 || !reflect.DeepEqual(batches, replayed) || batches[0].BatchID == batches[1].BatchID || batches[0].IdempotencyKey == batches[1].IdempotencyKey {
		t.Fatalf("prepared batches are not stable and distinct: %#v %#v", batches, replayed)
	}
	if batches[0].BatchID != "81b21e11-8778-57c1-983d-ff05fda6fba1" || batches[1].BatchID != "f6ef2278-bdc8-56b8-bce5-478a05511aeb" {
		t.Fatalf("cross-SDK batch identities=%s,%s", batches[0].BatchID, batches[1].BatchID)
	}
	left.VectorFloat32Le[0] = 9
	if batches[0].Vectors[0].GetVectorFloat32Le()[0] == 9 {
		t.Fatal("prepared upload retained caller-owned vector bytes")
	}
}

func TestEmbeddingPaginationPreservesInitialTokenAndRejectsRepeatedToken(t *testing.T) {
	var tokens []string
	items, err := collectEmbeddingPages("opaque-start", func(token string) ([]*clientv1.EmbeddingSet, string, error) {
		tokens = append(tokens, token)
		if len(tokens) == 1 {
			return []*clientv1.EmbeddingSet{{EmbeddingSetId: "set-1"}}, "opaque-next", nil
		}
		return []*clientv1.EmbeddingSet{{EmbeddingSetId: "set-2"}}, "", nil
	})
	if err != nil || len(items) != 2 || !reflect.DeepEqual(tokens, []string{"opaque-start", "opaque-next"}) {
		t.Fatalf("items=%v tokens=%v err=%v", items, tokens, err)
	}
	_, err = collectEmbeddingPages("", func(string) ([]*clientv1.EmbeddingSet, string, error) {
		return nil, "repeated", nil
	})
	if err == nil {
		t.Fatal("repeated page token was accepted")
	}
}

func TestEmbeddingTypedPublicationErrorsUseStructuredReasons(t *testing.T) {
	obsolete, err := status.New(codes.FailedPrecondition, "obsolete").WithDetails(&errdetails.ErrorInfo{Reason: EmbeddingReasonObsoletePublication})
	if err != nil {
		t.Fatal(err)
	}
	source, err := status.New(codes.Aborted, "source changed").WithDetails(&errdetails.ErrorInfo{Reason: EmbeddingReasonSourcePreconditionFailed})
	if err != nil {
		t.Fatal(err)
	}
	if !IsObsoleteEmbeddingPublication(obsolete.Err()) || IsEmbeddingSourcePreconditionFailed(obsolete.Err()) {
		t.Fatal("obsolete publication reason was not typed")
	}
	if !IsEmbeddingSourcePreconditionFailed(source.Err()) || IsObsoleteEmbeddingPublication(source.Err()) {
		t.Fatal("source precondition reason was not typed")
	}
}

func TestDerivedInvalidationRejectsRepeatedCursorSequence(t *testing.T) {
	seen := map[uint64]struct{}{}
	cursor := &clientv1.DerivedDataInvalidationCursor{Sequence: 7, Token: []byte{1, 2, 3}}
	if err := acceptDerivedInvalidationCursor(seen, cursor); err != nil {
		t.Fatal(err)
	}
	cursor.Token[0] = 9
	if err := acceptDerivedInvalidationCursor(seen, cursor); err == nil {
		t.Fatal("repeated cursor sequence was accepted")
	}
}

func TestEmbeddingEvidenceHandlesBuildRequestsWithoutExposingTokens(t *testing.T) {
	set := &clientv1.EmbeddingSet{
		EmbeddingSetId:   "58e07a1e-b944-4eb0-8293-a106e0be29ad",
		Scope:            &commonv1.ResourceScope{SpaceId: "space", DomainId: "domain"},
		WorkEpochId:      "work-1",
		RevisionToken:    []byte{1, 2, 3},
		PublicationToken: []byte{4, 5, 6},
	}
	handle, err := EmbeddingSetHandleFromProto(set)
	if err != nil {
		t.Fatal(err)
	}
	set.RevisionToken[0] = 9
	snapshot := &clientv1.DerivedSourceSnapshot{
		Work: &clientv1.DerivedDataWork{
			WorkEpochId: "work-1",
			Scope:       &commonv1.ResourceScope{SpaceId: "space", DomainId: "domain"},
		},
		SourceSnapshotToken: []byte{7, 8, 9},
	}
	source, err := DerivedSourceSnapshotHandleFromProto(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	request, err := NewPublishDerivedDataRequest(handle, source, "publish-1")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(request.GetPrecondition().GetRevisionToken(), []byte{1, 2, 3}) || !bytes.Equal(request.GetPublicationToken(), []byte{4, 5, 6}) || !bytes.Equal(request.GetSourceSnapshotToken(), []byte{7, 8, 9}) {
		t.Fatalf("request lost opaque evidence: %v", request)
	}
}

func embeddingVector(t *testing.T, id, key string, values []float32) *clientv1.EmbeddingVectorInput {
	t.Helper()
	raw, err := EncodeEmbeddingFloat32LE(values)
	if err != nil {
		t.Fatal(err)
	}
	return &clientv1.EmbeddingVectorInput{
		EmbeddingId:     id,
		InstanceKey:     key,
		VectorFloat32Le: raw,
		RepresentedSources: []*commonv1.DataRef{{
			EntityKind:  commonv1.EntityKind_ENTITY_KIND_NODE,
			EntityId:    "eb59acb7-d816-466b-ab2b-c710f470f90b",
			Kind:        commonv1.DataKind_DATA_KIND_PROPERTY,
			DynamicPath: "title",
		}},
	}
}
