package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// Provider identifies which AI provider to use for text transformation.
type Provider string

const (
	ProviderOpenAI Provider = "openai"
	ProviderGemini Provider = "gemini"
)

// DefaultProvider is used when no provider has been configured
const DefaultProvider = ProviderOpenAI

// ProviderSetting is the viper key storing the configured provider
const ProviderSetting = "provider"

// Default models used when no model has been configured for a provider
const (
	DefaultOpenAIModel = "gpt-5-nano"
	DefaultGeminiModel = "gemini-2.5-flash"
)

// Label is the human-readable name of the provider
func (p Provider) Label() string {
	switch p {
	case ProviderGemini:
		return "Gemini"
	default:
		return "OpenAI"
	}
}

// Providers lists all supported providers, in menu order
func Providers() []Provider {
	return []Provider{ProviderOpenAI, ProviderGemini}
}

// GetProvider gets the configured AI provider, falling back to DefaultProvider
func GetProvider() Provider {
	provider := Provider(viper.GetString(ProviderSetting))
	if provider == "" {
		return DefaultProvider
	}
	return provider
}

// GetAPIKey gets the API key configured for the given provider
func GetAPIKey(provider Provider) (string, error) {
	setting := APIKeySetting(provider)
	if !viper.IsSet(setting) {
		return "", fmt.Errorf("%s not set", setting)
	}
	return viper.GetString(setting), nil
}

// GetModel gets the configured model for the given provider, falling back to its default
func GetModel(provider Provider) string {
	model := viper.GetString(ModelSetting(provider))
	if model == "" {
		return defaultModel(provider)
	}
	return model
}

// APIKeySetting is the viper key storing the API key for the given provider
func APIKeySetting(provider Provider) string {
	return fmt.Sprintf("%s_api_key", provider)
}

// ModelSetting is the viper key storing the selected model for the given provider
func ModelSetting(provider Provider) string {
	return fmt.Sprintf("%s_model", provider)
}

func defaultModel(provider Provider) string {
	if provider == ProviderGemini {
		return DefaultGeminiModel
	}
	return DefaultOpenAIModel
}
