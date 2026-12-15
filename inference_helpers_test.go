package mycel

import (
	"context"
	"testing"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
	"google.golang.org/grpc"
)

type fakeInferenceAttemptClient struct {
	pageTokens []string
}

func (f *fakeInferenceAttemptClient) GetInferenceAttempt(context.Context, *adminv1.GetInferenceAttemptRequest, ...grpc.CallOption) (*adminv1.GetInferenceAttemptResponse, error) {
	return nil, nil
}

func (f *fakeInferenceAttemptClient) ListInferenceAttempts(_ context.Context, request *adminv1.ListInferenceAttemptsRequest, _ ...grpc.CallOption) (*adminv1.ListInferenceAttemptsResponse, error) {
	f.pageTokens = append(f.pageTokens, request.GetPageToken())
	if request.GetPageToken() == "" {
		return &adminv1.ListInferenceAttemptsResponse{Attempts: []*adminv1.InferenceAttempt{{InferenceAttemptId: "attempt-1"}}, NextPageToken: "page-2"}, nil
	}
	return &adminv1.ListInferenceAttemptsResponse{Attempts: []*adminv1.InferenceAttempt{{InferenceAttemptId: "attempt-2"}}}, nil
}

func (f *fakeInferenceAttemptClient) WatchInferenceAttempts(context.Context, *adminv1.WatchInferenceAttemptsRequest, ...grpc.CallOption) (grpc.ServerStreamingClient[adminv1.WatchInferenceAttemptsResponse], error) {
	return nil, nil
}

func TestInferenceAttemptOpaqueEvidenceCopiesAndTerminalState(t *testing.T) {
	attempt := &adminv1.InferenceAttempt{AuthorizationRevision: []byte{1, 2, 3}, State: commonv1.InferenceAttemptState_INFERENCE_ATTEMPT_STATE_AMBIGUOUS}
	revision := InferenceAttemptAuthorizationRevision(attempt)
	attempt.AuthorizationRevision[0] = 9
	bytes := revision.Bytes()
	bytes[1] = 8
	if got := revision.Bytes(); got[0] != 1 || got[1] != 2 || !IsInferenceAttemptTerminal(attempt) {
		t.Fatalf("opaque revision or terminal state changed: %v", got)
	}
	cursor := &adminv1.InferenceAttemptWatchCursor{Token: []byte{4, 5, 6}}
	token := InferenceAttemptCursorToken(cursor)
	cursor.Token[0] = 0
	if got := token.Bytes(); got[0] != 4 {
		t.Fatalf("opaque cursor token changed: %v", got)
	}
}

func TestListAllInferenceAttemptsPreservesRequestAndPaginates(t *testing.T) {
	fake := &fakeInferenceAttemptClient{}
	client := &AdminClient{InferenceAttempts: fake}
	request := &adminv1.ListInferenceAttemptsRequest{PageSize: 1, PageToken: ""}
	items, err := client.ListAllInferenceAttempts(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].GetInferenceAttemptId() != "attempt-1" || items[1].GetInferenceAttemptId() != "attempt-2" {
		t.Fatalf("attempts = %+v", items)
	}
	if request.GetPageToken() != "" || len(fake.pageTokens) != 2 || fake.pageTokens[1] != "page-2" {
		t.Fatalf("request mutated or pagination missed: request=%q tokens=%v", request.GetPageToken(), fake.pageTokens)
	}
}
