# Niceify CLI

A command-line application for text transformation on Linux (Ubuntu, CachyOS/Arch, etc.) with Wayland and X11 support.

## Features

- Transform selected text (currently supports uppercase transformation)
- Configure OpenAI API key for future AI-powered transformations
- Create, read, update, and delete transformation instructions
- System notifications for command execution status

## Requirements

- Go 1.24 or later
- Linux with Wayland or X11 (tested on Ubuntu and CachyOS/Arch)

### For Wayland
- wl-clipboard (`wl-copy`/`wl-paste`)

  `xclip` only understands X11 selections, so it can't see text selected in native Wayland clients.
  `wl-clipboard` is the Wayland-native equivalent used for all clipboard reads/writes.

  Ubuntu/Debian: `sudo apt install wl-clipboard`

  CachyOS/Arch: `sudo pacman -S wl-clipboard`

- ydotool

  Ubuntu/Debian: `sudo apt install ydotool`

  CachyOS/Arch: `sudo pacman -S ydotool`

### For X11
- xclip

  Ubuntu/Debian: `sudo apt install xclip`

  CachyOS/Arch: `sudo pacman -S xclip`

- xdotool

  Ubuntu/Debian: `sudo apt install xdotool`

  CachyOS/Arch: `sudo pacman -S xdotool`

## Installation

1. Clone the repository:
   ```
   git clone https://github.com/yourusername/niceify-cli.git
   cd niceify-cli
   ```

2. Build the application:
   ```
   make build_app
   ```

3. Add a custom hotkey in the system configs that will run the following command:
   ```
   niceify trigger
   ```

4. Additional configuration:

   ### For Wayland
   Due to Wayland's security restrictions, additional configuration of ydotool is required. Note that Wayland
   has no concept of synthesizing global keystrokes at all, so ydotool works around this by writing directly to
   `/dev/uinput`. This works on any compositor (including KWin/Plasma), unlike alternatives such as `wtype`,
   which only work on wlroots-based compositors (Sway, Hyprland, etc).

   Create a file:
   ```shell
   sudo nano /etc/udev/rules.d/99-ydotool.rules
   ```
   Add:
   ```shell
   KERNEL=="uinput", MODE="0660", GROUP="input"
   ```
   Then add your user to the input group:
   ```shell
   sudo usermod -aG input $USER
   ```
   Then reload udev and reboot:
   ```shell
   sudo udevadm control --reload-rules
   reboot
   ```
   After reboot, you should be able to run ydotool without sudo.

   **CachyOS/Arch — additional step:**

   The `ydotool` package on Arch/CachyOS (the ReimuNotMoe rewrite, v1.x) uses a client/server model: the
   `ydotool` command talks to a `ydotoold` daemon over a Unix socket instead of accessing `/dev/uinput`
   directly, so on top of the udev rule and group membership above, you also need to enable the daemon as a
   user service (no sudo):
   ```shell
   systemctl --user enable --now ydotool.service
   ```
   Without this service running, `ydotool key ...` will fail to connect to its socket.

   ### For X11
   No additional configuration is typically required for X11. The xclip and xdotool utilities should work out of the box after installation.

   ### Notifications
   Niceify sends desktop notifications via D-Bus (`org.freedesktop.Notifications`), so it needs a running
   notification daemon. Full desktop environments (GNOME, KDE Plasma, etc.) already provide one, so no extra
   setup is needed. If you're running a minimal window manager (e.g. a bare Hyprland or Sway setup), install a
   standalone notification daemon such as `mako` (Wayland) or `dunst`.

## Usage

### Configure OpenAI API Key

To set up your OpenAI API key for AI-powered transformations:

```
niceify configure
```

Follow the prompts to enter your API key.

### Manage Instructions

#### Add an instruction

```
niceify instructions add
```

For more info run
```shell
niceify help
```
