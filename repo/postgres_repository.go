package repo

import (
	"couponManagement/commons"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// PostgresCouponRepository is a PostgreSQL implementation of CouponRepository
type PostgresCouponRepository struct {
	db *sql.DB
}

// NewPostgresCouponRepository creates a new PostgreSQL coupon repository
func NewPostgresCouponRepository(connectionString string) (*PostgresCouponRepository, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, err
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Create table if not exists
	if err := createTables(db); err != nil {
		return nil, err
	}

	return &PostgresCouponRepository{db: db}, nil
}

// createTables creates the required tables if they don't exist
func createTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS coupons (
		id VARCHAR(36) PRIMARY KEY,
		type VARCHAR(50) NOT NULL,
		details JSONB NOT NULL,
		description TEXT,
		expiration_date TIMESTAMP,
		is_active BOOLEAN DEFAULT true,
		created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	
	CREATE INDEX IF NOT EXISTS idx_coupons_type ON coupons(type);
	CREATE INDEX IF NOT EXISTS idx_coupons_is_active ON coupons(is_active);
	CREATE INDEX IF NOT EXISTS idx_coupons_expiration ON coupons(expiration_date);
	`
	_, err := db.Exec(query)
	return err
}

// Close closes the database connection
func (r *PostgresCouponRepository) Close() error {
	return r.db.Close()
}

// Create adds a new coupon to the database
func (r *PostgresCouponRepository) Create(coupon *commons.Coupon) (*commons.Coupon, error) {
	coupon.ID = uuid.New().String()
	coupon.CreatedAt = time.Now()
	coupon.UpdatedAt = time.Now()
	coupon.IsActive = true

	detailsJSON, err := json.Marshal(coupon.Details)
	if err != nil {
		return nil, err
	}

	query := `
		INSERT INTO coupons (id, type, details, description, expiration_date, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err = r.db.Exec(query,
		coupon.ID,
		coupon.Type,
		detailsJSON,
		coupon.Description,
		coupon.ExpirationDate,
		coupon.IsActive,
		coupon.CreatedAt,
		coupon.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return coupon, nil
}

// GetAll retrieves all coupons from the database
func (r *PostgresCouponRepository) GetAll() ([]commons.Coupon, error) {
	query := `
		SELECT id, type, details, description, expiration_date, is_active, created_at, updated_at
		FROM coupons
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var coupons []commons.Coupon
	for rows.Next() {
		coupon, err := scanCoupon(rows)
		if err != nil {
			return nil, err
		}
		coupons = append(coupons, *coupon)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return coupons, nil
}

// GetByID retrieves a coupon by its ID
func (r *PostgresCouponRepository) GetByID(id string) (*commons.Coupon, error) {
	query := `
		SELECT id, type, details, description, expiration_date, is_active, created_at, updated_at
		FROM coupons
		WHERE id = $1
	`

	row := r.db.QueryRow(query, id)
	coupon, err := scanCouponRow(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, commons.ErrCouponNotFound
		}
		return nil, err
	}

	return coupon, nil
}

// Update updates an existing coupon
func (r *PostgresCouponRepository) Update(id string, updatedCoupon *commons.Coupon) (*commons.Coupon, error) {
	// First check if coupon exists
	existing, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	updatedCoupon.ID = id
	updatedCoupon.CreatedAt = existing.CreatedAt
	updatedCoupon.UpdatedAt = time.Now()

	detailsJSON, err := json.Marshal(updatedCoupon.Details)
	if err != nil {
		return nil, err
	}

	query := `
		UPDATE coupons
		SET type = $1, details = $2, description = $3, expiration_date = $4, is_active = $5, updated_at = $6
		WHERE id = $7
	`

	result, err := r.db.Exec(query,
		updatedCoupon.Type,
		detailsJSON,
		updatedCoupon.Description,
		updatedCoupon.ExpirationDate,
		updatedCoupon.IsActive,
		updatedCoupon.UpdatedAt,
		id,
	)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, commons.ErrCouponNotFound
	}

	return updatedCoupon, nil
}

// Delete removes a coupon from the database
func (r *PostgresCouponRepository) Delete(id string) error {
	query := `DELETE FROM coupons WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return commons.ErrCouponNotFound
	}

	return nil
}

// scanCoupon scans a row into a Coupon struct (for rows.Scan)
func scanCoupon(rows *sql.Rows) (*commons.Coupon, error) {
	var coupon commons.Coupon
	var detailsJSON []byte
	var expirationDate sql.NullTime

	err := rows.Scan(
		&coupon.ID,
		&coupon.Type,
		&detailsJSON,
		&coupon.Description,
		&expirationDate,
		&coupon.IsActive,
		&coupon.CreatedAt,
		&coupon.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(detailsJSON, &coupon.Details); err != nil {
		return nil, err
	}

	if expirationDate.Valid {
		coupon.ExpirationDate = &expirationDate.Time
	}

	return &coupon, nil
}

// scanCouponRow scans a single row into a Coupon struct (for row.Scan)
func scanCouponRow(row *sql.Row) (*commons.Coupon, error) {
	var coupon commons.Coupon
	var detailsJSON []byte
	var expirationDate sql.NullTime

	err := row.Scan(
		&coupon.ID,
		&coupon.Type,
		&detailsJSON,
		&coupon.Description,
		&expirationDate,
		&coupon.IsActive,
		&coupon.CreatedAt,
		&coupon.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(detailsJSON, &coupon.Details); err != nil {
		return nil, err
	}

	if expirationDate.Valid {
		coupon.ExpirationDate = &expirationDate.Time
	}

	return &coupon, nil
}
