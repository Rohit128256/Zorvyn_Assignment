package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"zorvyn_assesment/internals/schemas"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrEmailExists  = errors.New("a user with this email already exists")
	ErrUserNotFound = errors.New("user not found")
)

type DbStore struct {
	db *pgxpool.Pool
}

func NewDbStore(pool *pgxpool.Pool) *DbStore {
	return &DbStore{db: pool}
}

func (s *DbStore) CreateNewUser(ctx context.Context, DBInput *schemas.CreateUserIN) (*schemas.UserInDb, error) {
	query := `
		INSERT INTO users (name, email, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, password_hash, name, role, is_active, created_at, updated_at;
	`

	var user schemas.UserInDb

	err := s.db.QueryRow(ctx, query,
		DBInput.Name,
		DBInput.Email,
		DBInput.Password,
		DBInput.Role,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Name,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		// check if the error is a PostgreSQL error
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// 23505 is the error code for unique_violation
			if pgErr.Code == "23505" {
				return nil, ErrEmailExists
			}
		}
		// Return any other unexpected database errors
		return nil, err
	}

	return &user, nil
}

func (s *DbStore) GetUserByEmail(ctx context.Context, email string) (*schemas.UserInDb, error) {
	query := `
		SELECT id, email, password_hash, name, role, is_active, created_at, updated_at
		FROM users
		WHERE email = $1;
	`

	var user schemas.UserInDb

	err := s.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.Name,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (s *DbStore) GetOverallSummary(ctx context.Context) (*schemas.DashboardSummaryOUT, error) {
	query := `
		SELECT 
			COALESCE(SUM(CASE WHEN type = 'INCOME' THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN type = 'EXPENSE' THEN amount ELSE 0 END), 0) AS total_expense
		FROM financial_records
		WHERE is_deleted = false;
	`

	var summary schemas.DashboardSummaryOUT

	// execute the query and scan the two sums
	err := s.db.QueryRow(ctx, query).Scan(&summary.TotalIncome, &summary.TotalExpense)
	if err != nil {
		return nil, err
	}

	// calculate the net balance
	summary.NetBalance = summary.TotalIncome - summary.TotalExpense

	return &summary, nil
}

func (s *DbStore) GetCategoryTotals(ctx context.Context) ([]schemas.CategoryTotalOUT, error) {
	query := `
		SELECT category, COALESCE(SUM(amount), 0) AS total
		FROM financial_records
		WHERE is_deleted = false
		GROUP BY category
		ORDER BY total DESC;
	`

	rows, err := s.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var totals []schemas.CategoryTotalOUT

	// looping through the returned rows and maping them to our schema
	for rows.Next() {
		var ct schemas.CategoryTotalOUT
		if err := rows.Scan(&ct.Category, &ct.Total); err != nil {
			return nil, err
		}
		totals = append(totals, ct)
	}

	// checking for any errors encountered during iteration
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// no records exist, return an empty array instead of null
	if totals == nil {
		totals = []schemas.CategoryTotalOUT{}
	}

	return totals, nil
}

func (s *DbStore) GetFinancialRecords(ctx context.Context, filter schemas.RecordFilterIN) (*schemas.PaginatedRecordsOUT, error) {
	// 1. Base Query
	query := `
		SELECT id, amount, type, category, record_date, notes 
		FROM financial_records 
		WHERE is_deleted = false
	`

	args := []any{}
	argId := 1

	// 2. Dynamic Filtering
	if filter.Type != "" {
		query += fmt.Sprintf(" AND type = $%d", argId)
		args = append(args, filter.Type)
		argId++
	}

	if filter.Category != "" {
		query += fmt.Sprintf(" AND category = $%d", argId)
		args = append(args, filter.Category)
		argId++
	}

	if !filter.StartDate.IsZero() {
		query += fmt.Sprintf(" AND record_date >= $%d", argId)
		args = append(args, filter.StartDate)
		argId++
	}

	// cuursor pagination logic
	if !filter.CursorDate.IsZero() && filter.CursorID != "" {
		query += fmt.Sprintf(" AND (record_date, id) < ($%d, $%d)", argId, argId+1)
		args = append(args, filter.CursorDate, filter.CursorID)
		argId += 2
	}

	// enforcing limit
	limit := filter.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	query += fmt.Sprintf(" ORDER BY record_date DESC, id DESC LIMIT $%d", argId)
	args = append(args, limit)

	// execute Query
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var records []schemas.FinancialRecordOUT

	for rows.Next() {
		var rec schemas.FinancialRecordOUT
		var notes *string // using pointer to handle pgsql NULL values safely

		if err := rows.Scan(&rec.ID, &rec.Amount, &rec.Type, &rec.Category, &rec.RecordDate, &notes); err != nil {
			return nil, err
		}

		if notes != nil {
			rec.Notes = *notes
		}
		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// formatting response and setting next cursor
	result := &schemas.PaginatedRecordsOUT{
		Records: records,
	}

	if result.Records == nil {
		result.Records = []schemas.FinancialRecordOUT{}
	}

	// if we received a full page of records, there is likely a next page.
	if len(records) == limit {
		lastRecord := records[len(records)-1]
		result.NextCursorDt = &lastRecord.RecordDate
		result.NextCursorID = lastRecord.ID.String()
	}

	return result, nil
}

func (s *DbStore) GetRecordByID(ctx context.Context, id string) (*schemas.FinancialRecordOUT, error) {
	query := `
		SELECT id, amount, type, category, record_date, notes 
		FROM financial_records 
		WHERE id = $1 AND is_deleted = false;
	`

	var rec schemas.FinancialRecordOUT
	var notes *string

	err := s.db.QueryRow(ctx, query, id).Scan(
		&rec.ID,
		&rec.Amount,
		&rec.Type,
		&rec.Category,
		&rec.RecordDate,
		&notes,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) || err.Error() == "no rows in result set" {
			return nil, fmt.Errorf("record not found")
		}
		return nil, err
	}

	if notes != nil {
		rec.Notes = *notes
	}

	return &rec, nil
}

func (s *DbStore) CreateRecord(ctx context.Context, userID uuid.UUID, input *schemas.CreateRecordIN) (*schemas.FinancialRecordOUT, error) {
	query := `
		INSERT INTO financial_records (user_id, amount, type, category, record_date, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, amount, type, category, record_date, notes;
	`

	var rec schemas.FinancialRecordOUT
	var notes *string

	// If notes are empty, we can insert it as a NULL value in the database
	var dbNotes any
	if input.Notes == "" {
		dbNotes = nil
	} else {
		dbNotes = input.Notes
	}

	err := s.db.QueryRow(ctx, query,
		userID,
		input.Amount,
		input.Type,
		input.Category,
		input.RecordDate,
		dbNotes,
	).Scan(
		&rec.ID,
		&rec.Amount,
		&rec.Type,
		&rec.Category,
		&rec.RecordDate,
		&notes,
	)

	if err != nil {
		return nil, err
	}

	if notes != nil {
		rec.Notes = *notes
	}

	return &rec, nil
}

func (s *DbStore) DeleteRecord(ctx context.Context, recordID string) error {
	query := `
		UPDATE financial_records 
		SET is_deleted = true, updated_at = CURRENT_TIMESTAMP 
		WHERE id = $1 AND is_deleted = false;
	`

	commandTag, err := s.db.Exec(ctx, query, recordID)
	if err != nil {
		return err
	}

	// if 0 rows were affected, the record doesn't exist or is already deleted.
	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("record not found or already deleted")
	}

	return nil
}

