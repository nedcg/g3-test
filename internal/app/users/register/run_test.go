package register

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
	uc := NewUseCase(repo, hasher)

	req := Request{Email: "test@example.com", Password: "password123"}
	
	repo.EXPECT().GetUserByEmail(mock.Anything, req.Email).Return(core.User{}, errors.New("not found"))
	hasher.EXPECT().Hash(req.Password).Return("hashed", nil)
	repo.EXPECT().CreateUser(mock.Anything, mock.Anything).Return(nil)

	resp, err := uc.Execute(t.Context(), req)
	require.NoError(t, err)
	assert.NotEmpty(t, resp.UserID)
}
