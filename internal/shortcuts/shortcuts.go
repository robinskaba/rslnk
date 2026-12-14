package shortcuts

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func withShortcut(lnkPath string, fn func(*ole.IDispatch) error) error {
	ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED)
	defer ole.CoUninitialize()

	oleShellObject, err := oleutil.CreateObject("WScript.Shell")
	if err != nil {
		return err
	}
	defer oleShellObject.Release()

	wshell, err := oleShellObject.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return err
	}
	defer wshell.Release()

	cs, err := oleutil.CallMethod(wshell, "CreateShortcut", lnkPath)
	if err != nil {
		return err
	}
	idispatch := cs.ToIDispatch()
	defer idispatch.Release()

	return fn(idispatch)
}

func Create(where string, executable string, studio string, arguments []string) error {
	where = strings.TrimSuffix(where, ".lnk") + ".lnk"

	return withShortcut(where, func(s *ole.IDispatch) error {
		oleutil.PutProperty(s, "TargetPath", executable)
		oleutil.PutProperty(s, "Arguments", strings.Join(arguments, " "))
		oleutil.PutProperty(s, "IconLocation", fmt.Sprintf("%s, 0", studio))

		_, err := oleutil.CallMethod(s, "Save")
		return err
	})
}

func getShortcutTarget(lnkPath string) string {
	var target string
	_ = withShortcut(lnkPath, func(s *ole.IDispatch) error {
		if prop, err := oleutil.GetProperty(s, "TargetPath"); err == nil && prop.Value() != nil {
			target = prop.ToString()
		}
		return nil
	})
	return target
}

// UpdateIcon sets the icon of the shortcut at lnkPath to iconExe when the shortcut targets targetExe,
// saving it only if the icon differs. It reports false when the shortcut no longer exists or targets
// something else, and true otherwise, including when it could not be read
func UpdateIcon(lnkPath, targetExe, iconExe string) (bool, error) {
	if _, err := os.Stat(lnkPath); err != nil {
		// a missing shortcut must not be opened: saving it would create it again
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return true, err
	}

	ours := true
	changed := false
	err := withShortcut(lnkPath, func(s *ole.IDispatch) error {
		prop, err := oleutil.GetProperty(s, "TargetPath")
		if err != nil {
			return err
		}
		if !samePath(prop.ToString(), targetExe) {
			ours = false
			return nil
		}

		if prop, err := oleutil.GetProperty(s, "IconLocation"); err == nil && samePath(iconPath(prop.ToString()), iconExe) {
			return nil
		}
		if _, err = oleutil.PutProperty(s, "IconLocation", iconExe+", 0"); err != nil {
			return err
		}
		if _, err = oleutil.CallMethod(s, "Save"); err != nil {
			return err
		}
		changed = true
		return nil
	})
	if changed {
		notifyChanged(lnkPath)
	}
	return ours, err
}

// UpdatePinnedShortcutIcons updates the icons of the shortcuts in the taskbar and Start menu folders
// that target targetExe: pinning to the taskbar copies a shortcut there, out of rslnk's sight
func UpdatePinnedShortcutIcons(targetExe, iconExe string) error {
	appData := os.Getenv("APPDATA")
	dirs := []string{
		filepath.Join(appData, "Microsoft", "Internet Explorer", "Quick Launch", "User Pinned", "TaskBar"),
		filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs"),
	}

	var errs []error
	for _, dir := range dirs {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, file := range files {
			if filepath.Ext(file.Name()) != ".lnk" {
				continue
			}
			if _, err = UpdateIcon(filepath.Join(dir, file.Name()), targetExe, iconExe); err != nil {
				errs = append(errs, err)
			}
		}
	}

	return errors.Join(errs...)
}

// iconPath returns the file of an IconLocation value, dropping its ", index" suffix
func iconPath(iconLocation string) string {
	if i := strings.LastIndex(iconLocation, ","); i >= 0 {
		iconLocation = iconLocation[:i]
	}
	return strings.TrimSpace(iconLocation)
}

func samePath(a, b string) bool {
	return a != "" && b != "" && strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
