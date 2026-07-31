package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// DefaultOpenAIModel is used when no model has been configured
const DefaultOpenAIModel = "gpt-5-nano"

// GetOpenAIAPIKey gets the OpenAI API key from the config
func GetOpenAIAPIKey() (string, error) {
	if !viper.IsSet("openai_api_key") {
		return "", fmt.Errorf("openai_api_key not set")
	}
	return viper.GetString("openai_api_key"), nil
}

// GetOpenAIModel gets the configured OpenAI model, falling back to DefaultOpenAIModel
func GetOpenAIModel() string {
	if !viper.IsSet("openai_model") {
		return DefaultOpenAIModel
	}
	model := viper.GetString("openai_model")
	if model == "" {
		return DefaultOpenAIModel
	}
	return model
}
