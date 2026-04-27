package mock

import (
	"context"

	"test/internal/models"
)

type StaffRepo struct {
	CreateFn                    func(ctx context.Context, username, hash string, hospitalID int) (*models.Staff, error)
	FindByIDFn                  func(ctx context.Context, id int) (*models.Staff, error)
	FindByUsernameAndHospitalFn func(ctx context.Context, username string, hospitalID int) (*models.Staff, error)
}

func (m *StaffRepo) Create(ctx context.Context, username, hash string, hospitalID int) (*models.Staff, error) {
	return m.CreateFn(ctx, username, hash, hospitalID)
}

func (m *StaffRepo) FindByID(ctx context.Context, id int) (*models.Staff, error) {
	return m.FindByIDFn(ctx, id)
}

func (m *StaffRepo) FindByUsernameAndHospital(ctx context.Context, username string, hospitalID int) (*models.Staff, error) {
	return m.FindByUsernameAndHospitalFn(ctx, username, hospitalID)
}

type PatientRepo struct {
	FindByIDFn func(ctx context.Context, id string) (*models.Patient, error)
	CreateFn   func(ctx context.Context, p *models.Patient) (*models.Patient, error)
	ListFn     func(ctx context.Context) ([]models.Patient, error)
	GetFn      func(ctx context.Context, id int) (*models.Patient, error)
	UpdateFn   func(ctx context.Context, id int, p *models.Patient) (*models.Patient, error)
	DeleteFn   func(ctx context.Context, id int) error
	SearchFn   func(ctx context.Context, input models.PatientSearchInput) ([]models.Patient, error)
}

func (m *PatientRepo) FindByID(ctx context.Context, id string) (*models.Patient, error) {
	return m.FindByIDFn(ctx, id)
}

func (m *PatientRepo) Create(ctx context.Context, p *models.Patient) (*models.Patient, error) {
	return m.CreateFn(ctx, p)
}

func (m *PatientRepo) List(ctx context.Context) ([]models.Patient, error) {
	return m.ListFn(ctx)
}

func (m *PatientRepo) Get(ctx context.Context, id int) (*models.Patient, error) {
	return m.GetFn(ctx, id)
}

func (m *PatientRepo) Update(ctx context.Context, id int, p *models.Patient) (*models.Patient, error) {
	return m.UpdateFn(ctx, id, p)
}

func (m *PatientRepo) Delete(ctx context.Context, id int) error {
	return m.DeleteFn(ctx, id)
}

func (m *PatientRepo) Search(ctx context.Context, input models.PatientSearchInput) ([]models.Patient, error) {
	return m.SearchFn(ctx, input)
}
