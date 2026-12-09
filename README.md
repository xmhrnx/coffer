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
