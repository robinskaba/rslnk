package shortcuts

import (
	"fmt"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

func Create(where string, executable string, studio string, arguments []string) error {
	where = strings.TrimSuffix(where, ".lnk")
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

	cs, err := oleutil.CallMethod(wshell, "CreateShortcut", where+".lnk")
	if err != nil {
		return err
	}
	idispatch := cs.ToIDispatch()

	oleutil.PutProperty(idispatch, "TargetPath", executable)
	oleutil.PutProperty(idispatch, "Arguments", strings.Join(arguments, " "))
	oleutil.PutProperty(idispatch, "IconLocation", fmt.Sprintf("%s, 0", studio))

	_, err = oleutil.CallMethod(idispatch, "Save")
	if err != nil {
		return err
	}
	return nil
}

func UpdateIconToExe(lnkPath, exePath string) error {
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

	oleutil.PutProperty(idispatch, "IconLocation", exePath+", 0")

	oleutil.CallMethod(idispatch, "Save")

	return nil
}
