package mycel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

const MaximumEmbeddingDimensions = 8192

// EncodeEmbeddingFloat32LE returns the exact little-endian IEEE-754 binary32
// representation. Finite subnormals and signed zero are preserved.
func EncodeEmbeddingFloat32LE(values []float32) ([]byte, error) {
	if len(values) == 0 || len(values) > MaximumEmbeddingDimensions {
		return nil, fmt.Errorf("vector dimensions must be between 1 and %d", MaximumEmbeddingDimensions)
	}
	out := make([]byte, len(values)*4)
	for index, value := range values {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return nil, fmt.Errorf("vector component %d is not finite", index)
		}
		binary.LittleEndian.PutUint32(out[index*4:], math.Float32bits(value))
	}
	return out, nil
}

// EncodeEmbeddingFloat64LE explicitly rounds each finite Float64 component once
// to Float32 using round-to-nearest, ties-to-even. Float32 overflow is rejected.
func EncodeEmbeddingFloat64LE(values []float64) ([]byte, error) {
	if len(values) == 0 || len(values) > MaximumEmbeddingDimensions {
		return nil, fmt.Errorf("vector dimensions must be between 1 and %d", MaximumEmbeddingDimensions)
	}
	out := make([]byte, len(values)*4)
	for index, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, fmt.Errorf("vector component %d is not finite", index)
		}
		converted := float32(value)
		if math.IsInf(float64(converted), 0) {
			return nil, fmt.Errorf("vector component %d overflows Float32", index)
		}
		binary.LittleEndian.PutUint32(out[index*4:], math.Float32bits(converted))
	}
	return out, nil
}

// DecodeEmbeddingFloat32LE validates and decodes exact little-endian Float32
// bytes. The returned values retain signed-zero and finite-subnormal bits.
func DecodeEmbeddingFloat32LE(raw []byte) ([]float32, error) {
	if len(raw) == 0 || len(raw)%4 != 0 || len(raw)/4 > MaximumEmbeddingDimensions {
		return nil, fmt.Errorf("vector bytes must contain between 1 and %d Float32 components", MaximumEmbeddingDimensions)
	}
	values := make([]float32, len(raw)/4)
	for index := range values {
		value := math.Float32frombits(binary.LittleEndian.Uint32(raw[index*4:]))
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return nil, fmt.Errorf("vector component %d is not finite", index)
		}
		values[index] = value
	}
	return values, nil
}

// CanonicalEmbeddingBatchDigest computes the daemon-defined SHA-256 digest for
// one logical transport batch. Request ordering and physical placement are not
// included.
func CanonicalEmbeddingBatchDigest(setID string, vectors []*clientv1.EmbeddingVectorInput) ([]byte, error) {
	return canonicalEmbeddingDigest("myceldb.embedding-batch.v1", setID, vectors)
}

// CanonicalEmbeddingSetDigest computes the daemon-defined SHA-256 digest for a
// complete immutable embedding set.
func CanonicalEmbeddingSetDigest(setID string, vectors []*clientv1.EmbeddingVectorInput) ([]byte, error) {
	return canonicalEmbeddingDigest("myceldb.embedding-set.v1", setID, vectors)
}

