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

package main

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	stringSchema = &openapi3.Schema{Type: &openapi3.Types{openapi3.TypeString}}
	objectSchema = &openapi3.Schema{Type: &openapi3.Types{openapi3.TypeObject}, Properties: openapi3.Schemas{"name": {}}}
)

// required is a property the SDK holds as a value, optional one it holds as a pointer.
func required(name string, s codegen.Schema) codegen.Property {
	return codegen.Property{JsonFieldName: name, Schema: s, Required: true}
}

func optional(name string, s codegen.Schema) codegen.Property {
	return codegen.Property{JsonFieldName: name, Schema: s}
}

func goType(t string) codegen.Schema { return codegen.Schema{GoType: t} }

// ref is a $ref property's schema: its Go type is the referenced type's name.
func ref(name string, schema *openapi3.Schema) codegen.Schema {
	return codegen.Schema{GoType: name, DefineViaAlias: true, OAPISchema: schema}
}

func listOf(elem codegen.Schema) codegen.Schema {
	return codegen.Schema{GoType: "[]" + elem.TypeDecl(), ArrayType: &elem, SkipOptionalPointer: true}
}

func mapOf(elem codegen.Schema) codegen.Schema {
	return codegen.Schema{GoType: "map[string]" + elem.TypeDecl(), AdditionalPropertiesType: &elem, SkipOptionalPointer: true}
}

func TestSnake(t *testing.T) {
	assert.Equal(t, "allow_multi_jwt_oauth2_subscriptions", snake("allowMultiJwtOauth2Subscriptions"))
	assert.Equal(t, "source_id", snake("sourceId"))
	assert.Equal(t, "hrid", snake("hrid"))
	assert.Equal(t, "api_url", snake("apiURL"))
	assert.Equal(t, "x_gravitee_header", snake("x-gravitee-header"))
}

// One case per mapping row: SDK Go type → framework value and attr.Type.
func TestTfValueAndAttrType(t *testing.T) {
	tests := []struct {
		name     string
		schema   codegen.Schema
		value    string
		attrType string
	}{
		{"string", goType("string"), "types.String", "types.StringType"},
		{"enum", ref("PlanMode", stringSchema), "types.String", "types.StringType"},
		{"inline enum", codegen.Schema{GoType: "string", RefType: "HttpMethod", OAPISchema: stringSchema}, "types.String", "types.StringType"},
		{"bool", goType("bool"), "types.Bool", "types.BoolType"},
		{"int32", goType("int32"), "types.Int32", "types.Int32Type"},
		{"int", goType("int"), "types.Int64", "types.Int64Type"},
		{"int64", goType("int64"), "types.Int64", "types.Int64Type"},
		{"float64", goType("float64"), "types.Float64", "types.Float64Type"},
		{"timestamp", goType("time.Time"), "types.String", "types.StringType"},
		{"slice", listOf(goType("string")), "types.List", "types.ListType{ElemType: types.StringType}"},
		{"map", mapOf(goType("string")), "types.Map", "types.MapType{ElemType: types.StringType}"},
		{"struct", ref("GroupMember", objectSchema), "types.Object", "types.ObjectType{AttrTypes: GroupMember{}.AttrTypes()}"},
		{"polymorphic", ref("Listener", &openapi3.Schema{Extensions: map[string]any{"x-go-type": "OneOfListener"}}), "types.Object", "types.ObjectType{AttrTypes: Listener{}.AttrTypes()}"},
		{"unstructured", goType("unstructured.Unstructured"), "jsontypes.Normalized", "jsontypes.NormalizedType{}"},
		{"stringified", goType("unstructured.Stringified"), "jsontypes.Normalized", "jsontypes.NormalizedType{}"},
		{"free-form map", goType("map[string]interface{}"), "jsontypes.Normalized", "jsontypes.NormalizedType{}"},
		{"interface", goType("interface{}"), "jsontypes.Normalized", "jsontypes.NormalizedType{}"},
		{"map of maps", mapOf(mapOf(ref("ResponseTemplate", objectSchema))), "types.Map", "types.MapType{ElemType: types.MapType{ElemType: types.ObjectType{AttrTypes: ResponseTemplate{}.AttrTypes()}}}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := required("field", tt.schema)
			value, err := tfValue(p)
			require.NoError(t, err)
			assert.Equal(t, tt.value, value)
			attrType, err := tfAttrType(p)
			require.NoError(t, err)
			assert.Equal(t, tt.attrType, attrType)
		})
	}
}

