package app

import (
	"fmt"
	"os"
	"path/filepath"
)

var ErrNotSetup error = fmt.Errorf("rslnk has not been set up yet")

const APP_NAME = "rslnk"

// names of executables in the release files
const INSTALL_NAME = "rslnk.exe"
const PRE_BACKGROUND_NAME = "background.exe"

// names of executables in roaming/rslnk/bin
const BASE_NAME = "rslnk.exe"
const BACKGROUND_NAME = "rslnk-bg.exe"

var TARGET_EXE_NAMES = map[string]string{
	INSTALL_NAME:        BASE_NAME,
	PRE_BACKGROUND_NAME: BACKGROUND_NAME,
}

func GetBackgroundExe() (string, error) {
	appDir, err := getAppDir()
	if err != nil {
		return "", err
	}
	self := filepath.Join(appDir, "bin", BACKGROUND_NAME) // return background executable, built with custom flags
	_, err = os.Stat(self)
	if err != nil {
		return "", ErrNotSetup
	}

	return self, nil
}

func getAppDir() (string, error) {
	roaming, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(roaming, APP_NAME), nil
}

func moveSelf(targetDir string) error {
	baseExe, err := os.Executable()
	if err != nil {
		return err
	}
	backgroundExe := filepath.Join(filepath.Dir(baseExe), PRE_BACKGROUND_NAME)

	for _, file := range []string{backgroundExe, baseExe} {
		fileName := filepath.Base(file)
		file = filepath.Clean(file)
		targetName, ok := TARGET_EXE_NAMES[fileName]
		if !ok {
			return fmt.Errorf("missing target name of %s", fileName)
		}
		target := filepath.Join(targetDir, targetName)
		target = filepath.Clean(target)

		// create target dir if not exists
		if err := os.MkdirAll(targetDir, 0755); err != nil {
			return err
		}

		// copy executables
		binary, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		if err = os.WriteFile(target, binary, 0755); err != nil {
			return err
		}
	}

	return nil
}
