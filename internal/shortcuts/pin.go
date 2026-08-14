package shortcuts

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func getAppDir() (string, error) {
	roaming, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	appDir := filepath.Join(roaming, "Microsoft", "Windows", "Start Menu", "Programs")

	// ensure rslnk directory exists
	err = os.Mkdir(appDir, 0755)
	if err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}

	return appDir, nil
}

func moveFile(from string, to string) error {
	// classic move
	err := os.Rename(from, to)
	if err == nil {
		return nil
	}

	// cross drive move
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	target, err := os.Create(to)
	if err != nil {
		src.Close()
		return err
	}

	_, err = io.Copy(target, src)
	src.Close()
	target.Close()
	if err != nil {
		return err
	}

	return os.Remove(from)
}

func AddToApps(shortcut string) error {
	appDir, err := getAppDir()
	if err != nil {
		return err
	}

	if !strings.HasSuffix(shortcut, ".lnk") {
		shortcut += ".lnk"
	}
	original, err := filepath.Abs(shortcut) // absolute path required for moving the file
	if err != nil {
		return err
	}
	target := filepath.Join(appDir, filepath.Base(original))
	return moveFile(original, target)
}