// dynamically updates only the provided fields of a financial record
func (s *DbStore) UpdateRecord(ctx context.Context, recordID string, input *schemas.UpdateRecordIN) (*schemas.FinancialRecordOUT, error) {
	// ensuring atleast one field was provided
	if input.Amount == nil && input.Type == nil && input.Category == nil && input.RecordDate == nil && input.Notes == nil {
		return nil, fmt.Errorf("no fields provided for update")
	}

	query := "UPDATE financial_records SET "
	args := []any{}
	argID := 1
	var setClauses []string

	if input.Amount != nil {
		setClauses = append(setClauses, fmt.Sprintf("amount = $%d", argID))
		args = append(args, *input.Amount)
		argID++
	}
	if input.Type != nil {
		setClauses = append(setClauses, fmt.Sprintf("type = $%d", argID))
		args = append(args, *input.Type)
		argID++
	}
	if input.Category != nil {
		setClauses = append(setClauses, fmt.Sprintf("category = $%d", argID))
		args = append(args, *input.Category)
		argID++
	}
	if input.RecordDate != nil {
		setClauses = append(setClauses, fmt.Sprintf("record_date = $%d", argID))
		args = append(args, *input.RecordDate)
		argID++
	}
	if input.Notes != nil {
		setClauses = append(setClauses, fmt.Sprintf("notes = $%d", argID))
		if *input.Notes == "" {
			args = append(args, nil) // Handle clearing the notes
		} else {
			args = append(args, *input.Notes)
		}
		argID++
	}

	// always update the updated_at timestamp
	setClauses = append(setClauses, "updated_at = CURRENT_TIMESTAMP")

	query += strings.Join(setClauses, ", ")
	query += fmt.Sprintf(" WHERE id = $%d AND is_deleted = false RETURNING id, amount, type, category, record_date, notes;", argID)
	args = append(args, recordID)

	var rec schemas.FinancialRecordOUT
	var notes *string

	err := s.db.QueryRow(ctx, query, args...).Scan(
		&rec.ID,
		&rec.Amount,
		&rec.Type,
		&rec.Category,
		&rec.RecordDate,
		&notes,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("record not found")
		}
		return nil, err
	}

	if notes != nil {
		rec.Notes = *notes
	}

	return &rec, nil
}

