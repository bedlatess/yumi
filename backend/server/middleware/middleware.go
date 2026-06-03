package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/yumi/server/auth"
)

func CORSMiddleware(allowOrigins string) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin == "" {
			origin = "*"
		}
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS, PATCH")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-API-Token")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Content-Type")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func JWTAuth(authService *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "missing authorization header"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization format"})
			c.Abort()
			return
		}

		claims, err := authService.ValidateJWT(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or expired token"})
			c.Abort()
			return
		}

		c.Set("username", claims.Subject)
		c.Next()
	}
}

func APITokenAuth(authService *auth.Service, requiredType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, ok := resolveAPIToken(c, authService)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid or missing api token"})
			c.Abort()
			return
		}

		if requiredType != "" && token.Type != requiredType && token.Type != "full" {
			// Allow capability-rich tokens to pass even if they have a non-matching legacy "type".
			needsPublic := requiredType == "restricted" && token.HasCapability(auth.CapPublicRead)
			needsFull := requiredType == "full" && token.HasCapability(auth.CapAdmin)
			if !needsPublic && !needsFull {
				c.JSON(http.StatusForbidden, gin.H{"error": "insufficient token permissions"})
				c.Abort()
				return
			}
		}
		c.Next()
	}
}
