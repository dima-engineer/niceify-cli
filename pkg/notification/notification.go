package notification

import (
	"github.com/gen2brain/beeep"
)

// Notify sends a system notification with the given title and message
func Notify(title, message string) error {
	return beeep.Notify(title, message, "")
}
