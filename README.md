![Fleet](banners/fleet.png)

# Fleet

A desktop app to look after many GitHub repositories at once: merge Dependabot updates in bulk, see which repositories have failing CI, and work through open pull requests and issues without opening a hundred tabs.

Built with Go and [Wails v3](https://v3.wails.io/), with a Svelte UI. It talks to the GitHub API directly from your machine: no server, no telemetry.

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

No prebuilt binaries yet: [build it from source](#build-from-source).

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

Linux also needs the GTK and WebKit development packages (`libgtk-3-dev libwebkit2gtk-4.1-dev` on Debian/Ubuntu).

## Development

```bash
go test ./internal/...                              # backend
pnpm --dir frontend exec svelte-check               # frontend types
wails3 generate bindings -clean=true -ts            # after changing Fleet's methods
```

- `fleet.go`: the service the UI calls.
- `internal/github`: GraphQL reads (repositories, searches), the guarded merge, comments, update classification.
- `internal/auth`: device flow and credential storage.
- `frontend/src`: the Svelte UI.

## License

MIT. See [LICENSE.md](LICENSE.md).
