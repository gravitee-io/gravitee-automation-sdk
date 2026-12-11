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

package conv

import (
	"context"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// member is a model as the generator writes one, for sdkMember.
type member struct {
	Source types.String `tfsdk:"source"`
	Roles  types.Map    `tfsdk:"roles"`
}

type sdkMember struct {
	Source string
	Roles  map[string]string
}

func (member) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"source": types.StringType,
		"roles":  types.MapType{ElemType: types.StringType},
	}
}

func (m member) ToSDK(ctx context.Context) (out sdkMember, diags diag.Diagnostics) {
	out.Source = StringToSDK(m.Source)
	out.Roles = MapToSDK(ctx, &diags, m.Roles, ScalarTo(StringToSDK))
	return out, diags
}

func (m *member) FromSDK(ctx context.Context, v sdkMember) (diags diag.Diagnostics) {
	m.Source = StringFromSDK(v.Source, m.Source)
	m.Roles = MapFromSDK(ctx, &diags, v.Roles, m.Roles, types.StringType, ScalarFrom(types.StringValue))
	return diags
}

type mode string

var (
	ctx         = context.Background()
	memberType  = types.ObjectType{AttrTypes: member{}.AttrTypes()}
	stringsNull = types.ListNull(types.StringType)
)

func memberObject(t *testing.T, m member) types.Object {
	t.Helper()
	obj, diags := types.ObjectValueFrom(ctx, member{}.AttrTypes(), m)
	require.False(t, diags.HasError(), diags)
	return obj
}

func strings(values ...string) types.List {
	elems := make([]attr.Value, len(values))
	for i, v := range values {
		elems[i] = types.StringValue(v)
	}
	return types.ListValueMust(types.StringType, elems)
}

// Model value → SDK

func TestToSDK_NullAndUnknownAreZero(t *testing.T) {
	var diags diag.Diagnostics
	for _, v := range []types.String{types.StringNull(), types.StringUnknown()} {
		assert.Empty(t, StringToSDK(v))
		assert.Nil(t, StringPointerToSDK(v))
		assert.Nil(t, EnumPointerToSDK[mode](v))
	}
	for _, v := range []types.List{stringsNull, types.ListUnknown(types.StringType)} {
		assert.Nil(t, ListToSDK(ctx, &diags, v, ScalarTo(StringToSDK)))
	}
	assert.Nil(t, MapToSDK(ctx, &diags, types.MapNull(types.StringType), ScalarTo(StringToSDK)))
	assert.Nil(t, ObjectPointerToSDK(ctx, &diags, types.ObjectUnknown(member{}.AttrTypes()), member.ToSDK))
	assert.Zero(t, ObjectToSDK(ctx, &diags, types.ObjectNull(member{}.AttrTypes()), member.ToSDK))
	assert.Nil(t, JSONPointerToSDK[map[string]any](ctx, &diags, jsontypes.NewNormalizedNull()))
	assert.Nil(t, IntPointerToSDK(types.Int64Unknown()))
	assert.False(t, diags.HasError(), diags)
}

func TestListToSDK_KnownEmptyIsEmptySlice(t *testing.T) {
	var diags diag.Diagnostics
	got := ListToSDK(ctx, &diags, strings(), ScalarTo(StringToSDK))
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestMapToSDK_KnownEmptyIsEmptyMap(t *testing.T) {
	var diags diag.Diagnostics
	got := MapToSDK(ctx, &diags, types.MapValueMust(types.StringType, map[string]attr.Value{}), ScalarTo(StringToSDK))
	assert.NotNil(t, got)
	assert.Empty(t, got)
}

func TestObjectPointerToSDK_KnownObjectWithNullAttributesIsAPointer(t *testing.T) {
	var diags diag.Diagnostics
	obj := memberObject(t, member{Source: types.StringNull(), Roles: types.MapNull(types.StringType)})
	got := ObjectPointerToSDK(ctx, &diags, obj, member.ToSDK)
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, &sdkMember{}, got)
}

func TestJSONToSDK_Unmarshals(t *testing.T) {
	var diags diag.Diagnostics
	got := JSONToSDK[map[string]any](ctx, &diags, jsontypes.NewNormalizedValue(`{"a": 1}`))
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, map[string]any{"a": float64(1)}, got)

	JSONToSDK[map[string]any](ctx, &diags, jsontypes.NewNormalizedValue(`{`))
	assert.True(t, diags.HasError())
}

