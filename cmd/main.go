package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/handler"
	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/repo"
	"gitlab.com/GoncharovFyodor/2025-09-26-download-service/internal/service"
)

// @title Download Service API
// @version 1.0
// @description API для сервиса загрузки файлов по URL
// @termsOfService http://swagger.io/terms/

// @host localhost:8080
// @BasePath /api/v1
// @schemes http
func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatalf("не удалось создать директорию для данных: %v", err)
	}
	repository, err := repo.NewTaskRepository("data/tasks.jsonl")
	if err != nil {
		log.Fatalf("не удалось создать репозиторий: %v", err)
	}

	logChan := make(chan string, 100)
	go func() {
		for msg := range logChan {
			log.Println(msg)
		}
	}()

	srv := service.NewTaskService(repository, logChan)

	h := handler.NewTaskHandler(srv)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/tasks", h.GetTasks)
	mux.HandleFunc("GET /api/v1/tasks/{id}", h.GetTaskByID)
	mux.HandleFunc("POST /api/v1/tasks", h.CreateTask)

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()
	log.Println("Server started on port :8080")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}

	if err := srv.Close(ctx); err != nil {
		log.Printf("Service shutdown error: %v", err)
	}

	close(logChan)
	log.Println("Server exiting")
}
