package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/manojsachwani/bearty/internal/fonts"
	"github.com/manojsachwani/bearty/internal/install"
	"github.com/manojsachwani/bearty/internal/library"
	"github.com/manojsachwani/bearty/internal/theme"
)

// fakeMac points bearty at a made-up Bear.app and home folder, and puts
// stand-ins for sudo, pgrep, osascript and open first on PATH. Bear counts as
// running while the returned file exists.
func fakeMac(t *testing.T) (running string) {
	t.Helper()
	home, bin := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", "")
	oldApp, oldDefaults := install.BearApp, install.BearDefaults
	install.BearApp = filepath.Join(home, "Bear.app")
	install.BearDefaults = filepath.Join(home, "bear.plist")
	t.Cleanup(func() { install.BearApp, install.BearDefaults = oldApp, oldDefaults })
	os.MkdirAll(install.ThemesDir(), 0o755)
	os.MkdirAll(install.FontsDir(), 0o755)
	bearUpdate(t)

	running = filepath.Join(home, "bear-is-running")
	for name, script := range map[string]string{
		"sudo":      `[ "$1" = -v ] && exit 0; [ -e "$HOME/copy-fails" ] && { echo "cp: Operation not permitted" >&2; exit 1; }; exec "$@"`,
		"pgrep":     `[ -e "$HOME/bear-is-running" ]`,
		"osascript": `rm "$HOME/bear-is-running"`,
		"open":      `touch "$HOME/bear-is-running"`,
	} {
		os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755)
	}
	t.Setenv("PATH", bin+":"+os.Getenv("PATH"))
	return running
}

// bearUpdate puts Bear's own themes back.
func bearUpdate(t *testing.T) {
	t.Helper()
	for _, s := range []string{"Notes", "Dark Notes", "Nord"} {
		if err := os.WriteFile(filepath.Join(install.ThemesDir(), s+".theme"), []byte(`{"bear":"`+s+`"}`), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func slotHolds(slot string) string {
	b, _ := os.ReadFile(filepath.Join(install.ThemesDir(), slot+".theme"))
	return string(b)
}

func sample(name, slot string) library.Saved {
	return library.Saved{Name: name, Paper: "#F9F9F9", Ink: "#2F2F2F", Font: "Menlo-Regular", Size: 17, Slot: slot}
}

func setting(key string) string {
	out, _ := exec.Command("defaults", "read", install.BearDefaults, key).Output()
	return strings.TrimSpace(string(out))
}

func TestReapplyRestoresEveryTheme(t *testing.T) {
	fakeMac(t)
	one, two := sample("One", "Notes"), sample("Two", "Nord")
	two.Ink = "#334264"
	for _, s := range []library.Saved{one, two} {
		if err := apply(request{Entry: s, Install: true, SetTypography: true}, nil); err != nil {
			t.Fatal(err)
		}
	}
	first, second := slotHolds("Notes"), slotHolds("Nord")
	bearUpdate(t)
	if got := undoneNames(install.LoadRecord(installedPath())); got != "Two and 1 more" {
		t.Errorf("undone = %q", got)
	}
	if err := reapply(false); err != nil {
		t.Fatal(err)
	}
	if slotHolds("Notes") != first || slotHolds("Nord") != second {
		t.Error("reapply should put both themes back")
	}
	if undoneNames(install.LoadRecord(installedPath())) != "" {
		t.Error("nothing should be left to re-apply")
	}
}

func TestUseUpdatesRecordAndClearsSpacing(t *testing.T) {
	fakeMac(t)
	install.ApplyTypography([]install.Pref{{Key: "SFEditorLineWidthMultiplier", Type: "int", Value: "80"}}) // the user's own
	plain, tight := sample("Plain", "Notes"), sample("Tight", "Nord")
	tight.Type = theme.Typography{LineWidth: 48, ParagraphIndent: 0.6}
	for _, s := range []library.Saved{plain, tight} {
		if err := apply(request{Entry: s, Install: true, SetTypography: true}, nil); err != nil {
			t.Fatal(err)
		}
	}
	if setting("SFEditorLineWidthMultiplier") != "48" || setting("SFEditorParagraphIndentMultiplier") != "0.6" {
		t.Fatal("Tight's spacing wasn't applied")
	}
	saved, _ := findSaved("Plain")
	have := []fonts.Face{{Family: "Menlo", Style: "Regular", PostScript: "Menlo-Regular"}}
	bear := filepath.Join(install.ThemesDir(), "Notes.theme")
	before, _ := os.Stat(bear)
	if err := useTheme(saved, have, false); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.Stat(bear); !after.ModTime().Equal(before.ModTime()) {
		t.Error("switching to a theme Bear already has shouldn't copy it again")
	}
	if got := setting("SFEditorLineWidthMultiplier"); got != "80" {
		t.Errorf("line width = %q, want the user's own 80", got)
	}
	if got := setting("SFEditorParagraphIndentMultiplier"); got != "" {
		t.Errorf("indent = %q, want it unset again", got)
	}
	if got := setting("SFAppThemeName"); got != "Notes" {
		t.Errorf("selected theme = %q", got)
	}
	rec := install.LoadRecord(installedPath())
	if rec.Theme != "Plain" || len(rec.All()) != 2 {
		t.Errorf("record = %+v", rec)
	}
}

func TestFailedInstallReopensBear(t *testing.T) {
	running := fakeMac(t)
	os.WriteFile(running, nil, 0o644)
	os.WriteFile(filepath.Join(os.Getenv("HOME"), "copy-fails"), nil, 0o644)

	err := apply(request{Entry: sample("One", "Notes"), Install: true, Restart: true}, nil)
	if err == nil || !strings.Contains(err.Error(), "App Management") {
		t.Errorf("err = %v, want a hint about App Management", err)
	}
	if !install.BearRunning() {
		t.Error("Bear was left closed")
	}
	if s, ok := findSaved("One"); !ok || s.Slot != "" {
		t.Errorf("theme should be saved but not marked installed: %+v", s)
	}
}
