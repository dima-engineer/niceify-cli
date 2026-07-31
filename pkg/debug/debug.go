package debug

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

var logger *log.Logger

// Enable turns on debug logging to the given file path, creating parent
// directories as needed. It returns a close function that must be called
// once logging is no longer needed.
func Enable(path string) (func(), error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("failed to create debug log directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open debug log file: %w", err)
	}

	logger = log.New(f, "", log.LstdFlags|log.Lmicroseconds)
	logger.Printf("=== niceify debug session started ===")

	return func() { _ = f.Close() }, nil
}

// Logf writes a formatted line to the debug log. It is a no-op if debug
// logging has not been enabled via Enable.
func Logf(format string, args ...any) {
	if logger == nil {
		return
	}
	logger.Printf(format, args...)
}
