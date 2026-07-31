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

	provider, err := promptProvider(reader)
	if err != nil {
		return err
	}
	viper.Set(config.ProviderSetting, string(provider))

	effectiveKey, err := promptAPIKey(reader, provider)
	if err != nil {
		return err
	}

	if err := promptModel(reader, provider, effectiveKey); err != nil {
		return err
	}

	if err := viper.WriteConfig(); err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

// promptProvider asks the user which AI provider to use, defaulting to the currently configured one
func promptProvider(reader *bufio.Reader) (config.Provider, error) {
	current := config.GetProvider()
	providers := config.Providers()

	fmt.Println("Select AI provider:")
	for i, p := range providers {
		fmt.Printf("  %d) %s\n", i+1, p.Label())
	}
	fmt.Printf("Current provider: %s\n", current.Label())
	fmt.Print("Enter choice (number or name, leave empty to keep current): ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}
	input = strings.TrimSpace(input)
	if input == "" {
		return current, nil
	}

	if idx, convErr := strconv.Atoi(input); convErr == nil {
		if idx < 1 || idx > len(providers) {
			return "", fmt.Errorf("invalid selection: %d is not in the list above", idx)
		}
		return providers[idx-1], nil
	}

	selected := config.Provider(strings.ToLower(input))
	if !slices.Contains(providers, selected) {
		return "", fmt.Errorf("unknown provider: %q", input)
	}
	return selected, nil
}

// promptAPIKey asks the user for an API key for the given provider, keeping the
// current one if left blank. It returns the effective (new or existing) key.
func promptAPIKey(reader *bufio.Reader, provider config.Provider) (string, error) {
	currentKey, _ := config.GetAPIKey(provider)

	if currentKey != "" {
		fmt.Printf("Current %s API key: %s\n", provider.Label(), maskAPIKey(currentKey))
	} else {
		fmt.Printf("No %s API key configured.\n", provider.Label())
	}

	fmt.Printf("Enter new %s API key (leave empty to keep current): ", provider.Label())
	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("failed to read input: %w", err)
	}
	newKey := strings.TrimSpace(input)

	if newKey != "" {
		viper.Set(config.APIKeySetting(provider), newKey)
		return newKey, nil
	}
	return currentKey, nil
}

// promptModel lists the models available to effectiveKey for the given provider (when
// possible) and asks the user to pick or type one, keeping the current one if left blank.
func promptModel(reader *bufio.Reader, provider config.Provider, effectiveKey string) error {
	currentModel := config.GetModel(provider)
	fmt.Printf("Current %s model: %s\n", provider.Label(), currentModel)

	var allModels []string
	var availableModels []string
	if effectiveKey != "" {
		models, listErr := transform.ListModels(provider, effectiveKey)
		if listErr != nil {
			fmt.Printf("Warning: could not fetch available models: %v\n", listErr)
		} else {
			allModels = models
			if provider == config.ProviderOpenAI {
				availableModels = chatModelCandidates(models)
			} else {
				availableModels = append([]string(nil), models...)
			}
			sort.Strings(availableModels)
			fmt.Printf("Available %s models:\n", provider.Label())
			for i, m := range availableModels {
				fmt.Printf("  %d) %s\n", i+1, m)
			}
		}
	}

	fmt.Print("Enter new model (number from the list above, model name, or leave empty to keep current): ")
	input, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	newModel := strings.TrimSpace(input)
	if newModel == "" {
		return nil
	}

	if idx, convErr := strconv.Atoi(newModel); convErr == nil {
		if idx < 1 || idx > len(availableModels) {
			return fmt.Errorf("invalid selection: %d is not in the list above", idx)
		}
		newModel = availableModels[idx-1]
	} else if allModels != nil && !slices.Contains(allModels, newModel) {
		fmt.Printf("Warning: %q was not found in your account's available models. Saving it anyway.\n", newModel)
	}
	viper.Set(config.ModelSetting(provider), newModel)
	return nil
}

// chatModelCandidates filters a raw OpenAI model ID list down to models usable with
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
