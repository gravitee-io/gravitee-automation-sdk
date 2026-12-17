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

package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/gravitee-io/gravitee-automation-sdk/am-mock-server/server"
	"github.com/gravitee-io/gravitee-automation-sdk/common/pkg/auth"
	"github.com/spf13/cobra"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := newCommand().ExecuteContext(ctx); err != nil {
		os.Exit(1)
	}
}

func newCommand() *cobra.Command {
	var host string
	var port int
	var basePath string
	var authFile string
	var dryRunReject bool

	cmd := &cobra.Command{
		Use:          "am-mock-server",
		Short:        "Start the AM automation mock server",
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			var reg *auth.Registry
			if authFile != "" {
				cfg, err := auth.LoadConfig(authFile)
				if err != nil {
					return err
				}
				reg = auth.NewRegistry(*cfg, basePath)
			}
			return serve(cmd.Context(), host, port, basePath, reg, dryRunReject)
		},
	}

	cmd.Flags().StringVar(&host, "host", "127.0.0.1", "Listen address; 0.0.0.0 to accept connections from other hosts or containers")
	cmd.Flags().IntVar(&port, "port", 8080, "HTTP listen port")
	cmd.Flags().StringVar(&basePath, "base-path", server.BasePath, "API base path")
	cmd.Flags().StringVar(&authFile, "auth-file", "", "Path to auth config YAML (optional)")
	cmd.Flags().BoolVar(&dryRunReject, "dry-run-reject", false, "Reject PUT when ?dryRun=true")
	cmd.CompletionOptions.DisableDefaultCmd = true

	return cmd
}

func serve(ctx context.Context, host string, port int, basePath string, reg *auth.Registry, dryRunReject bool) error {
	handler := server.NewWithPath(server.NewMockAM(), basePath, reg, dryRunReject)
	listener, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: handler}

	errCh := make(chan error, 1)
	go func() {
		url := "http://" + listener.Addr().String()
		log.Printf("AM mock server listening on %s%s", url, basePath)
		log.Printf("AM mock faults at %s%s", url, server.FaultsPath)
		errCh <- srv.Serve(listener)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		return srv.Shutdown(context.Background())
	}
}
