package login

import (
	"errors"
	"testing"

	"github.com/USERNAME/REPONAME/internal/core"
	
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestExecute(t *testing.T) {
	t.Parallel()
	repo := NewMockrepository(t)
	hasher := NewMockpasswordHasher(t)
	tokenGen := NewMocktokenGenerator(t)
	uc := NewUseCase(repo, hasher, tokenGen)

	req := Request{Email: "test@example.com", Password: "password123"}
	user := core.User{ID: "123", Password: "hashed"}

	repo.EXPECT().GetUserByEmail(mock.Anything, req.Email).Return(user, nil)
	hasher.EXPECT().Compare(user.Password, req.Password).Return(nil)
	tokenGen.EXPECT().GenerateToken(user.ID).Return("jwt_token", nil)

	resp, err := uc.Execute(t.Context(), req)
	require.NoError(t, err)
	assert.Equal(t, "jwt_token", resp.Token)
}
