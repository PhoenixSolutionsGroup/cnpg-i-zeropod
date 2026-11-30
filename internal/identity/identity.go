// Package identity implements the CNPG-I identity service.
package identity

import (
	"context"

	"github.com/cloudnative-pg/cnpg-i/pkg/identity"

	"github.com/cnpg-i-zeropod/cnpg-i-zeropod/pkg/metadata"
)

// Implementation is the implementation of the identity service.
type Implementation struct {
	identity.IdentityServer
}

// GetPluginMetadata returns the plugin's metadata.
func (Implementation) GetPluginMetadata(
	context.Context,
	*identity.GetPluginMetadataRequest,
) (*identity.GetPluginMetadataResponse, error) {
	return &metadata.Data, nil
}

func (Implementation) GetPluginCapabilities(
	context.Context,
	*identity.GetPluginCapabilitiesRequest,
) (*identity.GetPluginCapabilitiesResponse, error) {
	return &identity.GetPluginCapabilitiesResponse{
		Capabilities: []*identity.PluginCapability{
			serviceCapability(identity.PluginCapability_Service_TYPE_LIFECYCLE_SERVICE),
			serviceCapability(identity.PluginCapability_Service_TYPE_RECONCILER_HOOKS),
		},
	}, nil
}

func serviceCapability(capabilityType identity.PluginCapability_Service_Type) *identity.PluginCapability {
	return &identity.PluginCapability{
		Type: &identity.PluginCapability_Service_{
			Service: &identity.PluginCapability_Service{Type: capabilityType},
		},
	}
}

// Probe returns the plugin's health status.
func (Implementation) Probe(
	context.Context,
	*identity.ProbeRequest,
) (*identity.ProbeResponse, error) {
	return &identity.ProbeResponse{Ready: true}, nil
}
