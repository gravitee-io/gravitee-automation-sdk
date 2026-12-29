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

package test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAIMCheck(t *testing.T) {
	out := newGammaCLI(t, "aim").mustRun("aim", "check")

	assert.Contains(t, out, "module aim is accessible")
}

func TestAIMMcpProxy(t *testing.T) {
	testGammaResource(t, gammaResource{
		module:   "aim",
		resource: "mcp-proxies",
		file:     "aim/mcp-proxy.yaml",
		hrid:     "giops-mcp-proxy",
		field:    "name",
		value:    "Giops MCP proxy",
		header:   `HRID\s+ENTITYID\s+MODE\s+CONTEXTPATH\s+STATE`,
		row:      `giops-mcp-proxy\s+mcp-proxy.giops\s+PROXY\s+/giops-mcp`,
	})
}

func TestAIMApplyAnExportedStudioProxy(t *testing.T) {
	requireMock(t, "the MCP server in testdata has no tools to discover")
	giops := newGammaCLI(t, "aim")
	giops.mustRun("aim", "apply", "mcp-servers", "-f", testdata(t, "aim/mcp-server.yaml"), "--yes")

	giops.mustRun("aim", "apply", "mcp-proxies", "-f", testdata(t, "aim/exported-studio-proxy.yaml"), "--yes")

	studio := giops.getJSON("aim", "mcp-proxies", "giops-studio")["studio"].(map[string]any)
	assert.Equal(t, []any{map[string]any{"server": "giops-mcp-server", "tool": "echo", "alias": "say"}}, studio["tools"],
		"AIM refuses a tool's entityId")
}

func TestAIMMcpServer(t *testing.T) {
	requireMock(t, "AIM connects to the MCP server, and the one in testdata does not exist")
	testGammaResource(t, gammaResource{
		module:   "aim",
		resource: "mcp-servers",
		file:     "aim/mcp-server.yaml",
		hrid:     "giops-mcp-server",
		field:    "entityId",
		value:    "mcp-server.giops",
		header:   `HRID\s+ENTITYID\s+ENDPOINT\s+LASTSYNCEDAT`,
		row:      `giops-mcp-server\s+mcp-server.giops\s+https://mcp.example.com/mcp`,
	})
}
