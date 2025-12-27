package api

import (
	"golang.org/x/crypto/bcrypt"
)

func hashKeyGenerate(password string) []byte {
	hashKey, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		panic(err)
	}
	return hashKey
}
