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

// Package conv converts Terraform framework values to SDK values and back. The generated mappers call it, one call
// per property, so the null, unknown and empty rules live here once:
//
//   - to the SDK, a null or unknown value is the zero value (nil pointer, nil slice or map, zero scalar);
//   - from the SDK, a nil pointer is null, and a zero scalar or an empty list or map stays null when the prior value
//     (the plan or the state the model held before) was null, so an attribute the user did not write stays unwritten.
package conv

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// To converts one element of a list or map to the SDK.
type To[M attr.Value, S any] func(ctx context.Context, diags *diag.Diagnostics, v M) S

// From converts one element of a list or map from the SDK; prior is the element at the same index or key in the
// prior list or map, null when there is none.
type From[S any, M attr.Value] func(ctx context.Context, diags *diag.Diagnostics, v S, prior M) M

// ScalarTo makes an element converter of a scalar one, such as StringToSDK.
func ScalarTo[M attr.Value, S any](toSDK func(M) S) To[M, S] {
	return func(_ context.Context, _ *diag.Diagnostics, v M) S {
		return toSDK(v)
	}
}

// ScalarFrom makes an element converter of a value constructor, such as types.StringValue. An element is always
// known: a zero scalar in a list is the zero value, never null.
func ScalarFrom[S any, M attr.Value](value func(S) M) From[S, M] {
	return func(_ context.Context, _ *diag.Diagnostics, v S, _ M) M {
		return value(v)
	}
}

func known(v attr.Value) bool {
	return !v.IsNull() && !v.IsUnknown()
}
