# Coffer

Coffer stores provisioning profiles, signing certificates, passwords,
App Store Connect keys and CI secrets by project in an encrypted vault.

## Desktop releases

Publishing a [GitHub release](https://github.com/xmhrnx/coffer/releases)
starts the [release workflow](.github/workflows/release.yml). It runs the Go
tests and attaches the following packages and a `SHA256SUMS` file once every
build succeeds. A tag push alone does not start a build.

| Platform | Download | Unlock requirements |
| --- | --- | --- |
| macOS 12+ | Universal DMG for Apple silicon and Intel | Touch ID or Mac password and Keychain |
| Windows x64 | Setup EXE | Windows Hello |
| Linux x86-64 | DEB or RPM | Enrolled fingerprint with fprintd and a Secret Service keyring |

Use a tag such as `v1.2.3` or `v1.2.3-rc.1`. Packages use the numeric version
and the workflow run number. Other tag formats fall back to the version in
`giode.toml`. The workflow does not sign with a Developer ID or Authenticode
certificate or submit builds for notarization.

Windows and Linux use the system title bar. Lock the vault beside Settings
or press Ctrl+L. macOS keeps Lock in the title bar and uses ⌘L. Installing
certificates into the login Keychain is available on macOS only.

## Development

Use Go 1.26.6. Giode and its bundled CLI share the version pinned in
`go.mod`. Run these commands from the repository root.

```sh
go tool giode run
go tool giode fmt -check ui
go tool giode test ./...
go tool giode test -race ./...
```

Use the Giode commands for app builds and tests so the `.gox` views are
compiled. The `demo` build tag uses sample data without opening a real vault.

### macOS memory check

Run `scripts/check-macos-memory.sh` on a Mac to build a temporary copy with
sample data. Close Coffer first so the test can open its own window. The
check samples the process's physical footprint every 50 ms after unlock,
while switching apps, in Settings, while idle, after locking and when minimized. It fails
if a sample exceeds 150 MB. The same check runs on GitHub Actions.

This budget covers the sample workload. Large file attachments, bigger
windows and memory-intensive key derivation for vault transfers can use more.

### UI structure

Start at [ui/app.gox](ui/app.gox) for the window and [ui/app.go](ui/app.go)
for the controllers that own its state. Each `.gox` file defines one component.
Use named GOX props for components and handlers, `<visible>` for conditional
children and `{...rows}` for prepared lists. Keep each view to a single GOX
tree. Define persistent widgets once in the matching `*_controls.gox` file
so inputs retain their state between frames. Keep prop types, list preparation,
event handlers and storage in Go.

For example, [app_dialog_controls.gox](ui/app_dialog_controls.gox) creates the
fields, [app_dialog.gox](ui/app_dialog.gox) binds them to the editor and
[detail/app_dialog.gox](ui/detail/app_dialog.gox) lays out the form.
Giode compiles the views during builds, so leave generated Go files out of
version control.

| Folder under `ui/` | Contents |
| --- | --- |
| `shell`, `navigation` | Lock screen, sidebar, profiles and app navigation |
| `detail`, `items` | App details, signing assets and certificate installation |
| `secrets`, `repository` | CI secrets, provisioning profile selection and repository import |
| `settings`, `transfer` | Account settings, Orchard, password defaults and vault transfers |
| `controls`, `theme`, `format` | Shared components, styles and display helpers |

## Using Coffer

In **New CI secret**, select **Generate a password**, choose the length and
character types, then click **Generate** to fill the masked value.

In an app's **CI secrets**, use the pencil on an inherited value to
override it only for that app. Delete the local override to inherit the
global value again. For **App's own provisioning profile**, choose or
confirm the profile in that app's secret row before pushing, even if only
one profile is available. This also applies to existing mappings that
previously picked a profile automatically.

Open **Settings** to manage GitHub, GitLab, Orchard, password defaults and
update checks on one page. **Save** applies the tokens and server URL to
the current profile and the other settings to the whole vault.

Use **Settings → Check for updates** at any time. By default, Coffer checks
GitHub on the first unlock after launch and daily while unlocked. To turn
this off, clear **Check automatically** and click **Save**. Checks use the
public release feed without sending tokens or vault data.

When an update is ready, click **Update now** in Settings or the notification,
or **Update available** in the sidebar. Coffer downloads the package for your
system and verifies its size and SHA-256 digest against GitHub’s release
metadata. Locking Coffer cancels the download and discards any staged package.

Save any Settings changes and finish active vault operations. Choose
**Install & restart** on macOS or Linux, or **Run installer** on Windows.
Coffer locks the vault and disconnects Orchard before installation. It
verifies the package again before using it.

- On macOS, run Coffer from a writable Applications folder. Coffer verifies
  the app identity, version, code signature and signing team before swapping
  the bundles.
- On Windows, approve the administrator prompt and follow Windows Setup.
- On Linux, approve the system package manager prompt through polkit.
  A standalone `coffer` executable in your home directory on Debian-based
  systems updates in place.

Orchard connects automatically when both updated apps are installed and
Coffer is unlocked under the same OS user. Use **Settings → Orchard** to
disable or re-enable access for the whole vault. Orchard can find matching
apps, retrieve signing inputs, and add secrets or keystores. Lock Coffer to
stop access. See the [installation and trust requirements](docs/orchard-protocol.md).
