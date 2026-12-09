//go:build windows

package storeurl

import "golang.org/x/sys/windows"

// volumeFree is the bytes free to this process on the volume dir is on, and false when it can't be
// read.
func volumeFree(dir string) (int64, bool) {
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return 0, false
	}
	var free, total, all uint64
	if err := windows.GetDiskFreeSpaceEx(p, &free, &total, &all); err != nil {
		return 0, false
	}
	return int64(free), true // #nosec G115 -- a volume's free bytes fit an int64
}
