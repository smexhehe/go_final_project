package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

type SigninRequest struct {
	Password string `json:"password"`
}

// Claims хранит полезную нагрузку JWT-токена.
type Claims struct {
	Hash string `json:"hash"`
	jwt.RegisteredClaims
}

// signinHandler проверяет пароль из запроса и возвращает JWT-токен.
func signinHandler(w http.ResponseWriter, r *http.Request) {
	var req SigninRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeJson(w, map[string]any{"error": "invalid request body"}, http.StatusBadRequest)
		return
	}
	pass := os.Getenv("TODO_PASSWORD")
	if req.Password != pass {
		writeJson(w, map[string]any{"error": "invalid password"}, http.StatusUnauthorized)
		return
	}
	claims := Claims{
		Hash: passwordHash(pass),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(pass))
	if err != nil {
		writeJson(w, map[string]any{"error": "failed to generate token"}, http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]any{"token": signedToken}, http.StatusOK)

}

// passwordHash возвращает SHA-256 хэш пароля в строковом виде.
func passwordHash(password string) string {
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}
