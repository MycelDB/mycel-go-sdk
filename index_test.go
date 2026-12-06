package mycel

import (
	"context"
	"testing"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
)

func TestHNSWConstructionOptionsValidateBoundsAndPreserveOmission(t *testing.T) {
	defaults, err := (HNSWConstructionOptions{}).Proto()
	if err != nil {
		t.Fatal(err)
	}
	if defaults.MaximumConnections != nil || defaults.ConstructionEffort != nil {
		t.Fatalf("omitted defaults became caller-owned values: %+v", defaults)
	}
	maximumConnections, constructionEffort := uint32(32), uint32(400)
	configured, err := (HNSWConstructionOptions{MaximumConnections: &maximumConnections, ConstructionEffort: &constructionEffort}).Proto()
	if err != nil || configured.GetMaximumConnections() != 32 || configured.GetConstructionEffort() != 400 {
		t.Fatalf("configured HNSW = %+v, %v", configured, err)
	}
	invalidEffort := uint32(16)
	if _, err := (HNSWConstructionOptions{MaximumConnections: &maximumConnections, ConstructionEffort: &invalidEffort}).Proto(); err == nil {
		t.Fatal("construction effort below maximum connections was accepted")
	}
}

type indexHelperFake struct {
	adminv1.AdminIndexServiceClient
	activate *adminv1.ActivateIndexVersionRequest
}

func (f *indexHelperFake) GetIndexVersion(context.Context, *adminv1.GetIndexVersionRequest, ...grpc.CallOption) (*adminv1.GetIndexVersionResponse, error) {
	return &adminv1.GetIndexVersionResponse{IndexVersion: &adminv1.IndexVersion{IndexVersionId: "version-1", Etag: []byte("opaque-etag")}}, nil
}
func (f *indexHelperFake) ActivateIndexVersion(_ context.Context, request *adminv1.ActivateIndexVersionRequest, _ ...grpc.CallOption) (*adminv1.ActivateIndexVersionResponse, error) {
	f.activate = request
	return &adminv1.ActivateIndexVersionResponse{IndexVersion: &adminv1.IndexVersion{IndexVersionId: request.GetIndexVersionId()}}, nil
}

func TestIndexLifecycleRejectsMissingIdentityBeforeTransport(t *testing.T) {
	fake := &indexHelperFake{}
	client := &AdminClient{Indexes: fake}
	if _, err := client.ActivateIndexVersion(context.Background(), &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, "version-1", ""); err == nil {
		t.Fatal("expected missing idempotency key to fail")
	}
	if fake.activate != nil {
		t.Fatal("invalid lifecycle request reached the transport")
	}
}

func TestActivateIndexVersionDerivesOpaqueEtag(t *testing.T) {
	fake := &indexHelperFake{}
	client := &AdminClient{Indexes: fake}
	_, err := client.ActivateIndexVersion(context.Background(), &commonv1.ResourceScope{SpaceId: "space-1", DomainId: "domain-1"}, "version-1", "identity-1")
	if err != nil {
		t.Fatal(err)
	}
	if fake.activate == nil || string(fake.activate.GetPrecondition().GetEtag()) != "opaque-etag" || fake.activate.GetIdempotencyKey() != "identity-1" {
		t.Fatalf("activate request=%+v", fake.activate)
	}
}
