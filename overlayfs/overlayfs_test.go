package overlayfs_test

import (
	"errors"
	"os"
	"os/exec"
	"path"
	"testing"

	"github.com/kytnacode/dotbox/overlayfs"
)

func makeAllList(t *testing.T, dirs ...string) {
	t.Helper()

	withoutErrors := true

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			withoutErrors = false

			t.Errorf("could not create %v: %v", dir, err)
		}
	}

	if !withoutErrors {
		t.FailNow()
	}
}

func TestMountOverlay_ShouldMount(t *testing.T) {
	t.Parallel()

	const (
		lowerName    = "lower.txt"
		lowerContent = "hello world!"
		upperName    = "upper.txt"
		upperContent = "hello again!"
	)

	tmpDir := t.TempDir()

	workDir := path.Join(tmpDir, "work")
	lowerDir := path.Join(tmpDir, "lower")
	upperDir := path.Join(tmpDir, "upper")
	mountDir := path.Join(tmpDir, "mnt")

	makeAllList(t, workDir, lowerDir, upperDir, mountDir)

	err := os.WriteFile(path.Join(lowerDir, lowerName), []byte(lowerContent), 0o600)
	if err != nil {
		t.Fatalf("could not create file in lower dir: %v", err)
	}

	err = overlayfs.MountOverlay(t.Context(), mountDir, lowerDir, upperDir, workDir)
	if err != nil {
		t.Fatalf("could not create overlayfs: %v", err)
	}

	t.Cleanup(func() {
		cmd := exec.Command("fusermount3", "-u", mountDir) //nolint:gosec

		if err := cmd.Run(); err != nil {
			t.Errorf("could not run umount command: %v", err)
		}
	})

	gotLowerContent, err := os.ReadFile(path.Join(mountDir, lowerName)) //nolint:gosec
	if err != nil {
		t.Fatalf("could not read lower file: %v", err)
	}

	err = os.WriteFile(path.Join(mountDir, upperName), []byte(upperContent), 0o600)
	if err != nil {
		t.Fatalf("could not write upper file: %v", err)
	}

	gotUpperContent, err := os.ReadFile(path.Join(mountDir, upperName)) //nolint:gosec
	if err != nil {
		t.Fatalf("could not read upper file: %v", err)
	}

	if string(gotLowerContent) != lowerContent {
		t.Errorf("expected lower file content to be '%v', got '%v'", lowerContent, string(gotLowerContent))
	}

	if string(gotUpperContent) != upperContent {
		t.Errorf("expected upper file content to be '%v', got '%v'", upperContent, string(gotUpperContent))
	}
}

func TestMountOverlay_ShouldReturnNotFoundError(t *testing.T) {
	t.Setenv("PATH", "")

	tmpDir := t.TempDir()

	workDir := path.Join(tmpDir, "work")
	lowerDir := path.Join(tmpDir, "lower")
	upperDir := path.Join(tmpDir, "upper")
	mountDir := path.Join(tmpDir, "mnt")

	makeAllList(t, workDir, lowerDir, upperDir, mountDir)

	err := overlayfs.MountOverlay(t.Context(), mountDir, lowerDir, upperDir, workDir)
	if !errors.Is(err, overlayfs.ErrFuseNotInstalled) {
		t.Fatalf("expected error to be '%v', got '%v'", overlayfs.ErrFuseNotInstalled, err)
	}

	if err == nil {
		t.Cleanup(func() {
			cmd := exec.Command("fusermount3", "-u", mountDir) //nolint:gosec

			if err := cmd.Run(); err != nil {
				t.Errorf("could not run umount command: %v", err)
			}
		})
	}
}

func TestIsMountpoint_ShouldReturnTrueOnMountPoints(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	workDir := path.Join(tmpDir, "work")
	lowerDir := path.Join(tmpDir, "lower")
	upperDir := path.Join(tmpDir, "upper")
	mountDir := path.Join(tmpDir, "mnt")

	makeAllList(t, workDir, lowerDir, upperDir, mountDir)

	err := overlayfs.MountOverlay(t.Context(), mountDir, lowerDir, upperDir, workDir)
	if err != nil {
		t.Fatalf("could not create overlayfs: %v", err)
	}

	t.Cleanup(func() {
		cmd := exec.Command("fusermount3", "-u", mountDir) //nolint:gosec

		if err := cmd.Run(); err != nil {
			t.Errorf("could not run umount command: %v", err)
		}
	})

	ok, err := overlayfs.IsMountpoint(t.Context(), mountDir)
	if err != nil {
		t.Fatalf("could not check if %v is a mountpoint: %v", mountDir, err)
	}

	if !ok {
		t.Fatalf("expected %v to be a mountpoint", mountDir)
	}
}

func TestIsMountpoint_ShouldReturnNotFoundError(t *testing.T) {
	t.Setenv("PATH", "")

	ok, err := overlayfs.IsMountpoint(t.Context(), t.TempDir())
	if !errors.Is(err, overlayfs.ErrFuseNotInstalled) {
		t.Errorf("expected error to be '%v', got '%v'", overlayfs.ErrFuseNotInstalled, err)
	}

	if ok {
		t.Error("expected ok to be false on error")
	}
}

func TestUnmount_ShouldUnmount(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	workDir := path.Join(tmpDir, "work")
	lowerDir := path.Join(tmpDir, "lower")
	upperDir := path.Join(tmpDir, "upper")
	mountDir := path.Join(tmpDir, "mnt")

	makeAllList(t, workDir, lowerDir, upperDir, mountDir)

	err := overlayfs.MountOverlay(t.Context(), mountDir, lowerDir, upperDir, workDir)
	if err != nil {
		t.Fatalf("could not create overlayfs: %v", err)
	}

	err = overlayfs.Unmount(t.Context(), mountDir)
	if err != nil {
		t.Fatalf("could not umount %v: %v", mountDir, err)
	}
}

func TestUnmount_ShouldReturnNotMountpointError(t *testing.T) {
	t.Parallel()

	tmpDir := t.TempDir()

	mountDir := path.Join(tmpDir, "mnt")

	err := overlayfs.Unmount(t.Context(), mountDir)
	if !errors.Is(err, overlayfs.ErrNotMountpoint) {
		t.Fatalf("expected error to be '%v', got '%v'", overlayfs.ErrNotMountpoint, err)
	}
}

func TestUnmount_ShouldReturnNotFoundError(t *testing.T) {
	t.Setenv("PATH", "")

	err := overlayfs.Unmount(t.Context(), t.TempDir())
	if !errors.Is(err, overlayfs.ErrFuseNotInstalled) {
		t.Fatalf("expected error to be '%v', got '%v'", overlayfs.ErrFuseNotInstalled, err)
	}
}
