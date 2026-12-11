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
	"encoding/json"
	"os"
	"testing"

	"github.com/gravitee-io/gravitee-automation-sdk/am-sdk/v2/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ctx = context.Background()

// A domain read into a model where nothing is written yet, then sent back, is the domain AM answered: nested
// settings, lists of objects, maps, enums and timestamps survive the trip.
func TestDomainRoundTrip(t *testing.T) {
	raw, err := os.ReadFile("testdata/domain.json")
	require.NoError(t, err)
	var domain sdk.Domain
	require.NoError(t, json.Unmarshal(raw, &domain))

	var m Domain
	require.False(t, m.FromSDK(ctx, domain).HasError())
	_, diags := types.ObjectValueFrom(ctx, Domain{}.AttrTypes(), m)
	require.False(t, diags.HasError(), "the model matches its attr.Type map: %v", diags)

	got, diags := m.ToSDK(ctx)
	require.False(t, diags.HasError(), diags)
	assert.Equal(t, domain, got)
}

// AM answers a timestamp with its own precision: a written value naming the same instant reads back as written.
func TestDomainTimestampKeepsWrittenText(t *testing.T) {
	m := Domain{CreatedAt: types.StringValue("2026-12-01T11:15:30.123+01:00")}
	var domain sdk.Domain
	require.NoError(t, json.Unmarshal([]byte(`{"key":"acme","name":"Acme","path":"/acme","createdAt":"2026-12-01T10:15:30.123Z"}`), &domain))

	require.False(t, m.FromSDK(ctx, domain).HasError())

	assert.Equal(t, "2026-12-01T11:15:30.123+01:00", m.CreatedAt.ValueString())
}
