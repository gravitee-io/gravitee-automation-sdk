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
	"errors"
	"fmt"

	sdkerrors "github.com/gravitee-io/gravitee-automation-sdk/common/pkg/errors"
	"github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/core"
	"github.com/gravitee-io/gravitee-automation-sdk/giops/pkg/modules/apim/internal"
	"github.com/spf13/cobra"
)

func Probe(cmd *cobra.Command, module core.Module, _ []string) error {
	err := internal.Client(cmd.Context()).Probe(cmd.Context())
	var httpErr sdkerrors.HttpError
	if errors.As(err, &httpErr) {
		err = core.ExpectSuccess(httpErr.Status, []byte(httpErr.Body))
	}
	if err != nil {
		return fmt.Errorf("cannot access API: %w", err)
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "module %s is accessible\n", module.Name)
	return err
}
