package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"os"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "niceify",
	Short: "Niceify CLI is a CLI tool to make text more nice using AI",
	Long:  `Niceify CLI is a CLI tool to make text more nice using AI. It uses OpenAI's API to transform text by some instruction.`,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Printf("failed to execute root command: %w", err)
		os.Exit(1)
	}
}
func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringP("instruction", "i", "", "Instruction to use for text transformation")
	rootCmd.PersistentFlags().Bool("trigger", false, "Trigger the text transformation")

}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		cobra.CheckErr(err)

		configDir := fmt.Sprintf("%s/.niceify-cli", home)
		err = os.MkdirAll(configDir, 0o755)
		cobra.CheckErr(err)

		viper.AddConfigPath(configDir)
		viper.SetConfigType("json")
		viper.SetConfigName("config")
	}

	viper.AutomaticEnv()

	err := viper.ReadInConfig() // Find and read the config file
	if err != nil {             // Handle errors reading the config file
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			err = viper.SafeWriteConfig()
			if err != nil {
				panic(fmt.Errorf("fatal error config file: %w", err))
			}
			return
		}
		panic(fmt.Errorf("fatal error config file: %w", err))
	}
}
