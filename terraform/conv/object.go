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

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

// The object helpers take the model's mapper methods as method expressions: Member.ToSDK and (*Member).FromSDK.

// ObjectToSDK reads v into its model and converts it with toSDK. A null or unknown object is the zero struct.
func ObjectToSDK[M, S any](
	ctx context.Context, diags *diag.Diagnostics, v types.Object, toSDK func(M, context.Context) (S, diag.Diagnostics),
) S {
	var out S
	if !known(v) {
		return out
	}
	var m M
	diags.Append(v.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	out, d := toSDK(m, ctx)
	diags.Append(d...)
	return out
}

// ObjectPointerToSDK is ObjectToSDK for an optional SDK field: a null or unknown object is nil, a known one a
// pointer even when every attribute is null, sent as `{}`.
func ObjectPointerToSDK[M, S any](
	ctx context.Context, diags *diag.Diagnostics, v types.Object, toSDK func(M, context.Context) (S, diag.Diagnostics),
) *S {
	if !known(v) {
		return nil
	}
	out := ObjectToSDK(ctx, diags, v, toSDK)
	return &out
}

// ObjectFromSDK converts v with fromSDK into the model read from prior, so each attribute is read with its prior.
func ObjectFromSDK[M, S any](
	ctx context.Context, diags *diag.Diagnostics, v S, prior types.Object, attrTypes map[string]attr.Type,
	fromSDK func(*M, context.Context, S) diag.Diagnostics,
) types.Object {
	var m M
	if known(prior) {
		diags.Append(prior.As(ctx, &m, basetypes.ObjectAsOptions{})...)
	}
	diags.Append(fromSDK(&m, ctx, v)...)
	out, d := types.ObjectValueFrom(ctx, attrTypes, m)
	diags.Append(d...)
	return out
}

// ObjectPointerFromSDK is ObjectFromSDK for an optional SDK field: nil is null.
func ObjectPointerFromSDK[M, S any](
	ctx context.Context, diags *diag.Diagnostics, v *S, prior types.Object, attrTypes map[string]attr.Type,
	fromSDK func(*M, context.Context, S) diag.Diagnostics,
) types.Object {
	if v == nil {
		return types.ObjectNull(attrTypes)
	}
	return ObjectFromSDK(ctx, diags, *v, prior, attrTypes, fromSDK)
}

// ObjectTo makes an element converter of ObjectToSDK, for objects in a list or a map.
func ObjectTo[M, S any](toSDK func(M, context.Context) (S, diag.Diagnostics)) To[types.Object, S] {
	return func(ctx context.Context, diags *diag.Diagnostics, v types.Object) S {
		return ObjectToSDK(ctx, diags, v, toSDK)
	}
}

// ObjectFrom makes an element converter of ObjectFromSDK, for objects in a list or a map.
func ObjectFrom[M, S any](
	attrTypes map[string]attr.Type, fromSDK func(*M, context.Context, S) diag.Diagnostics,
) From[S, types.Object] {
	return func(ctx context.Context, diags *diag.Diagnostics, v S, prior types.Object) types.Object {
		return ObjectFromSDK(ctx, diags, v, prior, attrTypes, fromSDK)
	}
}
