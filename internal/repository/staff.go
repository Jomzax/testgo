package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"test/internal/models"
)

type StaffRepository interface {
	FindByID(ctx context.Context, id int) (*models.Staff, error)
	Create(ctx context.Context, username, passwordHash string, hospitalID int) (*models.Staff, error)
	FindByUsernameAndHospital(ctx context.Context, username string, hospitalID int) (*models.Staff, error)
}

type postgresStaffRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresStaffRepo(pool *pgxpool.Pool) StaffRepository {
	return &postgresStaffRepo{pool: pool}
}

func scanStaff(row pgx.Row) (*models.Staff, error) {
	var s models.Staff
	err := row.Scan(&s.ID, &s.Username, &s.PasswordHash, &s.HospitalID)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *postgresStaffRepo) FindByID(ctx context.Context, id int) (*models.Staff, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, username, password_hash, hospital_id FROM staff WHERE id = $1`, id)
	s, err := scanStaff(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return s, err
}

func (r *postgresStaffRepo) Create(ctx context.Context, username, passwordHash string, hospitalID int) (*models.Staff, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO staff (username, password_hash, hospital_id)
		 VALUES ($1, $2, $3)
		 RETURNING id, username, password_hash, hospital_id`,
		username, passwordHash, hospitalID,
	)
	return scanStaff(row)
}

func (r *postgresStaffRepo) FindByUsernameAndHospital(ctx context.Context, username string, hospitalID int) (*models.Staff, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, username, password_hash, hospital_id FROM staff WHERE username = $1 AND hospital_id = $2`,
		username, hospitalID,
	)
	s, err := scanStaff(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return s, err
}
