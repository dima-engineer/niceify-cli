package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"niceify/pkg/clipboard"
	"niceify/pkg/instructions"
	"niceify/pkg/notification"
	"niceify/pkg/transform"
)

func init() {
	rootCmd.AddCommand(triggerCmd)
}

var triggerCmd = &cobra.Command{
	Use:   "trigger",
	Short: "Run transformation on the selected text.",
	RunE:  handleTrigger,
}

func handleTrigger(cmd *cobra.Command, args []string) error {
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
	err = clipboard.TransformSelectedText(func(text string) (string, error) {
		return transform.WithOpenAI(text, activeInstruction.Content)
	})

	if err == nil {
		// Send a notification on successful transformation
		notifyErr := notification.Notify(fmt.Sprintf("Niceify CLI: %s", activeInstruction.Name), "Text transformation completed successfully!")
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
	}

	return err
}
