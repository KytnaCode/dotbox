package dotbox

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path"

	"github.com/kytnacode/dotbox/overlayfs"
)

const (
	dataOverlayDir              = "overlays"
	dataOverlayBoxDir           = "upper"
	dataOverlayBoxWorkDir       = "work_box"
	dataOverlaySourceDir        = "source"
	dataOVerlaySourceChangesDir = "source_changes"
	dataOverlaySourceWorkDir    = "work_source"
)

// ErrOverlayMount is returned if an [Overlay] failed to mount.
var ErrOverlayMount = errors.New("could not mount overlay")

// OverlayFolders contains absolute overlay folders path.
type OverlayFolders struct {
	// Box path is the upperdir of the box overlay, that is, is where dotfiles changes will be stored.
	Box string

	// Source is the source overlay mount point, it contains unshadowed access to original dotfiles while
	// allow modifying it to fulfil app expectations.
	Source string

	// SourceChanges is the upper directory of the source overlay, that is, the directory where source changes
	// will be stored.
	SourceChanges string

	// WorkBox is the working directory for the box overlay.
	WorkBox string

	// WorkSource is the working directory for the source overlay.
	WorkSource string
}

// Overlay contains necessary data to mount and unmount a box overlay.
type Overlay struct {
	// targetPath is the path of the dotfiles that will be boxed.
	targetPath string
	paths      *Paths
	folders    *OverlayFolders

	mounted       bool
	targetSymlink string
}

// NewOverlay creates a new [Overlay].
func NewOverlay(paths *Paths, targetPath string) (*Overlay, error) {
	folders, err := getOverlayDirs(paths.DataDir, targetPath)
	if err != nil {
		return nil, err
	}

	return &Overlay{
		targetPath: targetPath,
		paths:      paths,
		folders:    folders,
	}, nil
}

// GetTargetPath returns overlay's target path.
func (ov *Overlay) GetTargetPath() string {
	return ov.targetPath
}

// GetSourcePath returns overlay's source mount path.
func (ov *Overlay) GetSourcePath() string {
	return ov.folders.Source
}

// Mount mounts the given overlay.
func (ov *Overlay) Mount(ctx context.Context) error {
	targetF, err := os.Stat(ov.targetPath)
	if err != nil {
		return fmt.Errorf("could not stat overlay target: %w", err)
	}

	symlinkF, err := os.Lstat(ov.targetPath)
	if err != nil {
		return fmt.Errorf("could not stat mountpoint: %w", err)
	}

	if symlinkF.Mode()&os.ModeSymlink != 0 {
		ov.targetSymlink, err = os.Readlink(ov.targetPath)
		if err != nil {
			return fmt.Errorf("could not follow symlink: %w", err)
		}
	}

	targetSource := ov.targetPath

	if ov.targetSymlink != "" {
		targetSource = ov.targetSymlink

		err = os.Remove(ov.targetPath)
		if err != nil {
			return fmt.Errorf("could not remove existing symlink: %w", err)
		}

		if targetF.IsDir() {
			err = os.MkdirAll(ov.targetPath, 0o740)
			if err != nil {
				return fmt.Errorf("could not make target dir: %w", err)
			}
		}
	}

	err = overlayfs.MountOverlay(ctx, ov.folders.Source, targetSource, ov.folders.SourceChanges, ov.folders.WorkSource)
	if err != nil {
		_ = ov.Unmount(ctx)

		return fmt.Errorf("source mount failed: %w: %w", ErrOverlayMount, err)
	}

	err = overlayfs.MountOverlay(ctx, ov.targetPath, targetSource, ov.folders.Box, ov.folders.WorkBox)
	if err != nil {
		_ = ov.Unmount(ctx)

		return fmt.Errorf("box mount failed: %w: %w", ErrOverlayMount, err)
	}

	ov.mounted = true

	return nil
}

// Unmount the overlay's mount points. If overlay is not mounted a nil error will be returned.
func (ov *Overlay) Unmount(ctx context.Context) error {
	if !ov.mounted {
		return nil
	}

	var errs error

	err := overlayfs.Unmount(ctx, ov.folders.Source)
	if errors.Is(err, overlayfs.ErrNotMountpoint) {
		err = nil
	}

	errs = errors.Join(errs, err)

	err = overlayfs.Unmount(ctx, ov.targetPath)
	if errors.Is(err, overlayfs.ErrNotMountpoint) {
		err = nil
	}

	errs = errors.Join(errs, err)

	if ov.targetSymlink != "" {
		err = os.RemoveAll(ov.targetPath)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("could not remove boxed config: %w", err)
		}

		err = os.Symlink(ov.targetSymlink, ov.targetPath)
		if err != nil {
			return fmt.Errorf("could not restore config symlink: %w", err)
		}

		ov.targetSymlink = ""
	}

	ov.mounted = false

	return errs
}

func getOverlayDirs(appDataDir, targetPath string) (dirs *OverlayFolders, err error) {
	overlaysDir := path.Join(appDataDir, dataOverlayDir)

	overlayID := base64.URLEncoding.EncodeToString([]byte(targetPath))

	overlayPath := path.Join(overlaysDir, overlayID)

	boxDir := path.Join(overlayPath, dataOverlayBoxDir)
	workBoxDir := path.Join(overlayPath, dataOverlayBoxWorkDir)
	workSourceDir := path.Join(overlayPath, dataOverlaySourceWorkDir)
	sourceDir := path.Join(overlayPath, dataOverlaySourceDir)
	sourceChangesDir := path.Join(overlayPath, dataOVerlaySourceChangesDir)

	err = mkdirAllList(0o750, boxDir, workBoxDir, workSourceDir, sourceDir, sourceChangesDir)
	if err != nil {
		return nil, fmt.Errorf("could not create overlay directories: %w", err)
	}

	return &OverlayFolders{
		Box:           boxDir,
		Source:        sourceDir,
		WorkBox:       workBoxDir,
		WorkSource:    workSourceDir,
		SourceChanges: sourceChangesDir,
	}, nil
}