func TestEnumToSDK_Converts(t *testing.T) {
	assert.Equal(t, mode("PUSH"), EnumToSDK[mode](types.StringValue("PUSH")))
	assert.Equal(t, new(mode("PUSH")), EnumPointerToSDK[mode](types.StringValue("PUSH")))
}

func TestListToSDK_ConvertsObjects(t *testing.T) {
	var diags diag.Diagnostics
	list := types.ListValueMust(memberType, []attr.Value{
		memberObject(t, member{Source: types.StringValue("memory"), Roles: types.MapNull(types.StringType)}),
	})
	got := ListToSDK(ctx, &diags, list, ObjectTo(member.ToSDK))
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, []sdkMember{{Source: "memory"}}, got)
}

// SDK value, with the prior model value → model

func TestListFromSDK_EmptyWrittenStaysEmpty(t *testing.T) {
	var diags diag.Diagnostics
	got := ListFromSDK(ctx, &diags, nil, strings(), types.StringType, ScalarFrom(types.StringValue))
	assert.Equal(t, strings(), got)
}

func TestMapFromSDK_EmptyWrittenStaysEmpty(t *testing.T) {
	var diags diag.Diagnostics
	empty := types.MapValueMust(types.StringType, map[string]attr.Value{})
	got := MapFromSDK(ctx, &diags, map[string]string{}, empty, types.StringType, ScalarFrom(types.StringValue))
	assert.Equal(t, empty, got)
}

func TestListFromSDK_EmptyUnwrittenIsNull(t *testing.T) {
	var diags diag.Diagnostics
	for _, prior := range []types.List{stringsNull, types.ListUnknown(types.StringType)} {
		got := ListFromSDK(ctx, &diags, []string{}, prior, types.StringType, ScalarFrom(types.StringValue))
		assert.Equal(t, stringsNull, got)
	}
	got := MapFromSDK(ctx, &diags, nil, types.MapUnknown(types.StringType), types.StringType, ScalarFrom(types.StringValue))
	assert.Equal(t, types.MapNull(types.StringType), got)
}

func TestPointerFromSDK_NilIsNull(t *testing.T) {
	var diags diag.Diagnostics
	assert.Equal(t, types.StringNull(), StringPointerFromSDK(nil))
	assert.Equal(t, types.BoolNull(), BoolPointerFromSDK(nil))
	assert.Equal(t, types.Int64Null(), IntPointerFromSDK(nil))
	assert.Equal(t, types.StringNull(), EnumPointerFromSDK[mode](nil))
	assert.Equal(t, jsontypes.NewNormalizedNull(), JSONPointerFromSDK[map[string]any](ctx, &diags, nil, jsontypes.NewNormalizedNull()))
	got := ObjectPointerFromSDK(ctx, &diags, nil, types.ObjectUnknown(member{}.AttrTypes()), member{}.AttrTypes(), (*member).FromSDK)
	assert.Equal(t, types.ObjectNull(member{}.AttrTypes()), got)
}

func TestScalarFromSDK_ZeroUnwrittenStaysNull(t *testing.T) {
	assert.Equal(t, types.StringNull(), StringFromSDK("", types.StringNull()))
	assert.Equal(t, types.BoolNull(), BoolFromSDK(false, types.BoolNull()))
	assert.Equal(t, types.Int64Null(), IntFromSDK(0, types.Int64Null()))
	assert.Equal(t, types.StringNull(), EnumFromSDK(mode(""), types.StringNull()))
}

func TestScalarFromSDK_ZeroWrittenIsKept(t *testing.T) {
	assert.Equal(t, types.StringValue(""), StringFromSDK("", types.StringValue("")))
	assert.Equal(t, types.BoolValue(false), BoolFromSDK(false, types.BoolUnknown()))
	assert.Equal(t, types.Int32Value(0), Int32FromSDK(0, types.Int32Value(3)))
}

