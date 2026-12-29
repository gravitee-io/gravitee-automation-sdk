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

func TestAuthzCheck(t *testing.T) {
	out := newGammaCLI(t, "authz").mustRun("authz", "check")

	assert.Contains(t, out, "module authz is accessible")
}

// newAuthzCLIWithPdp returns a CLI with the PDP gateway the schemas, entities and policies target.
func newAuthzCLIWithPdp(t *testing.T) cli {
	giops := newGammaCLI(t, "authz")
	giops.mustRun("authz", "apply", "pdps", "-f", testdata(t, "authz/pdp.yaml"), "--yes")
	return giops
}

func TestAuthzSchema(t *testing.T) {
	testGammaResource(t, gammaResource{
		module:   "authz",
		resource: "schemas",
		setup:    newAuthzCLIWithPdp,
		file:     "authz/schema.yaml",
		hrid:     "giops-schema",
		field:    "name",
		value:    "Giops schema",
		header:   `HRID\s+TARGET`,
		row:      `giops-schema\s+giops@eu`,
	})
}

func TestAuthzPdp(t *testing.T) {
	testGammaResource(t, gammaResource{
		module:   "authz",
		resource: "pdps",
		file:     "authz/pdp.yaml",
		hrid:     "giops-pdp",
		field:    "name",
		value:    "Giops PDP",
		header:   `HRID\s+ROUTINGSCOPE\s+ENDPOINT\s+STRICT`,
		row:      `giops-pdp\s+.*/authz/giops-eu`,
	})
}

func TestAuthzEntity(t *testing.T) {
	testGammaResource(t, gammaResource{
		module:   "authz",
		resource: "entities",
		setup:    newAuthzCLIWithPdp,
		file:     "authz/entity.yaml",
		hrid:     "giops-entity",
		field:    "entityId",
		value:    "giops-agents",
		header:   `HRID\s+ENTITYID\s+ENTITYTYPE`,
		row:      `giops-entity\s+giops-agents\s+Group`,
	})
}

func TestAuthzPolicy(t *testing.T) {
	testGammaResource(t, gammaResource{
		module:   "authz",
		resource: "policies",
		setup:    newAuthzCLIWithPdp,
		file:     "authz/policy.yaml",
		hrid:     "giops-policy",
		field:    "name",
		value:    "Giops policy",
		header:   `HRID\s+ENTITYID\s+POLICYSTATUS`,
		row:      `giops-policy\s+policy.giops`,
	})
}

func TestAuthzDeleteWithItsDryRun(t *testing.T) {
	withoutPdp := func(t *testing.T) cli { return newGammaCLI(t, "authz") }
	for _, r := range []struct {
		resource, file, hrid string
		start                func(*testing.T) cli
	}{
		{"pdps", "authz/pdp.yaml", "giops-pdp", withoutPdp},
		{"entities", "authz/entity.yaml", "giops-entity", newAuthzCLIWithPdp},
		{"policies", "authz/policy.yaml", "giops-policy", newAuthzCLIWithPdp},
	} {
		t.Run(r.resource, func(t *testing.T) {
			testDeleteDryRun(t, r.start, "authz", r.resource, r.file, r.hrid)
		})
	}
}
