package clipboard

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
	"unicode/utf8"
)

// Environment constants
const (
	EnvWayland = "wayland"
	EnvX11     = "x11"
)

// DetectEnvironment detects whether we're running in Wayland or X11
func DetectEnvironment() string {
	// Check if WAYLAND_DISPLAY is set
	cmd := exec.Command("sh", "-c", "echo $WAYLAND_DISPLAY")
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run()

	if strings.TrimSpace(out.String()) != "" {
		return EnvWayland
	}

	// Check if DISPLAY is set (X11)
	cmd = exec.Command("sh", "-c", "echo $DISPLAY")
	out.Reset()
	cmd.Stdout = &out
	_ = cmd.Run()

	if strings.TrimSpace(out.String()) != "" {
		return EnvX11
	}

	// Default to X11 if we can't determine
	return EnvX11
}

// GetSelectedText gets the currently selected text using wl-paste or xclip
func GetSelectedText() (string, error) {
	env := DetectEnvironment()

	if env == EnvWayland {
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
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return "", err
		}

		// Get the selected text using xclip
		cmd := exec.Command("xclip", "-o", "-selection", "primary")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			return "", fmt.Errorf("failed to get selected text: %w", err)
		}

		return out.String(), nil
	}
}

// ReplaceSelectedText replaces the currently selected text with the given text
func ReplaceSelectedText(text string) error {
	env := DetectEnvironment()

	if env == EnvWayland {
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
		// We'll use ydotool for this, which should work in most cases
		// Note: This might not work in all applications, and might require additional setup
		if err := checkYdotool(); err != nil {
			return err
		}
		cmd = exec.Command("ydotool", "key", "ctrl+v")
		err = cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to simulate paste: %w", err)
		}
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return err
		}

		// Copy the text to the clipboard
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to copy text to clipboard: %w", err)
		}

		// Simulate Ctrl+V to paste the text
		if err := checkXdotool(); err != nil {
			return err
		}
		cmd = exec.Command("xdotool", "key", "ctrl+v")
		err = cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to simulate paste: %w", err)
		}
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

// checkXdotool checks if xdotool is installed
func checkXdotool() error {
	_, err := exec.LookPath("xdotool")
	if err != nil {
		return fmt.Errorf("xdotool not found, please install xdotool: %w", err)
	}

	return nil
}

// checkXclip checks if xclip is installed
func checkXclip() error {
	_, err := exec.LookPath("xclip")
	if err != nil {
		return fmt.Errorf("xclip not found, please install xclip: %w", err)
	}

	return nil
}

// GetClipboardContent gets the current clipboard content
func GetClipboardContent() (string, error) {
	env := DetectEnvironment()

	if env == EnvWayland {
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
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return "", err
		}

		// Get the clipboard content using xclip
		cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			return "", fmt.Errorf("failed to get clipboard content: %w", err)
		}

		return out.String(), nil
	}
}

// GetClipboardBinaryContent gets the current clipboard content as binary data
func GetClipboardBinaryContent() ([]byte, error) {
	env := DetectEnvironment()

	if env == EnvWayland {
		// Check if wl-clipboard is installed
		if err := checkWlClipboard(); err != nil {
			return nil, err
		}

		// Get the clipboard content using wl-paste
		cmd := exec.Command("wl-paste", "--no-newline")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			return nil, fmt.Errorf("failed to get clipboard binary content: %w", err)
		}

		return out.Bytes(), nil
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return nil, err
		}

		// Get the clipboard content using xclip
		cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			return nil, fmt.Errorf("failed to get clipboard binary content: %w", err)
		}

		return out.Bytes(), nil
	}
}

// SetClipboardContent sets the clipboard content without pasting
func SetClipboardContent(text string) error {
	env := DetectEnvironment()

	if env == EnvWayland {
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
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return err
		}

		// Copy the text to the clipboard
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to copy text to clipboard: %w", err)
		}
	}

	return nil
}

