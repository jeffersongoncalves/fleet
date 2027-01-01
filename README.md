![Fleet](banners/fleet.png)

# Fleet

A desktop app to look after many GitHub repositories at once: merge Dependabot updates in bulk, see which repositories have failing CI, and work through open pull requests and issues without opening a hundred tabs.

Built with Go and [Wails v3](https://v3.wails.io/), with a Svelte UI. It talks to the GitHub API directly from your machine and keeps what it synced in a local SQLite database: no server, no telemetry.

## What it does

| Page | What you get |
|------|--------------|
| **Dependabot** | Every open Dependabot PR across your repositories and organizations, with the update size (patch, minor, major, group), CI state and mergeability. **Select safe** ticks the patch and minor updates that are green and conflict-free; **Merge** squash-merges the selection, one at a time. **Rebase** / **Recreate** comment `@dependabot rebase` / `@dependabot recreate` on the selection. |
| **CI** | The latest CI state of every repository's default branch, failing first. |
| **Pull requests** | Open pull requests that aren't from Dependabot: comment or close. |
| **Issues** | Open issues: comment or close. |
| **Repositories** | The catalog: filter by owner, CI state, archived and forks; stars, latest release, open issues and PRs, last push. |

### Merging is guarded

Before each merge Fleet re-reads the pull request on GitHub and merges only when it is open, not a draft, conflict-free and its checks passed. A pull request with no checks at all is not merged. The merge is pinned to the commit it checked, so a push in between makes GitHub refuse it instead of merging untested code.

"Select safe" treats a minor bump below 1.0 (`0.41 → 0.42`) and a patch bump below 0.1 (`0.0.21 → 0.0.22`) as major, since semver allows breaking changes there.

## Install

Download the archive for your system from [Releases](https://github.com/jeffersongoncalves/fleet/releases):

| System | File | |
|--------|------|--|
| Windows | `fleet_setup.exe` | installs for your user (no admin) in `%LocalAppData%\Programs\Fleet`, with a Start menu entry and an uninstaller. Or `winget install JeffersonGoncalves.Fleet` |
| Windows (portable) | `fleet_windows_amd64.zip` | unzip `fleet.exe` anywhere and run it |
| macOS (Apple silicon) | `fleet_darwin_arm64.dmg` | open it and drag `fleet.app` to Applications; the build is not notarized, so the first time right-click it and choose **Open** |
| macOS (Apple silicon, zip) | `fleet_darwin_arm64.zip` | the same `fleet.app`, zipped |
| Debian / Ubuntu | `fleet_linux_amd64.deb` | `sudo apt install ./fleet_linux_amd64.deb`; pulls in GTK 4 and WebKitGTK 6.0 (Ubuntu 24.04+, Debian 13+) |
| Linux (AppImage) | `fleet_linux_amd64.AppImage` | `chmod +x` it and run it; GTK and WebKit are bundled |
| Linux (portable) | `fleet_linux_amd64.tar.gz` | the bare binary; needs GTK 4 and WebKitGTK 6.0 (`libwebkitgtk-6.0-4` on Debian/Ubuntu) |

The binaries are not code-signed, so Windows SmartScreen may warn on the first run. `checksums.txt` in each release has the SHA-256 of every file.

### Updates

Fleet checks for a newer release when it starts. **Update to x.y.z** in the sidebar downloads it, checks it against `checksums.txt`, installs it and restarts. On Windows and Linux it replaces the binary; an installed Fleet also updates its version in "Installed apps", so winget sees it. On macOS it replaces the whole `fleet.app` bundle (swapping only the binary inside would break the bundle's signature). Since the build is not notarized, macOS may show the first-run warning again after an update: right-click `fleet.app` and choose **Open** once more. The in-place update can't replace a Fleet installed from the `.deb` (it lives in `/usr/local/bin`, owned by root) or an AppImage (read-only): install the new `.deb` or download the new AppImage instead.

## Local data

Lists are kept in a SQLite database in your cache folder (`%LocalAppData%\Fleet\fleet.db`, `~/Library/Caches/Fleet/fleet.db`, `~/.cache/Fleet/fleet.db`), per GitHub account. A page shows the last sync at once and syncs again in the background when it is more than 5 minutes old; **Refresh** syncs now.

Repositories sync incrementally: only those pushed since the last sync are fetched, and every 6 hours the whole list is fetched again, which also drops deleted repositories and refreshes stars and counts of repositories nobody pushed to. Dependabot, pull request and issue lists are fetched whole each time. Deleting `fleet.db` is safe: the next sync rebuilds it.

See the [privacy policy](PRIVACY.md) for everything Fleet stores and sends, and how to delete it.

## Sign in

Fleet signs in with GitHub's device flow: click **Sign in with GitHub**, enter the code shown in the page that opens, approve. The token is stored in your system's credential store (Windows Credential Manager, macOS Keychain, Secret Service on Linux) and never written to disk by Fleet.

Requested scopes: `repo` (read and merge pull requests, comment, close), `read:org` (list your organizations' repositories), `workflow` (merge Dependabot updates that touch GitHub Actions workflows).

For organizations with OAuth App access restrictions, an owner has to approve Fleet once.

### Environment variables

| Variable | Use |
|----------|-----|
| `FLEET_GITHUB_TOKEN` | Use this token instead of signing in (a personal access token, or `gh auth token`). Handy for development. |
| `FLEET_GITHUB_CLIENT_ID` | Client ID of your own GitHub OAuth App, for forks. Enable **Device Flow** in the app settings; no callback URL or secret is needed. |

## Build from source

Requirements: Go 1.26+, Node 26+ with pnpm, and the Wails CLI:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 build   # binary in bin/
wails3 dev     # hot reload
```

Linux also needs the GTK and WebKit development packages (`libgtk-4-dev libwebkitgtk-6.0-dev` on Debian/Ubuntu).

Local builds report version `dev` and never update themselves.

Releases: push a tag (`git tag 0.2.0 && git push origin 0.2.0`). The workflow writes the tag into `version.txt`, builds Windows, Linux and macOS plus the installers (Windows NSIS from `build/windows/nsis/project.nsi`, Linux `.deb` from `build/linux/nfpm/nfpm.yaml` and AppImage, macOS `.dmg`), and publishes the release with every file and `checksums.txt` attached.

## Development

```bash
go test ./internal/...                              # backend
pnpm --dir frontend exec svelte-check               # frontend types
wails3 generate bindings -clean=true -ts            # after changing Fleet's methods
```

- `fleet.go`: the service the UI calls.
- `internal/github`: GraphQL reads (repositories, searches), the guarded merge, comments, update classification.
- `internal/auth`: device flow and credential storage.
- `internal/store`: the SQLite store of synced lists.
- `internal/update`: release check and self-update.
- `frontend/src`: the Svelte UI.

## License

MIT. See [LICENSE.md](LICENSE.md).