func TestToSDKAndFromSDK(t *testing.T) {
	tests := []struct {
		name string
		prop codegen.Property
		to   string
		from string
	}{
		{"string", required("source", goType("string")),
			"conv.StringToSDK(m.Source)", "conv.StringFromSDK(v.Source, m.Source)"},
		{"optional string", optional("description", goType("string")),
			"conv.StringPointerToSDK(m.Description)", "conv.StringPointerFromSDK(v.Description)"},
		{"enum", required("mode", ref("PlanMode", stringSchema)),
			"conv.EnumToSDK[sdk.PlanMode](m.Mode)", "conv.EnumFromSDK(v.Mode, m.Mode)"},
		{"optional enum", optional("mode", ref("PlanMode", stringSchema)),
			"conv.EnumPointerToSDK[sdk.PlanMode](m.Mode)", "conv.EnumPointerFromSDK(v.Mode)"},
		{"int", optional("order", goType("int")),
			"conv.IntPointerToSDK(m.Order)", "conv.IntPointerFromSDK(v.Order)"},
		{"timestamp", required("createdAt", goType("time.Time")),
			"conv.TimeToSDK(&diags, m.CreatedAt)", "conv.TimeFromSDK(v.CreatedAt, m.CreatedAt)"},
		{"optional timestamp", optional("updatedAt", goType("time.Time")),
			"conv.TimePointerToSDK(&diags, m.UpdatedAt)", "conv.TimePointerFromSDK(v.UpdatedAt, m.UpdatedAt)"},
		{"list of timestamps", optional("dates", listOf(goType("time.Time"))),
			"conv.ListToSDK(ctx, &diags, m.Dates, conv.TimeTo)",
			"conv.ListFromSDK(ctx, &diags, v.Dates, m.Dates, types.StringType, conv.ScalarFrom(conv.TimeValue))"},
		{"list of strings", optional("tags", listOf(goType("string"))),
			"conv.ListToSDK(ctx, &diags, m.Tags, conv.ScalarTo(conv.StringToSDK))",
			"conv.ListFromSDK(ctx, &diags, v.Tags, m.Tags, types.StringType, conv.ScalarFrom(types.StringValue))"},
		{"list of enums", optional("methods", listOf(ref("HttpMethod", stringSchema))),
			"conv.ListToSDK(ctx, &diags, m.Methods, conv.ScalarTo(conv.EnumToSDK[sdk.HttpMethod]))",
			"conv.ListFromSDK(ctx, &diags, v.Methods, m.Methods, types.StringType, conv.ScalarFrom(conv.EnumValue[sdk.HttpMethod]))"},
		{"list of objects", optional("members", listOf(ref("GroupMember", objectSchema))),
			"conv.ListToSDK(ctx, &diags, m.Members, conv.ObjectTo(GroupMember.ToSDK))",
			"conv.ListFromSDK(ctx, &diags, v.Members, m.Members, types.ObjectType{AttrTypes: GroupMember{}.AttrTypes()}, conv.ObjectFrom(GroupMember{}.AttrTypes(), (*GroupMember).FromSDK))"},
		{"map of strings", optional("roles", mapOf(goType("string"))),
			"conv.MapToSDK(ctx, &diags, m.Roles, conv.ScalarTo(conv.StringToSDK))",
			"conv.MapFromSDK(ctx, &diags, v.Roles, m.Roles, types.StringType, conv.ScalarFrom(types.StringValue))"},
		{"map of maps", optional("responseTemplates", mapOf(mapOf(ref("ResponseTemplate", objectSchema)))),
			"conv.MapToSDK(ctx, &diags, m.ResponseTemplates, conv.MapTo(conv.ObjectTo(ResponseTemplate.ToSDK)))",
			"conv.MapFromSDK(ctx, &diags, v.ResponseTemplates, m.ResponseTemplates, types.MapType{ElemType: types.ObjectType{AttrTypes: ResponseTemplate{}.AttrTypes()}}, conv.MapFrom(types.ObjectType{AttrTypes: ResponseTemplate{}.AttrTypes()}, conv.ObjectFrom(ResponseTemplate{}.AttrTypes(), (*ResponseTemplate).FromSDK)))"},
		{"object", required("provider", ref("HttpDictionaryProvider", objectSchema)),
			"conv.ObjectToSDK(ctx, &diags, m.Provider, HttpDictionaryProvider.ToSDK)",
			"conv.ObjectFromSDK(ctx, &diags, v.Provider, m.Provider, HttpDictionaryProvider{}.AttrTypes(), (*HttpDictionaryProvider).FromSDK)"},
		{"optional object", optional("defaultMemberRoles", ref("GroupDefaultMemberRoles", objectSchema)),
			"conv.ObjectPointerToSDK(ctx, &diags, m.DefaultMemberRoles, GroupDefaultMemberRoles.ToSDK)",
			"conv.ObjectPointerFromSDK(ctx, &diags, v.DefaultMemberRoles, m.DefaultMemberRoles, GroupDefaultMemberRoles{}.AttrTypes(), (*GroupDefaultMemberRoles).FromSDK)"},
		{"free-form", optional("configuration", goType("unstructured.Unstructured")),
			"conv.JSONPointerToSDK[unstructured.Unstructured](ctx, &diags, m.Configuration)",
			"conv.JSONPointerFromSDK(ctx, &diags, v.Configuration, m.Configuration)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			to, err := toSDK(tt.prop)
			require.NoError(t, err)
			assert.Equal(t, tt.to, to)
			from, err := fromSDK(tt.prop)
			require.NoError(t, err)
			assert.Equal(t, tt.from, from)
		})
	}
}

