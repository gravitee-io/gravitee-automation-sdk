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
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ListToSDK converts each element with elem. A null or unknown list is nil, a known empty one an empty slice.
func ListToSDK[M attr.Value, S any](ctx context.Context, diags *diag.Diagnostics, v types.List, elem To[M, S]) []S {
	if !known(v) {
		return nil
	}
	out := make([]S, 0, len(v.Elements()))
	for _, e := range v.Elements() {
		out = append(out, elem(ctx, diags, as[M](diags, e)))
	}
	return out
}

// ListFromSDK converts each element with elem, element i with prior element i as its prior. An empty slice is an
// empty list when the prior list was known and empty (a written `[]` reads back `[]`), null otherwise.
func ListFromSDK[S any, M attr.Value](
	ctx context.Context, diags *diag.Diagnostics, v []S, prior types.List, elemType attr.Type, elem From[S, M],
) types.List {
	if len(v) == 0 {
		if known(prior) && len(prior.Elements()) == 0 {
			return types.ListValueMust(elemType, []attr.Value{})
		}
		return types.ListNull(elemType)
	}
	var priors []attr.Value
	if known(prior) {
		priors = prior.Elements()
	}
	elems := make([]attr.Value, len(v))
	for i, e := range v {
		var p M
		if i < len(priors) {
			p = as[M](diags, priors[i])
		}
		elems[i] = elem(ctx, diags, e, p)
	}
	out, d := types.ListValue(elemType, elems)
	diags.Append(d...)
	return out
}

// ListTo makes an element converter of ListToSDK, for a list nested in a list or a map.
func ListTo[M attr.Value, S any](elem To[M, S]) To[types.List, []S] {
	return func(ctx context.Context, diags *diag.Diagnostics, v types.List) []S {
		return ListToSDK(ctx, diags, v, elem)
	}
}

// ListFrom makes an element converter of ListFromSDK, for a list nested in a list or a map.
func ListFrom[S any, M attr.Value](elemType attr.Type, elem From[S, M]) From[[]S, types.List] {
	return func(ctx context.Context, diags *diag.Diagnostics, v []S, prior types.List) types.List {
		return ListFromSDK(ctx, diags, v, prior, elemType, elem)
	}
}

// MapToSDK converts each element with elem. A null or unknown map is nil, a known empty one an empty map.
func MapToSDK[M attr.Value, S any](ctx context.Context, diags *diag.Diagnostics, v types.Map, elem To[M, S]) map[string]S {
	if !known(v) {
		return nil
	}
	out := make(map[string]S, len(v.Elements()))
	for k, e := range v.Elements() {
		out[k] = elem(ctx, diags, as[M](diags, e))
	}
	return out
}

// MapFromSDK converts each element with elem, with the prior element of the same key as its prior. An empty map is
// an empty map when the prior map was known and empty, null otherwise.
func MapFromSDK[S any, M attr.Value](
	ctx context.Context, diags *diag.Diagnostics, v map[string]S, prior types.Map, elemType attr.Type, elem From[S, M],
) types.Map {
	if len(v) == 0 {
		if known(prior) && len(prior.Elements()) == 0 {
			return types.MapValueMust(elemType, map[string]attr.Value{})
		}
		return types.MapNull(elemType)
	}
	var priors map[string]attr.Value
	if known(prior) {
		priors = prior.Elements()
	}
	elems := make(map[string]attr.Value, len(v))
	for k, e := range v {
		var p M
		if pe, ok := priors[k]; ok {
			p = as[M](diags, pe)
		}
		elems[k] = elem(ctx, diags, e, p)
	}
	out, d := types.MapValue(elemType, elems)
	diags.Append(d...)
	return out
}

// MapTo makes an element converter of MapToSDK, for a map nested in a list or a map.
func MapTo[M attr.Value, S any](elem To[M, S]) To[types.Map, map[string]S] {
	return func(ctx context.Context, diags *diag.Diagnostics, v types.Map) map[string]S {
		return MapToSDK(ctx, diags, v, elem)
	}
}

// MapFrom makes an element converter of MapFromSDK, for a map nested in a list or a map.
func MapFrom[S any, M attr.Value](elemType attr.Type, elem From[S, M]) From[map[string]S, types.Map] {
	return func(ctx context.Context, diags *diag.Diagnostics, v map[string]S, prior types.Map) types.Map {
		return MapFromSDK(ctx, diags, v, prior, elemType, elem)
	}
}

// as asserts that an element of a list or map is an M. Only a model whose element type disagrees with its attr.Type
// map fails it.
func as[M attr.Value](diags *diag.Diagnostics, v attr.Value) M {
	m, ok := v.(M)
	if !ok {
		diags.AddError("Unexpected element type", fmt.Sprintf("Expected a %T, got a %T", m, v))
	}
	return m
}
