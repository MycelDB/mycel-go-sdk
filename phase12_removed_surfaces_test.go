package mycel

import (
	"reflect"
	"testing"

	_ "github.com/myceldb/mycel-go-sdk/gen/go/mycel/admin/v1"
	_ "github.com/myceldb/mycel-go-sdk/gen/go/mycel/client/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
)

func TestPhase12RemovedServiceDescriptorsAreAbsent(t *testing.T) {
	for _, name := range []protoreflect.FullName{
		"mycel.client.v1.SemanticService",
		"mycel.client.v1.SearchService",
		"mycel.admin.v1.AdminSemanticService",
		"mycel.admin.v1.AdminSemanticMaintenanceService",
		"mycel.admin.v1.AdminSemanticMigrationService",
		"mycel.admin.v1.AdminLexicalMaintenanceService",
		"mycel.admin.v1.AdminIntelligenceAccessProfileService",
		"mycel.admin.v1.AdminIntelligenceAccessCredentialService",
		"mycel.admin.v1.AdminIntelligenceAccessGrantService",
		"mycel.admin.v1.AdminIntelligenceAccessPolicyService",
		"mycel.admin.v1.AdminIntelligenceAccessUsageService",
	} {
		if descriptor, err := protoregistry.GlobalFiles.FindDescriptorByName(name); err == nil {
			t.Fatalf("removed descriptor %s is registered as %T", name, descriptor)
		}
	}
}

func TestPhase12ClientTypesExposeOnlyReplacementServices(t *testing.T) {
	clientType := reflect.TypeOf(Client{})
	for _, name := range []string{"Search", "Semantic"} {
		if _, ok := clientType.FieldByName(name); ok {
			t.Fatalf("Client still exposes removed field %s", name)
		}
	}
	if _, ok := clientType.FieldByName("Retrieval"); !ok {
		t.Fatal("Client does not expose Retrieval")
	}

	adminType := reflect.TypeOf(AdminClient{})
	for _, name := range []string{"LexicalMaintenance", "Semantic", "SemanticMaintenance", "SemanticMigration", "InferenceProfiles", "InferenceCredentials", "InferenceGrants", "InferencePolicies", "InferenceUsage"} {
		if _, ok := adminType.FieldByName(name); ok {
			t.Fatalf("AdminClient still exposes removed field %s", name)
		}
	}
	for _, name := range []string{"ManagedProfiles", "ManagedCredentials", "InferenceAuthorization", "InferenceBudgets", "InferenceAttempts", "RetrievalMaintenance", "RetrievalStorage", "SearchProfiles"} {
		if _, ok := adminType.FieldByName(name); !ok {
			t.Fatalf("AdminClient does not expose replacement field %s", name)
		}
	}
}
