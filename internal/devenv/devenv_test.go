package devenv

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) { os.Exit(RunTests(m)) }

// checkFolders fails unless every folder that the app can write to is below dir.
func checkFolders(t *testing.T, dir string) {
	t.Helper()
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]string{"home": home, "config": config, "cache": cache, "temp": os.TempDir()} {
		if _, err := os.Stat(got); err != nil {
			t.Errorf("%s folder does not exist: %v", name, err)
		}
		if !strings.HasPrefix(got, dir+string(filepath.Separator)) {
			t.Errorf("%s folder = %q, want it below %q", name, got, dir)
		}
	}
}

// keepEnv restores the variables that redirect changes when the test ends.
func keepEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"HOME", "USERPROFILE", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "APPDATA",
		"LOCALAPPDATA", "TMPDIR", "TMP", "TEMP", "XAUTHORITY",
	} {
		t.Setenv(name, os.Getenv(name))
	}
}

func TestRunTests_FoldersAreInCodebase(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	checkFolders(t, filepath.Join(root, DirName, "test"))
}

func TestUseForDevRun(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(moduleLine+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "internal", "ui")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	keepEnv(t)
	t.Chdir(sub)
	homeBefore := os.Getenv("HOME")

	dir, err := UseForDevRun()
	if err != nil {
		t.Fatalf("UseForDevRun: %v", err)
	}
	if releaseBuild {
		if dir != "" || os.Getenv("HOME") != homeBefore {
			t.Errorf("a release build must keep the real folders, got %q", dir)
		}
		return
	}
	// Compare with the working folder: the system can resolve links in it.
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(filepath.Dir(filepath.Dir(wd)), DirName, "run")
	if dir != want {
		t.Errorf("folder = %q, want %q", dir, want)
	}
	checkFolders(t, want)
}

func TestRootAbove_OtherModule(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/other\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if root, ok := rootAbove(dir); ok && root == dir {
		t.Errorf("rootAbove accepted the module of a different project")
	}
}
