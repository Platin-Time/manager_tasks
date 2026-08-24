package middleware

import (
	"context"
	"net/http"
	"prod/internal/service"
	"strings"
)

// AuthMiddleware защищает маршруты и проверяет токен
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Получаем заголовок Authorization
		authHeader := r.Header.Get("Authorization")
		var tokenString string
		// var claims jwt.MapClaims
		if r.URL.Path != "/register" && r.URL.Path != "/login"{
			if authHeader == "" {
				http.Error(w, "Отсутствует заголовок Authorization", http.StatusUnauthorized)
				return
			}

		// 2. Выделяем сам токен из формата "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Неверный формат заголовка Authorization", http.StatusUnauthorized)
				return
			}
			tokenString = parts[1]
		
		}
		// 3. Валидируем токен
		claims, err := service.VerifyToken(tokenString)
		if err != nil && r.URL.Path != "/register" && r.URL.Path != "/login"{
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
		}
		// id := claims["id"]
		// id, ok := claims["id"].(int)
		ctx := context.WithValue(r.Context(), "data", claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
