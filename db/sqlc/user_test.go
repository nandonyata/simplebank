package sqlc

import (
	"context"
	"testing"
	"time"

	"github.com/nandonyata/simplebank/util"
	"github.com/stretchr/testify/require"
)

func createRandomUser(t *testing.T) User {
	hashedPassword, err := util.HashPassword(util.RandomString(6))
	require.NoError(t, err)

	arg := CreateUserParams{
		Username:       util.RandomOwner(),
		HashedPassword: hashedPassword,
		Email:          util.RandomEmail(),
		FullName:       util.RandomOwner(),
	}

	user, err := testQueries.CreateUser(context.Background(), arg)

	require.NoError(t, err)
	require.NotEmpty(t, user)

	require.Equal(t, arg.Username, user.Username)
	require.Equal(t, arg.HashedPassword, user.HashedPassword)
	require.Equal(t, arg.Email, user.Email)
	require.Equal(t, arg.FullName, user.FullName)

	require.NotEmpty(t, user.CreatedAt)
	require.Zero(t, user.PasswordChangedAt)

	return user
}

func TestCreateUser(t *testing.T) {
	createRandomUser(t)
}

func TestGetUser(t *testing.T) {
	user := createRandomUser(t)

	findUser, err := testQueries.GetUser(context.Background(), user.Username)
	require.NoError(t, err)
	require.NotEmpty(t, findUser)

	require.Equal(t, user.Username, findUser.Username)
	require.Equal(t, user.HashedPassword, findUser.HashedPassword)
	require.Equal(t, user.Email, findUser.Email)
	require.Equal(t, user.FullName, findUser.FullName)
	require.WithinDuration(t, user.PasswordChangedAt, findUser.PasswordChangedAt, time.Second)
}
