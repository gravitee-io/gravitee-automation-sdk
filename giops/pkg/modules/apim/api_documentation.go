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

package apim

import (
	"context"

	apimsdk "github.com/gravitee-io/gravitee-automation-sdk/apim-sdk/pkg/sdk"
	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/store"
	"github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/core"
	res "github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/core/resources"
	"github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/modules/apim/internal"
)

// ApiDocumentation is the file format of a documentation page of an API: the page itself, plus the hrid of
// the API, which the API takes in the path.
type ApiDocumentation struct {
	Api string `json:"api"`
	apimsdk.Documentation
}

func ApiDocumentationApi(object store.Identifiable) string {
	return object.(*ApiDocumentation).Api
}

func ApiDocumentationColumns() []*res.Column {
	return []*res.Column{
		res.NewColumnFromField("Hrid"),
		res.NewColumnFromField("Type"),
		res.NewColumnFromField("Location"),
	}
}

func GetApiDocumentation(ctx context.Context, _ core.Module, kind res.Kind, id string) (any, error) {
	api, err := kind.GetParent()
	if err != nil {
		return nil, err
	}
	return res.HandleResponse(internal.Client(ctx).GetApiDocumentationWithResponse(ctx, api, id, nil))
}

func PutApiDocumentation(ctx context.Context, _ core.Module, kind res.Kind, _ *res.AdditionalOptions) error {
	_, err := putApiDocumentation(ctx, false, kind)
	return err
}

func DryRunApiDocumentation(ctx context.Context, _ core.Module, kind res.Kind, _ *res.AdditionalOptions) error {
	resp, err := putApiDocumentation(ctx, true, kind)
	if err != nil {
		return err
	}
	if resp.JSON200 == nil {
		return core.ErrNoDryRunResult
	}
	return internal.ToErrorList(resp.JSON200.Errors)
}

func DeleteApiDocumentation(ctx context.Context, _ core.Module, kind res.Kind, id string) error {
	api, err := kind.GetParent()
	if err != nil {
		return err
	}
	response, err := internal.Client(ctx).DeleteApiDocumentationWithResponse(ctx, api, id, nil)
	if err != nil {
		return err
	}
	return core.ExpectSuccess(response.StatusCode(), response.Body)
}

func putApiDocumentation(ctx context.Context, dryRun bool, kind res.Kind) (*apimsdk.UpsertApiDocumentationResponse, error) {
	api, err := kind.GetParent()
	if err != nil {
		return nil, err
	}
	body := kind.GetObject().(*ApiDocumentation).Documentation
	params := &apimsdk.UpsertApiDocumentationParams{DryRun: &dryRun}
	response, err := internal.Client(ctx).UpsertApiDocumentationWithResponse(ctx, api, params, body)
	if err != nil {
		return nil, err
	}
	return response, core.ExpectSuccess(response.StatusCode(), response.Body)
}
