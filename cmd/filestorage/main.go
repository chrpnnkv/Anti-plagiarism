package main

import (
	"HW3/internal/filestorage/config"
	"HW3/internal/filestorage/handler"
	"HW3/internal/filestorage/service"
	"HW3/internal/filestorage/storage"
	"log"
	"net/http"
)

func main() {
	cfg := config.Load()

	s3Cfg := storage.S3Config{
		Endpoint:  cfg.S3Endpoint,
		AccessKey: cfg.S3AccessKey,
		SecretKey: cfg.S3SecretKey,
		Bucket:    cfg.S3Bucket,
		UseSSL:    cfg.S3UseSSL,
	}
	s3Storage, err := storage.NewS3Storage(s3Cfg)
	if err != nil {
		log.Fatalf("failed to init S3 storage: %v", err)
	}

	fileStorageService := service.NewFileStorageService(s3Storage)

	h := handler.NewFileStorageHandler(fileStorageService)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Printf("filestorage listening on :%s", cfg.HTTPPort)
	if err := http.ListenAndServe(":"+cfg.HTTPPort, mux); err != nil {
		log.Fatal(err)
	}
}
