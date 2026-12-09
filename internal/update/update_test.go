package update

import (
	"regexp"
	"testing"
)

func TestAssetFilter(t *testing.T) {
	assets := []string{
		"checksums.txt", "fleet_darwin_arm64.dmg", "fleet_darwin_arm64.zip", "fleet_linux_amd64.AppImage",
		"fleet_linux_amd64.deb", "fleet_linux_amd64.tar.gz", "fleet_setup.exe", "fleet_windows_amd64.zip",
	}
	for _, c := range []struct{ goos, goarch, want string }{
		{"windows", "amd64", "fleet_windows_amd64.zip"},
		{"linux", "amd64", "fleet_linux_amd64.tar.gz"},
		{"darwin", "arm64", "fleet_darwin_arm64.zip"},
	} {
		re := regexp.MustCompile(assetFilter(c.goos, c.goarch))
		var got []string
		for _, a := range assets {
			if re.MatchString(a) {
				got = append(got, a)
			}
		}
		if len(got) != 1 || got[0] != c.want {
			t.Errorf("%s/%s matched %v, want [%s]", c.goos, c.goarch, got, c.want)
		}
	}
}
