package mycel

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/structpb"
)

const MaximumQueryExecutionTime = 120 * time.Second

// QueryParameters is the typed GQL parameter map. Retrieval text and TOP use
// scalar values; canonical vectors use QueryVectorParameter.
type QueryParameters map[string]*clientv1.QueryParameterValue

func QueryParameter(value any) (*clientv1.QueryParameterValue, error) {
	scalar, err := structpb.NewValue(value)
	if err != nil {
		return nil, err
	}
	return &clientv1.QueryParameterValue{Value: &clientv1.QueryParameterValue_ScalarOrStructured{ScalarOrStructured: scalar}}, nil
}

func QueryTextParameter(value string) *clientv1.QueryParameterValue {
	scalar, _ := QueryParameter(value)
	return scalar
}

func QueryVectorParameter(embeddingTypeID string, vector []float32) (*clientv1.QueryParameterValue, error) {
	encoded := make([]byte, len(vector)*4)
	for index, component := range vector {
		if math.IsNaN(float64(component)) || math.IsInf(float64(component), 0) {
			return nil, fmt.Errorf("query vector component %d must be finite", index)
		}
		binary.LittleEndian.PutUint32(encoded[index*4:], math.Float32bits(component))
	}
	return QueryVectorBytesParameter(embeddingTypeID, encoded)
}

func QueryVectorBytesParameter(embeddingTypeID string, vectorFloat32LE []byte) (*clientv1.QueryParameterValue, error) {
	embeddingTypeID = strings.TrimSpace(embeddingTypeID)
	if embeddingTypeID == "" {
		return nil, errors.New("query vector embedding type id is required")
	}
	if len(vectorFloat32LE) == 0 || len(vectorFloat32LE)%4 != 0 {
		return nil, errors.New("query vector must contain complete little-endian Float32 components")
	}
	for offset := 0; offset < len(vectorFloat32LE); offset += 4 {
		component := math.Float32frombits(binary.LittleEndian.Uint32(vectorFloat32LE[offset : offset+4]))
		if math.IsNaN(float64(component)) || math.IsInf(float64(component), 0) {
			return nil, fmt.Errorf("query vector component %d must be finite", offset/4)
		}
	}
	return &clientv1.QueryParameterValue{Value: &clientv1.QueryParameterValue_TypedVector{TypedVector: &clientv1.TypedQueryVector{EmbeddingTypeId: embeddingTypeID, VectorFloat32Le: append([]byte(nil), vectorFloat32LE...)}}}, nil
}

// QueryResourceLimitOptions contains optional caller-lowered query ceilings.
// Nil fields are omitted. Explicit zero is rejected because zero never means
// unbounded.
type QueryResourceLimitOptions struct {
	MaximumRetrievalPaths         *uint64
	MaximumTermExpansions         *uint64
	MaximumPostingsOrIndexEntries *uint64
	MaximumCandidatesExamined     *uint64
	MaximumVectorsScored          *uint64
	MaximumGraphStartNodes        *uint64
	MaximumNodesLoaded            *uint64
	MaximumEdgesLoaded            *uint64
	MaximumAdjacencyCalls         *uint64
	MaximumIntermediateRows       *uint64
	MaximumOutputRows             *uint64
	MaximumRetainedMemoryBytes    *uint64
	MaximumParallelWorkers        *uint32
	MaximumTraversalDepth         *uint32
	MaximumExecutionTime          *time.Duration
}

func (o QueryResourceLimitOptions) Proto() (*clientv1.QueryResourceLimits, error) {
	for _, value := range []struct {
		name  string
		value *uint64
	}{
		{"maximum retrieval paths", o.MaximumRetrievalPaths}, {"maximum term expansions", o.MaximumTermExpansions},
		{"maximum postings or index entries", o.MaximumPostingsOrIndexEntries}, {"maximum candidates examined", o.MaximumCandidatesExamined},
		{"maximum vectors scored", o.MaximumVectorsScored}, {"maximum graph start nodes", o.MaximumGraphStartNodes},
		{"maximum nodes loaded", o.MaximumNodesLoaded}, {"maximum edges loaded", o.MaximumEdgesLoaded},
		{"maximum adjacency calls", o.MaximumAdjacencyCalls}, {"maximum intermediate rows", o.MaximumIntermediateRows},
		{"maximum output rows", o.MaximumOutputRows}, {"maximum retained memory bytes", o.MaximumRetainedMemoryBytes},
	} {
		if value.value != nil && *value.value == 0 {
			return nil, fmt.Errorf("query %s must be greater than zero", value.name)
		}
	}
	for _, value := range []struct {
		name  string
		value *uint32
	}{{"maximum parallel workers", o.MaximumParallelWorkers}, {"maximum traversal depth", o.MaximumTraversalDepth}} {
		if value.value != nil && *value.value == 0 {
			return nil, fmt.Errorf("query %s must be greater than zero", value.name)
		}
	}
	out := &clientv1.QueryResourceLimits{
		MaximumRetrievalPaths: cloneUint64(o.MaximumRetrievalPaths), MaximumTermExpansions: cloneUint64(o.MaximumTermExpansions),
		MaximumPostingsOrIndexEntries: cloneUint64(o.MaximumPostingsOrIndexEntries), MaximumCandidatesExamined: cloneUint64(o.MaximumCandidatesExamined),
		MaximumVectorsScored: cloneUint64(o.MaximumVectorsScored), MaximumGraphStartNodes: cloneUint64(o.MaximumGraphStartNodes),
		MaximumNodesLoaded: cloneUint64(o.MaximumNodesLoaded), MaximumEdgesLoaded: cloneUint64(o.MaximumEdgesLoaded),
		MaximumAdjacencyCalls: cloneUint64(o.MaximumAdjacencyCalls), MaximumIntermediateRows: cloneUint64(o.MaximumIntermediateRows),
		MaximumOutputRows: cloneUint64(o.MaximumOutputRows), MaximumRetainedMemoryBytes: cloneUint64(o.MaximumRetainedMemoryBytes),
		MaximumParallelWorkers: cloneUint32(o.MaximumParallelWorkers), MaximumTraversalDepth: cloneUint32(o.MaximumTraversalDepth),
	}
	if o.MaximumExecutionTime != nil {
		if *o.MaximumExecutionTime <= 0 || *o.MaximumExecutionTime > MaximumQueryExecutionTime {
			return nil, fmt.Errorf("query maximum execution time must be between 1ns and %s", MaximumQueryExecutionTime)
		}
		out.MaximumExecutionTime = durationpb.New(*o.MaximumExecutionTime)
		if err := out.MaximumExecutionTime.CheckValid(); err != nil {
			return nil, fmt.Errorf("query maximum execution time: %w", err)
		}
	}
	return out, nil
}

func cloneUint32(value *uint32) *uint32 {
	if value == nil {
		return nil
	}
	out := *value
	return &out
}

func QueryValueScore(value *clientv1.QueryValue) (float64, bool) {
	if value == nil || value.GetScore() == nil {
		return 0, false
	}
	return value.GetScore().GetValue(), true
}

func QueryValueRank(value *clientv1.QueryValue) (uint32, bool) {
	if value == nil || value.GetRank() == nil {
		return 0, false
	}
	return value.GetRank().GetValue(), true
}

func QueryValueEvidence(value *clientv1.QueryValue) (*clientv1.QueryRetrievalEvidence, bool) {
	if value == nil || value.GetEvidence() == nil {
		return nil, false
	}
	return value.GetEvidence(), true
}
