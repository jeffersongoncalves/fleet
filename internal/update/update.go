// Package update checks GitHub Releases for a newer Fleet and replaces the running binary.
package update

import (
	"context"
	"runtime"

	"github.com/creativeprojects/go-selfupdate"
)

const repo = "jeffersongoncalves/fleet"

// Info describes the latest release compared with the running version.
type Info struct {
	Current   string `json:"current"`
	Available bool   `json:"available"`
	Latest    string `json:"latest"`
	URL       string `json:"url"`
	Notes     string `json:"notes"`
	// CanApply is false on macOS: replacing the binary inside a signed .app bundle breaks
	// its signature, so the UI links to the release instead.
	CanApply bool `json:"canApply"`
}

func latest(ctx context.Context) (*selfupdate.Updater, *selfupdate.Release, bool, error) {
	u, err := selfupdate.NewUpdater(selfupdate.Config{
		Validator: &selfupdate.ChecksumValidator{UniqueFilename: "checksums.txt"},
		// Only the archives: the Windows setup.exe is an installer, not the binary to swap in.
		Filters: []string{`\.(zip|tar\.gz)$`},
	})
	if err != nil {
		return nil, nil, false, err
	}
	rel, found, err := u.DetectLatest(ctx, selfupdate.ParseSlug(repo))
	return u, rel, found, err
}

// Check reports whether a release newer than current exists. A "dev" build never updates.
func Check(ctx context.Context, current string) (Info, error) {
	info := Info{Current: current}
	if current == "dev" {
		return info, nil
	}
	_, rel, found, err := latest(ctx)
	if err != nil || !found || rel.LessOrEqual(current) {
		return info, err
	}
	info.Available, info.Latest, info.URL, info.Notes = true, rel.Version(), rel.URL, rel.ReleaseNotes
	info.CanApply = runtime.GOOS != "darwin"
	return info, nil
}

// Apply downloads the latest release, checks it against checksums.txt and replaces the
// running executable. It returns the executable's path, to relaunch it.
func Apply(ctx context.Context) (string, error) {
	u, rel, found, err := latest(ctx)
	if err != nil {
		return "", err
	}
	if !found {
		return "", selfupdate.ErrAssetNotFound
	}
	exe, err := selfupdate.ExecutablePath()
	if err != nil {
		return "", err
	}
	if err := u.UpdateTo(ctx, rel, exe); err != nil {
		return "", err
	}
	recordVersion(rel.Version())
	return exe, nil
}
