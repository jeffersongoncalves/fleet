package update

import "golang.org/x/sys/windows/registry"

// uninstallKey is the per-user entry the setup.exe writes (UNINST_KEY_NAME in build/windows/nsis/project.nsi).
const uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\JeffersonGoncalves.Fleet`

// recordVersion keeps "Installed apps" and winget in step after a self-update. Portable copies
// (no uninstall entry) are left alone.
func recordVersion(version string) {
	k, err := registry.OpenKey(registry.CURRENT_USER, uninstallKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	_ = k.SetStringValue("DisplayVersion", version)
}
