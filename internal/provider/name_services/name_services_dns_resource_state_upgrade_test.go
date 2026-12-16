package name_services

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestNameServicesDNSResourceUpgradeStateV0(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	priorSchema := nameServicesDNSResourceSchemaV0()
	currentSchema := nameServicesDNSResourceSchema()
	dynamicDNSAttrTypes := map[string]attr.Type{
		"enabled":              types.BoolType,
		"fqdn":                 types.StringType,
		"skip_fqdn_validation": types.BoolType,
		"time_to_live":         types.StringType,
		"use_secure":           types.BoolType,
	}
	legacyData := NameServicesDNSResourceModel{
		CxProfileName:        types.StringValue("test-profile"),
		SVMName:              types.StringValue("test-svm"),
		ID:                   types.StringValue("test-svm-uuid"),
		SkipConfigValidation: types.BoolValue(false),
		Domains: []types.String{
			types.StringValue("example.com"),
		},
		NameServers: []types.String{
			types.StringValue("10.192.0.250"),
		},
		DynamicDNS: types.ObjectNull(dynamicDNSAttrTypes),
	}
	priorState := tfsdk.State{Schema: priorSchema}
	diags := priorState.Set(ctx, &legacyData)
	if diags.HasError() {
		t.Fatalf("failed to construct version 0 state: %v", diags)
	}

	upgrader, ok := (&NameServicesDNSResource{}).UpgradeState(ctx)[0]
	if !ok {
		t.Fatal("version 0 state upgrader is not registered")
	}

	req := resource.UpgradeStateRequest{State: &priorState}
	resp := resource.UpgradeStateResponse{
		State: tfsdk.State{Schema: currentSchema},
	}
	upgrader.StateUpgrader(ctx, req, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("state upgrade returned errors: %v", resp.Diagnostics)
	}

	var upgradedData NameServicesDNSResourceModel
	diags = resp.State.Get(ctx, &upgradedData)
	if diags.HasError() {
		t.Fatalf("failed to read upgraded state: %v", diags)
	}

	if !upgradedData.SkipConfigValidation.IsNull() {
		t.Fatalf("skip_config_validation must be null after upgrade, got: %s", upgradedData.SkipConfigValidation)
	}
	if !upgradedData.CxProfileName.Equal(legacyData.CxProfileName) ||
		!upgradedData.SVMName.Equal(legacyData.SVMName) ||
		!upgradedData.ID.Equal(legacyData.ID) {
		t.Fatal("state upgrade did not preserve resource identity fields")
	}
	if len(upgradedData.Domains) != 1 || !upgradedData.Domains[0].Equal(legacyData.Domains[0]) {
		t.Fatal("state upgrade did not preserve dns_domains")
	}
	if len(upgradedData.NameServers) != 1 || !upgradedData.NameServers[0].Equal(legacyData.NameServers[0]) {
		t.Fatal("state upgrade did not preserve name_servers")
	}
	if !upgradedData.DynamicDNS.Equal(legacyData.DynamicDNS) {
		t.Fatal("state upgrade did not preserve dynamic_dns")
	}
	if priorSchema.Version != 0 || currentSchema.Version != 1 {
		t.Fatalf("unexpected schema versions: prior=%d current=%d", priorSchema.Version, currentSchema.Version)
	}
}
