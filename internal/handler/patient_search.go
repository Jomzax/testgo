package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"test/internal/models"
	"test/internal/service"
	"test/internal/validator"
)

type PatientSearchHandler struct {
	svc *service.PatientService
}

func NewPatientSearchHandler(svc *service.PatientService) *PatientSearchHandler {
	return &PatientSearchHandler{svc: svc}
}

func (h *PatientSearchHandler) Search(c *gin.Context) {
	hospitalID := c.GetInt("hospital_id")

	input := models.PatientSearchInput{
		HospitalID:  hospitalID,
		NationalID:  c.Query("national_id"),
		PassportID:  c.Query("passport_id"),
		FirstName:   c.Query("first_name"),
		MiddleName:  c.Query("middle_name"),
		LastName:    c.Query("last_name"),
		DateOfBirth: c.Query("date_of_birth"),
		PhoneNumber: c.Query("phone_number"),
		Email:       c.Query("email"),
	}

	if ferr := validator.DateFormat("date_of_birth", input.DateOfBirth); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}

	list, err := h.svc.SearchByHospital(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if ferr := validator.NotEmpty("patients", len(list)); ferr != nil {
		c.JSON(http.StatusNotFound, ferr)
		return
	}
	c.JSON(http.StatusOK, list)
}
