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
	"encoding/json"
	"os"
	"testing"

	"github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestApiV4RoundTrip reads an API the mock answered (testdata/apiv4_state.json: HTTP and Kafka listeners, a flow
// with a condition selector, a JWT plan, a response template) into an empty model and converts it back: the PUT body
// is the one the State gives. Bodies are compared as JSON: the mock answers [] for lists nobody wrote, which read
// back as null attributes, and both are left out of the body.
func TestApiV4RoundTrip(t *testing.T) {
	raw, err := os.ReadFile("testdata/apiv4_state.json")
	require.NoError(t, err)
	var state sdk.ApiV4State
	require.NoError(t, json.Unmarshal(raw, &state))

	var m ApiV4
	require.False(t, m.FromSDK(ctx, state.Spec()).HasError())
	_, diags := types.ObjectValueFrom(ctx, ApiV4{}.AttrTypes(), m)
	require.False(t, diags.HasError(), "the model matches its attr.Type map: %v", diags)

	got, diags := m.ToSDK(ctx)
	require.False(t, diags.HasError(), diags)
	assert.JSONEq(t, mustJSON(t, state.Spec()), mustJSON(t, got))
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}