func canonicalEmbeddingDigest(domain, setID string, vectors []*clientv1.EmbeddingVectorInput) ([]byte, error) {
	setID = strings.TrimSpace(setID)
	if setID == "" {
		return nil, errors.New("embedding set id is required")
	}
	ordered := make([]*clientv1.EmbeddingVectorInput, len(vectors))
	for index, vector := range vectors {
		if vector == nil {
			return nil, fmt.Errorf("embedding vector %d is required", index)
		}
		ordered[index] = proto.Clone(vector).(*clientv1.EmbeddingVectorInput)
	}
	sort.Slice(ordered, func(left, right int) bool {
		if ordered[left].GetInstanceKey() != ordered[right].GetInstanceKey() {
			return ordered[left].GetInstanceKey() < ordered[right].GetInstanceKey()
		}
		return ordered[left].GetEmbeddingId() < ordered[right].GetEmbeddingId()
	})
	var out bytes.Buffer
	writeEmbeddingBytes(&out, []byte(domain))
	writeEmbeddingBytes(&out, []byte(setID))
	writeEmbeddingUint64(&out, uint64(len(ordered)))
	for index, vector := range ordered {
		if strings.TrimSpace(vector.GetEmbeddingId()) == "" || strings.TrimSpace(vector.GetInstanceKey()) == "" {
			return nil, fmt.Errorf("embedding vector %d requires embedding and instance identities", index)
		}
		if _, err := DecodeEmbeddingFloat32LE(vector.GetVectorFloat32Le()); err != nil {
			return nil, fmt.Errorf("embedding vector %d: %w", index, err)
		}
		writeEmbeddingBytes(&out, []byte(vector.GetEmbeddingId()))
		writeEmbeddingBytes(&out, []byte(vector.GetInstanceKey()))
		if err := writeEmbeddingSourceSegment(&out, vector.GetSourceSegment()); err != nil {
			return nil, fmt.Errorf("embedding vector %d source segment: %w", index, err)
		}
		if err := writeEmbeddingDataRefs(&out, vector.GetRepresentedSources()); err != nil {
			return nil, fmt.Errorf("embedding vector %d represented sources: %w", index, err)
		}
		writeEmbeddingBytes(&out, vector.GetVectorFloat32Le())
	}
	digest := sha256.Sum256(out.Bytes())
	return append([]byte(nil), digest[:]...), nil
}

func writeEmbeddingSourceSegment(out *bytes.Buffer, segment *clientv1.EmbeddingSourceSegment) error {
	if segment == nil {
		_ = out.WriteByte(0)
		return nil
	}
	_ = out.WriteByte(1)
	writeEmbeddingBytes(out, []byte(segment.GetSegmentKey()))
	writeEmbeddingUint64(out, segment.GetOrdinal())
	if err := writeEmbeddingDataRefs(out, segment.GetSources()); err != nil {
		return err
	}
	writeEmbeddingBytes(out, segment.GetSourceFingerprint())
	return nil
}

func writeEmbeddingDataRefs(out *bytes.Buffer, refs []*commonv1.DataRef) error {
	keys := make([]string, len(refs))
	for index, ref := range refs {
		key, err := embeddingDataRefKey(ref)
		if err != nil {
			return err
		}
		keys[index] = key
	}
	sort.Strings(keys)
	writeEmbeddingUint64(out, uint64(len(keys)))
	for _, key := range keys {
		writeEmbeddingBytes(out, []byte(key))
	}
	return nil
}

