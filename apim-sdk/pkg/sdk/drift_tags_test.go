// Copyright (C) 2015 The Gravitee team (http://gravitee.io)
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//         http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package sdk

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The drift overlay tags GKO relies on to accept values APIM fills in on its own; dropping one makes GKO report drift
// on every update.
func TestDriftTags_RemoteDefaults(t *testing.T) {
	const pluginConfig = "unstructured:ignore-remote-default"
	tests := []driftTag{
		{HttpSelector{}, "Path", "ignore-remote-default:/"},
		{HttpSelector{}, "PathOperator", "ignore-remote-default:STARTS_WITH"},
		{Entrypoint{}, "Qos", "ignore-remote-default:AUTO"},
		{FlowExecution{}, "Mode", "ignore-remote-default:case-insensitive,DEFAULT"},
		{AimMcpProxyGenericIdentityProvider{}, "UserInfoEndpoint", "ignore-remote-default:,/userinfo"},
		{APIResource{}, "Configuration", pluginConfig},
		{BaseStep{}, "Configuration", pluginConfig},
		{StepV4{}, "Configuration", pluginConfig},
		{EndpointV4{}, "Configuration", pluginConfig},
		{EndpointV4{}, "SharedConfigurationOverride", pluginConfig},
		{EndpointGroupV4{}, "SharedConfiguration", pluginConfig},
		{PageSource{}, "Configuration", pluginConfig},
		{PlanSecurity{}, "Configuration", pluginConfig},
		{ServiceV4{}, "Configuration", pluginConfig},
		{AimMcpProxyFlowStep{}, "Configuration", pluginConfig},
		{SubscriptionConsumerConfiguration{}, "EntrypointConfiguration", pluginConfig},
		{Documentation{}, "Configuration", "ignore-remote-default"},
		{DocumentationState{}, "Configuration", "ignore-remote-default"},
		{DocumentationOpenApiConfiguration{}, "Swagger", "ignore-remote-default"},
	}
	assertDriftTags(t, tests)
}

// APIM returns the block of the page's type for every such page, declared or not: each block of the configuration, the
// ones a later sync adds included, is accepted as it is until the manifest declares it.
func TestDriftTags_DocumentationConfigurationBlocks(t *testing.T) {
	typ := reflect.TypeFor[DocumentationConfiguration]()
	require.Positive(t, typ.NumField())
	for f := range typ.Fields() {
		t.Run(f.Name, func(t *testing.T) {
			assert.Equal(t, "ignore-remote-default", f.Tag.Get("drift"))
		})
	}
}

// A declared documentation configuration is compared setting by setting: a tag on one would hide a change made in the
// Console. Only the swagger block itself is tagged, in TestDriftTags_RemoteDefaults.
func TestDriftTags_DocumentationSettingsCompareExactly(t *testing.T) {
	for _, value := range []any{DocumentationOpenApiConfiguration{}, DocumentationSwaggerConfiguration{}} {
		typ := reflect.TypeOf(value)
		for f := range typ.Fields() {
			if typ == reflect.TypeFor[DocumentationOpenApiConfiguration]() && f.Name == "Swagger" {
				continue
			}
			t.Run(typ.Name()+"."+f.Name, func(t *testing.T) {
				_, tagged := f.Tag.Lookup("drift")
				assert.False(t, tagged)
			})
		}
	}
}

// GKO sends false for EnableFGA and MatchRequired, and the state may leave them out; GKO leaves FilterToolsList and
// RequireSubscription out unless true, and the state reports false. Neither must drift.
func TestDriftTags_McpProxyFalseIsUnset(t *testing.T) {
	assertDriftTags(t, []driftTag{
		{AimMcpProxyStudio{}, "EnableFGA", "empty-is-nil"},
		{AimMcpProxyFlowExecution{}, "MatchRequired", "empty-is-nil"},
		{AimMcpProxyStudio{}, "FilterToolsList", "empty-is-nil"},
		{AimMcpProxyOAuth2PlanSecurity{}, "RequireSubscription", "empty-is-nil"},
	})
}

// APIM stores the tags of an API as a set: their order never drifts, and a tag added in the Console to a proxy that
// declares none does.
func TestDriftTags_McpProxyTags(t *testing.T) {
	assertDriftTags(t, []driftTag{
		{AimMcpProxy{}, "Tags", "set:omitted-is-empty"},
	})
}