// SetClipboardBinaryContent sets the clipboard content with binary data
func SetClipboardBinaryContent(data []byte) error {
	env := DetectEnvironment()

	if env == EnvWayland {
		// Check if wl-clipboard is installed
		if err := checkWlClipboard(); err != nil {
			return err
		}

		// Copy the binary data to the clipboard
		cmd := exec.Command("wl-copy")
		cmd.Stdin = bytes.NewReader(data)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to copy binary data to clipboard: %w", err)
		}
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return err
		}

		// Copy the binary data to the clipboard
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = bytes.NewReader(data)
		err := cmd.Run()
		if err != nil {
			return fmt.Errorf("failed to copy binary data to clipboard: %w", err)
		}
	}

	return nil
}

func IsClipboardEmpty() (bool, error) {
	env := DetectEnvironment()
	if env == EnvWayland {
		// Check if wl-clipboard is installed
		if err := checkWlClipboard(); err != nil {
			return false, err
		}

		// Try to get clipboard content
		cmd := exec.Command("wl-paste", "--list-types")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()

		// If there's an error or no output, the clipboard is empty
		if err != nil || strings.TrimSpace(out.String()) == "" {
			return true, nil
		}
		return false, nil
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return false, err
		}

		// Try to get clipboard content
		cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()

		// If there's an error or no output, the clipboard is empty
		if err != nil || strings.TrimSpace(out.String()) == "" {
			return true, nil
		}
		return false, nil
	}
}

// IsClipboardText checks if the clipboard contains text data
func IsClipboardText() (bool, error) {
	env := DetectEnvironment()

	if env == EnvWayland {
		// Check if wl-clipboard is installed
		if err := checkWlClipboard(); err != nil {
			return false, err
		}

		// Check the MIME type of the clipboard content
		cmd := exec.Command("wl-paste", "--list-types")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()
		if err != nil {
			return false, fmt.Errorf("failed to get clipboard MIME types: %w", err)
		}

		// Check if the output contains text MIME types
		output := out.String()
		return strings.Contains(output, "text/") || strings.Contains(output, "TEXT"), nil
	} else {
		// Check if xclip is installed
		if err := checkXclip(); err != nil {
			return false, err
		}

		// For X11, we'll try to get the clipboard content and check if it's valid UTF-8
		// This is a simplification, but should work for most cases
		cmd := exec.Command("xclip", "-selection", "clipboard", "-o")
		var out bytes.Buffer
		cmd.Stdout = &out
		err := cmd.Run()

		// If there's an error running xclip, the clipboard might be empty or contain non-text data
		if err != nil {
			return false, nil
		}

		// Check if the content is valid UTF-8
		return utf8.Valid(out.Bytes()), nil
	}
}

// TransformSelectedText gets the selected text, transforms it, and replaces it
func TransformSelectedText(transformFunc func(string) (string, error)) error {

	var originalTextContent string
	var originalBinaryContent []byte

	isEmpty, err := IsClipboardEmpty()
	// Check if the clipboard contains text

	if !isEmpty {
		isText, err := IsClipboardText()
		if err != nil {
			return fmt.Errorf("failed to determine clipboard content type: %w", err)
		}
		// Save the original clipboard content based on its type
		if isText {
			originalTextContent, err = GetClipboardContent()
			if err != nil {
				return fmt.Errorf("failed to save original text clipboard content: %w", err)
			}
		} else {
			originalBinaryContent, err = GetClipboardBinaryContent()
			if err != nil {
				return fmt.Errorf("failed to save original binary clipboard content: %w", err)
			}
		}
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

	// Restore the original clipboard content based on its type
	if originalTextContent != "" {
		return SetClipboardContent(originalTextContent)
	} else if originalBinaryContent != nil {
		return SetClipboardBinaryContent(originalBinaryContent)
	}
	return nil
}
