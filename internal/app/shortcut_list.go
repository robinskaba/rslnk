package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const SHORTCUT_LIST_NAME = "shortcuts.json"

// ShortcutList records every shortcut rslnk knows of, so all of them can be kept up to date
// whichever one gets launched
type ShortcutList struct {
	IconExe   string   `json:"iconExe"`   // Roblox Studio executable the shortcut icons were last set to
	Shortcuts []string `json:"shortcuts"` // absolute paths of the shortcuts
}

// ShortcutPath returns the absolute path of a shortcut, with the .lnk extension
func ShortcutPath(lnkPath string) (string, error) {
	return filepath.Abs(strings.TrimSuffix(lnkPath, ".lnk") + ".lnk")
}

// LoadShortcutList reads the shortcut list. It always returns a usable list:
// an empty one when the file does not exist yet or cannot be read
func LoadShortcutList() (*ShortcutList, error) {
	list := &ShortcutList{}
	path, err := shortcutListPath()
	if err != nil {
		return list, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return list, nil
	}
	if err != nil {
		return list, err
	}
	if err = json.Unmarshal(data, list); err != nil {
		return &ShortcutList{}, err
	}
	return list, nil
}

// Add adds a shortcut path, as given by ShortcutPath, and reports whether it was not listed yet
func (l *ShortcutList) Add(lnkPath string) bool {
	for _, listed := range l.Shortcuts {
		if strings.EqualFold(listed, lnkPath) {
			return false
		}
	}
	l.Shortcuts = append(l.Shortcuts, lnkPath)
	return true
}

// Save writes the list to a temporary file and moves it in place, so a launch
// reading it at the same time never sees a half-written list
func (l *ShortcutList) Save() error {
	path, err := shortcutListPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), SHORTCUT_LIST_NAME+".*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

func shortcutListPath() (string, error) {
	appDir, err := getAppDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(appDir, SHORTCUT_LIST_NAME), nil
}
