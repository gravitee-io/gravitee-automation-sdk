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
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework-jsontypes/jsontypes"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// A free-form object (a policy's configuration) is a JSON string attribute, which the user writes with
// jsonencode({...}). The SDK type is not inferred on the way to the SDK: name it, as in
// JSONToSDK[unstructured.Unstructured](ctx, &diags, m.Configuration).

// JSONToSDK unmarshals v. A null or unknown value is the zero value.
func JSONToSDK[S any](_ context.Context, diags *diag.Diagnostics, v jsontypes.Normalized) S {
	var out S
	if !known(v) {
		return out
	}
	if err := json.Unmarshal([]byte(v.ValueString()), &out); err != nil {
		diags.AddError("Invalid JSON", err.Error())
	}
	return out
}

// JSONPointerToSDK is JSONToSDK for an optional SDK field: a null or unknown value is nil.
func JSONPointerToSDK[S any](ctx context.Context, diags *diag.Diagnostics, v jsontypes.Normalized) *S {
	if !known(v) {
		return nil
	}
	out := JSONToSDK[S](ctx, diags, v)
	return &out
}

// JSONFromSDK marshals v. A value that marshals to null (an empty free-form object) is null. Key order and spacing
// do not count as a change: the framework compares Normalized values semantically.
func JSONFromSDK[S any](_ context.Context, diags *diag.Diagnostics, v S, _ jsontypes.Normalized) jsontypes.Normalized {
	b, err := json.Marshal(v)
	if err != nil {
		diags.AddError("Cannot marshal JSON", err.Error())
		return jsontypes.NewNormalizedNull()
	}
	if string(b) == "null" {
		return jsontypes.NewNormalizedNull()
	}
	return jsontypes.NewNormalizedValue(string(b))
}

// JSONPointerFromSDK is JSONFromSDK for an optional SDK field: nil is null.
func JSONPointerFromSDK[S any](ctx context.Context, diags *diag.Diagnostics, v *S, prior jsontypes.Normalized) jsontypes.Normalized {
	if v == nil {
		return jsontypes.NewNormalizedNull()
	}
	return JSONFromSDK(ctx, diags, *v, prior)
}
