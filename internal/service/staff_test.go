package service

import (
	"context"
	"errors"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"test/internal/mock"
	"test/internal/models"
	"test/internal/repository"
)

func newStaffSvc(repo *mock.StaffRepo) *StaffService {
	return NewStaffService(repo, "test-secret")
}

func TestStaffService_Create_Success(t *testing.T) {
	repo := &mock.StaffRepo{
		CreateFn: func(_ context.Context, username, _ string, hospitalID int) (*models.Staff, error) {
			return &models.Staff{ID: 1, Username: username, HospitalID: hospitalID}, nil
		},
	}
	staff, err := newStaffSvc(repo).Create(context.Background(), models.StaffCreateInput{
		Username:   "alice",
		Password:   "secret",
		HospitalID: 1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if staff.Username != "alice" {
		t.Errorf("expected username alice, got %s", staff.Username)
	}
}

func TestStaffService_Create_UsernameTaken(t *testing.T) {
	repo := &mock.StaffRepo{
		CreateFn: func(_ context.Context, _, _ string, _ int) (*models.Staff, error) {
			return nil, errors.New("duplicate key")
		},
	}
	_, err := newStaffSvc(repo).Create(context.Background(), models.StaffCreateInput{
		Username:   "alice",
		Password:   "secret",
		HospitalID: 1,
	})
	if !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("expected ErrUsernameTaken, got %v", err)
	}
}

func TestStaffService_Login_Success(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	repo := &mock.StaffRepo{
		FindByUsernameAndHospitalFn: func(_ context.Context, _ string, _ int) (*models.Staff, error) {
			return &models.Staff{ID: 1, Username: "alice", PasswordHash: string(hash), HospitalID: 1}, nil
		},
	}
	token, err := newStaffSvc(repo).Login(context.Background(), models.StaffLoginInput{
		Username:   "alice",
		Password:   "password",
		HospitalID: 1,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if token == "" {
		t.Error("expected non-empty token")
	}
}

func TestStaffService_Login_UserNotFound(t *testing.T) {
	repo := &mock.StaffRepo{
		FindByUsernameAndHospitalFn: func(_ context.Context, _ string, _ int) (*models.Staff, error) {
			return nil, repository.ErrNotFound
		},
	}
	_, err := newStaffSvc(repo).Login(context.Background(), models.StaffLoginInput{
		Username:   "nobody",
		Password:   "password",
		HospitalID: 1,
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestStaffService_Login_WrongPassword(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("correct"), bcrypt.MinCost)
	repo := &mock.StaffRepo{
		FindByUsernameAndHospitalFn: func(_ context.Context, _ string, _ int) (*models.Staff, error) {
			return &models.Staff{ID: 1, Username: "alice", PasswordHash: string(hash), HospitalID: 1}, nil
		},
	}
	_, err := newStaffSvc(repo).Login(context.Background(), models.StaffLoginInput{
		Username:   "alice",
		Password:   "wrong",
		HospitalID: 1,
	})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}
