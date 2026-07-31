package transform

import (
	"context"
	"errors"
	"fmt"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"niceify/pkg/config"
	"niceify/pkg/notification"
)

// WithOpenAI transforms the input text using OpenAI's API
func WithOpenAI(text string, instruction string) (string, error) {
	// Get the OpenAI API key
	apiKey, err := config.GetOpenAIAPIKey()
	if err != nil {
		warningText := fmt.Sprintf("Failed to get OpenAI API key: %v", err)
		notifyErr := notification.Notify("Niceify CLI", warningText)
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
		return "", errors.New(warningText)
	}

	if apiKey == "" {
		warningText := "OpenAI API key not set, use --config to set it"
		notifyErr := notification.Notify("Niceify CLI", warningText)
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
		return "", errors.New(warningText)
	}

	// Create a new OpenAI client
	client := openai.NewClient(
		option.WithAPIKey(apiKey), // defaults to os.LookupEnv("OPENAI_API_KEY")
	)

	// Create the prompt with the template
	prompt := fmt.Sprintf(`You are an assistant that makes transformations to the input text by some instruction. Answer ONLY with the transformed text.
Instruction: %s

Input text:
%s`, instruction, text)

	// Create the chat completion request
	chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
		Messages: []openai.ChatCompletionMessageParamUnion{
			openai.UserMessage(prompt),
		},
		Model: config.GetOpenAIModel(),
	})
	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}
	return chatCompletion.Choices[0].Message.Content, nil
}

// ListModels returns the IDs of all models available to the given API key
func ListModels(apiKey string) ([]string, error) {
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
