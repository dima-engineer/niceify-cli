package config

import (
	"fmt"
	"github.com/spf13/viper"
)

// GetOpenAIAPIKey gets the OpenAI API key from the config
func GetOpenAIAPIKey() (string, error) {
	if !viper.IsSet("openai_api_key") {
		return "", fmt.Errorf("openai_api_key not set")
	}
	return viper.GetString("openai_api_key"), nil
}
