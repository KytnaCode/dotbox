package dotbox

import (
	"errors"
	"fmt"
	"os"
	"path"
)

// ErrNoDataDir indicates that user's data directory could not be found.
var ErrNoDataDir = errors.New("could not find user's data home")

// DotboxDataDirName is the name of the application data directory under `XDG_DATA_HOME` or `HOME/.local/share`.
const DotboxDataDirName = "dotbox"

const dataDirPath = ".local/share"

const (
	envXdgDataHome = "XDG_DATA_HOME"
	envHome        = "HOME"
)

// Paths contains application paths for application data, logs, or any other kind of application path.
type Paths struct {
	// DataDir is the application data directory. On Linux it will be `$XDG_DATA_HOME/dotbox`.
	DataDir string
}

// NewPaths creates new [Paths] with initialized values based on app's environment.
func NewPaths() (*Paths, error) {
	dataDir, err := getDataDir()
	if err != nil {
		return nil, err
	}

	return &Paths{
		DataDir: dataDir,
	}, nil
}

func getDataDir() (string, error) {
	dataHome := os.Getenv(envXdgDataHome)
	if dataHome == "" {
		home := os.Getenv(envHome)
		if home == "" {
			return "", fmt.Errorf("neither %v nor %v are set: %w", envXdgDataHome, envHome, ErrNoDataDir)
		}

		dataHome = path.Join(home, dataDirPath)
	}

	_, err := os.Stat(dataHome) //nolint:gosec // trust environment variables.
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNoDataDir
	}

	appData := path.Join(dataHome, DotboxDataDirName)

	_, err = os.Stat(appData) //nolint:gosec // trust environment variables.
	if errors.Is(err, os.ErrNotExist) {
		err = os.Mkdir(appData, 0o750) //nolint:gosec // trust environment variables.
		if err != nil {
			return "", fmt.Errorf("could not create %v: %w", appData, err)
		}
	}

	return appData, nil
}
