package auth

import "golang.org/x/crypto/bcrypt"

// bcrypt's default cost is a reasonable balance of security and latency
// for an auth endpoint; bump this over time as hardware gets faster.
const bcryptCost = bcrypt.DefaultCost

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
