package mycel

import (
	"bytes"
	"context"
	"testing"
	"time"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestSchemaPlanHandleBuildsOpaqueApplyRequest(t *testing.T) {
	plan := &adminv1.SchemaPlan{SchemaPlanId: "plan-1", DomainId: "domain-1", StructuralFingerprint: []byte{1, 2}, BaseRevision: &commonv1.DomainRevision{ConsistencyDomainId: "domain-1", Revision: 9}}
	handle, err := SchemaPlanHandleFromProto(plan)
	if err != nil {
		t.Fatal(err)
	}
	plan.StructuralFingerprint[0] = 9
	plan.BaseRevision.Revision = 10
	request, err := handle.ApplyRequest("apply-1")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(request.GetExpectedPlanFingerprint(), []byte{1, 2}) || request.GetExpectedBaseRevision().GetRevision() != 9 {
		t.Fatalf("apply request did not preserve opaque plan evidence: %+v", request)
	}
	request.ExpectedPlanFingerprint[0] = 8
	again, err := handle.ApplyRequest("apply-2")
	if err != nil || again.GetExpectedPlanFingerprint()[0] != 1 {
		t.Fatalf("apply request mutation escaped handle: %+v %v", again, err)
	}
}

func TestEffectiveCapabilitiesNormalizeWithoutClaimingCompleteness(t *testing.T) {
	capabilities := EffectiveCapabilitiesFromResponse(&commonv1.GetMyAccessResponse{EffectiveCapabilities: []string{" Query.Run ", "schema.apply"}, Complete: false, Warnings: []string{"partial"}})
	if !capabilities.Has("query.run") || !capabilities.Has("SCHEMA.APPLY") || capabilities.Complete() {
		t.Fatalf("unexpected capability snapshot: %+v", capabilities)
	}
	warnings := capabilities.Warnings()
	warnings[0] = "changed"
	if capabilities.Warnings()[0] != "partial" {
		t.Fatal("warnings were not copied")
	}
}

func TestInferenceAttemptWatchCursorRoundTripAndResume(t *testing.T) {
	expires := time.Now().UTC().Truncate(time.Second)
	cursor, err := InferenceAttemptWatchCursorFromProto(&adminv1.InferenceAttemptWatchCursor{Sequence: 9007199254740993, Token: []byte{1, 2, 3}, ExpireTime: timestamppb.New(expires)})
	if err != nil {
		t.Fatal(err)
	}
	request, err := ResumeInferenceAttemptWatchRequest(&adminv1.WatchInferenceAttemptsRequest{State: []commonv1.InferenceAttemptState{commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_PROVIDER_STARTED}}, cursor)
	if err != nil {
		t.Fatal(err)
	}
	if cursor.Sequence() != "9007199254740993" || request.GetCursor().GetSequence() != 9007199254740993 || !request.GetCursor().GetExpireTime().AsTime().Equal(expires) {
		t.Fatalf("cursor did not round trip: %+v", request.GetCursor())
	}
	request.Cursor.Token[0] = 9
	again, err := cursor.Proto()
	if err != nil || again.GetToken()[0] != 1 {
		t.Fatal("cursor token mutation escaped opaque copy")
	}
}

type fakeCredentialClient struct {
	adminv1.AdminInferenceCredentialServiceClient
	createRequest *adminv1.CreateInferenceCredentialRequest
}

func (f *fakeCredentialClient) CreateInferenceCredential(_ context.Context, request *adminv1.CreateInferenceCredentialRequest, _ ...grpc.CallOption) (*adminv1.CreateInferenceCredentialResponse, error) {
	f.createRequest = request
	if !bytes.Equal(request.GetSecretValue(), []byte("secret")) {
		return nil, context.Canceled
	}
	return &adminv1.CreateInferenceCredentialResponse{}, nil
}

func TestCreateManagedInferenceCredentialUsesAndClearsPrivateRequestCopy(t *testing.T) {
	fake := &fakeCredentialClient{}
	client := &AdminClient{ManagedCredentials: fake}
	base := &adminv1.CreateInferenceCredentialRequest{InferenceCredentialId: "credential-1"}
	secret := []byte("secret")
	if _, err := client.CreateManagedInferenceCredential(context.Background(), base, secret); err != nil {
		t.Fatal(err)
	}
	if len(base.GetSecretValue()) != 0 || !bytes.Equal(secret, []byte("secret")) {
		t.Fatal("caller-owned input was mutated")
	}
	if fake.createRequest == nil || !bytes.Equal(fake.createRequest.GetSecretValue(), make([]byte, len("secret"))) {
		t.Fatalf("SDK-owned request secret was retained: %v", fake.createRequest.GetSecretValue())
	}
	if _, err := client.CreateManagedInferenceCredential(context.Background(), &adminv1.CreateInferenceCredentialRequest{SecretValue: []byte("embedded")}, secret); err == nil {
		t.Fatal("embedded generated-request secret was accepted")
	}
}

type fakeEmbeddingDefinitionClient struct {
	adminv1.AdminEmbeddingDefinitionServiceClient
	tokens []string
}

func (f *fakeEmbeddingDefinitionClient) ListEmbeddingDefinitions(_ context.Context, request *adminv1.ListEmbeddingDefinitionsRequest, _ ...grpc.CallOption) (*adminv1.ListEmbeddingDefinitionsResponse, error) {
	f.tokens = append(f.tokens, request.GetPageToken())
	if request.GetPageToken() == "" {
		return &adminv1.ListEmbeddingDefinitionsResponse{EmbeddingDefinitions: []*adminv1.EmbeddingDefinition{{EmbeddingDefinitionId: "definition-1"}}, NextPageToken: "page-2"}, nil
	}
	return &adminv1.ListEmbeddingDefinitionsResponse{EmbeddingDefinitions: []*adminv1.EmbeddingDefinition{{EmbeddingDefinitionId: "definition-2"}}}, nil
}

func TestPhase3PaginationRejectsRepeatedPageToken(t *testing.T) {
	calls := 0
	_, err := collectPhase3Pages(func(string) ([]*adminv1.EmbeddingDefinition, string, error) {
		calls++
		return nil, "repeated", nil
	})
	if err == nil || calls != 2 {
		t.Fatalf("repeated page token was not rejected: calls=%d err=%v", calls, err)
	}
}

func TestListAllEmbeddingDefinitionsPreservesRequestAndPaginates(t *testing.T) {
	fake := &fakeEmbeddingDefinitionClient{}
	client := &AdminClient{EmbeddingDefinitions: fake}
	request := &adminv1.ListEmbeddingDefinitionsRequest{PageSize: 1}
	items, err := client.ListAllEmbeddingDefinitions(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[1].GetEmbeddingDefinitionId() != "definition-2" || request.GetPageToken() != "" || len(fake.tokens) != 2 {
		t.Fatalf("unexpected pagination result: items=%v request=%+v tokens=%v", items, request, fake.tokens)
	}
}
