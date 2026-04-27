package router

import (
	"github.com/gin-gonic/gin"

	"test/internal/handler"
	"test/internal/middleware"
)

func New(
	health *handler.HealthHandler,
	patient *handler.PatientHandler,
	staff *handler.StaffHandler,
	patientSearch *handler.PatientSearchHandler,
	hospital *handler.HospitalHandler,
	jwtSecret string,
) *gin.Engine {
	r := gin.Default()

	r.GET("/ping", health.Ping)
	r.GET("/health", health.Health)

	p := r.Group("/patient")
	{
		p.GET("/search/:id", patient.SearchByID)
		p.POST("", patient.Create)
		p.GET("", patient.List)
		p.GET("/:id", patient.Get)
		p.PUT("/:id", patient.Update)
		p.DELETE("/:id", patient.Delete)
	}

	s := r.Group("/staff")
	{
		s.POST("/create", staff.Create)
		s.POST("/login", staff.Login)
		s.GET("/:staff_id/search", staff.Search)
	}

	h := r.Group("/hospital")
	{
		h.POST("", hospital.Create)
		h.GET("", hospital.List)
	}

	auth := r.Group("/patient", middleware.Auth(jwtSecret))
	{
		auth.GET("/search", patientSearch.Search)
	}

	return r
}
