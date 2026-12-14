package utils

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type DatosToken struct {
	UsuarioID int64  `json:"user_id"`
	Correo    string `json:"email"`
	Rol       string `json:"role"`
	jwt.RegisteredClaims
}

func GenerarTokenAcceso(usuarioID int64, correo, rol, secreto, emisor, audiencia string, duracion time.Duration) (string, error) {
	ahora := time.Now().UTC()
	datos := DatosToken{
		UsuarioID: usuarioID,
		Correo:    correo,
		Rol:       rol,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    emisor,
			Audience:  jwt.ClaimStrings{audiencia},
			Subject:   fmt.Sprintf("%d", usuarioID),
			IssuedAt:  jwt.NewNumericDate(ahora),
			ExpiresAt: jwt.NewNumericDate(ahora.Add(duracion)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, datos)
	return token.SignedString([]byte(secreto))
}

func ValidarTokenAcceso(tokenStr, secreto, emisor, audiencia string) (*DatosToken, error) {
	datos := &DatosToken{}
	token, err := jwt.ParseWithClaims(
		tokenStr,
		datos,
		func(t *jwt.Token) (any, error) { return []byte(secreto), nil },
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer(emisor),
		jwt.WithAudience(audiencia),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("token inválido: %w", err)
	}
	if !token.Valid {
		return nil, fmt.Errorf("token inválido")
	}
	return datos, nil
}

func GenerarTokenRefresco() (string, string, error) {
	bytesAleatorios := make([]byte, 32)
	if _, err := rand.Read(bytesAleatorios); err != nil {
		return "", "", err
	}
	tokenPlano := hex.EncodeToString(bytesAleatorios)
	return tokenPlano, HashearToken(tokenPlano), nil
}

func HashearToken(tokenPlano string) string {
	suma := sha256.Sum256([]byte(tokenPlano))
	return hex.EncodeToString(suma[:])
}