func embeddingDataRefKey(ref *commonv1.DataRef) (string, error) {
	if ref == nil {
		return "", errors.New("data reference is required")
	}
	entityKind := map[commonv1.EntityKind]string{
		commonv1.EntityKind_ENTITY_KIND_NODE: "node",
		commonv1.EntityKind_ENTITY_KIND_EDGE: "edge",
	}[ref.GetEntityKind()]
	dataKind := map[commonv1.DataKind]string{
		commonv1.DataKind_DATA_KIND_ENTITY:                "entity",
		commonv1.DataKind_DATA_KIND_LABELS:                "labels",
		commonv1.DataKind_DATA_KIND_ENDPOINTS:             "endpoints",
		commonv1.DataKind_DATA_KIND_PROPERTY:              "property",
		commonv1.DataKind_DATA_KIND_PAYLOAD:               "payload",
		commonv1.DataKind_DATA_KIND_META:                  "meta",
		commonv1.DataKind_DATA_KIND_COLLECTION_MEMBERSHIP: "collection_membership",
	}[ref.GetKind()]
	if dataKind == "" || (dataKind != "collection_membership" && entityKind == "") {
		return "", errors.New("data reference has an unsupported kind")
	}
	raw, err := json.Marshal([]string{entityKind, strings.TrimSpace(ref.GetEntityId()), dataKind, strings.TrimSpace(ref.GetFieldId()), strings.TrimSpace(ref.GetDynamicPath()), strings.TrimSpace(ref.GetSubpath()), strings.TrimSpace(ref.GetCollectionId())})
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func writeEmbeddingBytes(out *bytes.Buffer, value []byte) {
	writeEmbeddingUint64(out, uint64(len(value)))
	_, _ = out.Write(value)
}

func writeEmbeddingUint64(out *bytes.Buffer, value uint64) {
	_ = binary.Write(out, binary.BigEndian, value)
}

// EmbeddingSetHandle retains server-issued set evidence without exposing
// construction, parsing, comparison or ordering operations.
type EmbeddingSetHandle struct {
	scope            *commonv1.ResourceScope
	setID            string
	workEpochID      string
	revisionToken    []byte
	publicationToken []byte
}

func EmbeddingSetHandleFromProto(value *clientv1.EmbeddingSet) (EmbeddingSetHandle, error) {
	if value == nil || value.GetScope() == nil || strings.TrimSpace(value.GetEmbeddingSetId()) == "" || len(value.GetRevisionToken()) == 0 {
		return EmbeddingSetHandle{}, errors.New("embedding set requires scope, identity and revision evidence")
	}
	return EmbeddingSetHandle{
		scope:            proto.Clone(value.GetScope()).(*commonv1.ResourceScope),
		setID:            value.GetEmbeddingSetId(),
		workEpochID:      value.GetWorkEpochId(),
		revisionToken:    append([]byte(nil), value.GetRevisionToken()...),
		publicationToken: append([]byte(nil), value.GetPublicationToken()...),
	}, nil
}

func (h EmbeddingSetHandle) SetID() string       { return h.setID }
func (h EmbeddingSetHandle) WorkEpochID() string { return h.workEpochID }

func (h EmbeddingSetHandle) precondition() (*clientv1.EmbeddingSetPrecondition, error) {
	if h.scope == nil || strings.TrimSpace(h.setID) == "" || len(h.revisionToken) == 0 {
		return nil, errors.New("valid embedding set handle is required")
	}
	return &clientv1.EmbeddingSetPrecondition{RevisionToken: append([]byte(nil), h.revisionToken...)}, nil
}

// DerivedSourceSnapshotHandle retains source-publication evidence only inside
// the SDK. Source values and the opaque token are not exposed.
type DerivedSourceSnapshotHandle struct {
	scope               *commonv1.ResourceScope
	workEpochID         string
	sourceSnapshotToken []byte
}

func DerivedSourceSnapshotHandleFromProto(value *clientv1.DerivedSourceSnapshot) (DerivedSourceSnapshotHandle, error) {
	work := value.GetWork()
	if value == nil || work == nil || work.GetScope() == nil || strings.TrimSpace(work.GetWorkEpochId()) == "" || len(value.GetSourceSnapshotToken()) == 0 {
		return DerivedSourceSnapshotHandle{}, errors.New("derived source snapshot requires scoped work and publication evidence")
	}
	return DerivedSourceSnapshotHandle{
		scope:               proto.Clone(work.GetScope()).(*commonv1.ResourceScope),
		workEpochID:         work.GetWorkEpochId(),
		sourceSnapshotToken: append([]byte(nil), value.GetSourceSnapshotToken()...),
	}, nil
}

// EmbeddingUploadBatch is a replay-safe prepared batch. Its identity,
// idempotency key, content digest and vectors remain stable across retries.
type EmbeddingUploadBatch struct {
	BatchID        string
	IdempotencyKey string
	ContentDigest  []byte
	Vectors        []*clientv1.EmbeddingVectorInput
}

// PrepareEmbeddingUploadBatches creates deterministic batch identities from a
// caller-persisted upload identity and immutable batch content.
func PrepareEmbeddingUploadBatches(setID, uploadID string, vectors []*clientv1.EmbeddingVectorInput, maximumVectorsPerBatch int) ([]EmbeddingUploadBatch, error) {
	setID = strings.TrimSpace(setID)
	uploadID = strings.TrimSpace(uploadID)
	if setID == "" || uploadID == "" {
		return nil, errors.New("embedding set id and stable upload identity are required")
	}
	if maximumVectorsPerBatch <= 0 || maximumVectorsPerBatch > 1024 {
		return nil, errors.New("maximum vectors per batch must be between 1 and 1024")
	}
	if len(vectors) == 0 {
		return nil, errors.New("at least one embedding vector is required")
	}
	batches := make([]EmbeddingUploadBatch, 0, (len(vectors)+maximumVectorsPerBatch-1)/maximumVectorsPerBatch)
	for offset := 0; offset < len(vectors); offset += maximumVectorsPerBatch {
		end := offset + maximumVectorsPerBatch
		if end > len(vectors) {
			end = len(vectors)
		}
		batchVectors := make([]*clientv1.EmbeddingVectorInput, end-offset)
		for index, vector := range vectors[offset:end] {
			if vector == nil {
				return nil, fmt.Errorf("embedding vector %d is required", offset+index)
			}
			batchVectors[index] = proto.Clone(vector).(*clientv1.EmbeddingVectorInput)
		}
		digest, err := CanonicalEmbeddingBatchDigest(setID, batchVectors)
		if err != nil {
			return nil, err
		}
		identityInput := []byte("myceldb.sdk.embedding-upload-batch.v1\x00" + setID + "\x00" + uploadID + "\x00")
		var batchIndexBytes [8]byte
		binary.BigEndian.PutUint64(batchIndexBytes[:], uint64(offset/maximumVectorsPerBatch))
		identityInput = append(identityInput, batchIndexBytes[:]...)
		identityInput = append(identityInput, digest...)
		identityDigest := sha256.Sum256(identityInput)
		batchID := uuidFromDigest(identityDigest)
		keyDigest := sha256.Sum256([]byte("myceldb.sdk.embedding-upload-key.v1\x00" + setID + "\x00" + uploadID + "\x00" + batchID))
		batches = append(batches, EmbeddingUploadBatch{
			BatchID:        batchID,
			IdempotencyKey: fmt.Sprintf("embedding-upload-%x", keyDigest[:20]),
			ContentDigest:  append([]byte(nil), digest...),
			Vectors:        batchVectors,
		})
	}
	return batches, nil
}

func uuidFromDigest(digest [32]byte) string {
	value := digest
	value[6] = (value[6] & 0x0f) | 0x50
	value[8] = (value[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", value[0:4], value[4:6], value[6:8], value[8:10], value[10:16])
}

// UploadEmbeddingBatches resumes at startBatch and returns the latest set
// handle plus committed progress. The prepared batches are never mutated.
func (c *Client) UploadEmbeddingBatches(ctx context.Context, handle EmbeddingSetHandle, batches []EmbeddingUploadBatch, startBatch int) (EmbeddingSetHandle, []*clientv1.EmbeddingBatchProgress, error) {
	if c == nil || c.Embedding == nil {
		return EmbeddingSetHandle{}, nil, errors.New("embedding client is not configured")
	}
	if startBatch < 0 || startBatch > len(batches) {
		return EmbeddingSetHandle{}, nil, errors.New("start batch is outside the prepared upload")
	}
	current := handle
	progress := make([]*clientv1.EmbeddingBatchProgress, 0, len(batches)-startBatch)
	for index := startBatch; index < len(batches); index++ {
		batch := batches[index]
		precondition, err := current.precondition()
		if err != nil {
			return EmbeddingSetHandle{}, progress, err
		}
		request := &clientv1.PutEmbeddingBatchRequest{
			Scope:          proto.Clone(current.scope).(*commonv1.ResourceScope),
			EmbeddingSetId: current.setID,
			Precondition:   precondition,
			BatchId:        batch.BatchID,
			ContentDigest:  append([]byte(nil), batch.ContentDigest...),
			IdempotencyKey: batch.IdempotencyKey,
		}
		for _, vector := range batch.Vectors {
			request.Vectors = append(request.Vectors, proto.Clone(vector).(*clientv1.EmbeddingVectorInput))
		}
		response, err := c.Embedding.PutEmbeddingBatch(ctx, request)
		if err != nil {
			return current, progress, err
		}
		current, err = EmbeddingSetHandleFromProto(response.GetEmbeddingSet())
		if err != nil {
			return EmbeddingSetHandle{}, progress, err
		}
		if response.GetProgress() == nil {
			return EmbeddingSetHandle{}, progress, errors.New("embedding batch response did not include progress")
		}
		progress = append(progress, proto.Clone(response.GetProgress()).(*clientv1.EmbeddingBatchProgress))
	}
	return current, progress, nil
}

func NewFinalizeEmbeddingSetRequest(handle EmbeddingSetHandle, vectors []*clientv1.EmbeddingVectorInput, expectedCount *uint64, idempotencyKey string) (*clientv1.FinalizeEmbeddingSetRequest, error) {
	precondition, err := handle.precondition()
	if err != nil {
		return nil, err
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		return nil, errors.New("finalize idempotency key is required")
	}
	digest, err := CanonicalEmbeddingSetDigest(handle.setID, vectors)
	if err != nil {
		return nil, err
	}
	request := &clientv1.FinalizeEmbeddingSetRequest{
		Scope:             proto.Clone(handle.scope).(*commonv1.ResourceScope),
		EmbeddingSetId:    handle.setID,
		Precondition:      precondition,
		ExpectedSetDigest: digest,
		IdempotencyKey:    idempotencyKey,
	}
	if expectedCount != nil {
		value := *expectedCount
		request.ExpectedCount = &value
	}
	return request, nil
}

func NewPublishEmbeddingSetRequest(handle EmbeddingSetHandle, source *DerivedSourceSnapshotHandle, idempotencyKey string) (*clientv1.PublishEmbeddingSetRequest, error) {
	precondition, err := handle.precondition()
	if err != nil {
		return nil, err
	}
	if len(handle.publicationToken) == 0 {
		return nil, errors.New("embedding set handle does not include publication evidence")
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		return nil, errors.New("publish idempotency key is required")
	}
	request := &clientv1.PublishEmbeddingSetRequest{
		Scope:            proto.Clone(handle.scope).(*commonv1.ResourceScope),
		EmbeddingSetId:   handle.setID,
		Precondition:     precondition,
		PublicationToken: append([]byte(nil), handle.publicationToken...),
		IdempotencyKey:   idempotencyKey,
	}
	if source != nil {
		if source.scope == nil || source.workEpochID != handle.workEpochID || !proto.Equal(source.scope, handle.scope) || len(source.sourceSnapshotToken) == 0 {
			return nil, errors.New("derived source evidence does not match the embedding set")
		}
		request.SourceSnapshotToken = append([]byte(nil), source.sourceSnapshotToken...)
	}
	return request, nil
}

func NewPublishDerivedDataRequest(handle EmbeddingSetHandle, source DerivedSourceSnapshotHandle, idempotencyKey string) (*clientv1.PublishDerivedDataRequest, error) {
	precondition, err := handle.precondition()
	if err != nil {
		return nil, err
	}
	if source.scope == nil || source.workEpochID != handle.workEpochID || !proto.Equal(source.scope, handle.scope) || len(source.sourceSnapshotToken) == 0 || len(handle.publicationToken) == 0 {
		return nil, errors.New("matching set and derived source evidence are required")
	}
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" {
		return nil, errors.New("derived publication idempotency key is required")
	}
	return &clientv1.PublishDerivedDataRequest{
		Scope:               proto.Clone(handle.scope).(*commonv1.ResourceScope),
		WorkEpochId:         source.workEpochID,
		EmbeddingSetId:      handle.setID,
		Precondition:        precondition,
		PublicationToken:    append([]byte(nil), handle.publicationToken...),
		SourceSnapshotToken: append([]byte(nil), source.sourceSnapshotToken...),
		IdempotencyKey:      idempotencyKey,
	}, nil
}

func (c *Client) ListAllEmbeddingSets(ctx context.Context, request *clientv1.ListEmbeddingSetsRequest) ([]*clientv1.EmbeddingSet, error) {
	if c == nil || c.Embedding == nil {
		return nil, errors.New("embedding client is not configured")
	}
	base := cloneRequest(request, &clientv1.ListEmbeddingSetsRequest{})
	return collectEmbeddingPages(base.GetPageToken(), func(token string) ([]*clientv1.EmbeddingSet, string, error) {
		req := proto.Clone(base).(*clientv1.ListEmbeddingSetsRequest)
		req.PageToken = token
		response, err := c.Embedding.ListEmbeddingSets(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetEmbeddingSets(), response.GetNextPageToken(), nil
	})
}

func (c *Client) ListAllDerivedDataWork(ctx context.Context, request *clientv1.ListDerivedDataWorkRequest) ([]*clientv1.DerivedDataWork, error) {
	if c == nil || c.DerivedData == nil {
		return nil, errors.New("derived data client is not configured")
	}
	base := cloneRequest(request, &clientv1.ListDerivedDataWorkRequest{})
	return collectEmbeddingPages(base.GetPageToken(), func(token string) ([]*clientv1.DerivedDataWork, string, error) {
		req := proto.Clone(base).(*clientv1.ListDerivedDataWorkRequest)
		req.PageToken = token
		response, err := c.DerivedData.ListDerivedDataWork(ctx, req)
		if err != nil {
			return nil, "", err
		}
		return response.GetWork(), response.GetNextPageToken(), nil
	})
}

func collectEmbeddingPages[T any](initialToken string, fetch func(string) ([]*T, string, error)) ([]*T, error) {
	var items []*T
	token := initialToken
	seen := map[string]struct{}{}
	if token != "" {
		seen[token] = struct{}{}
	}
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
			return nil, errors.New("embedding pagination returned a repeated page token")
		}
		seen[next] = struct{}{}
		token = next
	}
}

// EmbeddingExportStream validates header/chunk ordering, chunk sequence and
// canonical content digests while retaining resumable logical progress.
type EmbeddingExportStream struct {
	stream          grpc.ServerStreamingClient[clientv1.ExportEmbeddingSetResponse]
	setID           string
	headerReceived  bool
	finalReceived   bool
	lastSequence    uint64
	lastInstanceKey string
}

func (c *Client) OpenEmbeddingSetExport(ctx context.Context, request *clientv1.ExportEmbeddingSetRequest) (*EmbeddingExportStream, error) {
	if c == nil || c.Embedding == nil {
		return nil, errors.New("embedding client is not configured")
	}
	if request == nil {
		return nil, errors.New("embedding export request is required")
	}
	cloned := proto.Clone(request).(*clientv1.ExportEmbeddingSetRequest)
	stream, err := c.Embedding.ExportEmbeddingSet(ctx, cloned)
	if err != nil {
		return nil, err
	}
	return &EmbeddingExportStream{stream: stream, setID: cloned.GetEmbeddingSetId(), lastInstanceKey: cloned.GetStartAfterInstanceKey()}, nil
}

func (s *EmbeddingExportStream) Recv() (*clientv1.ExportEmbeddingSetResponse, error) {
	if s == nil || s.stream == nil {
		return nil, errors.New("embedding export stream is not configured")
	}
	if s.finalReceived {
		return nil, io.EOF
	}
	response, err := s.stream.Recv()
	if err != nil {
		return nil, err
	}
	switch part := response.GetPart().(type) {
	case *clientv1.ExportEmbeddingSetResponse_Header:
		if s.headerReceived || s.lastSequence != 0 || part.Header.GetEmbeddingSet().GetEmbeddingSetId() != s.setID {
			return nil, errors.New("embedding export returned an invalid or repeated header")
		}
		s.headerReceived = true
	case *clientv1.ExportEmbeddingSetResponse_Chunk:
		if !s.headerReceived || part.Chunk.GetSequence() != s.lastSequence+1 {
			return nil, errors.New("embedding export returned an invalid chunk sequence")
		}
		vectors := make([]*clientv1.EmbeddingVectorInput, len(part.Chunk.GetVectors()))
		for index, record := range part.Chunk.GetVectors() {
			vectors[index] = &clientv1.EmbeddingVectorInput{
				EmbeddingId:        record.GetEmbeddingId(),
				InstanceKey:        record.GetInstanceKey(),
				VectorFloat32Le:    append([]byte(nil), record.GetVectorFloat32Le()...),
				SourceSegment:      cloneSourceSegment(record.GetSourceSegment()),
				RepresentedSources: cloneDataRefs(record.GetRepresentedSources()),
			}
		}
		digest, digestErr := CanonicalEmbeddingBatchDigest(s.setID, vectors)
		if digestErr != nil || !bytes.Equal(digest, part.Chunk.GetContentDigest()) {
			return nil, errors.New("embedding export chunk digest validation failed")
		}
		if len(vectors) > 0 && part.Chunk.GetLastInstanceKey() != vectors[len(vectors)-1].GetInstanceKey() {
			return nil, errors.New("embedding export chunk resume point is invalid")
		}
		s.lastSequence = part.Chunk.GetSequence()
		if part.Chunk.GetLastInstanceKey() != "" {
			s.lastInstanceKey = part.Chunk.GetLastInstanceKey()
		}
		s.finalReceived = part.Chunk.GetFinalChunk()
	default:
		return nil, errors.New("embedding export returned an unknown part")
	}
	return response, nil
}

func (s *EmbeddingExportStream) LastInstanceKey() string {
	if s == nil {
		return ""
	}
	return s.lastInstanceKey
}

// DerivedInvalidationStream rejects repeated public cursor sequences without
// parsing, comparing or ordering the opaque cursor token.
type DerivedInvalidationStream struct {
	stream        grpc.ServerStreamingClient[clientv1.SubscribeDerivedDataInvalidationsResponse]
	seenSequences map[uint64]struct{}
}

func (c *Client) OpenDerivedDataInvalidations(ctx context.Context, request *clientv1.SubscribeDerivedDataInvalidationsRequest) (*DerivedInvalidationStream, error) {
	if c == nil || c.DerivedData == nil {
		return nil, errors.New("derived data client is not configured")
	}
	if request == nil {
		return nil, errors.New("derived invalidation request is required")
	}
	cloned := proto.Clone(request).(*clientv1.SubscribeDerivedDataInvalidationsRequest)
	stream, err := c.DerivedData.SubscribeDerivedDataInvalidations(ctx, cloned)
	if err != nil {
		return nil, err
	}
	seen := map[uint64]struct{}{}
	if cloned.GetCursor().GetSequence() != 0 {
		seen[cloned.GetCursor().GetSequence()] = struct{}{}
	}
	return &DerivedInvalidationStream{stream: stream, seenSequences: seen}, nil
}

func (s *DerivedInvalidationStream) Recv() (*clientv1.SubscribeDerivedDataInvalidationsResponse, error) {
	if s == nil || s.stream == nil {
		return nil, errors.New("derived invalidation stream is not configured")
	}
	response, err := s.stream.Recv()
	if err != nil {
		return nil, err
	}
	if err := acceptDerivedInvalidationCursor(s.seenSequences, response.GetCursor()); err != nil {
		return nil, err
	}
	return response, nil
}

func acceptDerivedInvalidationCursor(seen map[uint64]struct{}, cursor *clientv1.DerivedDataInvalidationCursor) error {
	sequence := cursor.GetSequence()
	if sequence == 0 || len(cursor.GetToken()) == 0 {
		return errors.New("derived invalidation response is missing cursor evidence")
	}
	if _, exists := seen[sequence]; exists {
		return errors.New("derived invalidation stream returned a repeated cursor")
	}
	seen[sequence] = struct{}{}
	return nil
}

func cloneSourceSegment(value *clientv1.EmbeddingSourceSegment) *clientv1.EmbeddingSourceSegment {
	if value == nil {
		return nil
	}
	return proto.Clone(value).(*clientv1.EmbeddingSourceSegment)
}

func cloneDataRefs(values []*commonv1.DataRef) []*commonv1.DataRef {
	out := make([]*commonv1.DataRef, len(values))
	for index, value := range values {
		if value != nil {
			out[index] = proto.Clone(value).(*commonv1.DataRef)
		}
	}
	return out
}

const (
	EmbeddingReasonObsoletePublication      = "OBSOLETE_PUBLICATION"
	EmbeddingReasonSourcePreconditionFailed = "SOURCE_PRECONDITION_FAILED"
)

func IsObsoleteEmbeddingPublication(err error) bool {
	structured, ok := ParseStructuredError(err)
	return ok && structured.Reason == EmbeddingReasonObsoletePublication
}

func IsEmbeddingSourcePreconditionFailed(err error) bool {
	structured, ok := ParseStructuredError(err)
	return ok && structured.Reason == EmbeddingReasonSourcePreconditionFailed
}
