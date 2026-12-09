//go:build !unix && !windows

package storeurl

// volumeFree reports nothing where the system has no call for a volume's free space.
func volumeFree(string) (int64, bool) { return 0, false }
