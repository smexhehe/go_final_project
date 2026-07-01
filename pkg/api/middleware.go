package api

import (
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

// auth проверяет JWT-токен из cookie token.
// Проверка включается только если задана переменная окружения TODO_PASSWORD.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")

		if len(pass) > 0 {
			var tokenString string

			cookie, err := r.Cookie("token")
			if err == nil {
				tokenString = cookie.Value
			}

			var valid bool

			claims := &Claims{}

			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
				return []byte(pass), nil
			})

			if err == nil && token.Valid && claims.Hash == passwordHash(pass) {
				valid = true
			}

			if !valid {
				writeJson(w, map[string]any{"error": "authentication required"}, http.StatusUnauthorized)
				return
			}
		}

		next(w, r)
	})
}
