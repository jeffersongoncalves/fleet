package update

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// bundleOf returns the .app bundle holding a macOS executable (X.app/Contents/MacOS/x).
func bundleOf(exe string) (string, error) {
	app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if filepath.Ext(app) != ".app" {
		return "", fmt.Errorf("%s is not inside an .app bundle", exe)
	}
	return app, nil
}

// swap puts the bundle at fresh in place of the one at app. Both must be on the same volume.
// If the second rename fails the old bundle is put back, so a failed update leaves Fleet as it was.
func swap(app, fresh string) error {
	old := app + ".old"
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if err := os.Rename(app, old); err != nil {
		return err
	}
	if err := os.Rename(fresh, app); err != nil {
		return errors.Join(err, os.Rename(old, app))
	}
	return os.RemoveAll(old)
}
