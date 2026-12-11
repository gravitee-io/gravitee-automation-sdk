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

// Command tfgen generates Terraform models and mappers: oapi-codegen run as a library, so its templates can call
// the functions in funcs.go, which its command line cannot add.
//
//	tfgen <config> <spec>
//
// The config is an oapi-codegen configuration file, read as the oapi-codegen command reads it.
package main

import (
	"fmt"
	"maps"
	"os"

	"github.com/oapi-codegen/oapi-codegen/v2/pkg/codegen"
	"github.com/oapi-codegen/oapi-codegen/v2/pkg/util"
	"go.yaml.in/yaml/v3"
)

type config struct {
	codegen.Configuration `yaml:",inline"`

	Output string `yaml:"output"`
	// SDKImport is the import path of the SDK package the models map to (apim-sdk or am-sdk), imported as sdk.
	SDKImport string `yaml:"sdk-import"`
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: tfgen <config> <spec>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "tfgen:", err)
		os.Exit(1)
	}
}

func run(configPath, specPath string) error {
	raw, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}
	var cfg config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return fmt.Errorf("parsing %s: %w", configPath, err)
	}
	cfg.Configuration = cfg.UpdateDefaults()
	if err := cfg.Validate(); err != nil {
		return fmt.Errorf("%s: %w", configPath, err)
	}

	overlay := util.LoadSwaggerWithOverlayOpts{Path: cfg.OutputOptions.Overlay.Path, Strict: true}
	if cfg.OutputOptions.Overlay.Strict != nil {
		overlay.Strict = *cfg.OutputOptions.Overlay.Strict
	}
	spec, err := util.LoadSwaggerWithOverlay(specPath, overlay)
	if err != nil {
		return fmt.Errorf("loading %s: %w", specPath, err)
	}

	if cfg.SDKImport == "" {
		return fmt.Errorf("%s: sdk-import is missing", configPath)
	}
	maps.Copy(codegen.TemplateFunctions, templateFunctions)
	codegen.TemplateFunctions["sdkImport"] = func() string { return cfg.SDKImport }
	code, err := codegen.Generate(spec, cfg.Configuration)
	if err != nil {
		return err
	}
	return os.WriteFile(cfg.Output, []byte(code), 0o644)
}
