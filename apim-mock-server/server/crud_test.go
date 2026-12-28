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

package server

import (
	"context"
	"testing"

	"github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/response"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var topLevelKinds = []struct {
	name string
	path string
	body func(hrid string) jsonObject
}{
	{"API", "/apis", apiBody},
	{"application", "/applications", applicationBody},
	{"group", "/groups", groupBody},
	{"dictionary", "/dictionaries", dictionaryBody},
	{"shared policy group", "/shared-policy-groups", sharedPolicyGroupBody},
	{"portal", "/portals", portalBody},
	{"portal theme", "/portal-themes", portalThemeBody},
	{"AIM catalog MCP server", "/aim/catalog/mcp-servers", aimCatalogMcpServerBody},
	{"AIM MCP proxy", "/aim/mcp-proxies", aimMcpProxyBody},
	{"AuthZ schema", "/authz/schemas", authzSchemaBody},
	{"AuthZ PDP gateway", "/authz/pdps", authzPdpBody},
	{"AuthZ entity", "/authz/entities", authzEntityBody},
	{"AuthZ policy", "/authz/policies", authzPolicyBody},
}

func TestPutGet(t *testing.T) {
	for _, kind := range topLevelKinds {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)
			url := collectionURL(srv, kind.path)

			put := putJSON(t, url, kind.body("test"))

			assert.Equal(t, "test", put["hrid"])
			assert.NotEmpty(t, put["id"])
			assert.Equal(t, "DEFAULT", put["organizationId"])
			assert.Equal(t, "DEFAULT", put["environmentId"])
			assert.Equal(t, put, getJSON(t, url, "test"))
		})
	}
}

func TestGet404(t *testing.T) {
	for _, kind := range topLevelKinds {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)

			assertGet404(t, collectionURL(srv, kind.path), "test")
		})
	}
}

func TestDelete(t *testing.T) {
	for _, kind := range topLevelKinds {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)
			url := collectionURL(srv, kind.path)
			putJSON(t, url, kind.body("test"))

			assertDeleteGone(t, url, "test")
		})
	}
}

func TestDelete404(t *testing.T) {
	for _, kind := range topLevelKinds {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)

			assertHridNotFound(t, httpDelete(t, collectionURL(srv, kind.path)+"/test"), "test")
		})
	}
}

type sdkCall func(ctx context.Context, client *sdk.APIMClient) (response.StatusCoder, error)

type sdkHridCall func(ctx context.Context, client *sdk.APIMClient, hrid string) (response.StatusCoder, error)

