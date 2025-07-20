package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"

	"niceify/pkg/clipboard"
	"niceify/pkg/config"
	"niceify/pkg/notification"
	"niceify/pkg/preset"
	"niceify/pkg/transform"
)

func main() {
	// Define command line flags
	triggerFlag := flag.Bool("trigger", false, "Trigger the text transformation")
	configFlag := flag.Bool("config", false, "Configure OpenAI API key")
	addPresetFlag := flag.Bool("add-preset", false, "Add a new preset")
	listPresetsFlag := flag.Bool("list-presets", false, "List all presets")
	editPresetFlag := flag.String("edit-preset", "", "Edit a preset by name")
	deletePresetFlag := flag.String("delete-preset", "", "Delete a preset by name")
	setActivePresetFlag := flag.String("set-active-preset", "", "Set the active preset by name")

	flag.Parse()

	// Handle the different command options
	switch {
	case *triggerFlag:
		fmt.Println("Trigger mode: Will transform selected text")
		if err := handleTrigger(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case *configFlag:
		fmt.Println("Config mode: Set up OpenAI API key")
		if err := handleConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case *addPresetFlag:
		fmt.Println("Add preset mode")
		if err := handleAddPreset(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case *listPresetsFlag:
		fmt.Println("List presets mode")
		if err := handleListPresets(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case *editPresetFlag != "":
		fmt.Printf("Edit preset mode: %s\n", *editPresetFlag)
		if err := handleEditPreset(*editPresetFlag); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case *deletePresetFlag != "":
		fmt.Printf("Delete preset mode: %s\n", *deletePresetFlag)
		if err := handleDeletePreset(*deletePresetFlag); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case *setActivePresetFlag != "":
		fmt.Printf("Set active preset mode: %s\n", *setActivePresetFlag)
		if err := handleSetActivePreset(*setActivePresetFlag); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Println("No valid option provided. Use --help for usage information.")
		flag.Usage()
		os.Exit(1)
	}
}

// handleTrigger processes the --trigger command
func handleTrigger() error {
	// Try to get the active preset
	activePreset, err := preset.GetActivePreset()
	if err != nil {
		warningText := "No active preset set, set a preset with --set-active-preset or use --add-preset to add a new preset."
		// If no active preset is set, use the default uppercase transformation
		fmt.Println(warningText)
		// Send a notification
		notifyErr := notification.Notify("Niceify CLI", warningText)
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
		return nil
	}

	// Use the active preset's content as the transformation type
	fmt.Printf("Using active preset: %s\n", activePreset.Name)
	err = clipboard.TransformSelectedText(func(text string) (string, error) {
		return transform.WithOpenAI(text, activePreset.Content)
	})

	if err == nil {
		// Send a notification on successful transformation
		notifyErr := notification.Notify(fmt.Sprintf("Niceify CLI: %s", activePreset.Name), "Text transformation completed successfully!")
		if notifyErr != nil {
			fmt.Printf("Warning: Failed to send notification: %v\n", notifyErr)
		}
	}

	return err
}

// handleConfig manages the OpenAI API key configuration
func handleConfig() error {
	reader := bufio.NewReader(os.Stdin)

	// Get the current API key
	currentKey, err := config.GetOpenAIAPIKey()
	if err != nil {
		return fmt.Errorf("failed to get current API key: %w", err)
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

	// If the user entered a new key, save it
	if newKey != "" {
		if err := config.SetOpenAIAPIKey(newKey); err != nil {
			return fmt.Errorf("failed to save API key: %w", err)
		}
		fmt.Println("OpenAI API key saved successfully.")
	} else {
		fmt.Println("API key unchanged.")
	}

	return nil
}

// maskAPIKey masks the API key for display
func maskAPIKey(key string) string {
	if len(key) <= 8 {
		return "********"
	}
	return key[:4] + "..." + key[len(key)-4:]
}

// handleAddPreset adds a new preset
func handleAddPreset() error {
	reader := bufio.NewReader(os.Stdin)

	// Prompt for preset name
	fmt.Print("Enter preset name: ")
	name, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	name = strings.TrimSpace(name)

	// Prompt for preset content
	fmt.Print("Enter preset content: ")
	content, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	content = strings.TrimSpace(content)

	// Add the preset
	if err := preset.AddPreset(name, content); err != nil {
		return fmt.Errorf("failed to add preset: %w", err)
	}

	presets, err := preset.ListPresets()
	if err != nil {
		return fmt.Errorf("failed to list presets: %w", err)
	}
	if len(presets) != 1 {
		fmt.Printf("Preset '%s' added successfully.\n", name)
		return nil
	}
	err = preset.SetActivePreset(name)
	if err != nil {
		return fmt.Errorf("failed to set active preset: %w", err)
	}
	fmt.Printf("Preset '%s' added successfully and set as active.\n", name)

	return nil
}

// handleListPresets lists all available presets
func handleListPresets() error {
	// Get all presets
	presets, err := preset.ListPresets()
	if err != nil {
		return fmt.Errorf("failed to list presets: %w", err)
	}

	// Display the presets
	if len(presets) == 0 {
		fmt.Println("No presets found.")
		return nil
	}

	// Get the active preset name
	activePresetName := ""
	presetsObj, err := preset.LoadPresets()
	if err == nil {
		activePresetName = presetsObj.ActivePreset
	}

	fmt.Println("Available presets:")
	for i, p := range presets {
		activeMarker := ""
		if p.Name == activePresetName {
			activeMarker = " (active)"
		}
		fmt.Printf("%d. %s%s: %s\n", i+1, p.Name, activeMarker, p.Content)
	}

	return nil
}

// handleEditPreset edits an existing preset
func handleEditPreset(name string) error {
	reader := bufio.NewReader(os.Stdin)

	// Get the current preset
	p, err := preset.GetPreset(name)
	if err != nil {
		return fmt.Errorf("failed to get preset: %w", err)
	}

	fmt.Printf("Current content: %s\n", p.Content)

	// Prompt for new content
	fmt.Print("Enter new content: ")
	content, err := reader.ReadString('\n')
	if err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	content = strings.TrimSpace(content)

	// Update the preset
	if err := preset.UpdatePreset(name, content); err != nil {
		return fmt.Errorf("failed to update preset: %w", err)
	}

	fmt.Printf("Preset '%s' updated successfully.\n", name)
	return nil
}

// handleDeletePreset deletes an existing preset
func handleDeletePreset(name string) error {
	// Delete the preset
	if err := preset.DeletePreset(name); err != nil {
		return fmt.Errorf("failed to delete preset: %w", err)
	}

	fmt.Printf("Preset '%s' deleted successfully.\n", name)
	return nil
}

// handleSetActivePreset sets the active preset
func handleSetActivePreset(name string) error {
	// Set the active preset
	if err := preset.SetActivePreset(name); err != nil {
		return fmt.Errorf("failed to set active preset: %w", err)
	}

	fmt.Printf("Preset '%s' set as active.\n", name)
	return nil
}
