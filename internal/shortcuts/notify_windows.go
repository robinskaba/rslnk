//go:build windows

package shortcuts

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	shcneUpdateItem = 0x00002000 // SHCNE_UPDATEITEM
	shcnfPathW      = 0x0005     // SHCNF_PATHW
)

var shChangeNotify = windows.NewLazySystemDLL("shell32.dll").NewProc("SHChangeNotify")

// notifyChanged tells Explorer a shortcut changed, so its cached icon is redrawn
func notifyChanged(lnkPath string) {
	path, err := windows.UTF16PtrFromString(lnkPath)
	if err != nil {
		return
	}
	shChangeNotify.Call(shcneUpdateItem, shcnfPathW, uintptr(unsafe.Pointer(path)), 0)
}
