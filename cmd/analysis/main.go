package main

import (
	"HW3/internal/analysis/config"
	"HW3/internal/analysis/filestorage"
	"HW3/internal/analysis/handler"
	"HW3/internal/analysis/repository"
	"HW3/internal/analysis/service"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DBURL)
	if err != nil {
		log.Fatal("failed to connect to DB:", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatal("DB is not reachable:", err)
	}

	workRepository := repository.NewPostgresWorkRepository(db)
	reportRepository := repository.NewPostgresReportsRepository(db)

	fsClient := filestorage.NewHTTPFileStorageClient(cfg.FileStorageURL)
	analysisService := service.NewAnalysisService(workRepository, reportRepository, fsClient)

	h := handler.NewAnalysisHandler(analysisService)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("analysis listening on :%s", cfg.HTTPPort)
	if err := http.ListenAndServe(":"+cfg.HTTPPort, mux); err != nil {
		log.Fatal(err)
	}
}
