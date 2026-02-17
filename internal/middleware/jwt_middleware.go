package middleware

import (
	"cafe/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// 1. Get Header Authorization
// 2. Format should be "Bearer <token>"
// 3. Validate token using util
// 4. Store user info to context
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Please login first",
			})
			return
		}

		// 2
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid authorization format",
			})
			return
		}

		tokenString := parts[1]

		// 3
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		// 4
		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)
		c.Set("role", claims.Role)
		c.Set("branch", claims.BranchID)

		c.Next()
	}
}
