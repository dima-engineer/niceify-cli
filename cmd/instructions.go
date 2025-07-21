package cmd

import (
	"fmt"
	"github.com/spf13/cobra"
	"niceify/pkg/instructions"
)

func init() {
	rootCmd.AddCommand(instructionCmd)

	instructionCmd.AddCommand(instructionListCmd)

	instructionAddCmd.Flags().StringP("name", "n", "", "Name of the instructions (Required)")
	instructionAddCmd.Flags().StringP("content", "c", "", "Content of the instructions, (Required)")
	_ = instructionAddCmd.MarkFlagRequired("name")
	_ = instructionAddCmd.MarkFlagRequired("content")
	instructionCmd.AddCommand(instructionAddCmd)

	instructionCmd.AddCommand(instructionSetCmd)

	instructionCmd.AddCommand(instructionDeleteCmd)
}

var instructionCmd = &cobra.Command{
	Use:   "instructions",
	Short: "Manage instructions for text transformation.",
}

var instructionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all instructions.",
	RunE:  handleListInstructions,
}

var instructionAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a new instructions.",
	RunE:  handleAddInstruction,
}

var instructionSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set the active instructions.",
	RunE:  handleSetInstruction,
}

var instructionDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete instruction by name.",
	RunE:  handleDeleteInstruction,
}

func handleListInstructions(cmd *cobra.Command, args []string) error {
	instructionsList, err := instructions.List()
	if err != nil {
		return fmt.Errorf("failed to list instructions: %w", err)
	}

	// Display the instructions
	if len(instructionsList.Items) == 0 {
		fmt.Println("No instructions found.")
		return nil
	}

	activeInstructionName := instructionsList.ActiveInstruction

	fmt.Println("Available instructions:")
	for i, p := range instructionsList.Items {
		activeMarker := ""
		if p.Name == activeInstructionName {
			activeMarker = " (active)"
		}
		fmt.Printf("%d. %s%s: %s\n", i+1, p.Name, activeMarker, p.Content)
	}

	return nil
}

func handleAddInstruction(cmd *cobra.Command, args []string) error {

	name := cmd.Flag("name").Value.String()
	content := cmd.Flag("content").Value.String()

	// Add the instructions
	if err := instructions.Add(name, content); err != nil {
		return fmt.Errorf("failed to add instructions: %w", err)
	}

	instructionsCount, err := instructions.Count()
	if err != nil {
		return fmt.Errorf("failed to get instructions count: %w", err)
	}

	if instructionsCount != 1 {
		fmt.Printf("Instruction '%s' added successfully.\n", name)
		return nil
	}
	err = instructions.SetActive(name)
	if err != nil {
		return fmt.Errorf("failed to set active instructions: %w", err)
	}
	fmt.Printf("Instruction '%s' added successfully and set as active.\n", name)

	return nil
}

func handleSetInstruction(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please specify the name of the instructions")
	}
	name := args[0]
	err := instructions.SetActive(name)
	if err != nil {
		return fmt.Errorf("failed to set active instructions: %w", err)
	}
	fmt.Printf("Instruction '%s' set as active.\n", name)
	return nil
}

func handleDeleteInstruction(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("please specify the name of the instructions")
	}
	name := args[0]
	err := instructions.Delete(name)
	if err != nil {
		return fmt.Errorf("failed to delete instructions: %w", err)
	}
	fmt.Printf("Instruction '%s' deleted successfully.\n", name)
	return nil
}
