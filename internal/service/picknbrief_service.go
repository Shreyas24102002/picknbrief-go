package service

import (
	"errors"
	"log/slog"

	"github.com/Shreyas24102002/picknbrief-go/internal/model"
	"github.com/Shreyas24102002/picknbrief-go/pkg/gemini"
)

type PicknBriefService struct {
	client *gemini.Client
}

func NewPicknBriefService(client *gemini.Client) *PicknBriefService {
	return &PicknBriefService{
		client: client,
	}
}

func (service *PicknBriefService) CreateContent(req model.Request) (string, error) {
	prompt, err := buildPrompt(req)
	if err != nil {
		return "", err
	}

	slog.Info("Prompt Passed to Gemini API", "prompt", prompt)

	response, err := service.client.GenerateContent(prompt)
	if err != nil {
		return "", err
	}

	if len(response.Candidates) == 0 {
		return "", errors.New("no content generated")
	}

	return response.Candidates[0].Content.Parts[0].Text, nil
}

func buildPrompt(req model.Request) (string, error) {
	switch req.Operation {

	case "summarize":
		return "Provide a clear and concise summary of the following text in a few sentences:\n\n" + req.Content, nil

	case "suggest":
		return "Based on the following content: suggest related topics and further reading. Format with headings and bullet points:\n\n" + req.Content, nil

	default:
		return "", errors.New("unsupported operation")
	}
}
