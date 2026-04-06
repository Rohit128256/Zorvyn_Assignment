package handlers

import (
	"errors"
	"net/http"

	"zorvyn_assesment/internals/auth"
	"zorvyn_assesment/internals/database"
	cache "zorvyn_assesment/internals/redis"
	"zorvyn_assesment/internals/schemas"
	"zorvyn_assesment/internals/security"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	store       *database.DbStore
	jwt         *auth.Jwt
	redis       *cache.RedisDB
	AdminCode   string
	AnalystCode string
}

func NewAuthHandler(store *database.DbStore, jwt *auth.Jwt, redis *cache.RedisDB, adminCode string, analystCode string) *AuthHandler {
	return &AuthHandler{
		store:       store,
		jwt:         jwt,
		redis:       redis,
		AdminCode:   adminCode,
		AnalystCode: analystCode,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var input schemas.CreateUserIN

	// binding json payload
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	// determine Role based on provided Code
	input.Role = "VIEWER"
	if input.Code != "" {
		if h.AdminCode != "" && input.Code == h.AdminCode {
			input.Role = "ADMIN"
		} else if h.AnalystCode != "" && input.Code == h.AnalystCode {
			input.Role = "ANALYST"
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid registration code"})
			return
		}
	}

	// hash the password using the security package
	hashedPassword, err := security.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process password"})
		return
	}
	// set the plain text password to hashed password before writing to DB
	input.Password = hashedPassword

	// create user in Db
	createdUser, err := h.store.CreateNewUser(c.Request.Context(), &input)
	if err != nil {
		if errors.Is(err, database.ErrEmailExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "User with this email already exists"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user account"})
		return
	}

	if !createdUser.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account deactivated by admin, please contact admin"})
		return
	}

	// generate access & refresh Tokens
	accessToken, err := h.jwt.Encode(createdUser.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}

	refreshToken, err := h.jwt.GenerateRefreshToken(createdUser.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	maxAge := 60 * 24 * 60 * 60
	c.SetCookie(
		"refresh_token",
		refreshToken,
		maxAge,
		"/",
		"",
		false,
		true,
	)

	//return the Access Token and basic User Info
	c.JSON(http.StatusCreated, gin.H{
		"message":      "User registered successfully",
		"access_token": accessToken,
		"token_type":   "Bearer",
		"user": gin.H{
			"id":    createdUser.ID,
			"name":  createdUser.Name,
			"email": createdUser.Email,
			"role":  createdUser.Role,
		},
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var input schemas.UserLoginIN

	// bind json payload
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	// fetch user from Db
	user, err := h.store.GetUserByEmail(c.Request.Context(), input.Email)
	if err != nil {
		if errors.Is(err, database.ErrUserNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "An error occurred during login"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Disabled by Admin"})
		return
	}

	// vrify password hash
	err = security.VerifyPassword(user.PasswordHash, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}

	// generate access & refresh tokens
	accessToken, err := h.jwt.Encode(user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate access token"})
		return
	}

	refreshToken, err := h.jwt.GenerateRefreshToken(user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate refresh token"})
		return
	}

	maxAge := 60 * 24 * 60 * 60
	c.SetCookie(
		"refresh_token",
		refreshToken,
		maxAge,
		"/",
		"",
		false,
		true,
	)

	// return the access token
	c.JSON(http.StatusOK, gin.H{
		"message":      "Login successful",
		"access_token": accessToken,
		"token_type":   "Bearer",
	})
}

func (h *AuthHandler) GetNewAccessToken(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Refresh token not found"})
		return
	}

	payload, err := h.jwt.Decode(refreshToken)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid or expired refresh token"})
		return
	}

	email, ok := payload["sub"].(string)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token payload"})
		return
	}

	newAccessToken, err := h.jwt.Encode(email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate new access token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"access_token": newAccessToken,
		"token_type":   "Bearer",
	})
}
