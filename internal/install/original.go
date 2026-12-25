package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/manojsachwani/bearty/internal/library"
)

// ErrNoOriginal means a slot already holds a custom theme and there is no
// copy of Bear's own one to go back to.
var ErrNoOriginal = errors.New("no copy of Bear's original theme")

// signedHashes reads the SHA-256 of every theme Bear shipped from its code
// signature. bearty never changes the signature, so it tells Bear's own
// files from replaced ones, whichever version of Bear is installed. It's
// empty when the signature can't be read.
func signedHashes() map[string][]byte {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(ThemesDir()), "_CodeSignature", "CodeResources"))
	if err != nil {
		return nil
	}
	root, _ := parsePlist(b).(map[string]any)
	files, _ := root["files2"].(map[string]any)
	out := map[string][]byte{}
	for name, v := range files {
		slot, ok := strings.CutSuffix(strings.TrimPrefix(name, "Resources/"), ".theme")
		if entry, isDict := v.(map[string]any); ok && isDict {
			if h, ok := entry["hash2"].([]byte); ok {
				out[slot] = h
			}
		}
	}
	return out
}

// parsePlist reads the dicts, strings and data of an XML property list.
// Other values come back as nil.
func parsePlist(b []byte) any {
	d := xml.NewDecoder(bytes.NewReader(b))
	var value func(xml.StartElement) any
	value = func(start xml.StartElement) any {
		switch start.Name.Local {
		case "dict":
			m, key := map[string]any{}, ""
			for {
				tok, err := d.Token()
				if err != nil {
					return m
				}
				switch t := tok.(type) {
				case xml.StartElement:
					if t.Name.Local == "key" {
						key = ""
						d.DecodeElement(&key, &t)
						continue
					}
					m[key] = value(t)
				case xml.EndElement:
					return m
				}
			}
		case "string", "data":
			var s string
			d.DecodeElement(&s, &start)
			if start.Name.Local == "string" {
				return s
			}
			raw, _ := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(s), ""))
			return raw
		}
		d.Skip()
		return nil
	}
	for {
		tok, err := d.Token()
		if err != nil {
			return nil
		}
		if t, ok := tok.(xml.StartElement); ok && t.Name.Local != "plist" {
			return value(t)
		}
	}
}

type origin int

const (
	originUnknown origin = iota // no signature to check against
	originBear                  // the file Bear shipped
	originCustom                // something else, such as a bearty theme
)

// originOf says whose theme data is, for a slot of the installed Bear.
func originOf(slot string, data []byte) origin {
	want, ok := signedHashes()[slot]
	if !ok {
		return originUnknown
	}
	if got := sha256.Sum256(data); bytes.Equal(got[:], want) {
		return originBear
	}
	return originCustom
}

// BackupPath is where Bear's original theme for a slot is kept.
func BackupPath(slot string) (string, error) {
	dir, err := library.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "originals", slot+".theme"), nil
}

// oldBackupPath is where bearty kept originals up to 0.1.4.
func oldBackupPath(slot string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Downloads", slot+".original.theme"), nil
}

// readBackup returns the slot's saved original, from either place.
func readBackup(slot string) ([]byte, error) {
	for _, where := range []func(string) (string, error){BackupPath, oldBackupPath} {
		if p, err := where(slot); err == nil {
			// 0.1.4 could save its own theme as the original; skip those.
			if b, err := os.ReadFile(p); err == nil && !writtenByBearty(slot, b) {
				return b, nil
			}
		}
	}
	return nil, fmt.Errorf("%s: %w", slot, ErrNoOriginal)
}

func writeBackup(slot string, data []byte) (string, error) {
	path, err := BackupPath(slot)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	return path, os.WriteFile(path, data, 0o644)
}

// Backup saves Bear's original theme for a slot, and saves it again when a
// Bear update has changed it. A custom theme is never taken for the
// original: when the slot holds one, an earlier backup is kept, and without
// one the error is ErrNoOriginal. created reports that a file was written.
func Backup(slot string) (path string, created bool, err error) {
	path, err = BackupPath(slot)
	if err != nil {
		return "", false, err
	}
	now, err := os.ReadFile(filepath.Join(ThemesDir(), slot+".theme"))
	if err != nil {
		return "", false, err
	}
	from := originOf(slot, now)
	saved, noBackup := os.ReadFile(path)
	if from == originBear {
		if noBackup == nil && bytes.Equal(saved, now) {
			return path, false, nil
		}
		path, err = writeBackup(slot, now)
		return path, err == nil, err
	}
	if noBackup == nil {
		return path, false, nil
	}
	if old, err := readBackup(slot); err == nil { // bring over a 0.1.4 backup
		path, err = writeBackup(slot, old)
		return path, err == nil, err
	}
	if from == originCustom || writtenByBearty(slot, now) {
		return "", false, fmt.Errorf("%s: %w", slot, ErrNoOriginal)
	}
	path, err = writeBackup(slot, now)
	return path, err == nil, err
}

// writtenByBearty reports whether data is what bearty last put in the slot.
func writtenByBearty(slot string, data []byte) bool {
	dir, err := library.ConfigDir()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(filepath.Join(dir, "installed", slot+".theme"))
	return err == nil && bytes.Equal(b, data)
}

// Backups lists the slots whose original bearty has saved.
func Backups(slots []string) []string {
	var have []string
	for _, s := range slots {
		if _, err := readBackup(s); err == nil {
			have = append(have, s)
		}
	}
	return have
}

// Restore puts Bear's original theme back in a slot. The backup is kept.
// When Bear already has its own theme there, for example after an update,
// nothing is copied, so an older original never replaces a newer one.
func Restore(slot string) error {
	if now, err := os.ReadFile(filepath.Join(ThemesDir(), slot+".theme")); err == nil && originOf(slot, now) == originBear {
		return nil
	}
	b, err := readBackup(slot)
	if err != nil {
		return err
	}
	return Theme(slot, b)
}
