package handlers

import (
	"net/http"
	"time"
	"zorvyn_assesment/internals/database"
	"zorvyn_assesment/internals/schemas"

	"github.com/google/uuid"

	"github.com/gin-gonic/gin"
)

type FinanceHandler struct {
	store *database.DbStore
}

func NewFinanceHandler(store *database.DbStore) *FinanceHandler {
	return &FinanceHandler{
		store: store,
	}
}

// handlers which are allowed for every role
// this handles the request to get the high-level dashboard data (for all the roles)
func (h *FinanceHandler) GetOverallSummary(c *gin.Context) {

	// fetch the summary from the database
	summary, err := h.store.GetOverallSummary(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to calculate dashboard summary"})
		return
	}

	//return the structured json
	c.JSON(http.StatusOK, gin.H{
		"message": "Dashboard summary retrieved successfully",
		"data":    summary,
	})
}

func (h *FinanceHandler) GetCategoryTotals(c *gin.Context) {

	totals, err := h.store.GetCategoryTotals(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve category totals"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Category totals retrieved successfully",
		"data":    totals,
	})
}

func (h *FinanceHandler) GetFinancialTrends(c *gin.Context) {
	// getet the period, defaulting to "month"
	period := c.DefaultQuery("period", "month")

	// default date range to the last 6 months
	endDate := time.Now()
	startDate := endDate.AddDate(0, -6, 0)

	// 3. Parse custom start date if provided
	if startDateStr := c.Query("startDate"); startDateStr != "" {
		parsedStart, err := time.Parse("2006-01-02", startDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid startDate format. Use YYYY-MM-DD"})
			return
		}
		startDate = parsedStart
	}

	// parse custom end date if provided
	if endDateStr := c.Query("endDate"); endDateStr != "" {
		parsedEnd, err := time.Parse("2006-01-02", endDateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid endDate format. Use YYYY-MM-DD"})
			return
		}
		endDate = parsedEnd
	}

	// fetching trends from the database
	trends, err := h.store.GetFinancialTrends(c.Request.Context(), period, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve financial trends"})
		return
	}

	// returning response
	c.JSON(http.StatusOK, gin.H{
		"message": "Trends retrieved successfully",
		"data":    trends,
	})
}

// handlers for analyst and admin only
func (h *FinanceHandler) GetFinancialRecords(c *gin.Context) {
	var filter schemas.RecordFilterIN

	// bind query parameters to the filter struct
	if err := c.ShouldBindQuery(&filter); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	// get records from the database
	result, err := h.store.GetFinancialRecords(c.Request.Context(), filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve financial records"})
		return
	}

	// return records and next cursors
	c.JSON(http.StatusOK, gin.H{
		"message": "Records retrieved successfully",
		"data":    result,
	})
}

func (h *FinanceHandler) GetRecordByID(c *gin.Context) {
	recordID := c.Param("id")

	if err := uuid.Validate(recordID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid record ID format"})
		return
	}

	record, err := h.store.GetRecordByID(c.Request.Context(), recordID)
	if err != nil {
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve record"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Record retrieved successfully",
		"data":    record,
	})
}

// only admin related handlers
// crud handlers for admin

func (h *FinanceHandler) CreateRecord(c *gin.Context) {
	var input schemas.CreateRecordIN

	// 1. Bind the JSON payload
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	userInterface, exists := c.Get("currentUser")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized: User context missing"})
		return
	}

	user, ok := userInterface.(*schemas.UserInDb)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error: Invalid user data"})
		return
	}

	record, err := h.store.CreateRecord(c.Request.Context(), user.ID, &input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create financial record"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Record created successfully",
		"data":    record,
	})
}

func (h *FinanceHandler) UpdateRecord(c *gin.Context) {

	recordID := c.Param("id")
	if err := uuid.Validate(recordID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid record ID format"})
		return
	}

	var input schemas.UpdateRecordIN
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input data"})
		return
	}

	record, err := h.store.UpdateRecord(c.Request.Context(), recordID, &input)
	if err != nil {
		if err.Error() == "no fields provided for update" {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err.Error() == "record not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update financial record"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Record updated successfully",
		"data":    record,
	})
}

func (h *FinanceHandler) DeleteRecord(c *gin.Context) {
	recordID := c.Param("id")
	if err := uuid.Validate(recordID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid record ID format"})
		return
	}

	//  soft delete
	err := h.store.DeleteRecord(c.Request.Context(), recordID)
	if err != nil {
		if err.Error() == "record not found or already deleted" {
			c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete financial record"})
		return
	}

	// returning success response
	c.JSON(http.StatusOK, gin.H{
		"message": "Record deleted successfully",
	})
}
