package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"niceify/pkg/clipboard"
	"niceify/pkg/debug"
	"niceify/pkg/instructions"
	"niceify/pkg/notification"
	"niceify/pkg/transform"
	"os"
	"path/filepath"
	"time"
)

var debugMode bool

func init() {
	rootCmd.AddCommand(triggerCmd)
	triggerCmd.Flags().BoolVar(&debugMode, "debug", false, "Wait 3s before running (so you can switch to the target window) and log details to ~/.niceify-cli/debug.log")
}

var triggerCmd = &cobra.Command{
	Use:   "trigger",
	Short: "Run transformation on the selected text.",
	RunE:  handleTrigger,
}

func handleTrigger(cmd *cobra.Command, args []string) error {
	if debugMode {
		home, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf("failed to determine home directory: %w", err)
		}
		logPath := filepath.Join(home, ".niceify-cli", "debug.log")

		closeLog, err := debug.Enable(logPath)
		if err != nil {
			return err
		}
		defer closeLog()

		fmt.Printf("Debug mode enabled, logging to %s\n", logPath)
		fmt.Println("Switch to the target window and select your text now, transformation runs in 3s...")
		debug.Logf("debug mode enabled via --debug flag")
		time.Sleep(3 * time.Second)
	}

	// Try to get the active instructions
	activeInstruction, err := instructions.GetActive()
	if err != nil {
		warningText := "No active instructions set, set a instructions with --set-active-instructions or use --add-instructions to add a new instructions."
		// If no active instructions is set, use the default uppercase transformation
		fmt.Println(warningText)
		// Send a notification
		notifyErr := notification.Notify("Niceify CLI", warningText)
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
		return nil
	}

	// Use the active instructions's content as the transformation type
	fmt.Printf("Using active instructions: %s\n", activeInstruction.Name)
	debug.Logf("active instruction: %s", activeInstruction.Name)
	err = clipboard.TransformSelectedText(func(text string) (string, error) {
		debug.Logf("selected text (%d bytes): %q", len(text), text)
		transformed, err := transform.WithOpenAI(text, activeInstruction.Content)
		if err != nil {
			debug.Logf("transform.WithOpenAI failed: %v", err)
		} else {
			debug.Logf("transformed text (%d bytes): %q", len(transformed), transformed)
		}
		return transformed, err
	})

	if err != nil {
		debug.Logf("TransformSelectedText failed: %v", err)
	}

	if err == nil {
		// Send a notification on successful transformation
		notifyErr := notification.Notify(fmt.Sprintf("Niceify CLI: %s", activeInstruction.Name), "Text transformation completed successfully!")
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
	}

	return err
}
