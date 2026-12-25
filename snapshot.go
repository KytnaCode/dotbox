package dotbox

import (
	"errors"
	"fmt"
	"os"
	"path"
	"time"
	"uuid"

	git "github.com/libgit2/git2go/v34"
)

const (
	snapshotTrackRemote = "other"
	snapshotBranch      = "main"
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

	snap := &Snapshot{
		repo: repo,
	}

	err = snap.Commit()
	if err != nil {
		err = errors.Join(err, snap.Close())

		return nil, fmt.Errorf("could not commit snapshot: %w", err)
	}

	return snap, nil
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

// Track sets other snapshot as the tracked one, diff computed with [Snapshot.DiffTracking] will be against that
// snapshot. If the snapshot `other` was already the tracked one by this snapshot, it will fetch changes from
// the other. If this snapshot was tracking a different snapshot it will be substituted.
func (s *Snapshot) Track(other *Snapshot) error {
	existingRemote, err := s.repo.Remotes.Lookup(snapshotTrackRemote)
	if gitErr, ok := errors.AsType[*git.GitError](err); ok {
		if gitErr.Code == git.ErrorCodeNotFound {
			err = nil
		} else {
			return fmt.Errorf("could not check if snapshot was already tracking other: %w", err)
		}
	}

	if err != nil {
		return fmt.Errorf("could not check if snapshot was already tracking other: %w", err)
	}

	if existingRemote != nil && existingRemote.Url() == other.repo.Path() {
		return s.fetch(existingRemote)
	}

	if existingRemote != nil {
		err = s.repo.Remotes.Delete(snapshotTrackRemote)
		if err != nil {
			return fmt.Errorf("could not remove previous tracking snapshot: %w", err)
		}
	}

	remote, err := s.repo.Remotes.Create(snapshotTrackRemote, other.repo.Path())
	if err != nil {
		return fmt.Errorf("could not track snapshot: %w", err)
	}

	return s.fetch(remote)
}

// Commit pendent changes in snapshot's target path.
func (s *Snapshot) Commit() error {
	ind, err := s.repo.Index()
	if err != nil {
		return fmt.Errorf("could not get repository index to add files: %w", err)
	}
	defer ind.Free()

	err = ind.AddAll([]string{"."}, git.IndexAddDefault, nil)
	if err != nil {
		return fmt.Errorf("could not add files to repository: %w", err)
	}

	err = ind.Write()
	if err != nil {
		return fmt.Errorf("could not write index changes: %w", err)
	}

	treeID, err := ind.WriteTree()
	if err != nil {
		return fmt.Errorf("could not write added files to git tree: %w", err)
	}

	tree, err := s.repo.LookupTree(treeID)
	if err != nil {
		return fmt.Errorf("could not get git index tree: %w", err)
	}
	defer tree.Free()

	parents, err := s.getParents()
	if err != nil {
		return err
	}

	if len(parents) == 1 {
		defer parents[0].Free()
	}

	sig := &git.Signature{
		Name:  "dotbox",
		Email: "dotbox@localhost",
		When:  time.Now(),
	}

	commitMsg := "snapshot-" + uuid.New().String()

	_, err = s.repo.CreateCommit("HEAD", sig, sig, commitMsg, tree, parents...)
	if err != nil {
		return fmt.Errorf("could not create snapshot commit: %w", err)
	}

	return nil
}

// DiffTracking computes the git diff patch between this snapshot and the tracked one. Set or update the tracked
// snapshot with [Snapshot.Track].
func (s *Snapshot) DiffTracking() (patch []byte, err error) {
	err = s.fetchTracking()
	if err != nil {
		return nil, fmt.Errorf("could not fetch tracking snapshot: %w", err)
	}

	selfTree, err := s.getHeadTree(snapshotBranch)
	if err != nil {
		return nil, fmt.Errorf("could not get own snapshot git head: %w", err)
	}

	otherTree, err := s.getHeadTree(formatRemoteRef(snapshotTrackRemote))
	if err != nil {
		return nil, fmt.Errorf("could not get other snapshot git head: %w", err)
	}

	diff, err := s.repo.DiffTreeToTree(selfTree, otherTree, nil)
	if err != nil {
		return nil, fmt.Errorf("could not get snapshots diff: %w", err)
	}

	patch, err = diff.ToBuf(git.DiffFormatPatch)
	if err != nil {
		return nil, fmt.Errorf("could not format diff: %w", err)
	}

	return patch, nil
}

// Close frees underlying repository view but doesn't delete its files.
func (s *Snapshot) Close() error {
	s.repo.Free()

	return nil
}

func (s *Snapshot) getHeadTree(ref string) (*git.Tree, error) {
	branch, err := s.repo.RevparseSingle(ref)
	if err != nil {
		return nil, fmt.Errorf("could not parse ref %v: %w", ref, err)
	}

	cmmt, err := s.repo.LookupCommit(branch.Id())
	if err != nil {
		return nil, fmt.Errorf("could not get commit with id %v: %w", branch.Id(), err)
	}

	tree, err := cmmt.Tree()
	if err != nil {
		return nil, fmt.Errorf("could not get commit tree: %w", err)
	}

	return tree, nil
}

func formatRemoteRef(remoteName string) string {
	return "refs/remotes/" + remoteName + "/" + snapshotBranch
}

func (s *Snapshot) getParents() (parents []*git.Commit, err error) {
	ref, err := s.repo.Head()
	if gitErr, ok := errors.AsType[*git.GitError](err); ok {
		if gitErr.Code == git.ErrorCodeUnbornBranch {
			return []*git.Commit{}, nil
		}
	}

	if err != nil {
		return nil, fmt.Errorf("could not get parent commit: %w", err)
	}

	cmmt, err := s.repo.LookupCommit(ref.Target())
	if err != nil {
		return nil, fmt.Errorf("could not find head commit: %w", err)
	}

	return []*git.Commit{cmmt}, nil
}

func (s *Snapshot) fetch(remote *git.Remote) error {
	err := remote.Fetch(nil, nil, "")
	if err != nil {
		return fmt.Errorf("could not update tracking snapshot: %w", err)
	}

	return nil
}

func (s *Snapshot) getOtherRemote() (*git.Remote, error) {
	remote, err := s.repo.Remotes.Lookup(snapshotTrackRemote)
	if gitErr, ok := errors.AsType[*git.GitError](err); ok {
		if gitErr.Code == git.ErrorCodeNotFound {
			err = nil
		}
	}

	if err != nil {
		return nil, fmt.Errorf("could not get tracking snapshot: %w", err)
	}

	return remote, err
}

func (s *Snapshot) fetchTracking() error {
	remote, err := s.getOtherRemote()
	if err != nil {
		return err
	}

	return s.fetch(remote)
}
