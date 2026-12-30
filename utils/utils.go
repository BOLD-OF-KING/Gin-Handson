package utils

import "golang.org/x/crypto/bcrypt"

func GenerateHash(pass string) (string, error) {

	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)

	return string(hash), err
}
