# Privacy Policy

Last updated: January 1, 2027

This policy covers Fleet, the desktop app published by Jefferson Gonçalves at <https://github.com/jeffersongoncalves/fleet>.

**In short:** Fleet runs on your computer and talks to GitHub. It has no server of its own, no telemetry, no analytics and no ads. The developer does not receive your data.

## What Fleet stores on your computer

| Data | Where |
|------|-------|
| Your GitHub access token, created when you sign in | Your system's credential store: Windows Credential Manager, macOS Keychain or Secret Service on Linux |
| Your GitHub username and the lists synced from GitHub: repositories you can access, private ones included (name, description, language, CI state, counts, dates), and open issues and pull requests (title, author's username, labels, state, dates) | A SQLite database in your cache folder: `%LocalAppData%\Fleet\fleet.db` on Windows, `~/Library/Caches/Fleet/fleet.db` on macOS, `~/.cache/Fleet/fleet.db` on Linux |
| Files kept by the system web view that draws the interface | The web view's data folder for Fleet (`%AppData%\fleet.exe` on Windows) |

Fleet does not encrypt the database. Anyone who can read your user's files can read it.

If you set the `FLEET_GITHUB_TOKEN` environment variable, Fleet uses that token and does not save it.

## What Fleet sends, and to whom

Fleet connects to GitHub (`github.com`, `api.github.com` and GitHub's download servers) over HTTPS to:

- sign you in with GitHub's device flow;
- read your username, your organizations, and the repositories, issues and pull requests you can access;
- do what you ask for: merge or close pull requests, close issues and post comments;
- check for a newer Fleet release when it starts, and download it when you choose to update.

Requests that read or change your GitHub data carry your access token. As with any connection, GitHub also sees your IP address. GitHub handles this data under the [GitHub Privacy Statement](https://docs.github.com/en/site-policy/privacy-policies/github-general-privacy-statement).

On Windows, the interface runs on Microsoft Edge WebView2. If it is missing, the Fleet installer runs Microsoft's WebView2 installer, which downloads it from Microsoft. WebView2 is a Microsoft component covered by the [Microsoft Privacy Statement](https://privacy.microsoft.com/privacystatement).

Fleet does not send your data to the developer, and the developer does not sell or share it.

## GitHub permissions

Fleet asks for the scopes `repo` (read repositories, merge and close pull requests, comment), `read:org` (list your organizations) and `workflow` (merge updates that change GitHub Actions workflows).

## How to delete your data

- **Token:** sign out in Fleet to remove it from the credential store. To revoke Fleet's access on GitHub as well, remove Fleet in [GitHub's authorized OAuth apps](https://github.com/settings/applications).
- **Synced lists:** close Fleet and delete the `Fleet` folder shown above. Signing out does not delete them.
- **Uninstalling** does not remove the token or the synced lists, so do both steps above first.

Data stays on your computer until you delete it. Synced lists are replaced as Fleet syncs.

## Changes and contact

Changes to this policy are published in this file, and its history is public in the repository. For privacy questions, write to the contact address in the [security policy](.github/SECURITY.md).
