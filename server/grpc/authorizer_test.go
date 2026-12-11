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

package grpc

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"go.woodpecker-ci.org/woodpecker/v3/server/model"
	mocks_store "go.woodpecker-ci.org/woodpecker/v3/server/store/mocks"
)

func TestAgentIdentityIgnoresClientMetadata(t *testing.T) {
	const (
		authenticatedAgentID int64 = 1
		spoofedAgentID             = "999"
	)

	jwtManager := NewJWTManager("test-secret")
	token, err := jwtManager.Generate(authenticatedAgentID)
	require.NoError(t, err)

	store := mocks_store.NewStore(t)
	store.On("AgentFind", authenticatedAgentID).Once().Return(&model.Agent{ID: authenticatedAgentID}, nil)
	s := RPC{store: store}

	ctx := metadata.NewIncomingContext(
		t.Context(),
		metadata.Pairs("agent_id", spoofedAgentID, "token", token),
	)

	handler := func(ctx context.Context, _ any) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		assert.Empty(t, md["agent_id"])
		return s.getAgentFromContext(ctx)
	}

	resp, err := NewAuthorizer(jwtManager).UnaryInterceptor(ctx, nil, &grpc.UnaryServerInfo{FullMethod: "/proto.Woodpecker/Next"}, handler)
	require.NoError(t, err)
	agent, ok := resp.(*model.Agent)
	require.True(t, ok)
	assert.Equal(t, authenticatedAgentID, agent.ID)
}

func TestGetAgentFromContextRequiresVerifiedIdentity(t *testing.T) {
	s := RPC{store: mocks_store.NewStore(t)}

	ctx := metadata.NewIncomingContext(t.Context(), metadata.Pairs("agent_id", "1"))
	_, err := s.getAgentFromContext(ctx)
	assert.Error(t, err)
}
