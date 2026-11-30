package identity

import (
	"context"
	"testing"

	"github.com/cloudnative-pg/cnpg-i/pkg/identity"
)

func TestGetPluginCapabilitiesAdvertisesLifecycleAndReconcilerHooks(t *testing.T) {
	result, err := Implementation{}.GetPluginCapabilities(
		context.Background(),
		&identity.GetPluginCapabilitiesRequest{},
	)
	if err != nil {
		t.Fatalf("GetPluginCapabilities: %v", err)
	}

	got := map[identity.PluginCapability_Service_Type]bool{}
	for _, capability := range result.GetCapabilities() {
		got[capability.GetService().GetType()] = true
	}

	if !got[identity.PluginCapability_Service_TYPE_LIFECYCLE_SERVICE] {
		t.Fatal("expected lifecycle service capability")
	}
	if !got[identity.PluginCapability_Service_TYPE_RECONCILER_HOOKS] {
		t.Fatal("expected reconciler hooks capability")
	}
}
