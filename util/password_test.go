package util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPassword(t *testing.T) {
	password := RandomString(6)

	hashedPassword, err := HashPassword(password)
	require.NoError(t, err)
	require.NotEmpty(t, hashedPassword)

	hashedPassword2, err := HashPassword(password)
	require.NoError(t, err)
	require.NotEmpty(t, hashedPassword2)
	require.NotEqual(t, hashedPassword, hashedPassword2)

	isCorrect := CheckPasswordHash(password, hashedPassword)
	require.True(t, isCorrect)

	wrongPassword := RandomString(6)
	isCorrect = CheckPasswordHash(wrongPassword, hashedPassword)
	require.False(t, isCorrect)
}
