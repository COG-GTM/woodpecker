// Copyright 2026 Woodpecker Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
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
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/urfave/cli/v3"

	store_mocks "go.woodpecker-ci.org/woodpecker/v3/server/store/mocks"
	"go.woodpecker-ci.org/woodpecker/v3/server/store/types"
)

func runWithServerFlags(t *testing.T, args []string, action func(*cli.Command)) {
	t.Helper()
	for _, env := range []string{"WOODPECKER_GRPC_SECRET", "WOODPECKER_GRPC_SECRET_FILE"} {
		t.Setenv(env, "")
		assert.NoError(t, os.Unsetenv(env))
	}
	cmd := &cli.Command{
		Name:  "test",
		Flags: flags,
		Action: func(_ context.Context, c *cli.Command) error {
			action(c)
			return nil
		},
	}
	assert.NoError(t, cmd.Run(t.Context(), append([]string{"test"}, args...)))
}

func TestGRPCSecretHasNoInsecureDefault(t *testing.T) {
	runWithServerFlags(t, nil, func(c *cli.Command) {
		assert.NotEqual(t, "secret", c.String("grpc-secret"))
	})
}

func TestSetupGRPCSecret(t *testing.T) {
	t.Run("explicit value is used", func(t *testing.T) {
		s := store_mocks.NewStore(t)
		runWithServerFlags(t, []string{"--grpc-secret", "a-strong-configured-value"}, func(c *cli.Command) {
			got, err := setupGRPCSecret(c, s)
			assert.NoError(t, err)
			assert.Equal(t, "a-strong-configured-value", got)
		})
	})

	t.Run("well-known default is rejected", func(t *testing.T) {
		s := store_mocks.NewStore(t)
		runWithServerFlags(t, []string{"--grpc-secret", "secret"}, func(c *cli.Command) {
			got, err := setupGRPCSecret(c, s)
			assert.Error(t, err)
			assert.Empty(t, got)
		})
	})

	t.Run("unset generates and persists a random secret", func(t *testing.T) {
		s := store_mocks.NewStore(t)
		var stored string
		s.On("ServerConfigGet", grpcSecretID).Return("", types.RecordNotExist)
		s.On("ServerConfigSet", grpcSecretID, mock.AnythingOfType("string")).
			Run(func(args mock.Arguments) { stored = args.String(1) }).
			Return(nil)
		runWithServerFlags(t, nil, func(c *cli.Command) {
			got, err := setupGRPCSecret(c, s)
			assert.NoError(t, err)
			assert.NotEmpty(t, got)
			assert.NotEqual(t, "secret", got)
			assert.Equal(t, stored, got)
		})
	})

	t.Run("unset reuses the stored secret", func(t *testing.T) {
		s := store_mocks.NewStore(t)
		s.On("ServerConfigGet", grpcSecretID).Return("stored-random-value", nil)
		runWithServerFlags(t, nil, func(c *cli.Command) {
			got, err := setupGRPCSecret(c, s)
			assert.NoError(t, err)
			assert.Equal(t, "stored-random-value", got)
		})
	})

	t.Run("store error is returned", func(t *testing.T) {
		s := store_mocks.NewStore(t)
		s.On("ServerConfigGet", grpcSecretID).Return("", errors.New("db down"))
		runWithServerFlags(t, nil, func(c *cli.Command) {
			_, err := setupGRPCSecret(c, s)
			assert.Error(t, err)
		})
	})
}
