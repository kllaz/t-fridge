package middleware

import (
	"net/http"
	"strings"
	"untitled5-solution/internal/domain"
	"untitled5-solution/internal/service"

	"github.com/gin-gonic/gin"
)

func JWTAuthMiddleware(tokenService service.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// Проверяем формат токена (Bearer token)
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		// Валидируем токен как access token
		claims, err := tokenService.ValidateToken(tokenString, service.AccessToken)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Добавляем информацию о пользователе в контекст
		c.Set("user_id", claims.UserID)
		c.Set("user_nickname", claims.UserNickname)

		c.Next()
	}
}

func GetCurrentUser(c *gin.Context) (*domain.User, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return nil, false
	}

	nickname, _ := c.Get("user_nickname")

	user := &domain.User{
		ID:       userID.(string),
		Nickname: nickname.(string),
	}

	return user, true
}
