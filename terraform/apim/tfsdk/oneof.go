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

	"github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-automation-sdk/terraform/conv"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The polymorphic types, hand-written as the SDK's OneOf* are (apim-sdk/pkg/sdk/oneof.go): one object attribute per
// variant, named after the variant's JSON field (listeners[].http, listeners[].kafka). The one known variant is the
// one sent; the generated variant models do the rest.

// OneOfListener is the Terraform model of sdk.OneOfListener.
type OneOfListener struct {
	Http         types.Object `tfsdk:"http"`
	Tcp          types.Object `tfsdk:"tcp"`
	Subscription types.Object `tfsdk:"subscription"`
	Kafka        types.Object `tfsdk:"kafka"`
}

// AttrTypes returns the attribute types of OneOfListener, to build it as a types.Object.
func (OneOfListener) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"http":         types.ObjectType{AttrTypes: HttpListener{}.AttrTypes()},
		"tcp":          types.ObjectType{AttrTypes: TcpListener{}.AttrTypes()},
		"subscription": types.ObjectType{AttrTypes: SubscriptionListener{}.AttrTypes()},
		"kafka":        types.ObjectType{AttrTypes: KafkaListener{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfListener) ToSDK(ctx context.Context) (out sdk.OneOfListener, diags diag.Diagnostics) {
	out.Http = conv.ObjectPointerToSDK(ctx, &diags, m.Http, HttpListener.ToSDK)
	out.Tcp = conv.ObjectPointerToSDK(ctx, &diags, m.Tcp, TcpListener.ToSDK)
	out.Subscription = conv.ObjectPointerToSDK(ctx, &diags, m.Subscription, SubscriptionListener.ToSDK)
	out.Kafka = conv.ObjectPointerToSDK(ctx, &diags, m.Kafka, KafkaListener.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfListener) FromSDK(ctx context.Context, v sdk.OneOfListener) (diags diag.Diagnostics) {
	m.Http = conv.ObjectPointerFromSDK(ctx, &diags, v.Http, m.Http, HttpListener{}.AttrTypes(), (*HttpListener).FromSDK)
	m.Tcp = conv.ObjectPointerFromSDK(ctx, &diags, v.Tcp, m.Tcp, TcpListener{}.AttrTypes(), (*TcpListener).FromSDK)
	m.Subscription = conv.ObjectPointerFromSDK(ctx, &diags, v.Subscription, m.Subscription, SubscriptionListener{}.AttrTypes(), (*SubscriptionListener).FromSDK)
	m.Kafka = conv.ObjectPointerFromSDK(ctx, &diags, v.Kafka, m.Kafka, KafkaListener{}.AttrTypes(), (*KafkaListener).FromSDK)
	return diags
}

// OneOfSelector is the Terraform model of sdk.OneOfSelector.
type OneOfSelector struct {
	Http      types.Object `tfsdk:"http"`
	Channel   types.Object `tfsdk:"channel"`
	Condition types.Object `tfsdk:"condition"`
	Mcp       types.Object `tfsdk:"mcp"`
}

// AttrTypes returns the attribute types of OneOfSelector, to build it as a types.Object.
func (OneOfSelector) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"http":      types.ObjectType{AttrTypes: HttpSelector{}.AttrTypes()},
		"channel":   types.ObjectType{AttrTypes: ChannelSelector{}.AttrTypes()},
		"condition": types.ObjectType{AttrTypes: ConditionSelector{}.AttrTypes()},
		"mcp":       types.ObjectType{AttrTypes: McpSelector{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfSelector) ToSDK(ctx context.Context) (out sdk.OneOfSelector, diags diag.Diagnostics) {
	out.Http = conv.ObjectPointerToSDK(ctx, &diags, m.Http, HttpSelector.ToSDK)
	out.Channel = conv.ObjectPointerToSDK(ctx, &diags, m.Channel, ChannelSelector.ToSDK)
	out.Condition = conv.ObjectPointerToSDK(ctx, &diags, m.Condition, ConditionSelector.ToSDK)
	out.Mcp = conv.ObjectPointerToSDK(ctx, &diags, m.Mcp, McpSelector.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfSelector) FromSDK(ctx context.Context, v sdk.OneOfSelector) (diags diag.Diagnostics) {
	m.Http = conv.ObjectPointerFromSDK(ctx, &diags, v.Http, m.Http, HttpSelector{}.AttrTypes(), (*HttpSelector).FromSDK)
	m.Channel = conv.ObjectPointerFromSDK(ctx, &diags, v.Channel, m.Channel, ChannelSelector{}.AttrTypes(), (*ChannelSelector).FromSDK)
	m.Condition = conv.ObjectPointerFromSDK(ctx, &diags, v.Condition, m.Condition, ConditionSelector{}.AttrTypes(), (*ConditionSelector).FromSDK)
	m.Mcp = conv.ObjectPointerFromSDK(ctx, &diags, v.Mcp, m.Mcp, McpSelector{}.AttrTypes(), (*McpSelector).FromSDK)
	return diags
}

// OneOfAimCatalogMcpServerAuth is the Terraform model of sdk.OneOfAimCatalogMcpServerAuth.
type OneOfAimCatalogMcpServerAuth struct {
	None   types.Object `tfsdk:"none"`
	Header types.Object `tfsdk:"header"`
	OAuth2 types.Object `tfsdk:"oauth2"`
}

// AttrTypes returns the attribute types of OneOfAimCatalogMcpServerAuth, to build it as a types.Object.
func (OneOfAimCatalogMcpServerAuth) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"none":   types.ObjectType{AttrTypes: AimCatalogMcpServerNoAuth{}.AttrTypes()},
		"header": types.ObjectType{AttrTypes: AimCatalogMcpServerHeaderAuth{}.AttrTypes()},
		"oauth2": types.ObjectType{AttrTypes: AimCatalogMcpServerOAuth2Auth{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfAimCatalogMcpServerAuth) ToSDK(ctx context.Context) (out sdk.OneOfAimCatalogMcpServerAuth, diags diag.Diagnostics) {
	out.None = conv.ObjectPointerToSDK(ctx, &diags, m.None, AimCatalogMcpServerNoAuth.ToSDK)
	out.Header = conv.ObjectPointerToSDK(ctx, &diags, m.Header, AimCatalogMcpServerHeaderAuth.ToSDK)
	out.OAuth2 = conv.ObjectPointerToSDK(ctx, &diags, m.OAuth2, AimCatalogMcpServerOAuth2Auth.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfAimCatalogMcpServerAuth) FromSDK(ctx context.Context, v sdk.OneOfAimCatalogMcpServerAuth) (diags diag.Diagnostics) {
	m.None = conv.ObjectPointerFromSDK(ctx, &diags, v.None, m.None, AimCatalogMcpServerNoAuth{}.AttrTypes(), (*AimCatalogMcpServerNoAuth).FromSDK)
	m.Header = conv.ObjectPointerFromSDK(ctx, &diags, v.Header, m.Header, AimCatalogMcpServerHeaderAuth{}.AttrTypes(), (*AimCatalogMcpServerHeaderAuth).FromSDK)
	m.OAuth2 = conv.ObjectPointerFromSDK(ctx, &diags, v.OAuth2, m.OAuth2, AimCatalogMcpServerOAuth2Auth{}.AttrTypes(), (*AimCatalogMcpServerOAuth2Auth).FromSDK)
	return diags
}

// OneOfAimMcpProxyUpstreamAuth is the Terraform model of sdk.OneOfAimMcpProxyUpstreamAuth.
type OneOfAimMcpProxyUpstreamAuth struct {
	None        types.Object `tfsdk:"none"`
	Passthrough types.Object `tfsdk:"passthrough"`
	ApiKey      types.Object `tfsdk:"api_key"`
	Bearer      types.Object `tfsdk:"bearer"`
	Basic       types.Object `tfsdk:"basic"`
	OAuth2      types.Object `tfsdk:"oauth2"`
}

// AttrTypes returns the attribute types of OneOfAimMcpProxyUpstreamAuth, to build it as a types.Object.
func (OneOfAimMcpProxyUpstreamAuth) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"none":        types.ObjectType{AttrTypes: AimMcpProxyNoUpstreamAuth{}.AttrTypes()},
		"passthrough": types.ObjectType{AttrTypes: AimMcpProxyPassthroughUpstreamAuth{}.AttrTypes()},
		"api_key":     types.ObjectType{AttrTypes: AimMcpProxyApiKeyUpstreamAuth{}.AttrTypes()},
		"bearer":      types.ObjectType{AttrTypes: AimMcpProxyBearerUpstreamAuth{}.AttrTypes()},
		"basic":       types.ObjectType{AttrTypes: AimMcpProxyBasicUpstreamAuth{}.AttrTypes()},
		"oauth2":      types.ObjectType{AttrTypes: AimMcpProxyOAuth2UpstreamAuth{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfAimMcpProxyUpstreamAuth) ToSDK(ctx context.Context) (out sdk.OneOfAimMcpProxyUpstreamAuth, diags diag.Diagnostics) {
	out.None = conv.ObjectPointerToSDK(ctx, &diags, m.None, AimMcpProxyNoUpstreamAuth.ToSDK)
	out.Passthrough = conv.ObjectPointerToSDK(ctx, &diags, m.Passthrough, AimMcpProxyPassthroughUpstreamAuth.ToSDK)
	out.ApiKey = conv.ObjectPointerToSDK(ctx, &diags, m.ApiKey, AimMcpProxyApiKeyUpstreamAuth.ToSDK)
	out.Bearer = conv.ObjectPointerToSDK(ctx, &diags, m.Bearer, AimMcpProxyBearerUpstreamAuth.ToSDK)
	out.Basic = conv.ObjectPointerToSDK(ctx, &diags, m.Basic, AimMcpProxyBasicUpstreamAuth.ToSDK)
	out.OAuth2 = conv.ObjectPointerToSDK(ctx, &diags, m.OAuth2, AimMcpProxyOAuth2UpstreamAuth.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfAimMcpProxyUpstreamAuth) FromSDK(ctx context.Context, v sdk.OneOfAimMcpProxyUpstreamAuth) (diags diag.Diagnostics) {
	m.None = conv.ObjectPointerFromSDK(ctx, &diags, v.None, m.None, AimMcpProxyNoUpstreamAuth{}.AttrTypes(), (*AimMcpProxyNoUpstreamAuth).FromSDK)
	m.Passthrough = conv.ObjectPointerFromSDK(ctx, &diags, v.Passthrough, m.Passthrough, AimMcpProxyPassthroughUpstreamAuth{}.AttrTypes(), (*AimMcpProxyPassthroughUpstreamAuth).FromSDK)
	m.ApiKey = conv.ObjectPointerFromSDK(ctx, &diags, v.ApiKey, m.ApiKey, AimMcpProxyApiKeyUpstreamAuth{}.AttrTypes(), (*AimMcpProxyApiKeyUpstreamAuth).FromSDK)
	m.Bearer = conv.ObjectPointerFromSDK(ctx, &diags, v.Bearer, m.Bearer, AimMcpProxyBearerUpstreamAuth{}.AttrTypes(), (*AimMcpProxyBearerUpstreamAuth).FromSDK)
	m.Basic = conv.ObjectPointerFromSDK(ctx, &diags, v.Basic, m.Basic, AimMcpProxyBasicUpstreamAuth{}.AttrTypes(), (*AimMcpProxyBasicUpstreamAuth).FromSDK)
	m.OAuth2 = conv.ObjectPointerFromSDK(ctx, &diags, v.OAuth2, m.OAuth2, AimMcpProxyOAuth2UpstreamAuth{}.AttrTypes(), (*AimMcpProxyOAuth2UpstreamAuth).FromSDK)
	return diags
}

// OneOfAimMcpProxyPlanSecurity is the Terraform model of sdk.OneOfAimMcpProxyPlanSecurity.
type OneOfAimMcpProxyPlanSecurity struct {
	KeyLess types.Object `tfsdk:"key_less"`
	ApiKey  types.Object `tfsdk:"api_key"`
	OAuth2  types.Object `tfsdk:"oauth2"`
}

// AttrTypes returns the attribute types of OneOfAimMcpProxyPlanSecurity, to build it as a types.Object.
func (OneOfAimMcpProxyPlanSecurity) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"key_less": types.ObjectType{AttrTypes: AimMcpProxyKeyLessPlanSecurity{}.AttrTypes()},
		"api_key":  types.ObjectType{AttrTypes: AimMcpProxyApiKeyPlanSecurity{}.AttrTypes()},
		"oauth2":   types.ObjectType{AttrTypes: AimMcpProxyOAuth2PlanSecurity{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfAimMcpProxyPlanSecurity) ToSDK(ctx context.Context) (out sdk.OneOfAimMcpProxyPlanSecurity, diags diag.Diagnostics) {
	out.KeyLess = conv.ObjectPointerToSDK(ctx, &diags, m.KeyLess, AimMcpProxyKeyLessPlanSecurity.ToSDK)
	out.ApiKey = conv.ObjectPointerToSDK(ctx, &diags, m.ApiKey, AimMcpProxyApiKeyPlanSecurity.ToSDK)
	out.OAuth2 = conv.ObjectPointerToSDK(ctx, &diags, m.OAuth2, AimMcpProxyOAuth2PlanSecurity.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfAimMcpProxyPlanSecurity) FromSDK(ctx context.Context, v sdk.OneOfAimMcpProxyPlanSecurity) (diags diag.Diagnostics) {
	m.KeyLess = conv.ObjectPointerFromSDK(ctx, &diags, v.KeyLess, m.KeyLess, AimMcpProxyKeyLessPlanSecurity{}.AttrTypes(), (*AimMcpProxyKeyLessPlanSecurity).FromSDK)
	m.ApiKey = conv.ObjectPointerFromSDK(ctx, &diags, v.ApiKey, m.ApiKey, AimMcpProxyApiKeyPlanSecurity{}.AttrTypes(), (*AimMcpProxyApiKeyPlanSecurity).FromSDK)
	m.OAuth2 = conv.ObjectPointerFromSDK(ctx, &diags, v.OAuth2, m.OAuth2, AimMcpProxyOAuth2PlanSecurity{}.AttrTypes(), (*AimMcpProxyOAuth2PlanSecurity).FromSDK)
	return diags
}

// OneOfAimMcpProxyFlowSelector is the Terraform model of sdk.OneOfAimMcpProxyFlowSelector.
type OneOfAimMcpProxyFlowSelector struct {
	Mcp       types.Object `tfsdk:"mcp"`
	Condition types.Object `tfsdk:"condition"`
}

// AttrTypes returns the attribute types of OneOfAimMcpProxyFlowSelector, to build it as a types.Object.
func (OneOfAimMcpProxyFlowSelector) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mcp":       types.ObjectType{AttrTypes: AimMcpProxyMcpFlowSelector{}.AttrTypes()},
		"condition": types.ObjectType{AttrTypes: AimMcpProxyConditionFlowSelector{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfAimMcpProxyFlowSelector) ToSDK(ctx context.Context) (out sdk.OneOfAimMcpProxyFlowSelector, diags diag.Diagnostics) {
	out.Mcp = conv.ObjectPointerToSDK(ctx, &diags, m.Mcp, AimMcpProxyMcpFlowSelector.ToSDK)
	out.Condition = conv.ObjectPointerToSDK(ctx, &diags, m.Condition, AimMcpProxyConditionFlowSelector.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfAimMcpProxyFlowSelector) FromSDK(ctx context.Context, v sdk.OneOfAimMcpProxyFlowSelector) (diags diag.Diagnostics) {
	m.Mcp = conv.ObjectPointerFromSDK(ctx, &diags, v.Mcp, m.Mcp, AimMcpProxyMcpFlowSelector{}.AttrTypes(), (*AimMcpProxyMcpFlowSelector).FromSDK)
	m.Condition = conv.ObjectPointerFromSDK(ctx, &diags, v.Condition, m.Condition, AimMcpProxyConditionFlowSelector{}.AttrTypes(), (*AimMcpProxyConditionFlowSelector).FromSDK)
	return diags
}

// OneOfAimMcpProxyIdentityProvider is the Terraform model of sdk.OneOfAimMcpProxyIdentityProvider.
type OneOfAimMcpProxyIdentityProvider struct {
	GraviteeAm    types.Object `tfsdk:"gravitee_am"`
	OAuth2Generic types.Object `tfsdk:"oauth2_generic"`
	OAuth2Auth0   types.Object `tfsdk:"oauth2_auth0"`
}

// AttrTypes returns the attribute types of OneOfAimMcpProxyIdentityProvider, to build it as a types.Object.
func (OneOfAimMcpProxyIdentityProvider) AttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"gravitee_am":    types.ObjectType{AttrTypes: AimMcpProxyGraviteeAmIdentityProvider{}.AttrTypes()},
		"oauth2_generic": types.ObjectType{AttrTypes: AimMcpProxyGenericIdentityProvider{}.AttrTypes()},
		"oauth2_auth0":   types.ObjectType{AttrTypes: AimMcpProxyAuth0IdentityProvider{}.AttrTypes()},
	}
}

// ToSDK converts m to the SDK.
func (m OneOfAimMcpProxyIdentityProvider) ToSDK(ctx context.Context) (out sdk.OneOfAimMcpProxyIdentityProvider, diags diag.Diagnostics) {
	out.GraviteeAm = conv.ObjectPointerToSDK(ctx, &diags, m.GraviteeAm, AimMcpProxyGraviteeAmIdentityProvider.ToSDK)
	out.OAuth2Generic = conv.ObjectPointerToSDK(ctx, &diags, m.OAuth2Generic, AimMcpProxyGenericIdentityProvider.ToSDK)
	out.OAuth2Auth0 = conv.ObjectPointerToSDK(ctx, &diags, m.OAuth2Auth0, AimMcpProxyAuth0IdentityProvider.ToSDK)
	return out, diags
}

// FromSDK reads v into m. m's current values are the prior: they decide between null and empty.
func (m *OneOfAimMcpProxyIdentityProvider) FromSDK(ctx context.Context, v sdk.OneOfAimMcpProxyIdentityProvider) (diags diag.Diagnostics) {
	m.GraviteeAm = conv.ObjectPointerFromSDK(ctx, &diags, v.GraviteeAm, m.GraviteeAm, AimMcpProxyGraviteeAmIdentityProvider{}.AttrTypes(), (*AimMcpProxyGraviteeAmIdentityProvider).FromSDK)
	m.OAuth2Generic = conv.ObjectPointerFromSDK(ctx, &diags, v.OAuth2Generic, m.OAuth2Generic, AimMcpProxyGenericIdentityProvider{}.AttrTypes(), (*AimMcpProxyGenericIdentityProvider).FromSDK)
	m.OAuth2Auth0 = conv.ObjectPointerFromSDK(ctx, &diags, v.OAuth2Auth0, m.OAuth2Auth0, AimMcpProxyAuth0IdentityProvider{}.AttrTypes(), (*AimMcpProxyAuth0IdentityProvider).FromSDK)
	return diags
}
