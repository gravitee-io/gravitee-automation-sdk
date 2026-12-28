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

package sdk

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDocumentationOpenApiConfiguration_WithDefaultsFillsEverySetting(t *testing.T) {
	configuration := DocumentationOpenApiConfiguration{
		Viewer:  DocumentationOpenApiConfigurationViewerSWAGGER,
		Swagger: &DocumentationSwaggerConfiguration{},
	}

	got, err := json.Marshal(configuration.WithDefaults())

	require.NoError(t, err)
	assert.JSONEq(t, `{
		"viewer": "SWAGGER",
		"tryItURL": "",
		"swagger": {
			"tryIt": false,
			"tryItAnonymous": false,
			"usePkce": false,
			"entrypointsAsServers": false,
			"contextPathAsServerPath": false,
			"showURL": false,
			"displayOperationId": false,
			"docExpansion": "none",
			"enableFiltering": false,
			"maxDisplayedTags": -1,
			"showExtensions": false,
			"showCommonExtensions": false,
			"disableSyntaxHighlight": false
		}
	}`, string(got))
}

// A setting declared with its zero value is not an unset one: 0 tags must not become -1, no limit.
func TestDocumentationOpenApiConfiguration_WithDefaultsKeepsWhatIsSet(t *testing.T) {
	configuration := DocumentationOpenApiConfiguration{
		Viewer:   DocumentationOpenApiConfigurationViewerSWAGGER,
		TryItURL: new("https://api.example.com"),
		Swagger: &DocumentationSwaggerConfiguration{
			TryIt:            new(true),
			EnableFiltering:  new(false),
			MaxDisplayedTags: new(0),
			DocExpansion:     new(DocExpansionFull),
		},
	}

	encoded, err := json.Marshal(configuration.WithDefaults())
	require.NoError(t, err)
	var got struct {
		TryItURL string         `json:"tryItURL"`
		Swagger  map[string]any `json:"swagger"`
	}
	require.NoError(t, json.Unmarshal(encoded, &got))

	assert.Equal(t, "https://api.example.com", got.TryItURL)
	assert.Equal(t, true, got.Swagger["tryIt"])
	assert.Equal(t, false, got.Swagger["enableFiltering"])
	assert.InDelta(t, 0, got.Swagger["maxDisplayedTags"], 0)
	assert.Equal(t, "full", got.Swagger["docExpansion"])
}

// APIM refuses a swagger block with the REDOC viewer.
func TestDocumentationOpenApiConfiguration_WithDefaultsAddsNoSwaggerBlock(t *testing.T) {
	configuration := DocumentationOpenApiConfiguration{Viewer: DocumentationOpenApiConfigurationViewerREDOC}

	got, err := json.Marshal(configuration.WithDefaults())

	require.NoError(t, err)
	assert.JSONEq(t, `{"viewer": "REDOC", "tryItURL": ""}`, string(got))
}

// The Swagger settings get their defaults only in a block that is set: a caller that wants them all sets an empty one.
func TestDocumentationOpenApiConfiguration_WithDefaultsLeavesAnUnsetSwaggerBlockUnset(t *testing.T) {
	configuration := DocumentationOpenApiConfiguration{Viewer: DocumentationOpenApiConfigurationViewerSWAGGER}

	got, err := json.Marshal(configuration.WithDefaults())

	require.NoError(t, err)
	assert.JSONEq(t, `{"viewer": "SWAGGER", "tryItURL": ""}`, string(got))
}

func TestDocumentationOpenApiConfiguration_WithDefaultsDoesNotChangeTheOriginal(t *testing.T) {
	configuration := DocumentationOpenApiConfiguration{
		Viewer:  DocumentationOpenApiConfigurationViewerSWAGGER,
		Swagger: &DocumentationSwaggerConfiguration{},
	}

	got := configuration.WithDefaults()

	require.NotNil(t, got.Swagger.TryIt)
	assert.Nil(t, configuration.Swagger.TryIt)
	assert.Nil(t, configuration.TryItURL)
}

// WithDefaults() reaches the block of the page's type, so a declared block is sent with every setting.
func TestDocumentationConfiguration_WithDefaultsReachesTheOpenApiBlock(t *testing.T) {
	configuration := DocumentationConfiguration{
		Openapi: &DocumentationOpenApiConfiguration{Viewer: DocumentationOpenApiConfigurationViewerREDOC},
	}

	got, err := json.Marshal(configuration.WithDefaults())

	require.NoError(t, err)
	assert.JSONEq(t, `{"openapi": {"viewer": "REDOC", "tryItURL": ""}}`, string(got))
}

// APIM refuses the openapi block on a page of another type: WithDefaults() must not add one.
func TestDocumentationConfiguration_WithDefaultsAddsNoBlock(t *testing.T) {
	got, err := json.Marshal(DocumentationConfiguration{}.WithDefaults())

	require.NoError(t, err)
	assert.JSONEq(t, `{}`, string(got))
}

// An unset configuration is left out of the request, which keeps the stored one in APIM: null would not do.
func TestDocumentation_OmitsAnUnsetConfiguration(t *testing.T) {
	page := Documentation{Hrid: "petstore", Name: "Petstore", Type: "OPENAPI", Content: "openapi: 3.0.3"}
	require.Nil(t, page.Configuration)

	for name, value := range map[string]Documentation{"as is": page, "with defaults": page.WithDefaults()} {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(value)
			require.NoError(t, err)
			var got map[string]any
			require.NoError(t, json.Unmarshal(encoded, &got))

			assert.NotContains(t, got, "configuration")
		})
	}
}

// GKO compares Spec() with the manifest: without the configuration, it would never see a drift.
func TestDocumentationState_SpecKeepsTheConfiguration(t *testing.T) {
	state := DocumentationState{Configuration: &DocumentationConfiguration{Openapi: &DocumentationOpenApiConfiguration{
		Viewer:   DocumentationOpenApiConfigurationViewerSWAGGER,
		TryItURL: new("https://api.example.com"),
		Swagger:  &DocumentationSwaggerConfiguration{TryIt: new(true)},
	}}}

	require.NotNil(t, state.Spec().Configuration)
	assert.Equal(t, state.Configuration, state.Spec().Configuration)
}
