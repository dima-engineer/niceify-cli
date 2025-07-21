package cmd

import (
	"bufio"
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"os"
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
	if newKey == "" {
		return nil
	}
	viper.Set("openai_api_key", newKey)
	err = viper.WriteConfig()
	if err != nil {
		return fmt.Errorf("failed to write config: %w", err)
	}

	return nil
}

func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "********"
	}
	return key[:4] + "..." + key[len(key)-4:]
}
