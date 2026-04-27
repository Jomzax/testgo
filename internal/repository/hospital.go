package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"test/internal/models"
)

type HospitalRepository interface {
	Create(ctx context.Context, name, code string) (*models.Hospital, error)
	List(ctx context.Context) ([]models.Hospital, error)
}

type postgresHospitalRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresHospitalRepo(pool *pgxpool.Pool) HospitalRepository {
	return &postgresHospitalRepo{pool: pool}
}

func (r *postgresHospitalRepo) Create(ctx context.Context, name, code string) (*models.Hospital, error) {
	var h models.Hospital
	err := r.pool.QueryRow(ctx,
		`INSERT INTO hospitals (name, code) VALUES ($1, $2) RETURNING id, name, code`,
		name, code,
	).Scan(&h.ID, &h.Name, &h.Code)
	return &h, err
}

func (r *postgresHospitalRepo) List(ctx context.Context) ([]models.Hospital, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, code FROM hospitals ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Hospital{}
	for rows.Next() {
		var h models.Hospital
		if err := rows.Scan(&h.ID, &h.Name, &h.Code); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}
