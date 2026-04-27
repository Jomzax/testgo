package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"test/internal/mock"
	"test/internal/models"
	"test/internal/repository"
	"test/internal/service"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func setupStaffRouter(staffRepo *mock.StaffRepo, patientRepo *mock.PatientRepo) *gin.Engine {
	patientSvc := service.NewPatientService(patientRepo, staffRepo)
	staffSvc := service.NewStaffService(staffRepo, "test-secret")
	h := NewStaffHandler(patientSvc, staffSvc)

	r := gin.New()
	r.POST("/staff/create", h.Create)
	r.POST("/staff/login", h.Login)
	return r
}

func postJSON(r *gin.Engine, path string, body any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// --- Create ---

func TestStaffHandler_Create_OK(t *testing.T) {
	staffRepo := &mock.StaffRepo{
		CreateFn: func(_ context.Context, username, _ string, hospitalID int) (*models.Staff, error) {
			return &models.Staff{ID: 1, Username: username, HospitalID: hospitalID}, nil
		},
	}
	w := postJSON(setupStaffRouter(staffRepo, &mock.PatientRepo{}), "/staff/create", map[string]any{
		"username":    "alice",
		"password":    "secret",
		"hospital_id": 1,
	})
	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestStaffHandler_Create_MissingUsername(t *testing.T) {
	w := postJSON(setupStaffRouter(&mock.StaffRepo{}, &mock.PatientRepo{}), "/staff/create", map[string]any{
		"password":    "secret",
		"hospital_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestStaffHandler_Create_MissingPassword(t *testing.T) {
	w := postJSON(setupStaffRouter(&mock.StaffRepo{}, &mock.PatientRepo{}), "/staff/create", map[string]any{
		"username":    "alice",
		"hospital_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestStaffHandler_Create_ShortPassword(t *testing.T) {
	w := postJSON(setupStaffRouter(&mock.StaffRepo{}, &mock.PatientRepo{}), "/staff/create", map[string]any{
		"username":    "alice",
		"password":    "abc",
		"hospital_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestStaffHandler_Create_InvalidHospitalID(t *testing.T) {
	w := postJSON(setupStaffRouter(&mock.StaffRepo{}, &mock.PatientRepo{}), "/staff/create", map[string]any{
		"username":    "alice",
		"password":    "secret",
		"hospital_id": 0,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestStaffHandler_Create_UsernameTaken(t *testing.T) {
	staffRepo := &mock.StaffRepo{
		CreateFn: func(_ context.Context, _, _ string, _ int) (*models.Staff, error) {
			return nil, repository.ErrNotFound
		},
	}
	w := postJSON(setupStaffRouter(staffRepo, &mock.PatientRepo{}), "/staff/create", map[string]any{
		"username":    "alice",
		"password":    "secret",
		"hospital_id": 1,
	})
	if w.Code != http.StatusConflict {
		t.Errorf("expected 409, got %d", w.Code)
	}
}

// --- Login ---

func TestStaffHandler_Login_OK(t *testing.T) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.MinCost)
	staffRepo := &mock.StaffRepo{
		FindByUsernameAndHospitalFn: func(_ context.Context, _ string, _ int) (*models.Staff, error) {
			return &models.Staff{ID: 1, Username: "alice", PasswordHash: string(hash), HospitalID: 1}, nil
		},
	}
	w := postJSON(setupStaffRouter(staffRepo, &mock.PatientRepo{}), "/staff/login", map[string]any{
		"username":    "alice",
		"password":    "password",
		"hospital_id": 1,
	})
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if w.Header().Get("Set-Cookie") == "" {
		t.Error("expected Set-Cookie header")
	}
}

func TestStaffHandler_Login_MissingUsername(t *testing.T) {
	w := postJSON(setupStaffRouter(&mock.StaffRepo{}, &mock.PatientRepo{}), "/staff/login", map[string]any{
		"password":    "secret",
		"hospital_id": 1,
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestStaffHandler_Login_InvalidCredentials(t *testing.T) {
	staffRepo := &mock.StaffRepo{
		FindByUsernameAndHospitalFn: func(_ context.Context, _ string, _ int) (*models.Staff, error) {
			return nil, repository.ErrNotFound
		},
	}
	w := postJSON(setupStaffRouter(staffRepo, &mock.PatientRepo{}), "/staff/login", map[string]any{
		"username":    "nobody",
		"password":    "wrong",
		"hospital_id": 1,
	})
	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}
