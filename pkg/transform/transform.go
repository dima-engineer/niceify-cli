package transform

import (
	"context"
	"fmt"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"niceify/pkg/config"
)

// WithOpenAI transforms the input text using OpenAI's API
func WithOpenAI(text string, instruction string) (string, error) {
	// Get the OpenAI API key
	apiKey, err := config.GetOpenAIAPIKey()
	if err != nil {
		return "", fmt.Errorf("failed to get OpenAI API key: %w", err)
	}

	if apiKey == "" {
		return "", fmt.Errorf("OpenAI API key not set, use --config to set it")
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
		Model: openai.ChatModelGPT4oMini,
	})
	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}
	return chatCompletion.Choices[0].Message.Content, nil
}
