// Package notice tells the user when a Bear update has removed their themes.
//
// A LaunchAgent runs `bearty check --notify` at login and every hour. It only
// reads files; putting themes back needs a password, so that stays with
// `bearty reapply`.
package notice

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Label identifies the LaunchAgent to macOS.
const Label = "com.manojsachwani.bearty"

const everySeconds = 3600

// AgentPath is where the LaunchAgent lives.
func AgentPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Library", "LaunchAgents", Label+".plist"), nil
}

// Enabled reports whether the notice is turned on.
func Enabled() bool {
	path, err := AgentPath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// Enable installs and starts the LaunchAgent. program is the bearty to run;
// it should be a path that survives upgrades, such as Homebrew's symlink.
func Enable(program string) error {
	path, err := AgentPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, agent(program, os.Getenv("XDG_CONFIG_HOME")), 0o644); err != nil {
		return err
	}
	launchctl("bootout", domain()+"/"+Label) // not running yet is fine
	if err := launchctl("bootstrap", domain(), path); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}

// Disable stops and removes the LaunchAgent.
func Disable() error {
	path, err := AgentPath()
	if err != nil {
		return err
	}
	launchctl("bootout", domain()+"/"+Label) // already stopped is fine
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func domain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

func launchctl(args ...string) error {
	if out, err := exec.Command("launchctl", args...).CombinedOutput(); err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

func agent(program, configHome string) []byte {
	esc := func(s string) string {
		var b bytes.Buffer
		xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	env := ""
	if configHome != "" { // launchd doesn't pass on the shell's settings
		env = "\t<key>EnvironmentVariables</key>\n\t<dict>\n\t\t<key>XDG_CONFIG_HOME</key>\n\t\t<string>" + esc(configHome) + "</string>\n\t</dict>\n"
	}
	return []byte(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + Label + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + esc(program) + `</string>
		<string>check</string>
		<string>--notify</string>
	</array>
` + env + `	<key>RunAtLoad</key>
	<true/>
	<key>StartInterval</key>
	<integer>` + strconv.Itoa(everySeconds) + `</integer>
	<key>ProcessType</key>
	<string>Background</string>
</dict>
</plist>
`)
}

// Show posts a macOS notification. The text is passed as arguments, so a
// theme's name can't run as a script.
func Show(title, body string) error {
	out, err := exec.Command("osascript",
		"-e", "on run argv",
		"-e", "display notification (item 2 of argv) with title (item 1 of argv)",
		"-e", "end run", title, body).CombinedOutput()
	if err != nil {
		return fmt.Errorf("show notification: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Once reports whether key is new since the last call with this file, so the
// same update is announced only once. An empty key forgets the last one.
func Once(path, key string) (bool, error) {
	if key == "" {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return false, err
		}
		return false, nil
	}
	if b, err := os.ReadFile(path); err == nil && string(b) == key {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(key), 0o644)
}
