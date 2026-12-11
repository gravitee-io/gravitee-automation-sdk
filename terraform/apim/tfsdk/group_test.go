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

package tfsdk

import (
	"context"
	"testing"

	"github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

func TestGroupRoundTrip(t *testing.T) {
	state := sdk.GroupState{
		DefaultMemberRoles: &sdk.GroupDefaultMemberRoles{Api: new("USER"), ApiProduct: new("OWNER"), Application: new("USER")},
		EnvironmentId:      new("DEFAULT"),
		Errors:             &sdk.Errors{Warning: []string{"unknown role"}},
		Hrid:               "developers",
		Id:                 new("d6b8f6b2-5a43-4f4f-b8f6-b25a43df4f6c"),
		MemberCount:        new(int64(2)),
		Members: []sdk.GroupMember{
			{Source: "memory", SourceId: "admin", Roles: map[string]string{"API": "OWNER", "APPLICATION": "USER"}},
			{Source: "gravitee", SourceId: "john.doe@acme.com"},
		},
		Name:           "Developers",
		NotifyMembers:  new(true),
		OrganizationId: new("DEFAULT"),
	}

	var m Group // every attribute null: nothing written yet
	require.False(t, m.FromSDK(ctx, state.Spec()).HasError())
	_, diags := types.ObjectValueFrom(ctx, Group{}.AttrTypes(), m)
	require.False(t, diags.HasError(), "the model matches its attr.Type map: %v", diags)

	got, diags := m.ToSDK(ctx)
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, state.Spec(), got)
}

func TestGroupEmptyMembersStayEmpty(t *testing.T) {
	m := Group{Members: types.ListValueMust(types.ObjectType{AttrTypes: GroupMember{}.AttrTypes()}, []attr.Value{})}

	require.False(t, m.FromSDK(ctx, sdk.GroupState{Hrid: "developers", Name: "Developers"}.Spec()).HasError())

	assert.False(t, m.Members.IsNull())
	assert.Empty(t, m.Members.Elements(), "a written members = [] reads back []")
}
