// Package devenv keeps the files of development and test runs inside the
// codebase. A run from source must never read or write the real invoices,
// settings or PDFs of the person who develops the app.
//
// It sets the environment variables that os.UserHomeDir, os.UserConfigDir and
// os.TempDir read. Thus the app, the Fyne toolkit and t.TempDir all follow,
// and the production code needs no special case.
package devenv

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// DirName is the folder at the root of the codebase that holds all files of
// development and test runs. Git ignores it.
const DirName = ".devdata"

const moduleLine = "module dock-invoice"

// ErrNoCodebase means that no parent folder contains the source code.
var ErrNoCodebase = errors.New("devenv: not inside the dock-invoice codebase")

// UseForDevRun moves a development run into <codebase>/.devdata/run, and
// returns that folder. It returns "" and changes nothing for a release build,
// or for a binary that is not in the codebase.
func UseForDevRun() (string, error) {
	if releaseBuild {
		return "", nil
	}
	root, err := findRoot()
	if errors.Is(err, ErrNoCodebase) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, DirName, "run")
	return dir, redirect(dir)
}

// RunTests runs the tests of a package in a new folder below
// <codebase>/.devdata/test, then deletes that folder. Call it from TestMain.
// If it cannot prepare the folder, it does not run the tests: they could
// otherwise write to the real home folder.
func RunTests(m interface{ Run() int }) int {
	root, err := findRoot()
	if err != nil {
		return fail(err)
	}
	parent := filepath.Join(root, DirName, "test")
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fail(err)
	}
	dir, err := os.MkdirTemp(parent, "")
	if err != nil {
		return fail(err)
	}
	defer os.RemoveAll(dir)
	if err := redirect(dir); err != nil {
		return fail(err)
	}
	return m.Run()
}

func fail(err error) int {
	fmt.Fprintf(os.Stderr, "devenv: tests did not run: %v\n", err)
	return 1
}

// redirect points the home, config and temporary folders at dir.
func redirect(dir string) error {
	// On Linux, X11 finds its access file through HOME when XAUTHORITY is not
	// set. Keep the real location, or the window cannot open.
	if os.Getenv("XAUTHORITY") == "" {
		if home, err := os.UserHomeDir(); err == nil {
			file := filepath.Join(home, ".Xauthority")
			if _, err := os.Stat(file); err == nil {
				if err := os.Setenv("XAUTHORITY", file); err != nil {
					return err
				}
			}
		}
	}

	home := filepath.Join(dir, "home")
	tmp := filepath.Join(dir, "tmp")
	vars := map[string]string{
		"HOME":            home,
		"USERPROFILE":     home,
		"XDG_CONFIG_HOME": filepath.Join(home, ".config"),
		"XDG_CACHE_HOME":  filepath.Join(home, ".cache"),
		"APPDATA":         filepath.Join(home, "AppData", "Roaming"),
		"LOCALAPPDATA":    filepath.Join(home, "AppData", "Local"),
		"TMPDIR":          tmp,
		"TMP":             tmp,
		"TEMP":            tmp,
	}
	for name, value := range vars {
		if err := os.MkdirAll(value, 0o755); err != nil {
			return fmt.Errorf("devenv: create folder: %w", err)
		}
		if err := os.Setenv(name, value); err != nil {
			return fmt.Errorf("devenv: set %s: %w", name, err)
		}
	}

	// macOS derives these two from HOME. Fyne does not create the parent
	// folders of its cache, so create them here.
	for _, find := range []func() (string, error){os.UserConfigDir, os.UserCacheDir} {
		path, err := find()
		if err != nil {
			return fmt.Errorf("devenv: find folder: %w", err)
		}
		if err := os.MkdirAll(path, 0o755); err != nil {
			return fmt.Errorf("devenv: create folder: %w", err)
		}
	}
	return nil
}

// findRoot looks for the codebase from the working folder, then from the
// folder of the executable. The second search covers a binary that "go build"
// wrote to the codebase and that was started from a different folder.
func findRoot() (string, error) {
	if wd, err := os.Getwd(); err == nil {
		if root, ok := rootAbove(wd); ok {
			return root, nil
		}
	}
	if exe, err := os.Executable(); err == nil {
		if root, ok := rootAbove(filepath.Dir(exe)); ok {
			return root, nil
		}
	}
	return "", ErrNoCodebase
}

// rootAbove returns dir or its nearest parent that holds this module's go.mod.
func rootAbove(dir string) (string, bool) {
	for {
		if isModuleFile(filepath.Join(dir, "go.mod")) {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

func isModuleFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	for s := bufio.NewScanner(f); s.Scan(); {
		if strings.TrimSpace(s.Text()) == moduleLine {
			return true
		}
	}
	return false
}
