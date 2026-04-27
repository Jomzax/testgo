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
}

type postgresStaffRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresStaffRepo(pool *pgxpool.Pool) StaffRepository {
	return &postgresStaffRepo{pool: pool}
}

func (r *postgresStaffRepo) FindByID(ctx context.Context, id int) (*models.Staff, error) {
	var s models.Staff
	err := r.pool.QueryRow(ctx,
		`SELECT id, username, hospital_id FROM staff WHERE id = $1`, id,
	).Scan(&s.ID, &s.Username, &s.HospitalID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}
