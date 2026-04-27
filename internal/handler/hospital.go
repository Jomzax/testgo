package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"test/internal/service"
	"test/internal/validator"
)

type HospitalHandler struct {
	svc *service.HospitalService
}

func NewHospitalHandler(svc *service.HospitalService) *HospitalHandler {
	return &HospitalHandler{svc: svc}
}

func (h *HospitalHandler) Create(c *gin.Context) {
	var body struct {
		Name string `json:"name"`
		Code string `json:"code"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if ferr := validator.Required("name", body.Name); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}
	if ferr := validator.Required("code", body.Code); ferr != nil {
		c.JSON(http.StatusBadRequest, ferr)
		return
	}

	hospital, err := h.svc.Create(c.Request.Context(), body.Name, body.Code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, hospital)
}

func (h *HospitalHandler) List(c *gin.Context) {
	list, err := h.svc.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if ferr := validator.NotEmpty("hospitals", len(list)); ferr != nil {
		c.JSON(http.StatusNotFound, ferr)
		return
	}
	c.JSON(http.StatusOK, list)
}
