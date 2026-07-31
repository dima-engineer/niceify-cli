package transform

import (
	"errors"
	"fmt"
	"niceify/pkg/config"
	"niceify/pkg/notification"
)

// Transform transforms the input text using the configured AI provider
func Transform(text string, instruction string) (string, error) {
	provider := config.GetProvider()

	apiKey, err := config.GetAPIKey(provider)
	if err != nil || apiKey == "" {
		return "", notifyAndError(fmt.Sprintf("%s API key not set, run `niceify configure` to set it", provider.Label()))
	}

	model := config.GetModel(provider)
	prompt := buildPrompt(text, instruction)

	switch provider {
	case config.ProviderGemini:
		return withGemini(apiKey, model, prompt)
	default:
		return withOpenAI(apiKey, model, prompt)
	}
}

// ListModels returns the IDs of all models available to the given provider and API key
func ListModels(provider config.Provider, apiKey string) ([]string, error) {
	switch provider {
	case config.ProviderGemini:
		return listGeminiModels(apiKey)
	default:
		return listOpenAIModels(apiKey)
	}
}

func buildPrompt(text string, instruction string) string {
	return fmt.Sprintf(`You are an assistant that makes transformations to the input text by some instruction. Answer ONLY with the transformed text.
Instruction: %s

Input text:
%s`, instruction, text)
}

func notifyAndError(warningText string) error {
	notifyErr := notification.Notify("Niceify CLI", warningText)
	if notifyErr != nil {
		fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
	}
	return errors.New(warningText)
}
