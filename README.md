# Niceify CLI

A command-line application for text transformation in Ubuntu with Wayland and X11 support.

## Features

- Transform selected text (currently supports uppercase transformation)
- Configure OpenAI API key for future AI-powered transformations
- Create, read, update, and delete transformation presets
- System notifications for command execution status

## Requirements

- Go 1.24 or later
- Ubuntu with Wayland or X11

### For Wayland
- wl-clipboard (`sudo apt install wl-clipboard`)
- ydotool (`sudo apt install ydotool`)

### For X11
- xclip (`sudo apt install xclip`)
- xdotool (`sudo apt install xdotool`)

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
   niceify --trigger
   ```

4. Additional configuration:

   ### For Wayland
   Due to Wayland's security restrictions, additional configuration of ydotool is required:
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

   ### For X11
   No additional configuration is typically required for X11. The xclip and xdotool utilities should work out of the box after installation.

## Usage

### Configure OpenAI API Key

To set up your OpenAI API key for AI-powered transformations:

```
niceify --config
```

Follow the prompts to enter your API key.

### Manage Presets

#### Add a Preset

```
niceify --add-preset
```

Follow the prompts to enter the preset name and content.

#### List Presets

```
niceify --list-presets
```

#### Set Active Presets

```
niceify --set-active-preset "preset-name"
```

#### Edit a Preset

```
niceify --edit-preset "preset-name"
```

Follow the prompts to update the preset content.

#### Delete a Preset

```
niceify --delete-preset "preset-name"
```
