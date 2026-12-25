// Package install puts generated themes and fonts into Bear.app.
//
// Bear has no theme import, so a theme replaces one of the built-in slots.
// Everything inside /Applications/Bear.app needs sudo, and a Bear update puts
// the original files back.
package install

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

// BearApp is where Bear is installed.
var BearApp = "/Applications/Bear.app"

// ThemesDir holds Bear's built-in .theme files.
func ThemesDir() string {
	return filepath.Join(BearApp, "Contents/Frameworks/BearCore.framework/Versions/A/Resources")
}

// FontsDir is loaded by Bear at launch (ATSApplicationFontsPath = ".").
func FontsDir() string { return filepath.Join(BearApp, "Contents/Resources") }

// Slots lists the built-in theme names that can be replaced.
func Slots() ([]string, error) {
	paths, err := filepath.Glob(filepath.Join(ThemesDir(), "*.theme"))
	if err != nil {
		return nil, err
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no themes found in %s; is Bear installed?", ThemesDir())
	}
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = strings.TrimSuffix(filepath.Base(p), ".theme")
	}
	sort.Strings(names)
	return names, nil
}

// AddedFonts lists fonts bearty downloaded that are now inside Bear.app.
// Everything bearty downloads is cached, so the cache is the record.
func AddedFonts() []string {
	dir, err := CacheDir()
	if err != nil {
		return nil
	}
	entries, _ := os.ReadDir(dir)
	var out []string
	for _, e := range entries {
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".otf", ".ttf", ".ttc":
			if _, err := os.Stat(filepath.Join(FontsDir(), e.Name())); err == nil {
				out = append(out, e.Name())
			}
		}
	}
	return out
}

// RemoveFonts deletes fonts bearty copied into Bear.
func RemoveFonts(files []string) error {
	if len(files) == 0 {
		return nil
	}
	args := []string{"rm", "-f"}
	for _, f := range files {
		args = append(args, filepath.Join(FontsDir(), filepath.Base(f)))
	}
	return sudo(args...)
}

// Theme replaces the slot's theme file with data.
func Theme(slot string, data []byte) error {
	tmp, err := os.CreateTemp("", "bearty-*.theme")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return sudoCopy(tmp.Name(), filepath.Join(ThemesDir(), slot+".theme"))
}

// Font copies an .otf into Bear's fonts folder unless an identical copy is there.
func Font(src string) (copied bool, err error) {
	dst := filepath.Join(FontsDir(), filepath.Base(src))
	want, err := os.ReadFile(src)
	if err != nil {
		return false, err
	}
	if have, err := os.ReadFile(dst); err == nil && bytes.Equal(have, want) {
		return false, nil
	}
	return true, sudoCopy(src, dst)
}

// BearRunning reports whether Bear is open.
func BearRunning() bool {
	return exec.Command("pgrep", "-x", "Bear").Run() == nil
}

func sudoCopy(src, dst string) error {
	if err := sudo("cp", src, dst); err != nil {
		return fmt.Errorf("copy to %s: %w", dst, err)
	}
	return nil
}

// Authorize asks for the user's password now, so a wrong one stops bearty
// before it quits Bear. sudo remembers it for the copies that follow.
func Authorize() error {
	if err := sudo("-v"); err != nil {
		return fmt.Errorf("bearty needs your password to change Bear: %w", err)
	}
	return nil
}

// sudo runs a command as root. macOS can stop even root from changing
// another app, so that failure says which setting allows it.
func sudo(args ...string) error {
	var errOut bytes.Buffer
	cmd := exec.Command("sudo", args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, io.MultiWriter(os.Stderr, &errOut)
	err := cmd.Run()
	if err != nil && strings.Contains(errOut.String(), "Operation not permitted") {
		return fmt.Errorf("%w; macOS blocked the change. Allow your terminal in System Settings → Privacy & Security → App Management, then try again", err)
	}
	return err
}
