package clipboard

import (
	"bytes"
	"fmt"
	"niceify/pkg/debug"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode/utf8"
)

// Environment constants
const (
	EnvWayland = "wayland"
	EnvX11     = "x11"
)

// Selection constants
const (
	selectionPrimary   = "primary"
	selectionClipboard = "clipboard"
)

// DetectEnvironment detects whether we're running in Wayland or X11
func DetectEnvironment() string {
	// Check if WAYLAND_DISPLAY is set
	cmd := exec.Command("sh", "-c", "echo $WAYLAND_DISPLAY")
	var out bytes.Buffer
	cmd.Stdout = &out
	_ = cmd.Run()

	if strings.TrimSpace(out.String()) != "" {
		debug.Logf("DetectEnvironment: WAYLAND_DISPLAY=%q, detected wayland", strings.TrimSpace(out.String()))
		return EnvWayland
	}

	// Check if DISPLAY is set (X11)
	cmd = exec.Command("sh", "-c", "echo $DISPLAY")
	out.Reset()
	cmd.Stdout = &out
	_ = cmd.Run()

	if strings.TrimSpace(out.String()) != "" {
		debug.Logf("DetectEnvironment: DISPLAY=%q, detected x11", strings.TrimSpace(out.String()))
		return EnvX11
	}

	// Default to X11 if we can't determine
	debug.Logf("DetectEnvironment: neither WAYLAND_DISPLAY nor DISPLAY set, defaulting to x11")
	return EnvX11
}

// readSelection reads the given X11/Wayland selection ("primary" or "clipboard"),
// using wl-paste on Wayland (xclip only understands X11 selections, so it can't
// see selections made in native Wayland clients) and xclip on X11.
func readSelection(selection string) ([]byte, error) {
	env := DetectEnvironment()

	var cmd *exec.Cmd
	if env == EnvWayland {
		if err := checkWlClipboard(); err != nil {
			return nil, err
		}
		args := []string{"--no-newline"}
		if selection == selectionPrimary {
			args = append(args, "--primary")
		}
		cmd = exec.Command("wl-paste", args...)
	} else {
		if err := checkXclip(); err != nil {
			return nil, err
		}
		cmd = exec.Command("xclip", "-o", "-selection", selection)
	}

	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err != nil {
		debug.Logf("readSelection(%s): %v failed: %v, stderr=%q", selection, cmd.Args, err, stderr.String())
		return nil, err
	}

	debug.Logf("readSelection(%s): got %d bytes via %v", selection, out.Len(), cmd.Args)
	return out.Bytes(), nil
}

// writeSelection writes data to the given X11/Wayland selection ("primary" or
// "clipboard"), using wl-copy on Wayland and xclip on X11.
func writeSelection(selection string, data []byte) error {
	env := DetectEnvironment()

	var cmd *exec.Cmd
	if env == EnvWayland {
		if err := checkWlClipboard(); err != nil {
			return err
		}
		var args []string
		if selection == selectionPrimary {
			args = append(args, "--primary")
		}
		cmd = exec.Command("wl-copy", args...)
	} else {
		if err := checkXclip(); err != nil {
			return err
		}
		cmd = exec.Command("xclip", "-selection", selection)
	}

	cmd.Stdin = bytes.NewReader(data)
	// Deliberately not capturing stderr here: both xclip and wl-copy fork a
	// background process to keep serving the selection after the invoking
	// process exits (Wayland/X11 have no persistent clipboard daemon by
	// default). That background process inherits any pipe we set up for
	// Stdout/Stderr and keeps it open, so cmd.Run() would block until some
	// other client takes ownership of the selection - often tens of seconds
	// later, or never. Only Stdin, which the child closes on exit, is safe here.
	err := cmd.Run()
	if err != nil {
		debug.Logf("writeSelection(%s): %v failed: %v", selection, cmd.Args, err)
		return err
	}

	debug.Logf("writeSelection(%s): wrote %d bytes via %v", selection, len(data), cmd.Args)
	return nil
}

// GetSelectedText gets the currently selected (highlighted) text. It prefers
// the primary selection (mouse-drag highlight), but falls back to the
// clipboard when the primary selection is empty - e.g. the user copied text
// with Ctrl+C instead of just highlighting it, which on Wayland does not
// populate the primary selection.
func GetSelectedText() (string, error) {
	data, err := readSelection(selectionPrimary)
	if err != nil {
		return "", fmt.Errorf("failed to get selected text: %w", err)
	}
	if len(data) == 0 {
		debug.Logf("GetSelectedText: primary selection empty, falling back to clipboard")
		clipData, clipErr := readSelection(selectionClipboard)
		if clipErr == nil && len(clipData) > 0 {
			data = clipData
		}
	}
	return string(data), nil
}

