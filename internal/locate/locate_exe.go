package locate

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

func GetLatestVersionExecutable() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	versionsDir := filepath.Join(cacheDir, "Roblox", "Versions")
	contents, err := os.ReadDir(versionsDir)
	if err != nil {
		return "", err
	}

	latest := struct {
		path     string
		modified time.Time
	}{}
	for _, ds := range contents {
		if ds.IsDir() {
			fi, err := ds.Info()
			if err != nil {
				slog.Warn("version directory info issue", "error", err)
				continue
			}
			exe := filepath.Join(versionsDir, ds.Name(), "RobloxStudioBeta.exe")
			_, err = os.Stat(exe)
			if fi.ModTime().After(latest.modified) && err == nil {
				latest.path = exe
				latest.modified = fi.ModTime()
			}
		}
	}
	if latest.path == "" {
		return "", fmt.Errorf("no version found in: %s", versionsDir)
	}

	return latest.path, nil
}
