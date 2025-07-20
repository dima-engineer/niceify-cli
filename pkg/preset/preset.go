package preset

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Preset represents a named transformation preset
type Preset struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

// Presets is a collection of presets
type Presets struct {
	Items        []Preset `json:"presets"`
	ActivePreset string   `json:"active_preset"`
}

const (
	// PresetDirName is the name of the directory where presets are stored
	PresetDirName = ".niceify-cli"
	// PresetFileName is the name of the presets file
	PresetFileName = "presets.json"
)

// GetPresetPath returns the path to the presets file
func GetPresetPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}

	presetDir := filepath.Join(homeDir, PresetDirName)
	if err := os.MkdirAll(presetDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create preset directory: %w", err)
	}

	return filepath.Join(presetDir, PresetFileName), nil
}

// LoadPresets loads the presets from the presets file
func LoadPresets() (*Presets, error) {
	presetPath, err := GetPresetPath()
	if err != nil {
		return nil, err
	}

	// Check if the presets file exists
	if _, err := os.Stat(presetPath); os.IsNotExist(err) {
 	// Create a default presets file if it doesn't exist
		defaultPresets := &Presets{
			Items:        []Preset{},
			ActivePreset: "",
		}
		return defaultPresets, nil
	}

	// Read the presets file
	data, err := os.ReadFile(presetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read presets file: %w", err)
	}

	// Parse the presets file
	var presets Presets
	if err := json.Unmarshal(data, &presets); err != nil {
		return nil, fmt.Errorf("failed to parse presets file: %w", err)
	}

	return &presets, nil
}

// SavePresets saves the presets to the presets file
func SavePresets(presets *Presets) error {
	presetPath, err := GetPresetPath()
	if err != nil {
		return err
	}

	// Marshal the presets to JSON
	data, err := json.MarshalIndent(presets, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal presets: %w", err)
	}

	// Write the presets file
	if err := os.WriteFile(presetPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write presets file: %w", err)
	}

	return nil
}

// AddPreset adds a new preset
func AddPreset(name, content string) error {
	presets, err := LoadPresets()
	if err != nil {
		return err
	}

	// Check if a preset with the same name already exists
	for _, p := range presets.Items {
		if p.Name == name {
			return fmt.Errorf("preset with name '%s' already exists", name)
		}
	}

	// Add the new preset
	presets.Items = append(presets.Items, Preset{
		Name:    name,
		Content: content,
	})

	return SavePresets(presets)
}

// GetPreset gets a preset by name
func GetPreset(name string) (*Preset, error) {
	presets, err := LoadPresets()
	if err != nil {
		return nil, err
	}

	// Find the preset with the given name
	for _, p := range presets.Items {
		if p.Name == name {
			return &p, nil
		}
	}

	return nil, fmt.Errorf("preset with name '%s' not found", name)
}

// UpdatePreset updates an existing preset
func UpdatePreset(name, content string) error {
	presets, err := LoadPresets()
	if err != nil {
		return err
	}

	// Find and update the preset with the given name
	found := false
	for i, p := range presets.Items {
		if p.Name == name {
			presets.Items[i].Content = content
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("preset with name '%s' not found", name)
	}

	return SavePresets(presets)
}

// DeletePreset deletes a preset by name
func DeletePreset(name string) error {
	presets, err := LoadPresets()
	if err != nil {
		return err
	}

	// Find and remove the preset with the given name
	found := false
	for i, p := range presets.Items {
		if p.Name == name {
			// Remove the preset from the slice
			presets.Items = append(presets.Items[:i], presets.Items[i+1:]...)
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("preset with name '%s' not found", name)
	}

	return SavePresets(presets)
}

// ListPresets returns all presets
func ListPresets() ([]Preset, error) {
	presets, err := LoadPresets()
	if err != nil {
		return nil, err
	}

	return presets.Items, nil
}

// SetActivePreset sets the active preset by name
func SetActivePreset(name string) error {
	presets, err := LoadPresets()
	if err != nil {
		return err
	}

	// Check if the preset exists
	found := false
	for _, p := range presets.Items {
		if p.Name == name {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("preset with name '%s' not found", name)
	}

	// Set the active preset
	presets.ActivePreset = name
	return SavePresets(presets)
}

// GetActivePreset gets the active preset
func GetActivePreset() (*Preset, error) {
	presets, err := LoadPresets()
	if err != nil {
		return nil, err
	}

	// If no active preset is set, return an error
	if presets.ActivePreset == "" {
		return nil, fmt.Errorf("no active preset set")
	}

	// Find the active preset
	for _, p := range presets.Items {
		if p.Name == presets.ActivePreset {
			return &p, nil
		}
	}

	return nil, fmt.Errorf("active preset '%s' not found", presets.ActivePreset)
}