// The tags of GKO's AuthZ DTOs: the state sorts targets and parents and answers [] for none, and GKO's DTO held
// strict and active as bool, where absent and false compare equal, and tag as a string, where absent and "" do.
func TestDriftTags_Authz(t *testing.T) {
	assertDriftTags(t, []driftTag{
		{AuthzSchema{}, "Hrid", "ignore"},
		{AuthzSchema{}, "Target", "empty-is-nil"},
		{AuthzPdp{}, "Hrid", "ignore"},
		{AuthzPdp{}, "Endpoint", "empty-is-nil"},
		{AuthzPdp{}, "Strict", "empty-is-nil"},
		{AuthzPdp{}, "Tag", "empty-is-nil"},
		{AuthzEntity{}, "Hrid", "ignore"},
		{AuthzEntity{}, "Active", "empty-is-true"},
		{AuthzEntity{}, "Attributes", "unstructured"},
		{AuthzEntity{}, "Parents", "set:omitted-is-empty"},
		{AuthzEntity{}, "Targets", "set:omitted-is-empty"},
		{AuthzPolicy{}, "Hrid", "ignore"},
		{AuthzPolicy{}, "Targets", "set:omitted-is-empty"},
		{AuthzPdpState{}, "Errors", "ignore"},
		{AuthzPdpState{}, "RoutingScope", "ignore"},
		{AuthzPolicyState{}, "PolicyStatus", "ignore"},
	})
}

// The tags of GKO's shared policy group DTO: GKO swaps the hrid for the id of a legacy group, and a GET returns no
// steps to a caller that may not update the group.
func TestDriftTags_SharedPolicyGroup(t *testing.T) {
	assertDriftTags(t, []driftTag{
		{SharedPolicyGroup{}, "Hrid", "ignore"},
		{SharedPolicyGroup{}, "CrossId", "ignore"},
		{SharedPolicyGroup{}, "Steps", "empty-is-nil"},
	})
}

// APIM answers an empty list for every phase of a v4 flow, declared or not: each phase a sync adds needs the tag too.
func TestDriftTags_FlowPhasesEmptyIsNil(t *testing.T) {
	typ := reflect.TypeFor[FlowV4]()
	phases := 0
	for field := range typ.Fields() {
		if field.Type != reflect.TypeFor[[]StepV4]() {
			continue
		}
		phases++
		t.Run(field.Name, func(t *testing.T) {
			assert.Equal(t, "empty-is-nil", field.Tag.Get("drift"))
		})
	}
	require.Positive(t, phases, "FlowV4 has no []StepV4 phase")
}

type driftTag struct {
	value any
	field string
	want  string
}

func assertDriftTags(t *testing.T, tests []driftTag) {
	t.Helper()
	for _, tt := range tests {
		typ := reflect.TypeOf(tt.value)
		t.Run(typ.Name()+"."+tt.field, func(t *testing.T) {
			f, ok := typ.FieldByName(tt.field)
			if !ok {
				t.Fatalf("%s has no field %s", typ.Name(), tt.field)
			}
			assert.Equal(t, tt.want, f.Tag.Get("drift"))
		})
	}
}

// The Dictionary tags ported from GKO: an empty properties map, encrypted map or description is the same as an absent
// one, and a masked remote secret equals the manifest value.
func TestDriftTags_Dictionary(t *testing.T) {
	tests := []struct {
		value any
		field string
		want  string
	}{
		{ManualDictionary{}, "Properties", "empty-is-nil"},
		{ManualDictionary{}, "EncryptedProperties", "empty-is-nil"},
		{EncryptableValue{}, "Value", "masked"},
		{Dictionary{}, "Description", "empty-is-nil"},
	}
	for _, tt := range tests {
		typ := reflect.TypeOf(tt.value)
		t.Run(typ.Name()+"."+tt.field, func(t *testing.T) {
			f, ok := typ.FieldByName(tt.field)
			if !ok {
				t.Fatalf("%s has no field %s", typ.Name(), tt.field)
			}
			assert.Equal(t, tt.want, f.Tag.Get("drift"))
		})
	}
}
