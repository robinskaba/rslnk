package shortcuts

import (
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

func UpdateIconToExe(lnkPath, exePath string) error {
	return withShortcut(lnkPath, func(s *ole.IDispatch) error {
		oleutil.PutProperty(s, "IconLocation", exePath+", 0")
		_, err := oleutil.CallMethod(s, "Save")
		return err
	})
}

func UpdatePinnedShortcutIcons(originalShortcutPath, latestStudioExe string) error {
	var origTarget, origArgs string

	_ = withShortcut(originalShortcutPath, func(s *ole.IDispatch) error {
		if prop, err := oleutil.GetProperty(s, "TargetPath"); err == nil && prop.Value() != nil {
			origTarget = prop.ToString()
		}
		if prop, err := oleutil.GetProperty(s, "Arguments"); err == nil && prop.Value() != nil {
			origArgs = prop.ToString()
		}
		return nil
	})

	appData := os.Getenv("APPDATA")
	dirs := []string{
		filepath.Join(appData, "Microsoft", "Internet Explorer", "Quick Launch", "User Pinned", "TaskBar"),
		filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs"),
	}

	for _, dir := range dirs {
		files, err := os.ReadDir(dir)
		if err != nil {
			continue
		}

		for _, file := range files {
			if filepath.Ext(file.Name()) != ".lnk" {
				continue
			}

			lnkPath := filepath.Join(dir, file.Name())

			_ = withShortcut(lnkPath, func(s *ole.IDispatch) error {
				var target, args string
				if prop, err := oleutil.GetProperty(s, "TargetPath"); err == nil && prop.Value() != nil {
					target = prop.ToString()
				}
				if prop, err := oleutil.GetProperty(s, "Arguments"); err == nil && prop.Value() != nil {
					args = prop.ToString()
				}

				if strings.EqualFold(target, originalShortcutPath) || (origTarget != "" && strings.EqualFold(target, origTarget) && strings.EqualFold(args, origArgs)) {
					oleutil.PutProperty(s, "IconLocation", latestStudioExe+", 0")
					_, err = oleutil.CallMethod(s, "Save")
					return err
				}
				return nil
			})
		}
	}

	return nil
}
