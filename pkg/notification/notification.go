package notification

import (
	"github.com/gen2brain/beeep"
)

// Notify sends a system notification with the given title and message
func Notify(title, message string) error {
	return beeep.Notify(title, message, "")
}

// NotifyWithIcon sends a system notification with the given title, message, and icon
func NotifyWithIcon(title, message, iconPath string) error {
	return beeep.Notify(title, message, iconPath)
}