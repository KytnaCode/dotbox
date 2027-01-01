package dotbox

import (
	"context"
	"errors"
	"fmt"
)

// Packer mounts a [Box], handles its lifecycle and allow performing operations on it.
//
// Not safe for concurrent use.
type Packer struct {
	mounted      bool
	paths        *Paths
	config       *Box
	overlay      *Overlay
	sourceSnap   *Snapshot
	modifiedSnap *Snapshot
}

// NewPacker creates a new [Packer] for the given [Box].
func NewPacker(config *Box) *Packer {
	return &Packer{
		config: config,
	}
}

// NewPackerWithpaths creates a new [Packer] for the given [Box] that will read application paths for the given
// [Paths] instance.
func NewPackerWithpaths(config *Box, paths *Paths) *Packer {
	return &Packer{
		config: config,
		paths:  paths,
	}
}

// Mount mounts the packer's [Box]. Calling it multiple times on an already mounted box always return nil error.
func (p *Packer) Mount(ctx context.Context) error {
	if p.mounted {
		return nil
	}

	var err error

	if p.paths == nil {
		p.paths, err = NewPaths()
		if err != nil {
			return err
		}
	}

	box := p.config.Inherit()

	ov, err := NewOverlay(p.paths, box.FindPath())
	if err != nil {
		return err
	}

	err = ov.Mount(ctx)
	if err != nil {
		return err
	}

	p.overlay = ov

	sourceSnap, err := ForceCreateSnapshot(p.overlay.folders.Source)
	if err != nil {
		if abortErr := p.abort(ctx); abortErr != nil {
			err = errors.Join(err, fmt.Errorf("box mount and cleanup failed: %w", abortErr))
		}

		return err
	}

	err = sourceSnap.Commit()
	if err != nil {
		if abortErr := p.abort(ctx); abortErr != nil {
			err = errors.Join(err, fmt.Errorf("box mount and cleanup failed: %w", abortErr))
		}

		return err
	}

	p.sourceSnap = sourceSnap

	modifiedSnap, err := ForceCreateSnapshot(p.overlay.GetTargetPath())
	if err != nil {
		if abortErr := p.abort(ctx); abortErr != nil {
			err = errors.Join(err, fmt.Errorf("box mount and cleanup failed: %w", abortErr))
		}

		return err
	}

	err = modifiedSnap.Commit()
	if err != nil {
		if abortErr := p.abort(ctx); abortErr != nil {
			err = errors.Join(err, fmt.Errorf("box mount and cleanup failed: %w", abortErr))
		}

		return err
	}

	p.modifiedSnap = modifiedSnap

	p.mounted = true

	return nil
}

// Unmount tries to close and cleanup packer's [Box].
func (p *Packer) Unmount(ctx context.Context) error {
	if !p.mounted {
		return nil
	}

	var errs error

	errs = errors.Join(errs, p.modifiedSnap.Close())
	errs = errors.Join(errs, p.sourceSnap.Close())
	errs = errors.Join(errs, p.overlay.Unmount(ctx))

	p.modifiedSnap = nil
	p.sourceSnap = nil
	p.overlay = nil

	p.mounted = false

	return errs
}

// Diff computes the diff between boxed modifications and source files, outputs a bunch of raw git patches.
func (p *Packer) Diff() (patches []byte, err error) {
	err = p.modifiedSnap.Commit()
	if err != nil {
		return nil, err
	}

	err = p.sourceSnap.Commit()
	if err != nil {
		return nil, err
	}

	err = p.sourceSnap.Track(p.modifiedSnap)
	if err != nil {
		return nil, err
	}

	return p.sourceSnap.DiffTracking()
}

func (p *Packer) abort(ctx context.Context) error {
	var errs error

	if p.sourceSnap != nil {
		errs = errors.Join(errs, p.sourceSnap.Close())
		p.sourceSnap = nil
	}

	if p.modifiedSnap != nil {
		errs = errors.Join(errs, p.modifiedSnap.Close())
		p.modifiedSnap = nil
	}

	if p.overlay != nil {
		errs = errors.Join(errs, p.overlay.Unmount(ctx))
		p.overlay = nil
	}

	p.mounted = false

	return errs
}
