package service

import (
	"context"

	"test/internal/models"
	"test/internal/repository"
)

type PatientService struct {
	repo      repository.PatientRepository
	staffRepo repository.StaffRepository
}

func NewPatientService(repo repository.PatientRepository, staffRepo repository.StaffRepository) *PatientService {
	return &PatientService{repo: repo, staffRepo: staffRepo}
}

func (s *PatientService) SearchByID(ctx context.Context, id string) (*models.Patient, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *PatientService) Create(ctx context.Context, p *models.Patient) (*models.Patient, error) {
	return s.repo.Create(ctx, p)
}

func (s *PatientService) List(ctx context.Context) ([]models.Patient, error) {
	return s.repo.List(ctx)
}

func (s *PatientService) Get(ctx context.Context, id int) (*models.Patient, error) {
	return s.repo.Get(ctx, id)
}

func (s *PatientService) Update(ctx context.Context, id int, p *models.Patient) (*models.Patient, error) {
	return s.repo.Update(ctx, id, p)
}

func (s *PatientService) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *PatientService) Search(ctx context.Context, input models.PatientSearchInput) ([]models.Patient, error) {
	staff, err := s.staffRepo.FindByID(ctx, input.StaffID)
	if err != nil {
		return nil, err
	}
	input.HospitalID = staff.HospitalID
	return s.repo.Search(ctx, input)
}

func (s *PatientService) SearchByHospital(ctx context.Context, input models.PatientSearchInput) ([]models.Patient, error) {
	return s.repo.Search(ctx, input)
}
