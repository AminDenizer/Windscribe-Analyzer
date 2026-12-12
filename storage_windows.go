//go:build windows

package main

import (
	"path/filepath"

	"golang.org/x/sys/windows"
)

func windowsStorageBases() (string, string, error) {
	local, err := windows.KnownFolderPath(windows.FOLDERID_LocalAppData, 0)
	if err != nil {
		return "", "", err
	}
	roaming, err := windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0)
	return local, roaming, err
}
func platformDocuments(home string) string {
	if p, err := windows.KnownFolderPath(windows.FOLDERID_Documents, 0); err == nil && filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(home, "Documents")
}
