package routes

import (
	"zorvyn_assesment/internals/handlers"
	"zorvyn_assesment/internals/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	router *gin.Engine,
	financeHandler *handlers.FinanceHandler,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	authMiddleware gin.HandlerFunc,
) {
	// api with a /api/v1 prefix
	v1 := router.Group("/api/v1")

	// public routes (No authentication required)
	authGroup := v1.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.GET("/refresh", authHandler.GetNewAccessToken)
	}

	// dashboard routes (Accessible by ALL authenticated roles)
	dashboardGroup := v1.Group("/dashboard")
	dashboardGroup.Use(authMiddleware)
	dashboardGroup.Use(middlewares.RequireRole("ADMIN", "ANALYST", "VIEWER"))
	{
		dashboardGroup.GET("/summary", financeHandler.GetOverallSummary)
		dashboardGroup.GET("/categories", financeHandler.GetCategoryTotals)
		dashboardGroup.GET("/trends", financeHandler.GetFinancialTrends)
	}

	// finance read routes (Accessible by ADMIN and ANALYST)
	financeReadGroup := v1.Group("/records")
	financeReadGroup.Use(authMiddleware)
	financeReadGroup.Use(middlewares.RequireRole("ADMIN", "ANALYST"))
	{
		financeReadGroup.GET("/", financeHandler.GetFinancialRecords)
		financeReadGroup.GET("/:id", financeHandler.GetRecordByID)
	}

	// finance mutation routes (Accessible by ADMIN only)
	financeMutationGroup := v1.Group("/records")
	financeMutationGroup.Use(authMiddleware)
	financeMutationGroup.Use(middlewares.RequireRole("ADMIN"))
	{
		financeMutationGroup.POST("/", financeHandler.CreateRecord)
		financeMutationGroup.PATCH("/:id", financeHandler.UpdateRecord) // PATCH is best for partial updates
		financeMutationGroup.DELETE("/:id", financeHandler.DeleteRecord)
	}

	// user management routes (Accessible by ADMIN only)
	usersGroup := v1.Group("/users")
	usersGroup.Use(authMiddleware)
	usersGroup.Use(middlewares.RequireRole("ADMIN"))
	{
		usersGroup.GET("/", userHandler.GetAllUsers)
		usersGroup.PATCH("/:id/status", userHandler.UpdateUserStatus)
		usersGroup.PATCH("/:id/role", userHandler.UpdateUserRole)
	}
}
