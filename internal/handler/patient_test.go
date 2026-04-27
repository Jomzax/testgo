package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"test/internal/mock"
	"test/internal/models"
	"test/internal/repository"
	"test/internal/service"
)

func setupPatientRouter(patientRepo *mock.PatientRepo) *gin.Engine {
	patientSvc := service.NewPatientService(patientRepo, &mock.StaffRepo{})
	h := NewPatientHandler(patientSvc)

	r := gin.New()
	r.GET("/patient/search/:id", h.SearchByID)
	r.POST("/patient", h.Create)
	r.GET("/patient", h.List)
	r.GET("/patient/:id", h.Get)
	r.PUT("/patient/:id", h.Update)
	r.DELETE("/patient/:id", h.Delete)
	return r
}

func doRequest(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		b, _ := json.Marshal(body)
		req = httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// --- SearchByID ---

func TestPatientHandler_SearchByID_Found(t *testing.T) {
	pr := &mock.PatientRepo{
		FindByIDFn: func(_ context.Context, id string) (*models.Patient, error) {
			return &models.Patient{NationalID: id, FirstNameTH: "สมชาย"}, nil
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodGet, "/patient/search/1234567890", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPatientHandler_SearchByID_NotFound(t *testing.T) {
	pr := &mock.PatientRepo{
		FindByIDFn: func(_ context.Context, _ string) (*models.Patient, error) {
			return nil, repository.ErrNotFound
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodGet, "/patient/search/9999999999", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// --- Create ---

func TestPatientHandler_Create_OK(t *testing.T) {
	pr := &mock.PatientRepo{
		CreateFn: func(_ context.Context, p *models.Patient) (*models.Patient, error) {
			p.ID = 1
			return p, nil
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodPost, "/patient", map[string]any{
		"patient_hn":  "HN001",
		"national_id": "1234567890",
	})
	if w.Code != http.StatusCreated {
		t.Errorf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestPatientHandler_Create_MissingHN(t *testing.T) {
	w := doRequest(setupPatientRouter(&mock.PatientRepo{}), http.MethodPost, "/patient", map[string]any{
		"national_id": "1234567890",
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestPatientHandler_Create_MissingBothIDs(t *testing.T) {
	w := doRequest(setupPatientRouter(&mock.PatientRepo{}), http.MethodPost, "/patient", map[string]any{
		"patient_hn": "HN001",
	})
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// --- List ---

func TestPatientHandler_List_OK(t *testing.T) {
	pr := &mock.PatientRepo{
		ListFn: func(_ context.Context) ([]models.Patient, error) {
			return []models.Patient{{ID: 1, FirstNameTH: "สมชาย"}}, nil
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodGet, "/patient", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

// --- Get ---

func TestPatientHandler_Get_Found(t *testing.T) {
	pr := &mock.PatientRepo{
		GetFn: func(_ context.Context, id int) (*models.Patient, error) {
			return &models.Patient{ID: id, FirstNameTH: "สมชาย"}, nil
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodGet, "/patient/1", nil)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestPatientHandler_Get_NotFound(t *testing.T) {
	pr := &mock.PatientRepo{
		GetFn: func(_ context.Context, _ int) (*models.Patient, error) {
			return nil, repository.ErrNotFound
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodGet, "/patient/999", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// --- Update ---

func TestPatientHandler_Update_OK(t *testing.T) {
	pr := &mock.PatientRepo{
		UpdateFn: func(_ context.Context, id int, p *models.Patient) (*models.Patient, error) {
			p.ID = id
			return p, nil
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodPut, "/patient/1", map[string]any{
		"patient_hn": "HN002",
	})
	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

func TestPatientHandler_Update_NotFound(t *testing.T) {
	pr := &mock.PatientRepo{
		UpdateFn: func(_ context.Context, _ int, _ *models.Patient) (*models.Patient, error) {
			return nil, repository.ErrNotFound
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodPut, "/patient/999", map[string]any{
		"patient_hn": "HN002",
	})
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}

// --- Delete ---

func TestPatientHandler_Delete_OK(t *testing.T) {
	pr := &mock.PatientRepo{
		DeleteFn: func(_ context.Context, _ int) error {
			return nil
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodDelete, "/patient/1", nil)
	if w.Code != http.StatusNoContent {
		t.Errorf("expected 204, got %d", w.Code)
	}
}

func TestPatientHandler_Delete_NotFound(t *testing.T) {
	pr := &mock.PatientRepo{
		DeleteFn: func(_ context.Context, _ int) error {
			return repository.ErrNotFound
		},
	}
	w := doRequest(setupPatientRouter(pr), http.MethodDelete, "/patient/999", nil)
	if w.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", w.Code)
	}
}
