package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// ship writes Bear's own version of a slot and signs it, like a Bear update.
func ship(t *testing.T, slot, data string) {
	t.Helper()
	put(t, slot, data)
	h := sha256.Sum256([]byte(data))
	dir := filepath.Join(filepath.Dir(ThemesDir()), "_CodeSignature")
	os.MkdirAll(dir, 0o755)
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>files</key><dict><key>Resources/%[1]s.theme</key><data>AAAA</data></dict>
<key>files2</key><dict>
<key>Resources/en.lproj/x.strings</key><dict><key>hash2</key><data>AAAA</data><key>optional</key><true/></dict>
<key>Resources/%[1]s.theme</key><dict><key>hash2</key><data>
	%[2]s
	</data></dict></dict>
<key>rules</key><dict><key>^Resources/</key><true/></dict>
</dict></plist>`, slot, base64.StdEncoding.EncodeToString(h[:]))
	if err := os.WriteFile(filepath.Join(dir, "CodeResources"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
}

func put(t *testing.T, slot, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(ThemesDir(), slot+".theme"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func backupOf(t *testing.T, slot string) string {
	t.Helper()
	b, err := readBackup(slot)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBackupNeverSavesACustomTheme(t *testing.T) {
	fakeBear(t)
	ship(t, "Notes", "bear v1")
	put(t, "Notes", "a bearty theme")
	if _, _, err := Backup("Notes"); !errors.Is(err, ErrNoOriginal) {
		t.Fatalf("err = %v, want ErrNoOriginal", err)
	}
	if got := Backups([]string{"Notes"}); len(got) != 0 {
		t.Errorf("Backups = %v", got)
	}
}

// Without a readable signature, bearty's own copy still gives it away.
func TestBackupRecognisesOwnThemeWithoutSignature(t *testing.T) {
	fakeBear(t)
	data := []byte("a bearty theme")
	put(t, "Notes", string(data))
	dir := filepath.Join(os.Getenv("HOME"), ".config", "bearty", "installed")
	if _, err := NewSlotFile("Notes", data, dir); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Backup("Notes"); !errors.Is(err, ErrNoOriginal) {
		t.Errorf("err = %v, want ErrNoOriginal", err)
	}
}

func TestBackupFollowsBearUpdates(t *testing.T) {
	fakeBear(t)
	ship(t, "Notes", "bear v1")
	Backup("Notes")
	put(t, "Notes", "a bearty theme")
	Backup("Notes")
	if got := backupOf(t, "Notes"); got != "bear v1" {
		t.Fatalf("backup = %q, want the original", got)
	}
	ship(t, "Notes", "bear v2")
	if _, created, err := Backup("Notes"); err != nil || !created {
		t.Fatalf("after an update: created=%v err=%v", created, err)
	}
	if got := backupOf(t, "Notes"); got != "bear v2" {
		t.Errorf("backup = %q, want the updated original", got)
	}
}

func TestOldBackupsInDownloadsStillWork(t *testing.T) {
	fakeBear(t)
	ship(t, "Notes", "bear v1")
	put(t, "Notes", "a bearty theme")
	old := filepath.Join(os.Getenv("HOME"), "Downloads", "Notes.original.theme")
	os.MkdirAll(filepath.Dir(old), 0o755)
	os.WriteFile(old, []byte("bear v1"), 0o644)

	if got := Backups([]string{"Notes"}); len(got) != 1 {
		t.Fatalf("Backups = %v", got)
	}
	if _, created, err := Backup("Notes"); err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	os.Remove(old) // clearing Downloads no longer matters
	if got := backupOf(t, "Notes"); got != "bear v1" {
		t.Errorf("backup = %q", got)
	}
}

func TestRestoreKeepsANewerOriginal(t *testing.T) {
	fakeBear(t)
	ship(t, "Notes", "bear v1")
	Backup("Notes")
	ship(t, "Notes", "bear v2")
	if err := Restore("Notes"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(ThemesDir(), "Notes.theme")); string(b) != "bear v2" {
		t.Errorf("slot = %q; an old backup replaced Bear's newer theme", b)
	}
}

// Checks the signature parsing against the real Bear, when it's here.
func TestSignatureListsBearsThemes(t *testing.T) {
	slots, err := Slots()
	if err != nil {
		t.Skip("Bear isn't installed")
	}
	hashes := signedHashes()
	for _, s := range slots {
		if len(hashes[s]) != sha256.Size {
			t.Errorf("no signed hash for %s", s)
		}
	}
}

func TestRecordKeepsEveryInstall(t *testing.T) {
	in := func(name string, slots ...string) Installed {
		i := Installed{Theme: name, Light: SlotFile{Slot: slots[0]}}
		if len(slots) > 1 {
			i.Dark = &SlotFile{Slot: slots[1]}
		}
		return i
	}
	names := func(r Record) string {
		var b bytes.Buffer
		for _, i := range r.All() {
			b.WriteString(i.Theme + " ")
		}
		return b.String()
	}
	r := Record{}.Add(in("A", "Notes")).Add(in("B", "Nord", "Dark Notes")).Add(in("C", "Print"))
	if got := names(r); got != "C B A " {
		t.Errorf("installs = %q", got)
	}
	if got := names(r.Add(in("A", "Notes"))); got != "A C B " {
		t.Errorf("switching back to A = %q", got)
	}
	if got := names(r.Add(in("D", "Dark Notes"))); got != "D C A " {
		t.Errorf("taking over B's dark slot = %q", got)
	}
	if got := names(r.WithoutSlot("Print")); got != "B A " {
		t.Errorf("after restoring Print = %q", got)
	}

	path := filepath.Join(t.TempDir(), "installed.json")
	if err := SaveRecord(path, r); err != nil {
		t.Fatal(err)
	}
	if got := names(LoadRecord(path)); got != "C B A " {
		t.Errorf("round trip = %q", got)
	}
	// A file from 0.1.4 holds one install.
	os.WriteFile(path, []byte(`{"theme":"Old","light":{"slot":"Notes"}}`), 0o644)
	if got := names(LoadRecord(path)); got != "Old " {
		t.Errorf("0.1.4 record = %q", got)
	}
	SaveRecord(path, Record{})
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Error("an empty record should remove the file")
	}
}
