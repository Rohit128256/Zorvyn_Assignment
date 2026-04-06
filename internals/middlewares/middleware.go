package middlewares

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"
	"zorvyn_assesment/internals/auth"
	"zorvyn_assesment/internals/database"
	cache "zorvyn_assesment/internals/redis"
	"zorvyn_assesment/internals/schemas"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func AuthMiddleware(store *database.DbStore, redis *cache.RedisDB, jwt *auth.Jwt) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error ": "Authorization header is Required"})
			return
		}

		headerParts := strings.Split(authHeader, " ")

		if len(headerParts) != 2 || headerParts[0] != "Bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Authorization header format must be Bearer {token}"})
			return
		}

		token := headerParts[1]

		payload, err := jwt.Decode(token)

		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		currUserEmail, ok := payload["sub"].(string)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token payload"})
			return
		}

		// cache check and database check for user
		cache_key := fmt.Sprintf("JwtAuth:%s", currUserEmail)
		if cached_user, err := redis.Get(c.Request.Context(), cache_key); err == nil && cached_user != "" {
			// cache hit
			var CachedData schemas.UserInDb
			if err := json.Unmarshal([]byte(cached_user), &CachedData); err == nil {

				if !CachedData.IsActive {
					c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Account deactivated by admin"})
					return
				}

				c.Set("currentUser", &CachedData)
				c.Next()
				return
			}
		}

		// cache miss db check
		CurrUser, err := store.GetUserByEmail(c.Request.Context(), currUserEmail)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			} else {
				// this is a server error
				log.Printf("Database error in auth middleware: %v", err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
			}
			return
		}

		if !CurrUser.IsActive {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Account deactivated by admin"})
			return
		}

		CurrUser.PasswordHash = ""

		// Background cache update (decoupled from request context)
		go func(data schemas.UserInDb) {
			bgCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()

			b, err := json.Marshal(data)
			if err != nil {
				return
			}
			if redis != nil {
				_ = redis.Set(bgCtx, cache_key, string(b), 1000)
			}
		}(*CurrUser)

		c.Set("currentUser", CurrUser)

		c.Next()
	}
}

func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userInterface, exists := c.Get("currentUser")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User not found in context"})
			return
		}

		user, ok := userInterface.(*schemas.UserInDb)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "Internal server error: Invalid user data"})
			return
		}

		// 3. Check if the user's role matches any of the allowed roles
		hasAccess := false
		for _, allowedRole := range allowedRoles {
			if user.Role == allowedRole {
				hasAccess = true
				break
			}
		}

		// 4. If they don't have access, block the request
		if !hasAccess {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Forbidden: You do not have the required permissions to perform this action"})
			return
		}

		// 5. If they have access, proceed to the next handler
		c.Next()
	}
}
