package service

import (
	"context"

	"test/internal/models"
	"test/internal/repository"
)

type PatientService struct {
	repo repository.PatientRepository
}

func NewPatientService(repo repository.PatientRepository) *PatientService {
	return &PatientService{repo: repo}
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
