# Coffer

A macOS vault for Apple signing assets: provisioning profiles, certificates and their passwords, App Store Connect keys and CI secrets, kept per app and unlocked with Touch ID or the Mac password.

## Development

Use Go 1.26.6. The Giode CLI is pinned in `go.mod`, so `go tool giode`
uses the project's version. From the repository root:

```sh
go tool giode run
go tool giode test ./...
```

Use the Giode commands for app builds and tests so the `.gox` views are
compiled. In **New CI secret**, select **Generate a password**, choose the
length and character types, then click **Generate** to fill the masked value.
The demo build tag uses sample data without opening a real vault.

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
