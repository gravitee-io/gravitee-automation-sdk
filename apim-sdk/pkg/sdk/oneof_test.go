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
	"encoding/json"
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestOneOf_RoundTrip(t *testing.T) {
	tests := []struct {
		name    string
		wire    string
		value   any
		variant func(any) any
	}{
		{
			name:    "listener",
			wire:    `{"type":"KAFKA","host":"kafka.local","port":9092}`,
			value:   &OneOfListener{},
			variant: func(v any) any { return v.(*OneOfListener).Kafka },
		},
		{
			name:    "MQTT listener",
			wire:    `{"type":"MQTT","host":"broker"}`,
			value:   &OneOfListener{},
			variant: func(v any) any { return v.(*OneOfListener).Mqtt },
		},
		{
			name:    "selector",
			wire:    `{"type":"CONDITION","condition":"{#request.headers['x'] != null}"}`,
			value:   &OneOfSelector{},
			variant: func(v any) any { return v.(*OneOfSelector).Condition },
		},
		{
			name:    "catalog MCP server auth",
			wire:    `{"type":"HEADER","name":"X-Token"}`,
			value:   &OneOfAimCatalogMcpServerAuth{},
			variant: func(v any) any { return v.(*OneOfAimCatalogMcpServerAuth).Header },
		},
		{
			name:    "MCP proxy upstream auth",
			wire:    `{"type":"API_KEY","apiKeyHeader":"X-Api-Key"}`,
			value:   &OneOfAimMcpProxyUpstreamAuth{},
			variant: func(v any) any { return v.(*OneOfAimMcpProxyUpstreamAuth).ApiKey },
		},
		{
			name:    "MCP proxy passthrough upstream auth",
			wire:    `{"type":"PASSTHROUGH"}`,
			value:   &OneOfAimMcpProxyUpstreamAuth{},
			variant: func(v any) any { return v.(*OneOfAimMcpProxyUpstreamAuth).Passthrough },
		},
		{
			name:    "MCP proxy plan security",
			wire:    `{"type":"API_KEY","source":"HEADER","apiKeyHeader":"X-Key","propagateApiKey":true}`,
			value:   &OneOfAimMcpProxyPlanSecurity{},
			variant: func(v any) any { return v.(*OneOfAimMcpProxyPlanSecurity).ApiKey },
		},
		{
			name:    "MCP proxy flow selector",
			wire:    `{"type":"MCP","methods":["tools/call"]}`,
			value:   &OneOfAimMcpProxyFlowSelector{},
			variant: func(v any) any { return v.(*OneOfAimMcpProxyFlowSelector).Mcp },
		},
		{
			name:    "MCP proxy identity provider",
			wire:    `{"type":"GRAVITEE_AM","name":"am"}`,
			value:   &OneOfAimMcpProxyIdentityProvider{},
			variant: func(v any) any { return v.(*OneOfAimMcpProxyIdentityProvider).GraviteeAm },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NoError(t, json.Unmarshal([]byte(tt.wire), tt.value))
			assert.NotNil(t, tt.variant(tt.value))

			out, err := json.Marshal(tt.value)
			require.NoError(t, err)
			assert.JSONEq(t, tt.wire, string(out))
		})
	}
}

// A spec sync that adds a variant to a polymorphic type fails here until its OneOf struct gets the field: without it, a
// read of the new variant fails with an unknown type.
func TestOneOf_EveryDiscriminatorValueHasAVariant(t *testing.T) {
	// One entry per x-go-type: OneOf<Name> in overlays/oneof.yaml.
	oneOfs := map[string]any{
		"Listener":                    OneOfListener{},
		"Selector":                    OneOfSelector{},
		"AimCatalogMcpServerAuth":     OneOfAimCatalogMcpServerAuth{},
		"AimMcpProxyUpstreamAuth":     OneOfAimMcpProxyUpstreamAuth{},
		"AimMcpProxyPlanSecurity":     OneOfAimMcpProxyPlanSecurity{},
		"AimMcpProxyFlowSelector":     OneOfAimMcpProxyFlowSelector{},
		"AimMcpProxyIdentityProvider": OneOfAimMcpProxyIdentityProvider{},
	}

	raw, err := os.ReadFile("../../overlays/oneof.yaml")
	require.NoError(t, err)
	var overlay struct {
		Actions []struct {
			Target string         `yaml:"target"`
			Update map[string]any `yaml:"update"`
		} `yaml:"actions"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &overlay))
	var overlaid []string
	for _, action := range overlay.Actions {
		if goType, _ := action.Update["x-go-type"].(string); strings.HasPrefix(goType, "OneOf") {
			overlaid = append(overlaid, strings.TrimPrefix(action.Target, "$.components.schemas."))
		}
	}
	assert.ElementsMatch(t, overlaid, slices.Collect(maps.Keys(oneOfs)), "the OneOf types of overlays/oneof.yaml")

	raw, err = os.ReadFile("../../openapi/openapi.yaml")
	require.NoError(t, err)
	var spec struct {
		Components struct {
			Schemas map[string]struct {
				Discriminator struct {
					Mapping map[string]string `yaml:"mapping"`
				} `yaml:"discriminator"`
			} `yaml:"schemas"`
		} `yaml:"components"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &spec))
	for schema, oneOf := range oneOfs {
		t.Run(schema, func(t *testing.T) {
			mapping := spec.Components.Schemas[schema].Discriminator.Mapping
			require.NotEmpty(t, mapping, "%s has no discriminator mapping", schema)
			typ := reflect.TypeOf(oneOf)
			var variants []string
			for field := range typ.Fields() {
				variants = append(variants, field.Tag.Get("oneof"))
			}
			assert.ElementsMatch(t, slices.Collect(maps.Keys(mapping)), variants)
		})
	}
}

func TestOneOf_UnknownTypeErrors(t *testing.T) {
	var listener OneOfListener
	err := json.Unmarshal([]byte(`{"type":"GRPC"}`), &listener)
	assert.ErrorContains(t, err, `unknown type "GRPC"`)
}

func TestOneOf_TwoVariantsErrors(t *testing.T) {
	listener := OneOfListener{Http: &HttpListener{}, Tcp: &TcpListener{}}
	_, err := json.Marshal(listener)
	assert.ErrorContains(t, err, "more than one variant set")
}

func TestOneOf_ZeroValueIsNull(t *testing.T) {
	out, err := json.Marshal(OneOfSelector{})
	require.NoError(t, err)
	assert.Equal(t, "null", string(out))
}

func TestOneOf_NestedVariantKeepsItsFields(t *testing.T) {
	wire := `{"serverUrl":"https://mcp.local","upstreamAuth":{"type":"API_KEY","apiKeyHeader":"X-Api-Key"}}`
	var proxy AimMcpProxyProxy
	require.NoError(t, json.Unmarshal([]byte(wire), &proxy))
	require.NotNil(t, proxy.UpstreamAuth.ApiKey)
	assert.Equal(t, "X-Api-Key", proxy.UpstreamAuth.ApiKey.ApiKeyHeader)

	out, err := json.Marshal(proxy)
	require.NoError(t, err)
	assert.JSONEq(t, wire, string(out))
}
