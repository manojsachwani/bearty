package library

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/manojsachwani/bearty/internal/theme"
)

func TestListHasBuiltinsWhenEmpty(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	list, err := List()
	if err != nil || len(list) != len(Builtins) || list[0].Name != "E-Paper" || list[1].Name != "Paper Pro" || list[2].Name != "All these things" {
		t.Fatalf("List = %v, %v", list, err)
	}
}

func TestSaveOverridesBuiltinAndRoundTrips(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	edited := Builtins[0]
	edited.Ink = "#3D4F74"
	edited.Builtin = false
	if _, err := Save(edited); err != nil {
		t.Fatal(err)
	}
	Save(Saved{Name: "Night Notes", Paper: "#EFDEC4", Ink: "#2F2F2F", Font: "Noteworthy-Light", Size: 17})

	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(Builtins)+1 {
		t.Fatalf("want built-ins + Night Notes, got %v", list)
	}
	if list[0].Name != "E-Paper" || list[0].Ink != "#3D4F74" || list[0].Builtin {
		t.Errorf("override not applied: %+v", list[0])
	}
	if last := list[len(list)-1]; last.Name != "Night Notes" {
		t.Errorf("last = %+v", last)
	}
}

func TestListSkipsBadFiles(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir, _ := Dir()
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{"), 0o644)
	os.WriteFile(filepath.Join(dir, "badhex.json"), []byte(`{"name":"X","paper":"red","ink":"#000000"}`), 0o644)

	list, err := List()
	if err == nil {
		t.Error("expected a warning about skipped files")
	}
	if len(list) != len(Builtins) {
		t.Errorf("bad files should be skipped, got %v", list)
	}
}

func TestSlug(t *testing.T) {
	if got := Slug("E-Paper (mine)!"); got != "e-paper-mine" {
		t.Errorf("Slug = %s", got)
	}
}

func TestRegionColoursRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	in := Saved{Name: "Mine", Paper: "#F9F9F9", Ink: "#CF5624", Font: "Inkina-Regular", Size: 19,
		Headings: "#123456"}
	in.Sidebar.Background = "#EEEEEE"
	in.NoteList.Title = "#000000"
	path, _ := Save(in)
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `"sidebar"`) || strings.Contains(string(b), `"icons"`) {
		t.Errorf("only set fields should be written:\n%s", b)
	}
	list, _ := List()
	var got Saved
	for _, s := range list {
		if s.Name == "Mine" {
			got = s
		}
	}
	if got.Sidebar.Background != "#EEEEEE" || got.NoteList.Title != "#000000" || got.Headings != "#123456" {
		t.Errorf("round trip: %+v", got)
	}
	// A theme with no overrides writes no region blocks.
	path, _ = Save(Saved{Name: "Plain", Paper: "#F9F9F9", Ink: "#CF5624", Size: 17})
	if b, _ := os.ReadFile(path); strings.Contains(string(b), "sidebar") {
		t.Errorf("empty overrides should be omitted:\n%s", b)
	}
}

// Paper Pro and All these things were designed in Bear. The built-ins must
// still match those files, except for colours deepened to be readable and the
// type settings, which came from Bear's preferences.
func TestBuiltinsMatchTheirDesigns(t *testing.T) {
	readable := map[string]bool{
		"base.text color": true, "base.accent color": true, "base.selection color": true, "base.text secondary color": true,
		"notes.title color": true, "notes.subtitle color": true, "notes.date color": true,
		"sidebar.text color": true, "sidebar.text secondary color": true, "sidebar.background secondary color": true,
		"sidebar.accent color": true, "sidebar.icon color": true, "sidebar.selected icon color": true,
		"editor.text light color": true, "editor.headers.text color": true, "editor.task.check color": true,
		"editor.tag.text color": true, "editor.tag.background color": true,
		"editor.highlighter.default.background color": true,
	}
	settings := map[string]bool{
		"editor.text size": true, "editor.text font": true, "editor.headers.font": true, "editor.line height multiplier": true,
		"editor.line width multiplier": true, "editor.paragraph spacing multiplier": true, "editor.paragraph indent multiplier": true,
	}
	for name, file := range map[string]string{"Paper Pro": "paper-pro", "All these things": "all-these-things"} {
		raw, err := os.ReadFile("testdata/" + file + ".theme")
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatal(err)
		}
		want := theme.Flatten(m)
		var b Saved
		for _, s := range Builtins {
			if s.Name == name {
				b = s
			}
		}
		out, err := theme.Build(b.Options()).JSON()
		if err != nil {
			t.Fatal(err)
		}
		var g map[string]any
		json.Unmarshal(out, &g)
		got := theme.Flatten(g)
		for k := range got {
			if _, ok := want[k]; !ok && !settings[k] {
				t.Errorf("%s: %s isn't in the design", name, k)
			}
		}
		for k, w := range want {
			if got[k] == w || readable[k] || settings[k] || strings.HasPrefix(k, "editor.code.syntax highlight.") {
				continue
			}
			t.Errorf("%s: %s = %v, design has %v", name, k, got[k], w)
		}
	}
}
