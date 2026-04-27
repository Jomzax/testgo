package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"test/internal/models"
	"test/internal/repository"
	"test/internal/service"
	"test/internal/validator"
)

type StaffHandler struct {
	svc *service.PatientService
}

func NewStaffHandler(svc *service.PatientService) *StaffHandler {
	return &StaffHandler{svc: svc}
}

func (h *StaffHandler) Search(c *gin.Context) {
	staffID, err := strconv.Atoi(c.Param("staff_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "staff_id must be integer"})
		return
	}

	if ferr := validator.PositiveID("staff_id", staffID); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}

	input := models.PatientSearchInput{
		StaffID:     staffID,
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

	list, err := h.svc.Search(c.Request.Context(), input)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "staff not found"})
		return
	case err != nil:
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if ferr := validator.NotEmpty("patients", len(list)); ferr != nil {
		c.JSON(http.StatusNotFound, ferr)
		return
	}
	c.JSON(http.StatusOK, list)
}
