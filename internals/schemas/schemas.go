package schemas

import (
	"time"

	"github.com/google/uuid"
)

type UserInDb struct {
	ID           uuid.UUID `db:"id" json:"id"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Name         string    `db:"name" json:"name"`
	Role         string    `db:"role" json:"role"`
	IsActive     bool      `db:"is_active" json:"is_active"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type CreateUserIN struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	Code     string `json:"code"`
}

type UserLoginIN struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type DashboardSummaryOUT struct {
	TotalIncome  float64 `json:"total_income"`
	TotalExpense float64 `json:"total_expense"`
	NetBalance   float64 `json:"net_balance"`
}

type CategoryTotalOUT struct {
	Category string  `json:"category"`
	Total    float64 `json:"total"`
}

// it defines the query parameters for filtering and cursor pagination
type RecordFilterIN struct {
	Type       string    `form:"type"`
	Category   string    `form:"category"`
	StartDate  time.Time `form:"startDate" time_format:"2006-01-02"`
	CursorDate time.Time `form:"cursorDate" time_format:"2006-01-02T15:04:05Z07:00"` // ISO8601 format for exact timestamp
	CursorID   string    `form:"cursorId"`
	Limit      int       `form:"limit"`
}

// FinancialRecordOUT represents a single record returned to the client
type FinancialRecordOUT struct {
	ID         uuid.UUID `json:"id"`
	Amount     float64   `json:"amount"`
	Type       string    `json:"type"`
	Category   string    `json:"category"`
	RecordDate time.Time `json:"record_date"`
	Notes      string    `json:"notes,omitempty"`
}

// PaginatedRecordsOUT encapsulates the records and the cursors for the next page
type PaginatedRecordsOUT struct {
	Records      []FinancialRecordOUT `json:"records"`
	NextCursorDt *time.Time           `json:"next_cursor_date,omitempty"`
	NextCursorID string               `json:"next_cursor_id,omitempty"`
}

// json payload for creating a new financial record
type CreateRecordIN struct {
	Amount     float64   `json:"amount" binding:"required,gt=0"`
	Type       string    `json:"type" binding:"required,oneof=INCOME EXPENSE"`
	Category   string    `json:"category" binding:"required"`
	RecordDate time.Time `json:"record_date" binding:"required" time_format:"2006-01-02T15:04:05Z07:00"`
	Notes      string    `json:"notes,omitempty"`
}

type UpdateRecordIN struct {
	Amount     *float64   `json:"amount,omitempty" binding:"omitempty,gt=0"`
	Type       *string    `json:"type,omitempty" binding:"omitempty,oneof=INCOME EXPENSE"`
	Category   *string    `json:"category,omitempty"`
	RecordDate *time.Time `json:"record_date,omitempty" time_format:"2006-01-02T15:04:05Z07:00"`
	Notes      *string    `json:"notes,omitempty"`
}

// UserFilterIN defines the query parameters for filtering and cursor pagination for users
type UserFilterIN struct {
	Role       string    `form:"role"`
	StartDate  time.Time `form:"startDate" time_format:"2006-01-02"`
	CursorDate time.Time `form:"cursorDate" time_format:"2006-01-02T15:04:05Z07:00"`
	CursorID   string    `form:"cursorId"`
	Limit      int       `form:"limit"`
}

// UserOUT represents a safe user record returned to the client (excludes password hash)
type UserOUT struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PaginatedUsersOUT encapsulates the users list and cursors for the next page
type PaginatedUsersOUT struct {
	Users        []UserOUT  `json:"users"`
	NextCursorDt *time.Time `json:"next_cursor_date,omitempty"`
	NextCursorID string     `json:"next_cursor_id,omitempty"`
}

type UpdateUserStatusIN struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type UpdateUserRoleIN struct {
	Role string `json:"role" binding:"required,oneof=ADMIN ANALYST VIEWER"`
}

type TrendSummaryOUT struct {
	PeriodDate   time.Time `json:"period_date"`
	TotalIncome  float64   `json:"total_income"`
	TotalExpense float64   `json:"total_expense"`
}