func TestListFromSDK_ElementReadWithItsPrior(t *testing.T) {
	var diags diag.Diagnostics
	// Element 0 had roles written as {}, element 1 had none.
	prior := types.ListValueMust(memberType, []attr.Value{
		memberObject(t, member{Source: types.StringValue("memory"), Roles: types.MapValueMust(types.StringType, map[string]attr.Value{})}),
		memberObject(t, member{Source: types.StringValue("memory"), Roles: types.MapNull(types.StringType)}),
	})
	got := ListFromSDK(ctx, &diags, []sdkMember{{Source: "memory"}, {Source: "memory"}, {Source: "gravitee"}},
		prior, memberType, ObjectFrom(member{}.AttrTypes(), (*member).FromSDK))
	require.False(t, diags.HasError(), diags)

	var members []member
	require.False(t, got.ElementsAs(ctx, &members, false).HasError())
	require.Len(t, members, 3)
	assert.Equal(t, types.MapValueMust(types.StringType, map[string]attr.Value{}), members[0].Roles)
	assert.True(t, members[1].Roles.IsNull())
	assert.Equal(t, types.StringValue("gravitee"), members[2].Source, "an element with no prior is read as is")
}

func TestListFromSDK_ScalarElementsAreKnown(t *testing.T) {
	var diags diag.Diagnostics
	got := ListFromSDK(ctx, &diags, []string{""}, stringsNull, types.StringType, ScalarFrom(types.StringValue))
	assert.Equal(t, strings(""), got)
}

func TestJSONFromSDK_IsNormalized(t *testing.T) {
	var diags diag.Diagnostics
	got := JSONFromSDK(ctx, &diags, map[string]any{"b": 1, "a": "x"}, jsontypes.NewNormalizedNull())
	require.False(t, diags.HasError(), diags)

	equal, d := got.StringSemanticEquals(ctx, jsontypes.NewNormalizedValue("{\n  \"a\": \"x\",\n  \"b\": 1\n}"))
	require.False(t, d.HasError(), d)
	assert.True(t, equal, "key order and spacing do not count as a change")
	assert.Equal(t, jsontypes.NewNormalizedNull(), JSONFromSDK[map[string]any](ctx, &diags, nil, jsontypes.NewNormalizedNull()))
}

func TestMapFromSDK_MapOfMapsNests(t *testing.T) {
	var diags diag.Diagnostics
	inner := types.MapType{ElemType: types.StringType}
	v := map[string]map[string]string{"DEFAULT": {"status": "400"}}
	got := MapFromSDK(ctx, &diags, v, types.MapNull(inner), inner, MapFrom(types.StringType, ScalarFrom(types.StringValue)))
	require.False(t, diags.HasError(), diags)
	back := MapToSDK(ctx, &diags, got, MapTo(ScalarTo(StringToSDK)))
	assert.Equal(t, v, back)
}

func TestTimeToSDK_ParsesRFC3339(t *testing.T) {
	var diags diag.Diagnostics
	got := TimePointerToSDK(&diags, types.StringValue("2026-12-01T10:15:30.123Z"))
	require.False(t, diags.HasError())
	assert.Equal(t, "2026-12-01T10:15:30.123Z", got.Format(time.RFC3339Nano))
}

func TestTimeToSDK_ReportsInvalidText(t *testing.T) {
	var diags diag.Diagnostics
	TimeToSDK(&diags, types.StringValue("yesterday"))
	assert.True(t, diags.HasError())
}

func TestTimeToSDK_NullAndUnknownAreZero(t *testing.T) {
	var diags diag.Diagnostics
	assert.Nil(t, TimePointerToSDK(&diags, types.StringNull()))
	assert.Nil(t, TimePointerToSDK(&diags, types.StringUnknown()))
	assert.True(t, TimeToSDK(&diags, types.StringNull()).IsZero())
}

func TestTimeFromSDK_SameInstantKeepsPrior(t *testing.T) {
	instant := time.Date(2026, 12, 1, 10, 15, 30, 0, time.UTC)
	prior := types.StringValue("2026-12-01T11:15:30+01:00")
	assert.Equal(t, prior, TimeFromSDK(instant, prior))
	assert.Equal(t, "2026-12-01T10:15:30Z", TimeFromSDK(instant, types.StringValue("2026-01-01T00:00:00Z")).ValueString())
}

func TestTimeFromSDK_ZeroUnwrittenIsNull(t *testing.T) {
	assert.True(t, TimeFromSDK(time.Time{}, types.StringNull()).IsNull())
	assert.True(t, TimePointerFromSDK(nil, types.StringValue("2026-12-01T10:15:30Z")).IsNull())
}
