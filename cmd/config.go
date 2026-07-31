package cmd

import (
	"bufio"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"niceify/pkg/config"
	"niceify/pkg/transform"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

var apiKey string

func init() {
	rootCmd.AddCommand(configCmd)
}

var configCmd = &cobra.Command{
	Use:   "configure",
	Short: "Configure application",
	Long:  `Configure application using subcommands`,
	RunE:  handleConfig,
}

func handleConfig(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	currentKey := ""

	if viper.IsSet("openai_api_key") {
		currentKey = viper.GetString("openai_api_key")
	}

	if currentKey != "" {
		fmt.Printf("Current OpenAI API key: %s\n", maskAPIKey(currentKey))
	} else {
		fmt.Println("No OpenAI API key configured.")
	}

	// Prompt for a new API key
	fmt.Print("Enter new OpenAI API key (leave empty to keep current): ")
	newKey, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}

	// Trim whitespace
	newKey = strings.TrimSpace(newKey)
	if newKey != "" {
		viper.Set("openai_api_key", newKey)
	}

	currentModel := config.GetOpenAIModel()
	fmt.Printf("Current OpenAI model: %s\n", currentModel)

	effectiveKey := newKey
	if effectiveKey == "" {
		effectiveKey = currentKey
	}

	var allModels []string
	var availableModels []string
	if effectiveKey != "" {
		models, listErr := transform.ListModels(effectiveKey)
		if listErr != nil {
			fmt.Printf("Warning: could not fetch available models: %v\n", listErr)
		} else {
			allModels = models
			availableModels = chatModelCandidates(models)
			sort.Strings(availableModels)
			fmt.Println("Available chat models:")
			for i, m := range availableModels {
				fmt.Printf("  %d) %s\n", i+1, m)
			}
		}
	}

	fmt.Print("Enter new OpenAI model (number from the list above, model name, or leave empty to keep current): ")
	newModel, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	newModel = strings.TrimSpace(newModel)

	if newModel != "" {
		if idx, convErr := strconv.Atoi(newModel); convErr == nil {
			if idx < 1 || idx > len(availableModels) {
				return fmt.Errorf("invalid selection: %d is not in the list above", idx)
			}
			newModel = availableModels[idx-1]
		} else if allModels != nil && !slices.Contains(allModels, newModel) {
			fmt.Printf("Warning: %q was not found in your account's available models. Saving it anyway.\n", newModel)
		}
		viper.Set("openai_model", newModel)
	}

	err = viper.WriteConfig()
	if err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// chatModelCandidates filters a raw model ID list down to models usable with
// the Chat Completions API, excluding embeddings, audio, image, and other
// non-chat model families.
func chatModelCandidates(models []string) []string {
	chatPrefixes := []string{"gpt-", "chatgpt-", "o1", "o3", "o4"}
	excludedSubstrings := []string{"embedding", "whisper", "tts", "dall-e", "moderation", "audio", "image", "realtime", "transcribe", "search"}

	candidates := make([]string, 0, len(models))
	for _, model := range models {
		hasChatPrefix := false
		for _, prefix := range chatPrefixes {
			if strings.HasPrefix(model, prefix) {
				hasChatPrefix = true
				break
			}
		}
		if !hasChatPrefix {
			continue
		}

		excluded := false
		for _, substr := range excludedSubstrings {
			if strings.Contains(model, substr) {
				excluded = true
				break
			}
		}
		if excluded {
			continue
		}

		candidates = append(candidates, model)
	}
	return candidates
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "********"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
