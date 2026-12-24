package dotbox_test

import (
	"os"
	"path"
	"testing"

	"github.com/kytnacode/dotbox"
)

func mkdirAllList(t *testing.T, dirs ...string) {
	t.Helper()

	withoutErrors := true

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			withoutErrors = false

			t.Errorf("could not create dir %v: %v", dir, err)
		}
	}

	if !withoutErrors {
		t.FailNow()
	}
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()

	err := os.WriteFile(name, []byte(content), 0o600)
	if err != nil {
		t.Fatalf("could not write file: %v", err)
	}
}

func readFile(t *testing.T, name string) string {
	t.Helper()

	content, err := os.ReadFile(name) //nolint:gosec
	if err != nil {
		t.Fatalf("could not read test file: %v", err)
	}

	return string(content)
}

func TestOverlayShouldMount(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	targetDir := path.Join(tmpDir, "target")
	appDataDir := path.Join(tmpDir, ".local/share/dotbox")

	const testFileName = "file.txt"

	testFilePath := path.Join(targetDir, testFileName)

	const (
		expectedSourceContent = "original"
		expectedBoxContent    = "boxed!"
	)

	mkdirAllList(t, targetDir, appDataDir)

	writeFile(t, testFilePath, expectedSourceContent)

	ov, err := dotbox.NewOverlay(&dotbox.Paths{DataDir: appDataDir}, targetDir)
	if err != nil {
		t.Fatalf("could not create overlay: %v", err)
	}

	err = ov.Mount(t.Context())
	if err != nil {
		t.Errorf("could not mount overlay: %v", err)
	}
	defer func() {
		if err := ov.Unmount(t.Context()); err != nil {
			t.Errorf("could not close overlay: %v", err)
		}
	}()

	writeFile(t, testFilePath, expectedBoxContent)

	gotSource := readFile(t, path.Join(ov.GetSourcePath(), testFileName))

	gotBox := readFile(t, testFilePath)

	if gotSource != expectedSourceContent {
		t.Errorf("expected file content at source mount to be '%v', got '%v'", expectedSourceContent, gotSource)
	}

	if gotBox != expectedBoxContent {
		t.Errorf("expected file content at box mount to be '%v', got '%v'", expectedBoxContent, gotBox)
	}
}
