package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/manojsachwani/bearty/internal/install"
	"github.com/manojsachwani/bearty/internal/library"
	"github.com/manojsachwani/bearty/internal/notice"
)

// settle is how long check waits before trusting that themes are gone: Bear
// or bearty may be halfway through replacing files.
var settle = 30 * time.Second

// check says whether a Bear update has removed any themes. With notify, it
// posts a notification instead, once per update, and otherwise stays quiet.
func check(notify bool) error {
	missing := func() string {
		if _, err := install.Slots(); err != nil {
			return "" // Bear isn't there, or is being replaced right now
		}
		return undoneNames(install.LoadRecord(installedPath()))
	}
	names := missing()
	if !notify {
		if names == "" {
			fmt.Println(ok, "Bear still has everything bearty installed.")
		} else {
			fmt.Println(warn, "A Bear update removed", names+". Run `bearty reapply` to put back what's missing.")
		}
		return nil
	}
	if names != "" {
		time.Sleep(settle)
		names = missing()
	}
	dir, err := library.ConfigDir()
	if err != nil {
		return err
	}
	key := ""
	if names != "" {
		key = names + " " + bearBuild()
	}
	fresh, err := notice.Once(filepath.Join(dir, "notified"), key)
	if err != nil || !fresh {
		return err
	}
	return notice.Show("Bear was updated", "It removed "+names+". Run bearty reapply to put your themes back.")
}

// bearBuild identifies the installed version of Bear.
func bearBuild() string {
	b, _ := os.ReadFile(filepath.Join(install.BearApp, "Contents", "Info.plist"))
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

// setNotify turns the update notice on or off, or says which it is.
func setNotify(state string) error {
	switch state {
	case "on":
		self, err := os.Executable() // keeps Homebrew's symlink, which upgrades don't move
		if err != nil {
			return err
		}
		if err := notice.Enable(self); err != nil {
			return err
		}
		fmt.Println(ok, "On. bearty checks every hour and tells you if a Bear update removes your themes.")
		fmt.Println("macOS shows the notice as coming from Script Editor. Turn it off with `bearty notify off`.")
	case "off":
		if err := notice.Disable(); err != nil {
			return err
		}
		fmt.Println(ok, "Off. bearty no longer checks in the background.")
	case "":
		if notice.Enabled() {
			fmt.Println("On. Turn it off with `bearty notify off`.")
		} else {
			fmt.Println("Off. Turn it on with `bearty notify on` to be told when a Bear update removes your themes.")
		}
	default:
		return fmt.Errorf("use `bearty notify on` or `bearty notify off`")
	}
	return nil
}
