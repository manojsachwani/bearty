package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/manojsachwani/bearty/internal/install"
	"github.com/manojsachwani/bearty/internal/notice"
)

// recordCalls makes a stand-in command that appends its arguments to a log.
func recordCalls(t *testing.T, name string) func() string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "log")
	os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\necho \"$@\" >> '"+log+"'\n"), 0o755)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	return func() string { b, _ := os.ReadFile(log); return string(b) }
}

func TestNoticeOncePerUpdate(t *testing.T) {
	fakeMac(t)
	old := settle
	settle = 0
	t.Cleanup(func() { settle = old })
	info := filepath.Join(install.BearApp, "Contents", "Info.plist")
	os.WriteFile(info, []byte("1"), 0o644)
	if err := apply(request{Entry: sample("One", "Notes"), Install: true}, nil); err != nil {
		t.Fatal(err)
	}
	shown := recordCalls(t, "osascript")
	times := func() int { return strings.Count(shown(), "Bear was updated") }
	run := func(want int, when string) {
		t.Helper()
		if err := check(true); err != nil {
			t.Fatal(err)
		}
		if got := times(); got != want {
			t.Errorf("%s: %d notices, want %d", when, got, want)
		}
	}
	run(0, "nothing removed")
	bearUpdate(t)
	run(1, "after an update")
	run(1, "an hour later")
	os.WriteFile(info, []byte("2"), 0o644)
	run(2, "after the next update")
	if err := reapply(false); err != nil {
		t.Fatal(err)
	}
	run(2, "after re-applying")
	bearUpdate(t)
	run(3, "removed again")
	os.RemoveAll(install.BearApp)
	run(3, "Bear missing, as during an update")
}

func TestNotifyOnAndOff(t *testing.T) {
	fakeMac(t)
	calls := recordCalls(t, "launchctl")
	if notice.Enabled() {
		t.Fatal("the notice must be off to begin with")
	}
	if err := setNotify("on"); err != nil {
		t.Fatal(err)
	}
	path, _ := notice.AgentPath()
	b, _ := os.ReadFile(path)
	if !notice.Enabled() || !strings.Contains(string(b), "<string>--notify</string>") || !strings.Contains(calls(), "bootstrap gui/") {
		t.Errorf("not turned on:\n%s\n%s", b, calls())
	}
	if err := setNotify("off"); err != nil {
		t.Fatal(err)
	}
	if notice.Enabled() || !strings.HasSuffix(strings.TrimSpace(calls()), notice.Label) {
		t.Errorf("not turned off:\n%s", calls())
	}
	if setNotify("maybe") == nil {
		t.Error("an unknown setting should fail")
	}
}
