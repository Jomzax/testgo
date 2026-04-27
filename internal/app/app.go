package app

import (
	"log"

	"test/internal/config"
	"test/internal/database"
	"test/internal/handler"
	"test/internal/repository"
	"test/internal/router"
	"test/internal/service"
)

func Run() {
	cfg := config.Load()

	dbPool, err := database.NewPostgresPool(cfg)
	if err != nil {
		log.Fatalf("database init failed: %v", err)
	}
	defer dbPool.Close()

	patientRepo := repository.NewPostgresPatientRepo(dbPool)
	patientSvc := service.NewPatientService(patientRepo)

	healthHandler := handler.NewHealthHandler(dbPool)
	patientHandler := handler.NewPatientHandler(patientSvc)

	r := router.New(healthHandler, patientHandler)

	addr := ":" + cfg.AppPort
	log.Printf("listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
