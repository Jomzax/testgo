package router

import (
	"github.com/gin-gonic/gin"

	"test/internal/handler"
)

func New(health *handler.HealthHandler, patient *handler.PatientHandler) *gin.Engine {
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

	return r
}
