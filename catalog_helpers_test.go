package mycel

import (
	"bytes"
	"testing"

	adminv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	commonv1 "github.com/myceldb/mycel-go-sdk/gen/go/mycel/common/v1"
)

func TestOpaqueETagCopiesBytesAndBuildsPrecondition(t *testing.T) {
	raw := []byte{1, 2, 3}
	resource := &adminv1.EmbeddingType{Etag: raw}
	etag := EmbeddingTypeETag(resource)
	raw[0] = 9
	if got := etag.Bytes(); !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatalf("etag bytes = %v", got)
	}
	precondition := etag.Precondition()
	precondition.Etag[1] = 8
	if got := etag.Bytes(); !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatalf("precondition mutation escaped opaque copy: %v", got)
	}
	fromResource := EmbeddingTypeETag(&adminv1.EmbeddingType{Etag: []byte{4, 5}})
	if !bytes.Equal(fromResource.Bytes(), []byte{4, 5}) {
		t.Fatalf("resource etag = %v", fromResource.Bytes())
	}
}

func TestParseEmbeddingTypeLifecycle(t *testing.T) {
	got, err := ParseEmbeddingTypeLifecycle(commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_DEPRECATED)
	if err != nil || got != EmbeddingTypeDeprecated {
		t.Fatalf("ParseEmbeddingTypeLifecycle() = %q, %v", got, err)
	}
	if _, err := ParseEmbeddingTypeLifecycle(commonv1.ResourceLifecycle_RESOURCE_LIFECYCLE_UNSPECIFIED); err == nil {
		t.Fatal("unspecified lifecycle parsed successfully")
	}
}
