//go:build !darwin

package update

import (
	"context"
	"os/exec"

	"github.com/creativeprojects/go-selfupdate"
)

// install replaces the running executable.
func install(ctx context.Context, u *selfupdate.Updater, _ selfupdate.Source, rel *selfupdate.Release, exe string) (*exec.Cmd, error) {
	if err := u.UpdateTo(ctx, rel, exe); err != nil {
		return nil, err
	}
	return exec.Command(exe), nil
}
