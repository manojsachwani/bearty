package install

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Installed records what bearty last put into Bear, so it can tell when a
// Bear update has undone it and put it back.
type Installed struct {
	Theme      string    `json:"theme"` // saved theme name
	Light      SlotFile  `json:"light"`
	Dark       *SlotFile `json:"dark,omitempty"`
	Fonts      []string  `json:"fonts,omitempty"` // font files copied into Bear.app
	Typography bool      `json:"typography"`      // Bear's typography was set to match
	At         time.Time `json:"at"`
}

// SlotFile is one theme file bearty wrote over a Bear slot.
type SlotFile struct {
	Slot   string `json:"slot"`
	SHA256 string `json:"sha256"`
	Copy   string `json:"copy"` // bearty's own copy, used to put it back
}

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// NewSlotFile records data installed over slot, keeping a copy in dir.
func NewSlotFile(slot string, data []byte, dir string) (SlotFile, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return SlotFile{}, err
	}
	cp := filepath.Join(dir, slot+".theme")
	if err := os.WriteFile(cp, data, 0o644); err != nil {
		return SlotFile{}, err
	}
	return SlotFile{Slot: slot, SHA256: sum(data), Copy: cp}, nil
}

// Record is everything bearty has put into Bear. The embedded install is the
// theme Bear is using; Others are themes in other slots. The current one is
// written at the top level, as bearty 0.1.4 did, so either version can read
// the file.
type Record struct {
	Installed
	Others []Installed `json:"others,omitempty"`
}

// All lists every install, the current one first.
func (r Record) All() []Installed {
	if r.Light.Slot == "" {
		return nil
	}
	return append([]Installed{r.Installed}, r.Others...)
}

func recordOf(all []Installed) Record {
	if len(all) == 0 {
		return Record{}
	}
	return Record{Installed: all[0], Others: all[1:]}
}

// Add makes in the current install. It replaces an earlier install of the
// same theme and any whose slot it took over.
func (r Record) Add(in Installed) Record {
	all := []Installed{in}
	for _, old := range r.All() {
		if old.Theme != in.Theme && !old.shares(in) {
			all = append(all, old)
		}
	}
	return recordOf(all)
}

// WithoutSlot drops the installs that use a slot.
func (r Record) WithoutSlot(slot string) Record {
	var all []Installed
	for _, in := range r.All() {
		if !in.Uses(slot) {
			all = append(all, in)
		}
	}
	return recordOf(all)
}

// Undone lists the installs a Bear update has removed.
func (r Record) Undone() []Installed {
	var out []Installed
	for _, in := range r.All() {
		if in.Undone() {
			out = append(out, in)
		}
	}
	return out
}

// Uses reports whether the install fills a slot.
func (in Installed) Uses(slot string) bool {
	for _, s := range in.Slots() {
		if s.Slot == slot {
			return true
		}
	}
	return false
}

func (in Installed) shares(other Installed) bool {
	for _, s := range other.Slots() {
		if in.Uses(s.Slot) {
			return true
		}
	}
	return false
}

// SaveRecord writes the record, or removes the file when nothing is installed.
func SaveRecord(path string, r Record) error {
	if len(r.All()) == 0 {
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	b, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}

// LoadRecord reads the record. It's empty when nothing was installed.
func LoadRecord(path string) Record {
	b, err := os.ReadFile(path)
	if err != nil {
		return Record{}
	}
	var r Record
	if json.Unmarshal(b, &r) != nil || r.Light.Slot == "" {
		return Record{}
	}
	return r
}

// Undone reports whether Bear no longer has what bearty installed, which
// happens when a Bear update restores its own themes and fonts.
func (in Installed) Undone() bool {
	for _, f := range in.Slots() {
		b, err := os.ReadFile(filepath.Join(ThemesDir(), f.Slot+".theme"))
		if err != nil || sum(b) != f.SHA256 {
			return true
		}
	}
	for _, font := range in.Fonts {
		if _, err := os.Stat(filepath.Join(FontsDir(), filepath.Base(font))); err != nil {
			return true
		}
	}
	return false
}

// Slots lists the theme files of the install.
func (in Installed) Slots() []SlotFile {
	s := []SlotFile{in.Light}
	if in.Dark != nil {
		s = append(s, *in.Dark)
	}
	return s
}

// SlotHas reports whether Bear's slot holds exactly data.
func SlotHas(slot string, data []byte) bool {
	b, err := os.ReadFile(filepath.Join(ThemesDir(), slot+".theme"))
	return err == nil && sum(b) == sum(data)
}