func TestAnonymousStructNeedsManualMark(t *testing.T) {
	p := optional("consoleNotification", goType("struct {\n\tGroups []string `json:\"groups\"`\n}"))
	value, err := tfValue(p)
	require.NoError(t, err)
	assert.Equal(t, "types.Object", value)
	_, err = toSDK(p)
	assert.ErrorContains(t, err, "consoleNotification: an anonymous struct has no model type")
}

func TestTerraformMark(t *testing.T) {
	skip := map[string]any{"x-terraform": "skip"}
	manual := map[string]any{"x-terraform": "manual"}

	mark, err := terraformMark(codegen.Property{Extensions: skip, Schema: goType("string")})
	require.NoError(t, err)
	assert.Equal(t, markSkip, mark)

	mark, err = terraformMark(codegen.TypeDefinition{Schema: codegen.Schema{OAPISchema: &openapi3.Schema{Extensions: manual}}})
	require.NoError(t, err)
	assert.Equal(t, markManual, mark)

	// A $ref property sees the referenced schema's extensions: the schema's mark is not the property's.
	marked := &openapi3.Schema{Type: &openapi3.Types{openapi3.TypeObject}, Extensions: manual}
	mark, err = terraformMark(codegen.Property{Extensions: manual, Schema: ref("PrimaryOwner", marked)})
	require.NoError(t, err)
	assert.Empty(t, mark)

	mark, err = terraformMark(codegen.Property{Extensions: skip, Schema: ref("PrimaryOwner", objectSchema)})
	require.NoError(t, err)
	assert.Equal(t, markSkip, mark)
}

func TestModelKind(t *testing.T) {
	assert.Equal(t, "struct", modelKind(codegen.TypeDefinition{TypeName: "Group", Schema: codegen.Schema{GoType: "struct {\n}", OAPISchema: objectSchema}}))
	assert.Equal(t, "alias", modelKind(codegen.TypeDefinition{TypeName: "GroupSpec", Schema: codegen.Schema{GoType: "Group", DefineViaAlias: true}}))
	assert.Equal(t, "alias", modelKind(codegen.TypeDefinition{TypeName: "Listener",
		Schema: ref("OneOfListener", &openapi3.Schema{Extensions: map[string]any{"x-go-type": "OneOfListener"}})}))
	assert.Empty(t, modelKind(codegen.TypeDefinition{TypeName: "Hrid", Schema: codegen.Schema{GoType: "string", DefineViaAlias: true, OAPISchema: stringSchema}}))
	assert.Empty(t, modelKind(codegen.TypeDefinition{TypeName: "PlanMode", Schema: codegen.Schema{GoType: "string", OAPISchema: stringSchema}}))
}
