package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"test/internal/models"
)

var ErrNotFound = errors.New("patient not found")

type PatientRepository interface {
	FindByID(ctx context.Context, id string) (*models.Patient, error)
	Create(ctx context.Context, p *models.Patient) (*models.Patient, error)
	List(ctx context.Context) ([]models.Patient, error)
	Get(ctx context.Context, id int) (*models.Patient, error)
	Update(ctx context.Context, id int, p *models.Patient) (*models.Patient, error)
	Delete(ctx context.Context, id int) error
	Search(ctx context.Context, input models.PatientSearchInput) ([]models.Patient, error)
}

type postgresPatientRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresPatientRepo(pool *pgxpool.Pool) PatientRepository {
	return &postgresPatientRepo{pool: pool}
}

const patientColumns = `
    id, patient_hn,
    first_name_th, middle_name_th, last_name_th,
    first_name_en, middle_name_en, last_name_en,
    date_of_birth,
    COALESCE(national_id, ''), COALESCE(passport_id, ''),
    phone_number, email, COALESCE(gender, ''),
    COALESCE(hospital_id, 0)
`

func scanPatient(row pgx.Row) (*models.Patient, error) {
	var (
		p   models.Patient
		dob *time.Time
	)
	err := row.Scan(
		&p.ID, &p.PatientHN,
		&p.FirstNameTH, &p.MiddleNameTH, &p.LastNameTH,
		&p.FirstNameEN, &p.MiddleNameEN, &p.LastNameEN,
		&dob,
		&p.NationalID, &p.PassportID,
		&p.PhoneNumber, &p.Email, &p.Gender,
		&p.HospitalID,
	)
	if err != nil {
		return nil, err
	}
	if dob != nil {
		p.DateOfBirth = dob.Format("2006-01-02")
	}
	return &p, nil
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func parseDOB(s string) (any, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, err
	}
	return t, nil
}

func (r *postgresPatientRepo) FindByID(ctx context.Context, id string) (*models.Patient, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+patientColumns+`
		FROM patients
		WHERE national_id = $1 OR passport_id = $1
		LIMIT 1;`, id)
	p, err := scanPatient(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *postgresPatientRepo) Create(ctx context.Context, p *models.Patient) (*models.Patient, error) {
	dob, err := parseDOB(p.DateOfBirth)
	if err != nil {
		return nil, err
	}
	row := r.pool.QueryRow(ctx, `
		INSERT INTO patients (
			patient_hn,
			first_name_th, middle_name_th, last_name_th,
			first_name_en, middle_name_en, last_name_en,
			date_of_birth, national_id, passport_id,
			phone_number, email, gender
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13
		)
		RETURNING `+patientColumns+`;`,
		p.PatientHN,
		p.FirstNameTH, p.MiddleNameTH, p.LastNameTH,
		p.FirstNameEN, p.MiddleNameEN, p.LastNameEN,
		dob, nullable(p.NationalID), nullable(p.PassportID),
		p.PhoneNumber, p.Email, nullable(p.Gender),
	)
	return scanPatient(row)
}

func (r *postgresPatientRepo) List(ctx context.Context) ([]models.Patient, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+patientColumns+` FROM patients ORDER BY id;`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Patient{}
	for rows.Next() {
		p, err := scanPatient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (r *postgresPatientRepo) Get(ctx context.Context, id int) (*models.Patient, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+patientColumns+` FROM patients WHERE id = $1;`, id)
	p, err := scanPatient(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (r *postgresPatientRepo) Update(ctx context.Context, id int, p *models.Patient) (*models.Patient, error) {
	dob, err := parseDOB(p.DateOfBirth)
	if err != nil {
		return nil, err
	}
	row := r.pool.QueryRow(ctx, `
		UPDATE patients SET
			patient_hn      = $2,
			first_name_th   = $3,
			middle_name_th  = $4,
			last_name_th    = $5,
			first_name_en   = $6,
			middle_name_en  = $7,
			last_name_en    = $8,
			date_of_birth   = $9,
			national_id     = $10,
			passport_id     = $11,
			phone_number    = $12,
			email           = $13,
			gender          = $14,
			updated_at      = NOW()
		WHERE id = $1
		RETURNING `+patientColumns+`;`,
		id,
		p.PatientHN,
		p.FirstNameTH, p.MiddleNameTH, p.LastNameTH,
		p.FirstNameEN, p.MiddleNameEN, p.LastNameEN,
		dob, nullable(p.NationalID), nullable(p.PassportID),
		p.PhoneNumber, p.Email, nullable(p.Gender),
	)
	updated, err := scanPatient(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return updated, err
}

func (r *postgresPatientRepo) Search(ctx context.Context, input models.PatientSearchInput) ([]models.Patient, error) {
	args := []any{input.HospitalID}
	i := 2
	where := "WHERE hospital_id = $1"

	add := func(col, val string) {
		if val != "" {
			where += fmt.Sprintf(" AND %s ILIKE $%d", col, i)
			args = append(args, "%"+val+"%")
			i++
		}
	}

	addBoth := func(colTH, colEN, val string) {
		if val != "" {
			where += fmt.Sprintf(" AND (%s ILIKE $%d OR %s ILIKE $%d)", colTH, i, colEN, i)
			args = append(args, "%"+val+"%")
			i++
		}
	}

	add("national_id", input.NationalID)
	add("passport_id", input.PassportID)
	addBoth("first_name_th", "first_name_en", input.FirstName)
	addBoth("middle_name_th", "middle_name_en", input.MiddleName)
	addBoth("last_name_th", "last_name_en", input.LastName)
	add("phone_number", input.PhoneNumber)
	add("email", input.Email)

	if input.DateOfBirth != "" {
		where += fmt.Sprintf(" AND date_of_birth = $%d", i)
		args = append(args, input.DateOfBirth)
		i++
	}

	rows, err := r.pool.Query(ctx, `SELECT `+patientColumns+` FROM patients `+where+` ORDER BY id;`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Patient{}
	for rows.Next() {
		p, err := scanPatient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (r *postgresPatientRepo) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM patients WHERE id = $1;`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
