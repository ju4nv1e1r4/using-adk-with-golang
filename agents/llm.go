package agents

import (
	"context"
	"log"

	"google.golang.org/adk/model"
	"google.golang.org/adk/model/gemini"
	"google.golang.org/genai"
)

func LLM(ctx context.Context, apiKey string) (model.LLM, error) {
	model, err := gemini.NewModel(
		ctx,
		"gemini-2.0-flash",
		&genai.ClientConfig{
			APIKey: apiKey,
		},
	)
	if err != nil {
		log.Fatalf("[LLM] Failed to call LLM: %v", err)
	}

	return model, nil
}
