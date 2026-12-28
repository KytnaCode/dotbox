// Package overlayfs expose tiny wrappers around fuse file system operations.
package overlayfs

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
)

const (
	isNotMountpointExitCode = 32
	exitCodeNotFound        = 127
)

var (
	// ErrMountFailed indicates overlay mounting failed but `fuse-overlayfs` is installed and accessible.
	ErrMountFailed = errors.New("failed to mount overlayfs")

	// ErrFuseNotInstalled indicates overlay mounting failed because `fuse-overlayfs` is not installed.
	ErrFuseNotInstalled = errors.New("fuse or fuse-overlayfs not installed")

	// ErrNotMountpoint is returned if trying to unmount a non mount point path.
	ErrNotMountpoint = errors.New("the given path is not a mount point")
)

func formatOptions(lower, upper, work string) string {
	return fmt.Sprintf("lowerdir=%v,upperdir=%v,workdir=%v", lower, upper, work)
}

// MountOverlay mounts a fuse overlay at the given path.
//
// This is just a tiny wrapper around `fuse-overlayfs`. It's up to caller to validate and sanitize paths.
func MountOverlay(ctx context.Context, mountpoint, lower, upper, work string) error {
	return mountOverlay(ctx, mountpoint, lower, upper, work, nil)
}

// MountOverlayUser mounts a fuse overlay at the given path with files owned by the given UID.
//
// This is just a tiny wrapper around `fuse-overlayfs`. It's up to caller to validate and sanitize paths.
func MountOverlayUser(ctx context.Context, mountpoint, lower, upper, work string, uid uint) error {
	return mountOverlay(ctx, mountpoint, lower, upper, work, &uid)
}

func mountOverlay(ctx context.Context, mountpoint, lower, upper, work string, uid *uint) error {
	args := []string{"-o", formatOptions(lower, upper, work)}

	if uid != nil {
		args = append(args, "-o", fmt.Sprintf("squash_to_uid=%v", *uid))
	}

	args = append(args, mountpoint)

	//nolint:gosec // sanitization is up to caller
	cmd := exec.CommandContext(ctx, "fuse-overlayfs", args...)

	err := cmd.Run()
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("fuse-overlayfs not found: %w", ErrFuseNotInstalled)
	}

	if err != nil {
		return fmt.Errorf("could not mount overlay at %v: %w: %w", mountpoint, ErrMountFailed, err)
	}

	return nil
}

// IsMountpoint returns true if the given path is a mount point. If the path is not a mount point a false value will be
// returned without error.
//
// This is just a tiny wrapper around `mountpoint` command. It's up to caller validate and sanitize the given path.
func IsMountpoint(ctx context.Context, path string) (bool, error) {
	cmd := exec.CommandContext(ctx, "mountpoint", path) //nolint:gosec // sanitization is up to caller.

	err := cmd.Run()
	if errors.Is(err, exec.ErrNotFound) {
		return false, fmt.Errorf("mountpoint not found: %w", ErrFuseNotInstalled)
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		if exitErr.ExitCode() == isNotMountpointExitCode {
			return false, nil
		}

		return false, fmt.Errorf("could not check if the given path is a mountpoint: %w", exitErr)
	}

	if err != nil {
		return false, fmt.Errorf("could not check if %v is a mountpoint: %w", path, err)
	}

	return true, nil
}

// Unmount the FUSE mount point at the given path.
//
// This is just a tiny wrapper around fusermount3.
func Unmount(ctx context.Context, mountpoint string) error {
	cmd := exec.CommandContext(ctx, "fusermount3", "-z", "-u", mountpoint) //nolint:gosec // sanitization is up to caller.

	err := cmd.Run()
	if errors.Is(err, exec.ErrNotFound) {
		return fmt.Errorf("fusermount3 not found: %w", ErrFuseNotInstalled)
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		if exitErr.ExitCode() == 1 {
			return ErrNotMountpoint
		}

		return fmt.Errorf("could not unmount %v: %w", mountpoint, exitErr)
	}

	if err != nil {
		return fmt.Errorf("could not umount overlay or bind mount: %w", err)
	}

	return nil
}
