package dotbox_test

import (
	"errors"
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
