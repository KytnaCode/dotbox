package dotbox

import (
	"errors"
	"fmt"
	"os"
	"path"
	"time"

	git "github.com/libgit2/git2go/v34"
)

// ErrNotSnapshot is returned if the given directory doesn't contain a snapshot.
var ErrNotSnapshot = errors.New("directory is not a valid snapshot")

// Snapshot is a view into a dotfiles snapshot. Diff and patch operations are supported between snapshots. Snapshots
// are internally git repositories, so creating a snapshot of a git repository will overwrite existing `.git` folder.
type Snapshot struct {
	repo *git.Repository
}

// ForceCreateSnapshot creates a snapshot of the given path, if the path already contains a snapshot it's overridden.
//
// WARNING: AS snapshots are internally git repositories, this will overwrite the `.git` folder at the target path.
func ForceCreateSnapshot(target string) (*Snapshot, error) {
	gitDir := path.Join(target, ".git")

	err := os.RemoveAll(gitDir)
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}

	if err != nil {
		return nil, fmt.Errorf("could not delete existing .git folder: %w", err)
	}

	repo, err := git.InitRepository(target, false)
	if err != nil {
		return nil, fmt.Errorf("could init snapshot repository: %w", err)
	}

	ind, err := repo.Index()
	if err != nil {
		return nil, fmt.Errorf("could not get repository index to add files: %w", err)
	}
	defer ind.Free()

	err = ind.AddAll([]string{"."}, git.IndexAddDefault, nil)
	if err != nil {
		return nil, fmt.Errorf("could not add files to repository: %w", err)
	}

	err = ind.Write()
	if err != nil {
		return nil, fmt.Errorf("could not write index changes: %w", err)
	}

	treeID, err := ind.WriteTree()
	if err != nil {
		return nil, fmt.Errorf("could not write added files to git tree: %w", err)
	}

	tree, err := repo.LookupTree(treeID)
	if err != nil {
		return nil, fmt.Errorf("could not get git index tree: %w", err)
	}
	defer tree.Free()

	sig := &git.Signature{
		Name:  "dotbox",
		Email: "dotbox@localhost",
		When:  time.Now(),
	}

	_, err = repo.CreateCommit("HEAD", sig, sig, "snapshot", tree)
	if err != nil {
		return nil, fmt.Errorf("could not create snapshot commit: %w", err)
	}

	return &Snapshot{
		repo: repo,
	}, nil
}

// OpenSnapshot opens a snapshot at the given path. If not snapshot found returns [ErrNotSnapshot]. It treats any
// git repository as a snapshot.
func OpenSnapshot(path string) (*Snapshot, error) {
	repo, err := git.OpenRepository(path)
	if gitErr, ok := errors.AsType[*git.GitError](err); ok {
		if gitErr.Code == git.ErrorCodeNotFound {
			return nil, ErrNotSnapshot
		}
	}

	if err != nil {
		return nil, fmt.Errorf("could not open snapshot: %w", err)
	}

	return &Snapshot{
		repo: repo,
	}, nil
}

// OpenOrCreateSnapshot open the snapshot at the given path, if not exists create it. It treats any git repository as
// a snapshot.
func OpenOrCreateSnapshot(target string) (*Snapshot, error) {
	res, err := OpenSnapshot(target)
	if errors.Is(err, ErrNotSnapshot) {
		return ForceCreateSnapshot(target)
	}

	return res, err
}

// Close frees underlying repository view but doesn't delete its files.
func (s *Snapshot) Close() error {
	s.repo.Free()

	return nil
}
