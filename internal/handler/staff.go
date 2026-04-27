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
	svc      *service.PatientService
	staffSvc *service.StaffService
}

func NewStaffHandler(svc *service.PatientService, staffSvc *service.StaffService) *StaffHandler {
	return &StaffHandler{svc: svc, staffSvc: staffSvc}
}

func (h *StaffHandler) Create(c *gin.Context) {
	var input models.StaffCreateInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if ferr := validator.Required("username", input.Username); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}
	if ferr := validator.Required("password", input.Password); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}
	if ferr := validator.MinLength("password", input.Password, 4); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}
	if ferr := validator.PositiveID("hospital_id", input.HospitalID); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}

	staff, err := h.staffSvc.Create(c.Request.Context(), input)
	if errors.Is(err, service.ErrUsernameTaken) {
		c.JSON(http.StatusConflict, gin.H{"error": "username already taken in this hospital"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": staff.ID, "username": staff.Username, "hospital_id": staff.HospitalID})
}

func (h *StaffHandler) Login(c *gin.Context) {
	var input models.StaffLoginInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if ferr := validator.Required("username", input.Username); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}
	if ferr := validator.Required("password", input.Password); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}
	if ferr := validator.PositiveID("hospital_id", input.HospitalID); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}

	token, err := h.staffSvc.Login(c.Request.Context(), input)
	if errors.Is(err, service.ErrInvalidCredentials) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username, password, or hospital"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.SetCookie("access_token", token, service.CookieMaxAge, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "login successful"})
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
