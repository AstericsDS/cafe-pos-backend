package middleware

import (
	"cafe-pos-backend/models"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Ambil auth header
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse {
				Status: "error",
				Message: "authorization header required",
			})
			return
		}

		// Trim "Bearer" prefix
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		// Verifikasi
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse {
				Status: "error",
				Message: "invalid or expired token",
			})
			return
		}

		// Simpan token ke context gin
		claims := token.Claims.(jwt.MapClaims)
		c.Set("user_id", claims["user_id"])
		c.Set("role", claims["role"])

		// Continue to handler
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get("role")

		if role != "admin" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, models.APIResponse {
				Status: "error",
				Message: "admin access required",
			})
			return
		}

		c.Next()
	}
}