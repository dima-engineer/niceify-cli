package transform

import (
	"context"
	"fmt"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
)

func withOpenAI(apiKey string, model string, prompt string) (string, error) {
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		Model: model,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}
	return chatCompletion.Choices[0].Message.Content, nil
}

// listOpenAIModels returns the IDs of all models available to the given API key
func listOpenAIModels(apiKey string) ([]string, error) {
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
	)

	page, err := client.Models.List(context.TODO())
	if err != nil {
		return nil, fmt.Errorf("failed to list models: %w", err)
	}

	ids := make([]string, 0, len(page.Data))
	for _, model := range page.Data {
		ids = append(ids, model.ID)
	}
	return ids, nil
}
