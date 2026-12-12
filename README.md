# Coffer

A macOS vault for Apple signing assets: provisioning profiles, certificates and their passwords, App Store Connect keys and CI secrets, kept per app and unlocked with Touch ID or the Mac password.

## Development

Use Go 1.26.6. The Giode CLI is pinned in `go.mod`, so `go tool giode`
uses the project's version. Run these commands from the repository root.

```sh
go tool giode run
go tool giode fmt -check ui
go tool giode test ./...
go tool giode test -race ./...
```

Use the Giode commands for app builds and tests so the `.gox` views are
compiled. The `demo` build tag uses sample data without opening a real vault.

### UI structure

Start at [ui/app.gox](ui/app.gox) for the window and [ui/app.go](ui/app.go)
for the controllers that own its state. Each `.gox` file defines one component.
Keep event handling, storage and background work in Go. Giode compiles the
views during builds, so leave generated Go files out of version control.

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

Open **Settings** to manage GitHub, GitLab, Orchard and password defaults
on one page. **Save** applies the current profile's tokens and server URL
along with the vault-wide password defaults.

Click **Connect Orchard** to copy a one-time pairing code. Pairing and
disconnecting take effect immediately, independently of **Save**.
Orchard can then find an app and fetch its signing credentials at build time.
See the [Orchard integration protocol](docs/orchard-protocol.md).

Under **Password generator**, set the default length and character
types for new passwords. The starting default is 56 characters with uppercase
letters, lowercase letters and digits, without symbols.
