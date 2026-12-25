package install

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/manojsachwani/bearty/internal/theme"
)

// BearDefaults is Bear's preferences domain. Its Settings → Typography values
// override a theme's font, size and spacing, so a theme's font only shows up
// once these match. A plist path works too, which tests use.
var BearDefaults = "net.shinyfrog.bear"

// Pref is one typed preference value.
type Pref struct {
	Key     string `json:"key"`
	Type    string `json:"type"` // string, int or float
	Value   string `json:"value"`
	Missing bool   `json:"missing,omitempty"` // not set before bearty changed it
}

// typographyKeys are the Bear preferences bearty manages: Settings →
// Typography, plus the theme chosen for light and dark mode.
var typographyKeys = []struct{ key, typ string }{
	{"SFEditorFont", "string"},
	{"SFEditorHeadingsFont", "string"},
	{"SFEditorCodeFont", "string"},
	{"SFEditorFontSize", "int"},
	{"SFEditorLineHeightMultiplier", "float"},
	{"SFEditorLineWidthMultiplier", "int"},
	{"SFEditorParagraphSpacingMultiplier", "float"},
	{"SFEditorParagraphIndentMultiplier", "float"},
	// Which theme Bear uses in light and dark mode.
	{"SFAppThemeName", "string"},
	{"SFAppDarkThemeName", "string"},
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// TypographyPrefs are Bear's typography settings for a theme. Settings the
// theme doesn't set are left out; see WithOwnTypography.
func TypographyPrefs(o theme.Options) []Pref {
	lh := o.Type.LineHeight
	if lh == 0 {
		lh = theme.DefaultLineHeight
	}
	prefs := []Pref{
		{Key: "SFEditorFont", Type: "string", Value: o.Font.PostScript},
		{Key: "SFEditorHeadingsFont", Type: "string", Value: o.Font.Heading},
		{Key: "SFEditorCodeFont", Type: "string", Value: o.CodeResolved().Font},
		{Key: "SFEditorFontSize", Type: "int", Value: strconv.Itoa(o.Size)},
		{Key: "SFEditorLineHeightMultiplier", Type: "float", Value: num(lh)},
	}
	if o.Type.LineWidth != 0 {
		prefs = append(prefs, Pref{Key: "SFEditorLineWidthMultiplier", Type: "int", Value: strconv.Itoa(int(o.Type.LineWidth))})
	}
	if o.Type.ParagraphSpacing != 0 {
		prefs = append(prefs, Pref{Key: "SFEditorParagraphSpacingMultiplier", Type: "float", Value: num(o.Type.ParagraphSpacing)})
	}
	if o.Type.ParagraphIndent != 0 {
		prefs = append(prefs, Pref{Key: "SFEditorParagraphIndentMultiplier", Type: "float", Value: num(o.Type.ParagraphIndent)})
	}
	return prefs
}

// ReadTypography reads Bear's current typography settings.
func ReadTypography() []Pref {
	var prefs []Pref
	for _, k := range typographyKeys {
		out, err := exec.Command("defaults", "read", BearDefaults, k.key).Output()
		p := Pref{Key: k.key, Type: k.typ, Value: strings.TrimSpace(string(out))}
		if err != nil {
			p.Value, p.Missing = "", true
		}
		prefs = append(prefs, p)
	}
	return prefs
}

// BackupTypography saves Bear's current settings to path, once: a later
// install keeps what was saved first, so the backup always holds the user's
// own settings. Keys added to bearty since that backup are added to it.
func BackupTypography(path string) (created bool, err error) {
	current := ReadTypography()
	prefs := current
	if b, err := os.ReadFile(path); err == nil {
		var saved []Pref
		if err := json.Unmarshal(b, &saved); err != nil {
			return false, fmt.Errorf("read %s: %w", path, err)
		}
		have := map[string]bool{}
		for _, p := range saved {
			have[p.Key] = true
		}
		missing := false
		for _, p := range current {
			if !have[p.Key] {
				saved = append(saved, p)
				missing = true
			}
		}
		if !missing {
			return false, nil
		}
		prefs = saved
	}
	b, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, append(b, '\n'), 0o644)
}

// ApplyTypography writes the settings to Bear, clearing ones marked missing.
func ApplyTypography(prefs []Pref) error {
	for _, p := range prefs {
		if err := writePref(p); err != nil {
			return err
		}
	}
	return nil
}

// WithOwnTypography adds the typography settings missing from prefs, with the
// user's own values from the backup at path. Without this, spacing set by one
// theme would carry over to the next.
func WithOwnTypography(prefs []Pref, path string) ([]Pref, error) {
	saved, err := readPrefs(path)
	if err != nil {
		return nil, err
	}
	set := map[string]bool{"SFAppThemeName": true, "SFAppDarkThemeName": true} // not typography
	for _, p := range prefs {
		set[p.Key] = true
	}
	for _, p := range saved {
		if !set[p.Key] {
			prefs = append(prefs, p)
		}
	}
	return prefs, nil
}

func readPrefs(path string) ([]Pref, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var prefs []Pref
	if err := json.Unmarshal(b, &prefs); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return prefs, nil
}

// RestoreTypography puts back the settings saved by BackupTypography and
// removes the backup.
func RestoreTypography(path string) error {
	prefs, err := readPrefs(path)
	if err != nil {
		return err
	}
	if err := ApplyTypography(prefs); err != nil {
		return err
	}
	return os.Remove(path)
}

func writePref(p Pref) error {
	if p.Missing {
		exec.Command("defaults", "delete", BearDefaults, p.Key).Run() // absent already is fine
		return nil
	}
	flag := map[string]string{"string": "-string", "int": "-int", "float": "-float"}[p.Type]
	if flag == "" {
		return fmt.Errorf("unknown type %q for %s", p.Type, p.Key)
	}
	if out, err := exec.Command("defaults", "write", BearDefaults, p.Key, flag, p.Value).CombinedOutput(); err != nil {
		return fmt.Errorf("set Bear's %s: %v: %s", p.Key, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// SelectThemes makes Bear use light in light mode and dark in dark mode.
func SelectThemes(light, dark string) error {
	if err := writePref(Pref{Key: "SFAppThemeName", Type: "string", Value: light}); err != nil {
		return err
	}
	return writePref(Pref{Key: "SFAppDarkThemeName", Type: "string", Value: dark})
}
