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
	"net/http"
	"testing"

	ammock "github.com/gravitee-io/gravitee-automation-sdk/am-mock-server/server"
	apimmock "github.com/gravitee-io/gravitee-automation-sdk/apim-mock-server/server"
	"github.com/stretchr/testify/assert"
)

func TestDeleteRefusesDryRunWithYes(t *testing.T) {
	giops := newAMCLI(t)
	giops.mustRun("am", "apply", "domains", "-f", testdata(t, "am/domain.yaml"), "--yes")

	r := giops.run("am", "delete", "domains", "giops-domain", "--dry-run", "--yes")

	assert.ErrorContains(t, r.err, "none of the others can be")
	giops.getJSON("am", "domains", "giops-domain")
}

func TestDeleteAsksFirst(t *testing.T) {
	giops := newAMCLI(t)
	giops.mustRun("am", "apply", "domains", "-f", testdata(t, "am/domain.yaml"), "--yes")

	r := giops.runWithInput("n\n", "am", "delete", "domains", "giops-domain")
	assert.NoError(t, r.err, r.out)
	assert.Contains(t, r.out, "Delete? [y/N]")
	giops.getJSON("am", "domains", "giops-domain")

	r = giops.runWithInput("y\n", "am", "delete", "domains", "giops-domain")
	assert.NoError(t, r.err, r.out)
	giops.requireAbsent("am", "domains", "giops-domain")
}

func TestExtraArgumentsAreRefused(t *testing.T) {
	for _, args := range [][]string{
		{"am", "get", "domains", "one", "two"},
		{"am", "apply", "domains", "one", "-f", testdata(t, "am/domain.yaml"), "--yes"},
		{"am", "delete", "domains", "one", "two", "--yes"},
	} {
		r := newAMCLI(t).run(args...)

		assert.Error(t, r.err, args)
	}
}

// One resource per error type of the APIM client: core APIM, AIM and AuthZ.
func TestGammaDryRunErrorsStopTheApply(t *testing.T) {
	requireMock(t, "only the mock rejects every dry run")
	for _, r := range []struct{ module, resource, file, hrid string }{
		{"apim", "groups", "apim/group.yaml", "giops-group"},
		{"aim", "mcp-servers", "aim/mcp-server.yaml", "giops-mcp-server"},
		{"authz", "schemas", "authz/schema.yaml", "giops-schema"},
	} {
		t.Run(r.module, func(t *testing.T) {
			giops := newCLI(t, r.module, apimmock.New(apimmock.NewMockAPIM(true)), apimmock.BasePath, mockAPI())

			result := giops.runWithInput("y\n", r.module, "apply", r.resource, "-f", testdata(t, r.file))

			assert.ErrorContains(t, result.err, "all PUT request are rejected on purpose")
			assert.NotContains(t, result.out, "Apply?")
			giops.requireAbsent(r.module, r.resource, r.hrid)
		})
	}
}

func TestDryRunWarningsLetTheApplyGoOn(t *testing.T) {
	requireMock(t, "a server answering every PUT with a warning")
	for _, r := range []struct{ module, resource, file, basePath, body string }{
		{"am", "domains", "am/domain.yaml", ammock.BasePath, `{"dryRunErrors":[{"severity":"WARNING","message":"watch out"}]}`},
		{"apim", "groups", "apim/group.yaml", apimmock.BasePath, `{"errors":{"warning":["watch out"]}}`},
	} {
		t.Run(r.module, func(t *testing.T) {
			warn := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(r.body))
			})
			giops := newCLI(t, r.module, warn, r.basePath, mockAPI())

			result := giops.runWithInput("y\n", r.module, "apply", r.resource, "-f", testdata(t, r.file))

			assert.NoError(t, result.err, result.out)
			assert.Regexp(t, `(?s)Warning.*: watch out.*Apply\?.*applied successfully`, result.out)
			assert.Len(t, giops.queries(http.MethodPut), 2, "a dry run, then the apply")
		})
	}
}
