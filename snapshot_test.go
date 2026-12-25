package dotbox_test

import (
	"errors"
	"path"
	"testing"

	"github.com/kytnacode/dotbox"
)

func TestForceCreateSnapshot_ShouldCreateSnapshot(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	snap, err := dotbox.ForceCreateSnapshot(tmpDir)
	if err != nil {
		t.Fatalf("could not create snapshot: %v", err)
	}

	if err := snap.Close(); err != nil {
		t.Errorf("could not close snapshot: %v", err)
	}
}

func TestOpenSnapshot_ShouldReturnErrNoSnapshot(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	_, err := dotbox.OpenSnapshot(tmpDir)
	if !errors.Is(err, dotbox.ErrNotSnapshot) {
		t.Fatalf("expected error to be '%v', got '%v'", dotbox.ErrNotSnapshot, err)
	}
}

func TestOpenSnapshot_ShouldOpenSnapshot(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	snap, err := dotbox.ForceCreateSnapshot(tmpDir)
	if err != nil {
		t.Fatalf("could not create test snapshot: %v", err)
	}

	// Close snapshot object, underlying files still exist.
	if err := snap.Close(); err != nil {
		t.Fatalf("could not close test snapshot: %v", err)
	}

	snap, err = dotbox.OpenSnapshot(tmpDir)
	if err != nil {
		t.Fatalf("could not reopen snapshot: %v", err)
	}

	if err := snap.Close(); err != nil {
		t.Fatalf("could not close snapshot: %v", err)
	}
}

func TestSnapshotShouldComputeDiffs(t *testing.T) {
	t.Parallel()

	const expected = `diff --git a/shared.txt b/shared.txt
index a23daa8..eeae37a 100644
--- a/shared.txt
+++ b/shared.txt
@@ -1 +1 @@
-A's version
\ No newline at end of file
+B's version
\ No newline at end of file
`

	tmpDir := t.TempDir()

	const filename = "shared.txt"

	snapADir := path.Join(tmpDir, "a")

	snapA, err := dotbox.ForceCreateSnapshot(snapADir)
	if err != nil {
		t.Fatalf("could not create snapshot A: %v", err)
	}

	writeFile(t, path.Join(snapADir, filename), "A's version")

	err = snapA.Commit()
	if err != nil {
		t.Fatalf("could not commit A snapshot: %v", err)
	}

	snapBDir := path.Join(tmpDir, "b")

	snapB, err := dotbox.ForceCreateSnapshot(snapBDir)
	if err != nil {
		t.Fatalf("could not create snapshot A: %v", err)
	}

	writeFile(t, path.Join(snapBDir, filename), "B's version")

	err = snapB.Commit()
	if err != nil {
		t.Fatalf("could not commit B snapshot: %v", err)
	}

	err = snapA.Track(snapB)
	if err != nil {
		t.Fatalf("snap A could not track snap b: %v", err)
	}

	patch, err := snapA.DiffTracking()
	if err != nil {
		t.Fatalf("could not compute diff: %v", err)
	}

	if string(patch) != expected {
		t.Log("Expected diff patch to be :")
		t.Log(expected)
		t.Log("------")
		t.Log("Got:")
		t.Log(string(patch))
		t.FailNow()
	}
}
