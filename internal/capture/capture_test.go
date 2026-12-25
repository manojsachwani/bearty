package capture

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/manojsachwani/bearty/internal/library"
	"github.com/manojsachwani/bearty/internal/theme"
)

const bearThemes = "/Applications/Bear.app/Contents/Frameworks/BearCore.framework/Versions/A/Resources"

func check(t *testing.T, path, dir string) {
	t.Helper()
	m, err := theme.Load(path, dir)
	if err != nil {
		t.Fatal(err)
	}
	want := theme.Resolve(theme.Flatten(m))
	s, err := File(path, dir, filepath.Base(path))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	got, err := theme.Build(s.Options()).Values()
	if err != nil {
		t.Fatal(err)
	}
	for k, w := range want {
		if !same(got[k], w) {
			t.Errorf("%s: %s = %v, want %v", filepath.Base(path), k, got[k], w)
		}
	}
}

// The built-ins capture back without needing Extra. The files two of them
// were designed as predate bearty's readable colours, so those may use it.
func TestCaptureBeartyThemes(t *testing.T) {
	for _, f := range []string{"paper-pro.theme", "all-these-things.theme"} {
		check(t, filepath.Join("..", "library", "testdata", f), "")
	}
	for _, b := range library.Builtins {
		path := filepath.Join(t.TempDir(), b.Name+".theme")
		if err := theme.Write(b.Options(), path); err != nil {
			t.Fatal(err)
		}
		check(t, path, "")
		if s, _ := File(path, "", b.Name); len(s.Extra) > 0 {
			t.Errorf("%s: a bearty theme should capture with no extra keys, got %v", b.Name, s.Extra)
		}
	}
}

// Every theme in Bear's own folder must rebuild exactly.
func TestCaptureEveryBearTheme(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(bearThemes, "*.theme"))
	if len(files) == 0 {
		t.Skip("Bear not installed")
	}
	for _, f := range files {
		check(t, f, bearThemes)
	}
	t.Logf("captured %d themes", len(files))
}

func TestCaptureRejectsNonTheme(t *testing.T) {
	p := filepath.Join(t.TempDir(), "x.theme")
	os.WriteFile(p, []byte(`{"hello": 1}`), 0o644)
	if _, err := File(p, "", "x"); err == nil {
		t.Error("a file with no colors should be rejected")
	}
}
