package util

import (
	"fmt"
	"math/rand/v2"
	"strings"
)

const alphabet = "abcdefghijklmnopqrstuvwxyz"

// RandomInt generates random int value
func RandomInt(min, max int) int {
	return rand.IntN(max-min+1) + min
}

// RandomMoney generates random money
func RandomMoney() int64 {
	return int64(RandomInt(0, 10000))
}

// RandomString generates random string value
func RandomString(n int) string {
	var sb strings.Builder
	alphabetLen := len(alphabet)

	for i := 0; i < n; i++ {
		char := alphabet[rand.IntN(alphabetLen)]
		sb.WriteByte(char)
	}

	return sb.String()
}

// RandomOwner generates random owner name
func RandomOwner() string {
	return RandomString(6)
}

// RandomCurrency generates random currency
func RandomCurrency() string {
	currencies := []string{USD, IDR}
	n := len(currencies)
	return currencies[rand.IntN(n)]
}

// RandomEmail generates random currency
func RandomEmail() string {
	return fmt.Sprintf("%s@email.com", RandomString(6))
}
