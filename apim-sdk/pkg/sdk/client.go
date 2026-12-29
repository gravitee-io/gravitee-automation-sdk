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
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/errors"
)

// APIMClient is the generated APIM Automation API client, sharing one base URL, org/env, auth, and HTTP client.
type APIMClient struct {
	ClientWithResponsesInterface
	server string
	editor RequestEditorFn
}

// NewAPIMClient builds an APIMClient from ac, resolved first (see APIContext.Resolve).
// Trailing slashes are stripped from BaseURL.
// OrgID and EnvID are baked into the server URL (empty becomes "DEFAULT").
// Auth must be exactly one of bearer or basic.
// The HTTP client has no timeout; use WithHTTPClient to set one or any other HTTP setting.
func NewAPIMClient(ac APIContext) (*APIMClient, error) {
	resolved, err := ac.Resolve()
	if err != nil {
		return nil, err
	}

	baseUrl, err := url.Parse(strings.TrimRight(resolved.BaseURL, "/"))
	if err != nil {
		return nil, errors.NewClientError(err)
	}

	editor, err := resolved.AuthInterceptor()
	if err != nil {
		return nil, err
	}

	server, err := NewScopedServerURL(
		ScopedServerURLBaseUrlVariable(baseUrl.String()),
		ScopedServerURLEnvIdVariable(resolved.GetEnvIdOrDefault()),
		ScopedServerURLOrgIdVariable(resolved.GetOrgIdOrDefault()),
	)
	if err != nil {
		return nil, err
	}

	return (&APIMClient{server: server, editor: editor}).WithHTTPClient(&http.Client{})
}

// WithHTTPClient returns a new APIMClient with the same server URL and auth, sending requests through httpClient.
// The receiver is left unchanged.
func (c *APIMClient) WithHTTPClient(httpClient *http.Client) (*APIMClient, error) {
	client, err := NewClientWithResponses(
		c.server,
		WithHTTPClient(httpClient),
		WithRequestEditorFn(c.editor),
	)
	if err != nil {
		return nil, err
	}
	return &APIMClient{ClientWithResponsesInterface: client, server: c.server, editor: c.editor}, nil
}

// probeHrid names a Group nobody should create: Probe only needs APIM to look it up.
var probeHrid = "gravitee-automation-sdk-probe"

// Probe checks that BaseURL serves the APIM Automation API, and that APIM accepts the credentials, org and env.
// The API has no list or environment endpoint, so it looks up a Group: found, or "HRID not found", both mean
// access is granted. Any other answer is returned as an errors.HttpError: 401 for bad credentials, 400 for an
// unknown org or env, a 404 that does not name the HRID when BaseURL is not the Automation API.
func (c *APIMClient) Probe(ctx context.Context) error {
	resp, err := c.GetGroupWithResponse(ctx, probeHrid, nil)
	if err != nil {
		return errors.NewClientError(err)
	}
	if resp.StatusCode() == http.StatusOK || isProbeHridNotFound(resp) {
		return nil
	}
	return errors.HttpError{Status: resp.StatusCode(), Body: string(resp.Body)}
}

// isProbeHridNotFound tells a missing probe Group apart from other 404s, such as a wrong BaseURL.
func isProbeHridNotFound(resp *GetGroupResponse) bool {
	return resp.JSON404 != nil && resp.JSON404.Message != nil && strings.Contains(*resp.JSON404.Message, probeHrid)
}
