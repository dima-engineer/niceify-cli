package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

// GetSelectedText gets the currently selected text using wl-paste
func GetSelectedText() (string, error) {
	// Check if wl-clipboard is installed
	if err := checkWlClipboard(); err != nil {
		return "", err
	}

	// Get the selected text using wl-paste
	cmd := exec.Command("wl-paste", "--primary")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get selected text: %w", err)
	}

	return out.String(), nil
}

// ReplaceSelectedText replaces the currently selected text with the given text
func ReplaceSelectedText(text string) error {
	// Check if wl-clipboard is installed
	if err := checkWlClipboard(); err != nil {
		return err
	}

	// Copy the text to the clipboard
	cmd := exec.Command("wl-copy")
	cmd.Stdin = strings.NewReader(text)
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to copy text to clipboard: %w", err)
	}

	// Simulate Ctrl+V to paste the text
	// This is a bit tricky in Wayland, as there's no direct way to simulate key presses
	// We'll use xdotool for this, which should work in most cases
	// Note: This might not work in all applications, and might require additional setup
	if err := checkYdotool(); err != nil {
		return err
	}
	cmd = exec.Command("ydotool", "key", "ctrl+v")
	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to simulate paste: %w", err)
	}

	return nil
}

// checkWlClipboard checks if wl-clipboard is installed
func checkWlClipboard() error {
	// Check if wl-paste is available
	_, err := exec.LookPath("wl-paste")
	if err != nil {
		return fmt.Errorf("wl-paste not found, please install wl-clipboard: %w", err)
	}

	// Check if wl-copy is available
	_, err = exec.LookPath("wl-copy")
	if err != nil {
		return fmt.Errorf("wl-copy not found, please install wl-clipboard: %w", err)
	}

	return nil
}

// checkXdotool checks if xdotool is installed
func checkYdotool() error {
	_, err := exec.LookPath("ydotool")
	if err != nil {
		return fmt.Errorf("ydotool not found, please install ydotool: %w", err)
	}

	return nil
}

// GetClipboardContent gets the current clipboard content using wl-paste
func GetClipboardContent() (string, error) {
	// Check if wl-clipboard is installed
	if err := checkWlClipboard(); err != nil {
		return "", err
	}

	// Get the clipboard content using wl-paste
	cmd := exec.Command("wl-paste")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("failed to get clipboard content: %w", err)
	}

	return out.String(), nil
}

// SetClipboardContent sets the clipboard content without pasting
func SetClipboardContent(text string) error {
	// Check if wl-clipboard is installed
	if err := checkWlClipboard(); err != nil {
		return err
	}

	// Copy the text to the clipboard
	cmd := exec.Command("wl-copy")
	cmd.Stdin = strings.NewReader(text)
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("failed to copy text to clipboard: %w", err)
	}

	return nil
}

// TransformSelectedText gets the selected text, transforms it, and replaces it
func TransformSelectedText(transformFunc func(string) (string, error)) error {
	// Save the original clipboard content
	originalClipboardContent, err := GetClipboardContent()
	if err != nil {
		return fmt.Errorf("failed to save original clipboard content: %w", err)
	}

	// Get the selected text
	text, err := GetSelectedText()
	if err != nil {
		return err
	}

	// Transform the text
	transformedText, err := transformFunc(text)
	if err != nil {
		return err
	}

	// Replace the selected text
	err = ReplaceSelectedText(transformedText)
	if err != nil {
		return err
	}

	// Restore the original clipboard content
	return SetClipboardContent(originalClipboardContent)
}