// ReplaceSelectedText replaces the currently selected text with the given text
func ReplaceSelectedText(text string) error {
	// Copy the text to the clipboard
	if err := writeSelection(selectionClipboard, []byte(text)); err != nil {
		return fmt.Errorf("failed to copy text to clipboard: %w", err)
	}

	env := DetectEnvironment()
	debug.Logf("ReplaceSelectedText: environment=%s", env)

	if env == EnvWayland && os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") != "" {
		// On Hyprland, ask the compositor to deliver Ctrl+V straight to the
		// focused window. Going through ydotool's separate virtual keyboard
		// races with the still-held hotkey modifiers (and IME grabs like
		// fcitx5): Hyprland occasionally drops the synthetic V release, so the
		// client keeps auto-repeating "v" and treats Ctrl/V as stuck until its
		// keyboard focus changes. code:55 is the V key position, so this also
		// works in non-Latin layouts.
		err := pasteViaHyprland()
		if err == nil {
			waitForPasteRequest()
			return nil
		}
		debug.Logf("ReplaceSelectedText: Hyprland paste failed, falling back to ydotool: %v", err)
	}

	if env == EnvWayland {
		// Simulate Ctrl+V to paste the text
		// This is a bit tricky in Wayland, as there's no direct way to simulate key presses
		// We'll use ydotool for this, which should work in most cases
		// Note: This might not work in all applications, and might require additional setup
		if err := checkYdotool(); err != nil {
			debug.Logf("ReplaceSelectedText: ydotool not found: %v", err)
			return err
		}
		// ydotool's "key" command does not understand xdotool-style symbolic
		// names like "ctrl+v" - it only accepts raw Linux keycodes as
		// <keycode>:<pressed> pairs, and silently no-ops on anything else.
		// KEY_LEFTCTRL=29, KEY_V=47 (see /usr/include/linux/input-event-codes.h).
		cmd := exec.Command("ydotool", "key", "29:1", "47:1", "47:0", "29:0")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		debug.Logf("ReplaceSelectedText: ran `ydotool key 29:1 47:1 47:0 29:0`, err=%v, stderr=%q", err, stderr.String())
		if err != nil {
			return fmt.Errorf("failed to simulate paste: %w", err)
		}
		// Send the releases again in case the compositor dropped them, which
		// would otherwise leave "v" auto-repeating in the focused window.
		_ = exec.Command("ydotool", "key", "47:0", "29:0").Run()
	} else {
		// Simulate Ctrl+V to paste the text
		if err := checkXdotool(); err != nil {
			debug.Logf("ReplaceSelectedText: xdotool not found: %v", err)
			return err
		}
		cmd := exec.Command("xdotool", "key", "ctrl+v")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		debug.Logf("ReplaceSelectedText: ran `xdotool key ctrl+v`, err=%v, stderr=%q", err, stderr.String())
		if err != nil {
			return fmt.Errorf("failed to simulate paste: %w", err)
		}
	}

	waitForPasteRequest()

	return nil
}

// pasteViaHyprland sends Ctrl+V to the focused window via Hyprland's
// send_shortcut dispatcher. hyprctl eval exits non-zero if the Lua fails.
func pasteViaHyprland() error {
	if _, err := exec.LookPath("hyprctl"); err != nil {
		return err
	}
	cmd := exec.Command("hyprctl", "eval", `hl.dispatch(hl.dsp.send_shortcut({ mods = "CTRL", key = "code:55" }))`)
	out, err := cmd.CombinedOutput()
	debug.Logf("pasteViaHyprland: ran %v, err=%v, output=%q", cmd.Args, err, string(out))
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// waitForPasteRequest gives the paste target time to fetch the clipboard. The
// keypress is delivered asynchronously: the application still has to request
// the clipboard contents from its owner and receive them before the paste is
// visible. Without this wait, the caller's clipboard restore step can overwrite
// the clipboard before that request happens, pasting the old content instead.
func waitForPasteRequest() {
	time.Sleep(300 * time.Millisecond)
}

// checkYdotool checks if ydotool is installed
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

// checkWlClipboard checks if wl-copy and wl-paste (wl-clipboard) are installed
func checkWlClipboard() error {
	if _, err := exec.LookPath("wl-copy"); err != nil {
		return fmt.Errorf("wl-copy not found, please install wl-clipboard: %w", err)
	}
	if _, err := exec.LookPath("wl-paste"); err != nil {
		return fmt.Errorf("wl-paste not found, please install wl-clipboard: %w", err)
	}

	return nil
}

// GetClipboardContent gets the current clipboard content
func GetClipboardContent() (string, error) {
	data, err := readSelection(selectionClipboard)
	if err != nil {
		return "", fmt.Errorf("failed to get clipboard content: %w", err)
	}
	return string(data), nil
}

// GetClipboardBinaryContent gets the current clipboard content as binary data
func GetClipboardBinaryContent() ([]byte, error) {
	data, err := readSelection(selectionClipboard)
	if err != nil {
		return nil, fmt.Errorf("failed to get clipboard binary content: %w", err)
	}
	return data, nil
}

// SetClipboardContent sets the clipboard content without pasting
func SetClipboardContent(text string) error {
	if err := writeSelection(selectionClipboard, []byte(text)); err != nil {
		return fmt.Errorf("failed to copy text to clipboard: %w", err)
	}
	return nil
}

// SetClipboardBinaryContent sets the clipboard content with binary data
func SetClipboardBinaryContent(data []byte) error {
	if err := writeSelection(selectionClipboard, data); err != nil {
		return fmt.Errorf("failed to copy binary data to clipboard: %w", err)
	}
	return nil
}

func IsClipboardEmpty() (bool, error) {
	// Try to get clipboard content; both xclip and wl-paste return a non-zero
	// exit code when the clipboard is empty/unset, which readSelection surfaces as an error.
	data, err := readSelection(selectionClipboard)
	if err != nil || strings.TrimSpace(string(data)) == "" {
		return true, nil
	}
	return false, nil
}

// IsClipboardText checks if the clipboard contains text data
func IsClipboardText() (bool, error) {
	// This is a simplification, but should work for most cases: try to read the
	// clipboard and check if the content is valid UTF-8.
	data, err := readSelection(selectionClipboard)

	// If there's an error reading the clipboard, it might be empty or contain non-text data
	if err != nil {
		return false, nil
	}

	return utf8.Valid(data), nil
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
