package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/Shreyas24102002/picknbrief-go/internal/model"
	"github.com/Shreyas24102002/picknbrief-go/internal/service"
)

type PicknBriefHandler struct {
	service *service.PicknBriefService
}

func NewPicknBriefHandler(service *service.PicknBriefService) *PicknBriefHandler {
	return &PicknBriefHandler{
		service: service,
	}
}

func (handler *PicknBriefHandler) ProcessContent(w http.ResponseWriter, r *http.Request){
	// Here, we will be processing the incoming request and calling the service to generate the content using Gemini API. Finally, we will be sending the response back to the client.\

	var req model.Request

	err:= json.NewDecoder(r.Body).Decode(&req)
	if err !=nil {
		slog.Error("Error decoding request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := handler.service.CreateContent(req)
	if err != nil {
		slog.Error("Error processing content", "error", err)
		http.Error(w, "Error processing content", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"result": result,
	})

}
