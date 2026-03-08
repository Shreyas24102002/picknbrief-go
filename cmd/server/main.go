package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/Shreyas24102002/picknbrief-go/internal/config"
	"github.com/Shreyas24102002/picknbrief-go/internal/handler"
	"github.com/Shreyas24102002/picknbrief-go/internal/service"
	"github.com/Shreyas24102002/picknbrief-go/pkg/gemini"
)

func main() {

	// Storing configuration in a variable for later use
	cfg := config.Load()

	// geminiClient
	geminiClient := gemini.NewClient(cfg.GeminiURL, cfg.GeminiKey)

	// Calling the Service: Basically, business logic of the app is present in the service layer.
	picknbriefService := service.NewPicknBriefService(geminiClient)

	// Here, we will be initializing the handler and passing the service to it. The handler will be responsible for handling the HTTP requests and responses.
	picknbriefHandler := handler.NewPicknBriefHandler(picknbriefService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /picknbrief/api", picknbriefHandler.ProcessContent)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	slog.Info("Starting server", "port", port)

	err := http.ListenAndServe(":"+port, mux)
	if err != nil {
		log.Fatal(err)
	}

}
