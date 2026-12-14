package mycel

import (
	"encoding/binary"
	"math"
	"testing"
	"time"

	clientv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
)

func TestQueryParameterBuildersPreserveTypedVectorBytes(t *testing.T) {
	text := QueryTextParameter("private query")
	if text.GetScalarOrStructured().GetStringValue() != "private query" {
		t.Fatalf("text parameter = %+v", text)
	}
	vector, err := QueryVectorParameter("embedding-type-1", []float32{1.25, -2.5})
	if err != nil {
		t.Fatal(err)
	}
	encoded := vector.GetTypedVector().GetVectorFloat32Le()
	if len(encoded) != 8 || math.Float32frombits(binary.LittleEndian.Uint32(encoded[:4])) != 1.25 || math.Float32frombits(binary.LittleEndian.Uint32(encoded[4:])) != -2.5 {
		t.Fatalf("typed vector bytes = %x", encoded)
	}
	encoded[0] = 0
	if vector.GetTypedVector().GetVectorFloat32Le()[0] != 0 {
		t.Fatal("test setup did not mutate returned protobuf bytes")
	}
	raw := make([]byte, 4)
	binary.LittleEndian.PutUint32(raw, math.Float32bits(3.5))
	fromBytes, err := QueryVectorBytesParameter("embedding-type-1", raw)
	if err != nil {
		t.Fatal(err)
	}
	raw[0] = 0
	if math.Float32frombits(binary.LittleEndian.Uint32(fromBytes.GetTypedVector().GetVectorFloat32Le())) != 3.5 {
		t.Fatal("typed vector builder retained caller-owned bytes")
	}
	if _, err := QueryVectorParameter("embedding-type-1", []float32{float32(math.NaN())}); err == nil {
		t.Fatal("non-finite vector was accepted")
	}
}

func TestQueryResourceLimitsAndTypedResultHelpers(t *testing.T) {
	candidates, workers := uint64(25), uint32(2)
	deadline := 5 * time.Second
	limits, err := (QueryResourceLimitOptions{MaximumCandidatesExamined: &candidates, MaximumParallelWorkers: &workers, MaximumExecutionTime: &deadline}).Proto()
	if err != nil {
		t.Fatal(err)
	}
	if limits.GetMaximumCandidatesExamined() != 25 || limits.GetMaximumParallelWorkers() != 2 || limits.GetMaximumExecutionTime().AsDuration() != deadline {
		t.Fatalf("limits = %+v", limits)
	}
	zero := uint64(0)
	if _, err := (QueryResourceLimitOptions{MaximumCandidatesExamined: &zero}).Proto(); err == nil {
		t.Fatal("explicit zero limit was accepted")
	}
	score, ok := QueryValueScore(&clientv1.QueryValue{Value: &clientv1.QueryValue_Score{Score: &clientv1.QueryScoreValue{Value: 0.75}}})
	if !ok || score != 0.75 {
		t.Fatalf("score = %v %v", score, ok)
	}
	rank, ok := QueryValueRank(&clientv1.QueryValue{Value: &clientv1.QueryValue_Rank{Rank: &clientv1.QueryRankValue{Value: 3}}})
	if !ok || rank != 3 {
		t.Fatalf("rank = %v %v", rank, ok)
	}
	evidence := &clientv1.QueryRetrievalEvidence{PathId: "path-1"}
	gotEvidence, ok := QueryValueEvidence(&clientv1.QueryValue{Value: &clientv1.QueryValue_Evidence{Evidence: evidence}})
	if !ok || gotEvidence.GetPathId() != "path-1" {
		t.Fatalf("evidence = %+v %v", gotEvidence, ok)
	}
}
