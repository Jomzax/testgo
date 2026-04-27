package service

import (
	"context"
	"errors"
	"testing"

	"test/internal/mock"
	"test/internal/models"
	"test/internal/repository"
)

func newPatientSvc(pr *mock.PatientRepo, sr *mock.StaffRepo) *PatientService {
	return NewPatientService(pr, sr)
}

func TestPatientService_SearchByID_Found(t *testing.T) {
	pr := &mock.PatientRepo{
		FindByIDFn: func(_ context.Context, id string) (*models.Patient, error) {
			return &models.Patient{NationalID: id, FirstNameTH: "สมชาย"}, nil
		},
	}
	p, err := newPatientSvc(pr, &mock.StaffRepo{}).SearchByID(context.Background(), "1234567890")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.NationalID != "1234567890" {
		t.Errorf("expected national_id 1234567890, got %s", p.NationalID)
	}
}

func TestPatientService_SearchByID_NotFound(t *testing.T) {
	pr := &mock.PatientRepo{
		FindByIDFn: func(_ context.Context, _ string) (*models.Patient, error) {
			return nil, repository.ErrNotFound
		},
	}
	_, err := newPatientSvc(pr, &mock.StaffRepo{}).SearchByID(context.Background(), "9999999999")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestPatientService_SearchByHospital_Success(t *testing.T) {
	pr := &mock.PatientRepo{
		SearchFn: func(_ context.Context, input models.PatientSearchInput) ([]models.Patient, error) {
			if input.HospitalID != 1 {
				t.Errorf("expected hospital_id 1, got %d", input.HospitalID)
			}
			return []models.Patient{{ID: 1, FirstNameTH: "สมชาย"}}, nil
		},
	}
	list, err := newPatientSvc(pr, &mock.StaffRepo{}).SearchByHospital(context.Background(), models.PatientSearchInput{HospitalID: 1})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Errorf("expected 1 patient, got %d", len(list))
	}
}

func TestPatientService_Search_StaffNotFound(t *testing.T) {
	sr := &mock.StaffRepo{
		FindByIDFn: func(_ context.Context, _ int) (*models.Staff, error) {
			return nil, repository.ErrNotFound
		},
	}
	_, err := newPatientSvc(&mock.PatientRepo{}, sr).Search(context.Background(), models.PatientSearchInput{StaffID: 99})
	if err == nil {
		t.Error("expected error, got nil")
	}
}
