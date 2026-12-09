package utils

import "golang.org/x/crypto/bcrypt"

const costoBcrypt = 12

func EncriptarClave(clavePlana string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(clavePlana), costoBcrypt)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func VerificarClave(hash, clavePlana string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(clavePlana))
}
