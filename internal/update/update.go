// Package update checks GitHub Releases for a newer Fleet and installs it: the binary on
// Windows and Linux, the whole .app bundle on macOS.
package update

import (
	"context"
	"os/exec"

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
}

func latest(ctx context.Context) (*selfupdate.Updater, selfupdate.Source, *selfupdate.Release, bool, error) {
	src, err := selfupdate.NewGitHubSource(selfupdate.GitHubConfig{})
	if err != nil {
		return nil, nil, nil, false, err
	}
	u, err := selfupdate.NewUpdater(selfupdate.Config{
		Source:    src,
		Validator: &selfupdate.ChecksumValidator{UniqueFilename: "checksums.txt"},
		// Only the archives: setup.exe, .deb, .AppImage and .dmg are installers, not what gets swapped in.
		Filters: []string{`\.(zip|tar\.gz)$`},
	})
	if err != nil {
		return nil, nil, nil, false, err
	}
	rel, found, err := u.DetectLatest(ctx, selfupdate.ParseSlug(repo))
	return u, src, rel, found, err
}

// Check reports whether a release newer than current exists. A "dev" build never updates.
func Check(ctx context.Context, current string) (Info, error) {
	info := Info{Current: current}
	if current == "dev" {
		return info, nil
	}
	_, _, rel, found, err := latest(ctx)
	if err != nil || !found || rel.LessOrEqual(current) {
		return info, err
	}
	info.Available, info.Latest, info.URL, info.Notes = true, rel.Version(), rel.URL, rel.ReleaseNotes
	return info, nil
}

// Apply downloads the latest release, checks it against checksums.txt and installs it over
// the running copy. It returns the command that starts the new version.
func Apply(ctx context.Context) (*exec.Cmd, error) {
	u, src, rel, found, err := latest(ctx)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, selfupdate.ErrAssetNotFound
	}
	exe, err := selfupdate.ExecutablePath()
	if err != nil {
		return nil, err
	}
	restart, err := install(ctx, u, src, rel, exe)
	if err != nil {
		return nil, err
	}
	recordVersion(rel.Version())
	return restart, nil
}
