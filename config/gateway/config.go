package gateway

import (
	"context"

	"github.com/crossplane/upjet/v2/pkg/config"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// emptyIDPlaceholder is the Terraform ID of a resource that is not created
// yet. It is the same value as in config/external_name.go.
const emptyIDPlaceholder = "00000000-0000-0000-0000-000000000000"

// Configure configures the resources of the gateway group.
func Configure(p *config.Provider) {
	p.AddResourceConfigurator("infisical_gateway", func(r *config.Resource) {
		r.Kind = "Gateway"
		r.ShortGroup = "gateway"
	})

	p.AddResourceConfigurator("infisical_gateway_enrollment_token", func(r *config.Resource) {
		r.Kind = "EnrollmentToken"
		r.ShortGroup = "gateway"
		r.References["gateway_id"] = config.Reference{TerraformName: "infisical_gateway"}
		// The Terraform Read of an enrollment token only checks that the
		// gateway still uses token auth, and keeps the ID it was given, so a
		// token that was never minted would look as if it exists.
		r.TerraformPluginFrameworkIsStateEmptyFn = stateWithoutID
	})
}

// stateWithoutID reports whether the Terraform state has no ID, or only the
// ID of a resource that is not created yet.
func stateWithoutID(_ context.Context, state tftypes.Value, _ rschema.Schema) (bool, error) {
	var attributes map[string]tftypes.Value
	if err := state.As(&attributes); err != nil {
		return false, err
	}
	id, ok := attributes["id"]
	if !ok || id.IsNull() || !id.IsKnown() {
		return true, nil
	}
	var value string
	if err := id.As(&value); err != nil {
		return false, err
	}
	return value == "" || value == emptyIDPlaceholder, nil
}
