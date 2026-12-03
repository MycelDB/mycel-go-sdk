package mycel

import (
	"bytes"
	"context"
	"testing"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type fakeManagedInferenceCatalogClient struct {
	adminv1.AdminInferenceCatalogServiceClient
	rootETag       []byte
	versionETag    []byte
	createVersion  *adminv1.CreateInferenceCatalogVersionRequest
	activate       *adminv1.ActivateInferenceCatalogVersionRequest
	retire         *adminv1.RetireInferenceCatalogVersionRequest
	rootReadCount  int
	versionReadCnt int
}

func (f *fakeManagedInferenceCatalogClient) GetInferenceEndpoint(_ context.Context, request *adminv1.GetInferenceEndpointRequest, _ ...grpc.CallOption) (*adminv1.GetInferenceEndpointResponse, error) {
	f.rootReadCount++
	return &adminv1.GetInferenceEndpointResponse{InferenceEndpoint: &adminv1.InferenceEndpoint{
		InferenceEndpointId: request.GetInferenceEndpointId(),
		Scope:               proto.Clone(request.GetScope()).(*commonv1.ResourceScope),
		Etag:                append([]byte(nil), f.rootETag...),
	}}, nil
}

func (f *fakeManagedInferenceCatalogClient) GetInferenceCatalogVersion(_ context.Context, request *adminv1.GetInferenceCatalogVersionRequest, _ ...grpc.CallOption) (*adminv1.GetInferenceCatalogVersionResponse, error) {
	f.versionReadCnt++
	return &adminv1.GetInferenceCatalogVersionResponse{InferenceCatalogVersion: &adminv1.InferenceCatalogVersion{
		InferenceCatalogVersionId: request.GetInferenceCatalogVersionId(),
		Scope:                     proto.Clone(request.GetScope()).(*commonv1.ResourceScope),
		Etag:                      append([]byte(nil), f.versionETag...),
	}}, nil
}

func (f *fakeManagedInferenceCatalogClient) CreateInferenceCatalogVersion(_ context.Context, request *adminv1.CreateInferenceCatalogVersionRequest, _ ...grpc.CallOption) (*adminv1.CreateInferenceCatalogVersionResponse, error) {
	f.createVersion = request
	return &adminv1.CreateInferenceCatalogVersionResponse{}, nil
}

func (f *fakeManagedInferenceCatalogClient) ActivateInferenceCatalogVersion(_ context.Context, request *adminv1.ActivateInferenceCatalogVersionRequest, _ ...grpc.CallOption) (*adminv1.ActivateInferenceCatalogVersionResponse, error) {
	f.activate = request
	return &adminv1.ActivateInferenceCatalogVersionResponse{}, nil
}

func (f *fakeManagedInferenceCatalogClient) RetireInferenceCatalogVersion(_ context.Context, request *adminv1.RetireInferenceCatalogVersionRequest, _ ...grpc.CallOption) (*adminv1.RetireInferenceCatalogVersionResponse, error) {
	f.retire = request
	return &adminv1.RetireInferenceCatalogVersionResponse{}, nil
}

func TestManagedInferenceCatalogMutationsDeriveFreshServerETags(t *testing.T) {
	scope := &commonv1.ResourceScope{SpaceId: "space-1"}
	fake := &fakeManagedInferenceCatalogClient{rootETag: []byte{1, 2}, versionETag: []byte{3, 4}}
	client := &AdminClient{InferenceCatalog: fake}

	create := &adminv1.CreateInferenceCatalogVersionRequest{
		Scope:                     proto.Clone(scope).(*commonv1.ResourceScope),
		ResourceKind:              adminv1.InferenceCatalogResourceKind_INFERENCE_CATALOG_RESOURCE_KIND_ENDPOINT,
		ResourceId:                "endpoint-1",
		InferenceCatalogVersionId: "version-2",
		Contract: &adminv1.CreateInferenceCatalogVersionRequest_Endpoint{Endpoint: &adminv1.InferenceEndpointVersion{
			ConnectorType: "openai-compatible",
			EndpointUrl:   "https://inference.example.test/v1",
		}},
		IdempotencyKey: "create-version-1",
	}
	if _, err := client.CreateManagedInferenceCatalogVersion(context.Background(), create); err != nil {
		t.Fatal(err)
	}
	if create.GetResourcePrecondition() != nil || fake.createVersion == nil || !bytes.Equal(fake.createVersion.GetResourcePrecondition().GetEtag(), []byte{1, 2}) {
		t.Fatalf("catalog version creation did not derive fresh root etag: input=%+v sent=%+v", create, fake.createVersion)
	}

	activate := &adminv1.ActivateInferenceCatalogVersionRequest{
		Scope:                     proto.Clone(scope).(*commonv1.ResourceScope),
		InferenceCatalogVersionId: "version-2",
		IdempotencyKey:            "activate-1",
	}
	if _, err := client.ActivateManagedInferenceCatalogVersion(context.Background(), activate); err != nil {
		t.Fatal(err)
	}
	if activate.GetPrecondition() != nil || fake.activate == nil || !bytes.Equal(fake.activate.GetPrecondition().GetEtag(), []byte{3, 4}) {
		t.Fatalf("catalog activation did not derive fresh version etag: input=%+v sent=%+v", activate, fake.activate)
	}

	retire := &adminv1.RetireInferenceCatalogVersionRequest{
		Scope:                     proto.Clone(scope).(*commonv1.ResourceScope),
		InferenceCatalogVersionId: "version-2",
		IdempotencyKey:            "retire-1",
	}
	if _, err := client.RetireManagedInferenceCatalogVersion(context.Background(), retire); err != nil {
		t.Fatal(err)
	}
	if retire.GetPrecondition() != nil || fake.retire == nil || !bytes.Equal(fake.retire.GetPrecondition().GetEtag(), []byte{3, 4}) {
		t.Fatalf("catalog retirement did not derive fresh version etag: input=%+v sent=%+v", retire, fake.retire)
	}
	if fake.rootReadCount != 1 || fake.versionReadCnt != 2 {
		t.Fatalf("expected fresh reads for every mutation, root=%d version=%d", fake.rootReadCount, fake.versionReadCnt)
	}

	withEvidence := proto.Clone(create).(*adminv1.CreateInferenceCatalogVersionRequest)
	withEvidence.ResourcePrecondition = &commonv1.EtagPrecondition{Etag: []byte{9}}
	if _, err := client.CreateManagedInferenceCatalogVersion(context.Background(), withEvidence); err == nil {
		t.Fatal("caller-supplied root precondition was accepted")
	}
	fake.versionETag = nil
	if _, err := client.ActivateManagedInferenceCatalogVersion(context.Background(), activate); err == nil {
		t.Fatal("catalog activation accepted a missing current etag")
	}
}
