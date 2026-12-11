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

// Package tfsdk holds the Terraform models of the APIM Automation API and their mappers to the SDK, generated from
// the same spec and overlays as the SDK (models.gen.go), plus the hand-written polymorphic types (oneof.go).
package tfsdk

//go:generate go run ../../../common/cmd/mergeoverlay ../../../apim-sdk/overlays/models.yaml ../../../apim-sdk/overlays/oneof.yaml ../../overlays/apim.yaml ../../gen/apim/overlay.gen.yaml
//go:generate go run ../../cmd/tfgen ../../gen/apim/cfg.yaml ../../../apim-sdk/openapi/openapi.yaml
