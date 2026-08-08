package api

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

// auth проверяет JWT-токен из cookie token.
// Проверка включается только если задана переменная окружения TODO_PASSWORD.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if len(password) > 0 {
			var tokenString string

			cookie, err := r.Cookie("token")
			if err == nil {
				tokenString = cookie.Value
			}

			var valid bool

			claims := &Claims{}

			token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
				return []byte(password), nil
			})

			if err == nil && token.Valid && claims.Hash == passwordHash(password) {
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
