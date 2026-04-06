package handlers

import (
	"net/http"
	"zorvyn_assesment/internals/database"
	cache "zorvyn_assesment/internals/redis"
	"zorvyn_assesment/internals/schemas"

	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	store *database.DbStore
	redis *cache.RedisDB
}

// NewUserHandler creates a new handler for user management operations
func NewUserHandler(store *database.DbStore, redis *cache.RedisDB) *UserHandler {
	return &UserHandler{
		store: store,
		redis: redis,
	}
}

// GetAllUsers handles fetching a paginated and filtered list of all registered users
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	var filter schemas.UserFilterIN

	// binding query parameters to the filter struct
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters format"})
		return
	}

	// fethcing users from the database
	result, err := h.store.GetAllUsers(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve users list"})
		return
	}

	// returning the structured with users and cursors
	c.JSON(http.StatusOK, gin.H{
		"message": "Users retrieved successfully",
		"data":    result,
	})
}

func (h *UserHandler) UpdateUserStatus(c *gin.Context) {

	userID := c.Param("id")
	if err := uuid.Validate(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}

	var input schemas.UpdateUserStatusIN
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data. 'is_active' boolean is required."})
		return
	}

	email, err := h.store.UpdateUserStatus(c.Request.Context(), userID, *input.IsActive)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user status"})
		return
	}

	statusMsg := "disabled"
	if *input.IsActive {
		statusMsg = "enabled"
	}

	cacheKey := fmt.Sprintf("JwtAuth:%s", email)
	_ = h.redis.Remove(c.Request.Context(), cacheKey)

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("User account successfully %s", statusMsg),
	})
}

func (h *UserHandler) UpdateUserRole(c *gin.Context) {
	userID := c.Param("id")
	if err := uuid.Validate(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID format"})
		return
	}

	var input schemas.UpdateUserRoleIN
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data. Must provide a valid role (ADMIN, ANALYST, VIEWER)."})
		return
	}

	err := h.store.UpdateUserRole(c.Request.Context(), userID, input.Role)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user role"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("User role successfully updated to %s", input.Role),
	})
}
