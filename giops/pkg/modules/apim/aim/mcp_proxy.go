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

package aim

import (
	"context"

	apimsdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/core"
	res "github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/core/resources"
	"github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/modules/apim/internal"
)

// McpProxy is the file of an MCP proxy. It decodes as a State, so that what get prints can be applied back:
// Spec drops the read-only fields AIM refuses in a PUT, such as the entityId of a studio's tools.
type McpProxy struct {
	apimsdk.AimMcpProxyState
}

// Identity returns the hrid.
func (p McpProxy) Identity() string {
	return p.Hrid
}

func McpProxyColumns() []*res.Column {
	return []*res.Column{
		res.NewColumnFromField("Hrid"),
		res.NewColumnFromField("EntityId"),
		res.NewColumnFromField("Mode"),
		res.NewColumnFromField("ContextPath"),
		res.NewColumnFromField("State"),
	}
}

func GetMcpProxy(ctx context.Context, _ core.Module, _ res.Kind, id string) (any, error) {
	return res.HandleResponse(internal.Client(ctx).GetAimMcpProxyWithResponse(ctx, id))
}

func PutMcpProxy(ctx context.Context, _ core.Module, kind res.Kind, _ *res.AdditionalOptions) error {
	_, err := putMcpProxy(ctx, false, kind)
	return err
}

func DryRunMcpProxy(ctx context.Context, _ core.Module, kind res.Kind, _ *res.AdditionalOptions) error {
	resp, err := putMcpProxy(ctx, true, kind)
	if err != nil {
		return err
	}
	if resp.JSON200 == nil {
		return core.ErrNoDryRunResult
	}
	return internal.ToAimErrorList(resp.JSON200.Errors)
}

func DeleteMcpProxy(ctx context.Context, _ core.Module, _ res.Kind, id string) error {
	response, err := internal.Client(ctx).DeleteAimMcpProxyWithResponse(ctx, id)
	if err != nil {
		return err
	}
	return core.ExpectSuccess(response.StatusCode(), response.Body)
}

func putMcpProxy(ctx context.Context, dryRun bool, kind res.Kind) (*apimsdk.UpsertAimMcpProxyResponse, error) {
	body := kind.GetObject().(*McpProxy).Spec()
	params := &apimsdk.UpsertAimMcpProxyParams{DryRun: &dryRun}
	response, err := internal.Client(ctx).UpsertAimMcpProxyWithResponse(ctx, params, body)
	if err != nil {
		return nil, err
	}
	return response, core.ExpectSuccess(response.StatusCode(), response.Body)
}