func sdkKinds(t *testing.T) []struct {
	name   string
	upsert sdkCall
	get    sdkHridCall
	delete sdkHridCall
} {
	return []struct {
		name   string
		upsert sdkCall
		get    sdkHridCall
		delete sdkHridCall
	}{
		{
			"API",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertApiWithResponse(ctx, nil, as[sdk.ApiV4](t, apiBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetApiWithResponse(ctx, hrid, nil)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteApiWithResponse(ctx, hrid, nil)
			},
		},
		{
			"application",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertApplicationWithResponse(ctx, nil, as[sdk.Application](t, applicationBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetApplicationWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteApplicationWithResponse(ctx, hrid)
			},
		},
		{
			"group",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertGroupWithResponse(ctx, nil, as[sdk.Group](t, groupBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetGroupWithResponse(ctx, hrid, nil)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteGroupWithResponse(ctx, hrid, nil)
			},
		},
		{
			"dictionary",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertDictionaryWithResponse(ctx, nil, as[sdk.Dictionary](t, dictionaryBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetDictionaryWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteDictionaryWithResponse(ctx, hrid)
			},
		},
		{
			"shared policy group",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertSharedPolicyGroupWithResponse(ctx, nil, as[sdk.SharedPolicyGroup](t, sharedPolicyGroupBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetSharedPolicyGroupWithResponse(ctx, hrid, nil)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteSharedPolicyGroupWithResponse(ctx, hrid, nil)
			},
		},
		{
			"portal",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertPortalWithResponse(ctx, nil, as[sdk.Portal](t, portalBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetPortalWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeletePortalWithResponse(ctx, hrid)
			},
		},
		{
			"portal theme",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertPortalThemeWithResponse(ctx, nil, as[sdk.PortalTheme](t, portalThemeBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetPortalThemeWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeletePortalThemeWithResponse(ctx, hrid)
			},
		},
		{
			"AIM catalog MCP server",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAimCatalogMcpServerWithResponse(ctx, nil, as[sdk.AimCatalogMcpServer](t, aimCatalogMcpServerBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAimCatalogMcpServerWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAimCatalogMcpServerWithResponse(ctx, hrid)
			},
		},
		{
			"AIM MCP proxy",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAimMcpProxyWithResponse(ctx, nil, as[sdk.AimMcpProxy](t, aimMcpProxyBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAimMcpProxyWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAimMcpProxyWithResponse(ctx, hrid)
			},
		},
		{
			"AuthZ schema",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzSchemaWithResponse(ctx, nil, as[sdk.AuthzSchema](t, authzSchemaBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzSchemaWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzSchemaWithResponse(ctx, hrid)
			},
		},
		{
			"AuthZ PDP gateway",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzPdpWithResponse(ctx, nil, as[sdk.AuthzPdp](t, authzPdpBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzPdpWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzPdpWithResponse(ctx, hrid, nil)
			},
		},
		{
			"AuthZ entity",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzEntityWithResponse(ctx, nil, as[sdk.AuthzEntity](t, authzEntityBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzEntityWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzEntityWithResponse(ctx, hrid, nil)
			},
		},
		{
			"AuthZ policy",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzPolicyWithResponse(ctx, nil, as[sdk.AuthzPolicy](t, authzPolicyBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzPolicyWithResponse(ctx, hrid)
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzPolicyWithResponse(ctx, hrid, nil)
			},
		},
	}
}

func TestPutGetSDK(t *testing.T) {
	for _, kind := range sdkKinds(t) {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)
			client := newAPIMClient(t, srv)

			put, err := kind.upsert(t.Context(), client)
			state := assertSDKOK(t, put, err)

			get, err := kind.get(t.Context(), client, "test")
			assert.Equal(t, state, assertSDKOK(t, get, err))
		})
	}
}

func TestGet404SDK(t *testing.T) {
	for _, kind := range sdkKinds(t) {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)

			get, err := kind.get(t.Context(), newAPIMClient(t, srv), "test")
			assertSDK404(t, get, err)
		})
	}
}

func TestDeleteSDK(t *testing.T) {
	for _, kind := range sdkKinds(t) {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)
			client := newAPIMClient(t, srv)
			put, err := kind.upsert(t.Context(), client)
			assertSDKOK(t, put, err)

			del, err := kind.delete(t.Context(), client, "test")
			assertSDKNoContent(t, del, err)

			get, err := kind.get(t.Context(), client, "test")
			assertSDK404(t, get, err)
		})
	}
}

func TestDelete404SDK(t *testing.T) {
	for _, kind := range sdkKinds(t) {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)

			del, err := kind.delete(t.Context(), newAPIMClient(t, srv), "test")
			assertSDK404(t, del, err)
		})
	}
}

func TestUpsertGroupSDK_IgnoreMembersKeepsStoredMembers(t *testing.T) {
	_, srv := createAPIMServer(t)
	client := newAPIMClient(t, srv)
	upsertGroup(t, client, nil, "john")

	upsertGroup(t, client, &sdk.UpsertGroupParams{IgnoreMembers: new(true)}, "jane")

	assert.Equal(t, groupMembers("john"), getGroup(t, client).Members)
}

func TestUpsertGroupSDK_IgnoreMembersCreatesWithoutMembers(t *testing.T) {
	_, srv := createAPIMServer(t)
	client := newAPIMClient(t, srv)

	upsertGroup(t, client, &sdk.UpsertGroupParams{IgnoreMembers: new(true)}, "john")

	assert.Empty(t, getGroup(t, client).Members)
}

func TestUpsertGroupSDK_IgnoreMembersDryRunStoresNothing(t *testing.T) {
	_, srv := createAPIMServer(t)
	client := newAPIMClient(t, srv)

	upsertGroup(t, client, &sdk.UpsertGroupParams{IgnoreMembers: new(true), DryRun: new(true)}, "john")

	get, err := client.GetGroupWithResponse(t.Context(), "developers", nil)
	assertSDK404(t, get, err)
}

func upsertGroup(t *testing.T, client *sdk.APIMClient, params *sdk.UpsertGroupParams, members ...string) {
	t.Helper()
	put, err := client.UpsertGroupWithResponse(t.Context(), params,
		sdk.Group{Hrid: "developers", Name: "Developers", Members: groupMembers(members...)})
	assertSDKOK(t, put, err)
}

func getGroup(t *testing.T, client *sdk.APIMClient) sdk.GroupState {
	t.Helper()
	get, err := client.GetGroupWithResponse(t.Context(), "developers", nil)
	assertSDKOK(t, get, err)
	return *get.JSON200
}

func groupMembers(sourceIDs ...string) []sdk.GroupMember {
	members := make([]sdk.GroupMember, 0, len(sourceIDs))
	for _, id := range sourceIDs {
		members = append(members, sdk.GroupMember{Source: "memory", SourceId: id, Roles: map[string]string{"API": "USER"}})
	}
	return members
}

func TestUpsertAimMcpProxySDK_PassthroughUpstreamAuthRoundTrips(t *testing.T) {
	_, srv := createAPIMServer(t)
	client := newAPIMClient(t, srv)
	proxy := as[sdk.AimMcpProxy](t, aimMcpProxyBody("studio"))
	proxy.Mode = sdk.AimMcpProxyModeSTUDIO
	proxy.Studio = &sdk.AimMcpProxyStudio{
		Tools: []sdk.AimMcpProxyStudioTool{{Server: "github", Tool: "create_issue"}},
		UpstreamAuth: []sdk.AimMcpProxyStudioUpstreamAuth{{
			Server: "github",
			Auth:   sdk.AimMcpProxyUpstreamAuth{Passthrough: &sdk.AimMcpProxyPassthroughUpstreamAuth{}},
		}},
	}

	put, err := client.UpsertAimMcpProxyWithResponse(t.Context(), nil, proxy)
	assertSDKOK(t, put, err)

	get, err := client.GetAimMcpProxyWithResponse(t.Context(), "studio")
	assertSDKOK(t, get, err)
	assert.NotNil(t, get.JSON200.Studio.UpstreamAuth[0].Auth.Passthrough)
}

// The state holds the configuration sent, with the defaults of the settings left out.
func TestUpsertApiDocumentationSDK_ConfigurationRoundTrips(t *testing.T) {
	_, srv := createAPIMServerWithParents(t)
	client := newAPIMClient(t, srv)
	page := openAPIDocumentation(t)

	put, err := client.UpsertApiDocumentationWithResponse(t.Context(), apiHrid, nil, page)
	assertSDKOK(t, put, err)

	get, err := client.GetApiDocumentationWithResponse(t.Context(), apiHrid, page.Hrid, nil)
	assertSDKOK(t, get, err)
	assert.Equal(t, new(page.Configuration.WithDefaults()), get.JSON200.Configuration)
}

func TestUpsertPortalDocumentationSDK_ConfigurationRoundTrips(t *testing.T) {
	_, srv := createAPIMServerWithParents(t)
	client := newAPIMClient(t, srv)
	page := openAPIDocumentation(t)

	put, err := client.UpsertPortalDocumentationWithResponse(t.Context(), portalHrid, nil, page)
	assertSDKOK(t, put, err)

	get, err := client.GetPortalDocumentationWithResponse(t.Context(), portalHrid, page.Hrid)
	assertSDKOK(t, get, err)
	assert.Equal(t, new(page.Configuration.WithDefaults()), get.JSON200.Configuration)
}

// documentationEndpoints upsert and read a page through the API and the portal documentation endpoints, which share the
// configuration's resolution.
var documentationEndpoints = []struct {
	name string
	put  func(t *testing.T, client *sdk.APIMClient, page sdk.Documentation) *sdk.DocumentationState
	get  func(t *testing.T, client *sdk.APIMClient, hrid string) *sdk.DocumentationState
}{
	{
		"API",
		func(t *testing.T, client *sdk.APIMClient, page sdk.Documentation) *sdk.DocumentationState {
			put, err := client.UpsertApiDocumentationWithResponse(t.Context(), apiHrid, nil, page)
			assertSDKOK(t, put, err)
			return put.JSON200
		},
		func(t *testing.T, client *sdk.APIMClient, hrid string) *sdk.DocumentationState {
			get, err := client.GetApiDocumentationWithResponse(t.Context(), apiHrid, hrid, nil)
			assertSDKOK(t, get, err)
			return get.JSON200
		},
	},
	{
		"portal",
		func(t *testing.T, client *sdk.APIMClient, page sdk.Documentation) *sdk.DocumentationState {
			put, err := client.UpsertPortalDocumentationWithResponse(t.Context(), portalHrid, nil, page)
			assertSDKOK(t, put, err)
			return put.JSON200
		},
		func(t *testing.T, client *sdk.APIMClient, hrid string) *sdk.DocumentationState {
			get, err := client.GetPortalDocumentationWithResponse(t.Context(), portalHrid, hrid)
			assertSDKOK(t, get, err)
			return get.JSON200
		},
	},
}

// As APIM does, a PUT without a configuration keeps the stored one, in the answer and on a later read.
func TestUpsertDocumentationSDK_OmittedConfigurationKeepsTheStoredOne(t *testing.T) {
	for _, endpoint := range documentationEndpoints {
		t.Run(endpoint.name, func(t *testing.T) {
			_, srv := createAPIMServerWithParents(t)
			client := newAPIMClient(t, srv)
			page := openAPIDocumentation(t)
			stored := endpoint.put(t, client, page).Configuration
			require.NotNil(t, stored)

			page.Configuration = nil
			assert.Equal(t, stored, endpoint.put(t, client, page).Configuration)
			assert.Equal(t, stored, endpoint.get(t, client, page.Hrid).Configuration)
		})
	}
}

// As APIM does, an OPENAPI page without a configuration and nothing to keep gets Redoc, and SWAGGER without a swagger
// block gets every Swagger setting at its default. An empty configuration keeps the stored openapi block, as one left
// out does. The configuration a page of another type was sent is not kept when it becomes an OPENAPI page. A page of
// another type gets none, even one that was an OPENAPI page.
func TestUpsertDocumentationSDK_ResolvesTheConfiguration(t *testing.T) {
	redoc := &sdk.DocumentationConfiguration{Openapi: &sdk.DocumentationOpenApiConfiguration{
		Viewer: sdk.DocumentationOpenApiConfigurationViewerREDOC, TryItURL: new(""),
	}}
	storedConfiguration := openAPIDocumentation(t).Configuration.WithDefaults()
	everyDefault := sdk.DocumentationSwaggerConfiguration{}.WithDefaults()
	asIs := func(page sdk.Documentation) sdk.Documentation {
		return page
	}
	withoutConfiguration := func(page sdk.Documentation) sdk.Documentation {
		page.Configuration = nil
		return page
	}
	markdown := func(sdk.Documentation) sdk.Documentation {
		return as[sdk.Documentation](t, documentationBody("petstore"))
	}
	tests := []struct {
		name     string
		stored   func(sdk.Documentation) sdk.Documentation
		page     func(sdk.Documentation) sdk.Documentation
		expected *sdk.DocumentationConfiguration
	}{
		{"omitted on a new page", nil, withoutConfiguration, redoc},
		{"SWAGGER without a swagger block", nil, func(page sdk.Documentation) sdk.Documentation {
			page.Configuration = &sdk.DocumentationConfiguration{Openapi: &sdk.DocumentationOpenApiConfiguration{
				Viewer: sdk.DocumentationOpenApiConfigurationViewerSWAGGER,
			}}
			return page
		}, &sdk.DocumentationConfiguration{Openapi: &sdk.DocumentationOpenApiConfiguration{
			Viewer: sdk.DocumentationOpenApiConfigurationViewerSWAGGER, TryItURL: new(""), Swagger: &everyDefault,
		}}},
		{"an empty configuration on a page with one stored", asIs, func(page sdk.Documentation) sdk.Documentation {
			page.Configuration = &sdk.DocumentationConfiguration{}
			return page
		}, &storedConfiguration},
		{"omitted on a page that becomes OPENAPI", func(page sdk.Documentation) sdk.Documentation {
			stored := markdown(page)
			stored.Configuration = page.Configuration
			return stored
		}, withoutConfiguration, redoc},
		{"a page that is not OPENAPI", nil, markdown, nil},
		{"an empty configuration on a page that is not OPENAPI", nil, func(page sdk.Documentation) sdk.Documentation {
			page = markdown(page)
			page.Configuration = &sdk.DocumentationConfiguration{}
			return page
		}, nil},
		{"a page that becomes Markdown", asIs, markdown, nil},
	}
	for _, endpoint := range documentationEndpoints {
		for _, tt := range tests {
			t.Run(endpoint.name+"/"+tt.name, func(t *testing.T) {
				_, srv := createAPIMServerWithParents(t)
				client := newAPIMClient(t, srv)
				page := openAPIDocumentation(t)
				if tt.stored != nil {
					endpoint.put(t, client, tt.stored(page))
				}
				page = tt.page(page)

				assert.Equal(t, tt.expected, endpoint.put(t, client, page).Configuration)
				assert.Equal(t, tt.expected, endpoint.get(t, client, page.Hrid).Configuration)
			})
		}
	}
}

func openAPIDocumentation(t *testing.T) sdk.Documentation {
	t.Helper()
	page := as[sdk.Documentation](t, documentationBody("petstore"))
	page.Type = "OPENAPI"
	page.Content = "openapi: 3.0.3"
	page.Configuration = &sdk.DocumentationConfiguration{Openapi: &sdk.DocumentationOpenApiConfiguration{
		Viewer:   sdk.DocumentationOpenApiConfigurationViewerSWAGGER,
		TryItURL: new("https://api.example.com"),
		Swagger:  &sdk.DocumentationSwaggerConfiguration{TryIt: new(true)},
	}}
	return page
}

// A dry-run delete of a PDP gateway, an entity or a policy answers the state and deletes nothing, and
// answers 404 for a hrid that does not exist.
func TestDeleteAuthzDryRunSDK_KeepsTheResource(t *testing.T) {
	dryRun := new(true)
	kinds := []struct {
		name   string
		upsert sdkCall
		delete sdkHridCall
		get    sdkHridCall
	}{
		{
			"AuthZ PDP gateway",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzPdpWithResponse(ctx, nil, as[sdk.AuthzPdp](t, authzPdpBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzPdpWithResponse(ctx, hrid, &sdk.DeleteAuthzPdpParams{DryRun: dryRun})
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzPdpWithResponse(ctx, hrid)
			},
		},
		{
			"AuthZ entity",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzEntityWithResponse(ctx, nil, as[sdk.AuthzEntity](t, authzEntityBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzEntityWithResponse(ctx, hrid, &sdk.DeleteAuthzEntityParams{DryRun: dryRun})
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzEntityWithResponse(ctx, hrid)
			},
		},
		{
			"AuthZ policy",
			func(ctx context.Context, c *sdk.APIMClient) (response.StatusCoder, error) {
				return c.UpsertAuthzPolicyWithResponse(ctx, nil, as[sdk.AuthzPolicy](t, authzPolicyBody("test")))
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.DeleteAuthzPolicyWithResponse(ctx, hrid, &sdk.DeleteAuthzPolicyParams{DryRun: dryRun})
			},
			func(ctx context.Context, c *sdk.APIMClient, hrid string) (response.StatusCoder, error) {
				return c.GetAuthzPolicyWithResponse(ctx, hrid)
			},
		},
	}
	for _, kind := range kinds {
		t.Run(kind.name, func(t *testing.T) {
			_, srv := createAPIMServer(t)
			client := newAPIMClient(t, srv)
			put, err := kind.upsert(t.Context(), client)
			state := assertSDKOK(t, put, err)

			del, err := kind.delete(t.Context(), client, "test")
			assert.Equal(t, state, assertSDKOK(t, del, err))

			get, err := kind.get(t.Context(), client, "test")
			assert.Equal(t, state, assertSDKOK(t, get, err))

			missing, err := kind.delete(t.Context(), client, "missing")
			assertSDK404(t, missing, err)
		})
	}
}
