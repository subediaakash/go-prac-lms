package middleware

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	secret := []byte(os.Getenv("JWT_SECRET"))
	return func(c *gin.Context) {
		tokenStr := c.GetHeader("Authorization")
		if tokenStr == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Missing token"})
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			return secret, nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}
		claims := token.Claims.(jwt.MapClaims)

		// Debug: Print claims to see what we're getting
		for key, value := range claims {
			println("Claim:", key, "Type:", fmt.Sprintf("%T", value), "Value:", fmt.Sprintf("%v", value))
		}

		// Safely extract user_id
		userID, ok := claims["user_id"].(float64)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid user_id in token"})
			return
		}

		// Safely extract email
		email, ok := claims["email"].(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid email in token"})
			return
		}

		// Safely extract role
		var roleInt int
		if roleFloat, ok := claims["role"].(float64); ok {
			roleInt = int(roleFloat)
		} else if roleIntDirect, ok := claims["role"].(int); ok {
			roleInt = roleIntDirect
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid role in token"})
			return
		}

		c.Set("user_id", uint(userID))
		c.Set("email", email)
		c.Set("role", roleInt)
		c.Next()
	}
}
