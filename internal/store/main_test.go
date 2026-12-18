package store

import (
	"os"
	"testing"

	"dock-invoice/internal/devenv"
)

// TestMain keeps all files that the tests write inside the codebase.
func TestMain(m *testing.M) { os.Exit(devenv.RunTests(m)) }