func (s *DbStore) GetAllUsers(ctx context.Context, filter schemas.UserFilterIN) (*schemas.PaginatedUsersOUT, error) {
	// 'WHERE 1=1' to easily append dynamic conditions
	query := `
		SELECT id, email, name, role, is_active, created_at, updated_at 
		FROM users 
		WHERE 1=1
	`

	args := []any{}
	argId := 1

	// dynamic filtering
	if filter.Role != "" {
		query += fmt.Sprintf(" AND role = $%d", argId)
		args = append(args, filter.Role)
		argId++
	}

	if !filter.StartDate.IsZero() {
		query += fmt.Sprintf(" AND created_at >= $%d", argId)
		args = append(args, filter.StartDate)
		argId++
	}

	// cursor pagination logic (Keyset Pagination)
	if !filter.CursorDate.IsZero() && filter.CursorID != "" {
		query += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d)", argId, argId+1)
		args = append(args, filter.CursorDate, filter.CursorID)
		argId += 2
	}

	// enforcing limits
	limit := filter.Limit
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", argId)
	args = append(args, limit)

	// execute Query
	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []schemas.UserOUT

	for rows.Next() {
		var u schemas.UserOUT

		if err := rows.Scan(&u.ID, &u.Email, &u.Name, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// format response and determine next cursor
	result := &schemas.PaginatedUsersOUT{
		Users: users,
	}

	if result.Users == nil {
		result.Users = []schemas.UserOUT{}
	}

	if len(users) == limit {
		lastUser := users[len(users)-1]
		result.NextCursorDt = &lastUser.CreatedAt
		result.NextCursorID = lastUser.ID.String()
	}

	return result, nil
}

func (s *DbStore) UpdateUserStatus(ctx context.Context, userID string, isActive bool) (string, error) {
	query := `
		UPDATE users 
		SET is_active = $1, updated_at = CURRENT_TIMESTAMP 
		WHERE id = $2;
		RETURNING email;
	`

	var email string
	err := s.db.QueryRow(ctx, query, isActive, userID).Scan(&email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("user not found")
		}
		return "", err
	}

	return email, nil
}

func (s *DbStore) UpdateUserRole(ctx context.Context, userID string, newRole string) error {
	query := `
		UPDATE users 
		SET role = $1, updated_at = CURRENT_TIMESTAMP 
		WHERE id = $2;
	`

	commandTag, err := s.db.Exec(ctx, query, newRole, userID)
	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("user not found")
	}

	return nil
}

func (s *DbStore) GetFinancialTrends(ctx context.Context, period string, startDate time.Time, endDate time.Time) ([]schemas.TrendSummaryOUT, error) {
	// Strict validation: default to 'month' if they pass anything other than 'week'
	if period != "week" {
		period = "month"
	}

	// DATE_TRUNC query
	query := `
		SELECT 
			DATE_TRUNC($1, record_date) AS period_date,
			COALESCE(SUM(CASE WHEN type = 'INCOME' THEN amount ELSE 0 END), 0) AS total_income,
			COALESCE(SUM(CASE WHEN type = 'EXPENSE' THEN amount ELSE 0 END), 0) AS total_expense
		FROM financial_records
		WHERE is_deleted = false 
		  AND record_date >= $2 
		  AND record_date <= $3
		GROUP BY period_date
		ORDER BY period_date ASC;
	`

	// execute query
	rows, err := s.db.Query(ctx, query, period, startDate, endDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var trends []schemas.TrendSummaryOUT

	// maping the rows to our struct
	for rows.Next() {
		var t schemas.TrendSummaryOUT
		if err := rows.Scan(&t.PeriodDate, &t.TotalIncome, &t.TotalExpense); err != nil {
			return nil, err
		}
		trends = append(trends, t)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// ensuring we return an empty array [] instead of 'null' for the JSON response if there is no data
	if trends == nil {
		trends = []schemas.TrendSummaryOUT{}
	}

	return trends, nil
}
