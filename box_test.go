package dotbox_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/kytnacode/dotbox"
)

func writeTestFile(t *testing.T, name string, content string) (newPath string) {
	t.Helper()

	tmpDir := t.TempDir()

	pth := filepath.Join(tmpDir, name)

	if err := os.WriteFile(pth, []byte(content), 0o400); err != nil {
		t.Fatalf("could not write test file: %v", err)
	}

	return pth
}

func TestReadConfig(t *testing.T) {
	t.Parallel()

	expected := map[string]string{
		"neovim":   "~/.config/nvim",
		"hyprland": "~/.config/hypr",
	}

	mainFileContent := fmt.Sprintf(`
	return {
		boxes = {
			{
				name = "neovim",
				find_path = function()
          return "%v"
				end,
			},
			{
				name = "hyprland",
				find_path = function()
				  return "%v"
				end,
			}
		}
	}
	`, expected["neovim"], expected["hyprland"])

	mainPath := writeTestFile(t, "i.nit.lua", mainFileContent)

	conf, closeFn, err := dotbox.ReadConfig(mainPath)
	if err != nil {
		t.Fatalf("could not read configuration: %v", err)
	}
	defer func() {
		if err := closeFn(); err != nil {
			t.Fatalf("error closing configuration: %v", err)
		}
	}()

	if len(conf.Boxes) != len(expected) {
		t.Fatalf("expected %v box(es), got %v boxes: %v", len(expected), len(conf.Boxes), conf.Boxes)
	}

	for _, boxDef := range conf.Boxes {
		gotPath := boxDef.FindPath()

		if gotPath != expected[boxDef.Name] {
			t.Fatalf("expected neovim path to be %v, got %v", expected[boxDef.Name], gotPath)
		}
	}
}
