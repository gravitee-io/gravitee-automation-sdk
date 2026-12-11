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
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// Each scalar kind has four functions: <Kind>ToSDK and <Kind>PointerToSDK for a required and an optional SDK field,
// <Kind>FromSDK and <Kind>PointerFromSDK back.

func StringToSDK(v types.String) string { return v.ValueString() }

func StringPointerToSDK(v types.String) *string { return pointerToSDK(v, v.ValueString) }

func StringFromSDK(v string, prior types.String) types.String {
	return fromSDK(v, prior, types.StringValue, types.StringNull)
}

func StringPointerFromSDK(v *string) types.String { return types.StringPointerValue(v) }

func BoolToSDK(v types.Bool) bool { return v.ValueBool() }

func BoolPointerToSDK(v types.Bool) *bool { return pointerToSDK(v, v.ValueBool) }

func BoolFromSDK(v bool, prior types.Bool) types.Bool {
	return fromSDK(v, prior, types.BoolValue, types.BoolNull)
}

func BoolPointerFromSDK(v *bool) types.Bool { return types.BoolPointerValue(v) }

func Int32ToSDK(v types.Int32) int32 { return v.ValueInt32() }

func Int32PointerToSDK(v types.Int32) *int32 { return pointerToSDK(v, v.ValueInt32) }

func Int32FromSDK(v int32, prior types.Int32) types.Int32 {
	return fromSDK(v, prior, types.Int32Value, types.Int32Null)
}

func Int32PointerFromSDK(v *int32) types.Int32 { return types.Int32PointerValue(v) }

func Int64ToSDK(v types.Int64) int64 { return v.ValueInt64() }

func Int64PointerToSDK(v types.Int64) *int64 { return pointerToSDK(v, v.ValueInt64) }

func Int64FromSDK(v int64, prior types.Int64) types.Int64 {
	return fromSDK(v, prior, types.Int64Value, types.Int64Null)
}

func Int64PointerFromSDK(v *int64) types.Int64 { return types.Int64PointerValue(v) }

// The SDK's int fields are Terraform Int64 attributes.

func IntToSDK(v types.Int64) int { return int(v.ValueInt64()) }

func IntPointerToSDK(v types.Int64) *int {
	return pointerToSDK(v, func() int { return int(v.ValueInt64()) })
}

func IntFromSDK(v int, prior types.Int64) types.Int64 {
	return fromSDK(v, prior, IntValue, types.Int64Null)
}

func IntPointerFromSDK(v *int) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return IntValue(*v)
}

// IntValue is the Int64 value of v: types.Int64Value for the SDK's int.
func IntValue(v int) types.Int64 { return types.Int64Value(int64(v)) }

func Float64ToSDK(v types.Float64) float64 { return v.ValueFloat64() }

func Float64PointerToSDK(v types.Float64) *float64 { return pointerToSDK(v, v.ValueFloat64) }

func Float64FromSDK(v float64, prior types.Float64) types.Float64 {
	return fromSDK(v, prior, types.Float64Value, types.Float64Null)
}

func Float64PointerFromSDK(v *float64) types.Float64 { return types.Float64PointerValue(v) }

// A timestamp is a time.Time in the SDK and an RFC 3339 String attribute in Terraform. Reading one back keeps the
// prior text when it is the same instant, so a value written with another precision or offset is not a change.

func TimeToSDK(diags *diag.Diagnostics, v types.String) time.Time {
	if !known(v) {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339Nano, v.ValueString())
	if err != nil {
		diags.AddError("Invalid timestamp", "expected an RFC 3339 timestamp, such as 2026-01-31T12:00:00Z: "+err.Error())
	}
	return t
}

func TimePointerToSDK(diags *diag.Diagnostics, v types.String) *time.Time {
	if !known(v) {
		return nil
	}
	t := TimeToSDK(diags, v)
	return &t
}

func TimeFromSDK(v time.Time, prior types.String) types.String {
	if v.IsZero() && prior.IsNull() {
		return types.StringNull()
	}
	if known(prior) {
		if t, err := time.Parse(time.RFC3339Nano, prior.ValueString()); err == nil && t.Equal(v) {
			return prior
		}
	}
	return TimeValue(v)
}

func TimePointerFromSDK(v *time.Time, prior types.String) types.String {
	if v == nil {
		return types.StringNull()
	}
	return TimeFromSDK(*v, prior)
}

// TimeValue is the RFC 3339 String value of v.
func TimeValue(v time.Time) types.String { return types.StringValue(v.Format(time.RFC3339Nano)) }

// TimeTo converts a timestamp element of a list or map to the SDK.
func TimeTo(_ context.Context, diags *diag.Diagnostics, v types.String) time.Time { return TimeToSDK(diags, v) }

// An enum is a named string type in the SDK and a String attribute in Terraform. The SDK type is not inferred on the
// way to the SDK: name it, as in EnumToSDK[sdk.PlanMode](m.Mode).

func EnumToSDK[E ~string](v types.String) E { return E(v.ValueString()) }

func EnumPointerToSDK[E ~string](v types.String) *E {
	return pointerToSDK(v, func() E { return E(v.ValueString()) })
}

func EnumFromSDK[E ~string](v E, prior types.String) types.String {
	return fromSDK(v, prior, EnumValue[E], types.StringNull)
}

func EnumPointerFromSDK[E ~string](v *E) types.String {
	if v == nil {
		return types.StringNull()
	}
	return EnumValue(*v)
}

// EnumValue is the String value of v: types.StringValue for a named string type.
func EnumValue[E ~string](v E) types.String { return types.StringValue(string(v)) }

func pointerToSDK[T any](v attr.Value, value func() T) *T {
	if !known(v) {
		return nil
	}
	out := value()
	return &out
}

func fromSDK[T comparable, M attr.Value](v T, prior M, value func(T) M, null func() M) M {
	var zero T
	if v == zero && prior.IsNull() {
		return null()
	}
	return value(v)
}
