package main

import (
	"HW3/internal/gateway/analysis"
	"HW3/internal/gateway/config"
	"HW3/internal/gateway/filestorage"
	"HW3/internal/gateway/handler"
	"HW3/internal/gateway/service"
	"log"
	"net/http"

	_ "HW3/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Gateway API
// @version 1.0
// @description Сервис-посредник между FileStorage и Analysis.
// @host localhost:8082
// @BasePath /
func main() {
	cfg := config.Load()

	analysisClient := analysis.NewHTTPAnalysisClient(cfg.AnalysisURL)
	fileStorageClient := filestorage.NewHTTPFileStorageClient(cfg.FileStorageURL)

	gatewayService := service.NewGatewayService(fileStorageClient, analysisClient)

	h := handler.NewGatewayHandler(gatewayService)
	mux := http.NewServeMux()
	mux.Handle("/swagger/", httpSwagger.WrapHandler)
	h.RegisterRoutes(mux)

	log.Printf("gateway listening on :%s", cfg.GatewayListenPort)
	if err := http.ListenAndServe(":"+cfg.GatewayListenPort, mux); err != nil {
		log.Fatal(err)
	}
}
