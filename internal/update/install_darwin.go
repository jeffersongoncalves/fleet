package update

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/creativeprojects/go-selfupdate"
)

// install replaces the whole .app bundle: swapping only the binary inside it would break the
// bundle's ad-hoc signature, and Gatekeeper would refuse to open it.
func install(ctx context.Context, _ *selfupdate.Updater, src selfupdate.Source, rel *selfupdate.Release, exe string) (*exec.Cmd, error) {
	app, err := bundleOf(exe)
	if err != nil {
		return nil, err
	}
	archive, err := fetch(ctx, src, rel, rel.AssetID)
	if err != nil {
		return nil, err
	}
	sums, err := fetch(ctx, src, rel, rel.ValidationAssetID)
	if err != nil {
		return nil, err
	}
	if err := (&selfupdate.ChecksumValidator{}).Validate(rel.AssetName, archive, sums); err != nil {
		return nil, err
	}

	// Extract next to the current bundle, so the swap is a rename on the same volume.
	tmp, err := os.MkdirTemp(filepath.Dir(app), ".fleet-update-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	zip := filepath.Join(tmp, rel.AssetName)
	if err := os.WriteFile(zip, archive, 0o600); err != nil {
		return nil, err
	}
	// ditto unpacks what `ditto -c -k --keepParent` packed in release.yml, permissions and signature intact.
	if out, err := exec.CommandContext(ctx, "ditto", "-x", "-k", zip, tmp).CombinedOutput(); err != nil {
		return nil, errors.Join(err, errors.New(string(out)))
	}
	fresh, err := filepath.Glob(filepath.Join(tmp, "*.app"))
	if err != nil || len(fresh) != 1 {
		return nil, errors.New("the release archive has no .app bundle")
	}
	if err := swap(app, fresh[0]); err != nil {
		return nil, err
	}
	// The build is not notarized: without the quarantine flag macOS opens it without asking again.
	_ = exec.Command("xattr", "-dr", "com.apple.quarantine", app).Run()
	return exec.Command("open", "-n", app), nil
}

func fetch(ctx context.Context, src selfupdate.Source, rel *selfupdate.Release, id int64) ([]byte, error) {
	r, err := src.DownloadReleaseAsset(ctx, rel, id)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}
