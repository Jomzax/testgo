package service

import (
	"context"

	"test/internal/models"
	"test/internal/repository"
)

type HospitalService struct {
	repo repository.HospitalRepository
}

func NewHospitalService(repo repository.HospitalRepository) *HospitalService {
	return &HospitalService{repo: repo}
}

func (s *HospitalService) Create(ctx context.Context, name, code string) (*models.Hospital, error) {
	return s.repo.Create(ctx, name, code)
}

func (s *HospitalService) List(ctx context.Context) ([]models.Hospital, error) {
	return s.repo.List(ctx)
}
