package dotbox_test

import (
	"errors"
	"os"
	"path"
	"testing"

	"github.com/kytnacode/dotbox"
)

func TestPaths_ShouldReturnXdgDataHome(t *testing.T) {
	tmpDir := t.TempDir()

	t.Setenv("XDG_DATA_HOME", tmpDir)

	expected := path.Join(tmpDir, dotbox.DotboxDataDirName)

	paths, err := dotbox.NewPaths()
	if err != nil {
		t.Fatalf("could not initialize app paths: %v", err)
	}

	appDir := paths.DataDir

	if appDir != expected {
		t.Errorf("expected data dir to be %v, got %v", expected, appDir)
	}

	if _, err := os.Stat(appDir); errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected data dir to be automatically created")
	}
}

func TestPaths_ShouldReturnDerivedDataDirFromHome(t *testing.T) {
	tmpDir := t.TempDir()

	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("HOME", tmpDir)

	datahome := path.Join(tmpDir, ".local/share")

	if err := os.MkdirAll(datahome, 0o700); err != nil {
		t.Fatalf("could not create fake data home at %v: %v", datahome, err)
	}

	expected := path.Join(tmpDir, ".local/share", dotbox.DotboxDataDirName)

	paths, err := dotbox.NewPaths()
	if err != nil {
		t.Fatalf("could not initialize app paths: %v", err)
	}

	appDir := paths.DataDir

	if appDir != expected {
		t.Errorf("expected data dir to be %v, got %v", expected, appDir)
	}

	if _, err := os.Stat(appDir); errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected data dir to be automatically created")
	}
}
