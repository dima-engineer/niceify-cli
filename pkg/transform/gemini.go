package transform

import (
	"context"
	"fmt"
	"google.golang.org/genai"
	"slices"
	"strings"
)

func newGeminiClient(apiKey string) (*genai.Client, error) {
	client, err := genai.NewClient(context.TODO(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}
	return client, nil
}

func withGemini(apiKey string, model string, prompt string) (string, error) {
	client, err := newGeminiClient(apiKey)
	if err != nil {
		return "", err
	}

	response, err := client.Models.GenerateContent(context.TODO(), model, genai.Text(prompt), nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}
	return response.Text(), nil
}

// listGeminiModels returns the IDs of all models available to the given API key that
// support content generation (i.e. can be used for chat-style transformations)
func listGeminiModels(apiKey string) ([]string, error) {
	client, err := newGeminiClient(apiKey)
	if err != nil {
		return nil, err
	}

	var ids []string
	for model, err := range client.Models.All(context.TODO()) {
		if err != nil {
			return nil, fmt.Errorf("failed to list models: %w", err)
		}
		if slices.Contains(model.SupportedActions, "generateContent") {
			ids = append(ids, strings.TrimPrefix(model.Name, "models/"))
		}
	}
	return ids, nil
}
