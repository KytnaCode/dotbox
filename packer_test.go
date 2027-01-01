package dotbox_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/kytnacode/dotbox"
)

func unmountPacker(t *testing.T, p *dotbox.Packer) {
	t.Helper()

	if err := p.Unmount(t.Context()); err != nil {
		t.Fatalf("packer could not unmount box: %v", err)
	}
}

func TestPacker_ShouldMountOverlay(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	dataDir := filepath.Join(tmpDir, "data")
	targetDir := filepath.Join(tmpDir, "target")

	sharedFile := filepath.Join(targetDir, "shared")

	sourceContent := "Source"
	boxedContent := "Boxed"

	mkdirAllList(t, dataDir, targetDir)

	writeFile(t, sharedFile, sourceContent)

	paths := dotbox.Paths{
		DataDir: dataDir,
	}

	config := &dotbox.Box{
		Name:     "test",
		FindPath: func() string { return targetDir },
	}

	packer := dotbox.NewPackerWithpaths(config, &paths)

	err := packer.Mount(t.Context())
	if err != nil {
		t.Fatalf("packer could not mount box: %v", err)
	}
	defer unmountPacker(t, packer)

	writeFile(t, sharedFile, boxedContent)

	gotMounted := readFile(t, sharedFile)

	if err := packer.Unmount(t.Context()); err != nil {
		t.Fatalf("packer could not unmount box: %v", err)
	}

	gotAfterUnmount := readFile(t, sharedFile)

	if gotMounted != boxedContent {
		t.Errorf("expected boxed content to be '%v', got '%v'", boxedContent, gotMounted)
	}

	if gotAfterUnmount != sourceContent {
		t.Errorf("expected source content to be restored to '%v', got '%v'", sourceContent, gotAfterUnmount)
	}
}

func TestPacker_ShouldComputeDiff(t *testing.T) {
	t.Parallel()

	const expectedDiff = `diff --git a/shared b/shared
index c1534df..933fb70 100644
--- a/shared
+++ b/shared
@@ -1 +1 @@
-Source
\ No newline at end of file
+Boxed
\ No newline at end of file
`

	tmpDir := t.TempDir()

	dataDir := filepath.Join(tmpDir, "data")
	targetDir := filepath.Join(tmpDir, "target")

	sharedFile := filepath.Join(targetDir, "shared")

	sourceContent := "Source"
	boxedContent := "Boxed"

	mkdirAllList(t, dataDir, targetDir)

	writeFile(t, sharedFile, sourceContent)

	paths := dotbox.Paths{
		DataDir: dataDir,
	}

	config := &dotbox.Box{
		Name:     "test",
		FindPath: func() string { return targetDir },
	}

	packer := dotbox.NewPackerWithpaths(config, &paths)

	err := packer.Mount(t.Context())
	if err != nil {
		t.Fatalf("packer could not mount box: %v", err)
	}
	defer unmountPacker(t, packer)

	writeFile(t, sharedFile, boxedContent)

	diff, err := packer.Diff()
	if err != nil {
		t.Fatalf("could not compute diff: %v", err)
	}

	if !bytes.Equal(diff, []byte(expectedDiff)) {
		t.Log("Expected diff to be:")
		t.Logf("%v", expectedDiff)
		t.Log("---------")
		t.Log("Got:")
		t.Logf("%v", string(diff))
		t.FailNow()
	}
}
