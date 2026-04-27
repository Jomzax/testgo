package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"test/internal/middleware"
	"test/internal/mock"
	"test/internal/models"
	"test/internal/service"
)

const testJWTSecret = "test-secret"

func makeToken(staffID, hospitalID int) string {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"staff_id":    float64(staffID),
		"hospital_id": float64(hospitalID),
		"username":    "testuser",
		"exp":         time.Now().Add(time.Hour).Unix(),
	})
	signed, _ := token.SignedString([]byte(testJWTSecret))
	return signed
}

func setupSearchRouter(patientRepo *mock.PatientRepo) *gin.Engine {
	patientSvc := service.NewPatientService(patientRepo, &mock.StaffRepo{})
	h := NewPatientSearchHandler(patientSvc)

	r := gin.New()
	auth := r.Group("/patient", middleware.Auth(testJWTSecret))
	auth.GET("/search", h.Search)
	return r
}

func TestPatientSearchHandler_Search_OK(t *testing.T) {
	pr := &mock.PatientRepo{
		SearchFn: func(_ context.Context, _ models.PatientSearchInput) ([]models.Patient, error) {
			return []models.Patient{{ID: 1, FirstNameTH: "สมชาย"}}, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
	req.Header.Set("Authorization", "Bearer "+makeToken(1, 1))
	w := httptest.NewRecorder()
	setupSearchRouter(pr).ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPatientSearchHandler_Search_NoAuth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
	w := httptest.NewRecorder()
	setupSearchRouter(&mock.PatientRepo{}).ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestPatientSearchHandler_Search_InvalidToken(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	w := httptest.NewRecorder()
	setupSearchRouter(&mock.PatientRepo{}).ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

func TestPatientSearchHandler_Search_NoResults(t *testing.T) {
	pr := &mock.PatientRepo{
		SearchFn: func(_ context.Context, _ models.PatientSearchInput) ([]models.Patient, error) {
			return []models.Patient{}, nil
		},
	}
	req := httptest.NewRequest(http.MethodGet, "/patient/search", nil)
	req.Header.Set("Authorization", "Bearer "+makeToken(1, 1))
	w := httptest.NewRecorder()
	setupSearchRouter(pr).ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

func TestPatientSearchHandler_Search_InvalidDateFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/patient/search?date_of_birth=32-13-2000", nil)
	req.Header.Set("Authorization", "Bearer "+makeToken(1, 1))
	w := httptest.NewRecorder()
	setupSearchRouter(&mock.PatientRepo{}).ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
