# Coffer and Orchard local signing (v3)

Install both updated apps under the same OS account. Open Orchard and unlock
Coffer in either order. Orchard checks availability at startup, periodically
and when you open its Coffer panel. Each build automatically finds its app.
There are no invitations, persisted bridge keys, passwords or per-app grants.

Coffer enables local access by default. **Settings → Orchard → Disable Orchard**
stops access for every profile and persists across restarts. Locking, sleep,
quitting and disabling close the socket, cancel outstanding requests and
discard pending imports. Unlock starts a new listener when access is enabled.
Credentials already delivered to a running build remain with that build.

## Installation and trust

Install trusted packages and protect the installed apps from modification.
Both ends verify the kernel identity of the peer on each new stream before
exchanging application data. A matching process name, project or user ID
alone is insufficient.

| OS | How the apps verify each other |
| --- | --- |
| macOS | The socket account, kernel audit token, Security framework validity and bundle identifiers `app.coffer` and `com.orchard.app`. When both apps have a Team ID they must share an Apple-verified team. With an ad hoc build, use the exact installed `/Applications/Coffer.app` and `/Applications/Orchard.app`. The running executable path and code hash must match the installed bundle. |
| Linux | The socket UID and PID, then the executable inode from `/proc` against `/usr/bin/{coffer,orchard}` or `/usr/local/bin/{coffer,orchard}`. Files and all directories must be root-owned without group or other write permission. |
| Windows | Local AF_UNIX peer PID, process token SID and image path under the system Program Files directory. Use both current setup installers with their default destinations. |

The installation is a trust boundary. Ad hoc signing checks integrity and
does not attest the publisher. Anyone who can replace a trusted installation,
inject code into a trusted process, or control either app can compromise the
connection. Development binaries, renamed copies and unverified installation
paths can fail verification. There is no weaker network or code fallback.

## Local transport and matching

- HTTP/1.1 framing runs entirely inside an OS-local AF_UNIX stream. Use
  `/tmp/coffer-orchard-<effective UID>/v3.sock` in an owner-only directory
  on macOS and Linux, or `CofferIPC\v3.sock` under the Windows LocalAppData
  known folder. `coffer.local` is a fixed Host header. No DNS, TCP, proxy,
  redirects, cookies or Authorization headers are used. Each request has
  its own connection. Both apps must verify the peer before use.
- Old pairing material is ignored. Coffer drops legacy keys and digests on
  the next vault save. The old Orchard credential store entry, if present,
  is never read or used by v3. Upgrade both apps together.
- `POST /v3/status` with `{}` returns `{"version":3}` only. This check
  does not search the vault or wake the UI thread.
- Normalize the actual Git fetch remote to `host/owner/name`, keeping
  subgroup paths and non-default ports. Remove the scheme, username,
  default port, trailing slash and final `.git` suffix. Lowercase the host
  and, for `github.com` only, lowercase the path. Do not infer the remote
  from project-controlled manifest values.
- Coffer checks all vault profiles for an app already linked to that remote.
  An optional exact `bundle_id` can disambiguate apps in a shared repo.
  If the remote has no match, Coffer can match an *unlinked* app by exact
  bundle ID. Bundle ID never bypasses an app's existing repository link
  or substitutes a different app for a matched repository with a conflicting
  bundle ID. A GitLab numeric project ID alone is not a remote path.
  Zero matches or multiple remaining matches fail rather than guessing.
- All requests are POSTs with `Content-Type: application/json` exactly.
  Do not send an `Origin` header or put credentials in URLs. Responses
  carry `Cache-Control: no-store`.

## HTTP exchange

### Discover the matched app and available signing inputs

`POST /v3/lookup`

```json
{"repository":"github.com/example/app"}
```

Use `bundle_id` instead for a project that is not linked to a Git remote
in Coffer, or alongside `repository` to disambiguate a shared remote.

```json
{
  "app":"Example",
  "bundle_id":"com.example.app",
  "team_id":"TEAMID",
  "names":["BUILD_PROVISION_PROFILE_BASE64"],
  "assets":[
    {"id":"a23e4f","name":"iOS Distribution","kind":"profile","filename":"ios.mobileprovision","platforms":["iOS"]},
    {"id":"b71cd2","name":"Android release","kind":"file","filename":"release.jks"}
  ]
}
```

This is metadata only. `names` lists effective CI mapping names, including
inherited values and app overrides. `assets` lists the app's own stored
assets plus items from its vault profile's Globals (marked `shared:true`).
Assets can include `detail` and `expires` when available. They have kinds
`profile`, `p12`, `certificate`, `apikey`, `file`, and `secret`.
Orchard can use direct asset IDs for certificates, provisioning files, App
Store Connect keys, keystores or passwords without a CI mapping. Use
target/platform metadata to choose exact items, and fail on ambiguity rather
than guessing. An existing **app's own provisioning profile** CI mapping
still requires its configured profile selection in Coffer.

### Fetch for the current build

`POST /v3/values` takes the same project selector.

```json
{
  "repository":"github.com/example/app",
  "names":["BUILD_PROVISION_PROFILE_BASE64"],
  "assets":["b71cd2"]
}
```

```json
{
  "values":{"BUILD_PROVISION_PROFILE_BASE64":"<standard base64>"},
  "assets":{"b71cd2":{"kind":"file","filename":"release.jks","data":"<standard base64>","password":"<if stored on the item>"}}
}
```

Each asset is keyed by ID and includes only applicable fields among
`kind`, `filename`, `data`, `password`, `key_id`, and `issuer_id`.
File contents use standard padded base64. CI text mappings are literal
strings. Never treat `filename` as a filesystem path. The request must
contain a total of 1–32 distinct requested names and/or asset IDs, be at
most 16 KiB, and identify the app. An unavailable item, missing value, or
unconfirmed profile fails the entire request. Coffer never reads credentials
from other apps by asset ID and does not expose GitHub or GitLab connection
tokens.

| Result | Orchard action |
| --- | --- |
| Socket or identity failure | Verify both installations, enable Orchard in Coffer Settings and unlock the vault. |
| `400`, `403`, `405`, `415` | Correct the request or local HTTP client settings. |
| `401` | Check Orchard access in Coffer Settings. |
| `404` | No matching app. Check the repository link or bundle ID stored in Coffer. |
| `409` | Check for duplicate app matches, missing signing assets, unconfirmed profiles, or an oversized response. |
| `503` | Check that Coffer is open and unlocked, then retry. |

## Build-runner responsibilities

Fetch just in time, validate that the response contains exactly what was
requested, and pass secrets only to the signing step for a trusted checkout.
A matching remote or bundle ID is not proof that untrusted build scripts
are safe. Do not log received values, and do not
cache material or write it into the project. Use isolated temporary keychains
and owner-only temporary files as appropriate. Clean up on success, failure,
and cancellation.

## Add a CI secret or import a release keystore

The verified Orchard app can add new secrets to the automatically matched
app. Imports never overwrite a secret, shared mapping, or existing file.
Coffer saves writes in the encrypted vault. They do not automatically push
to any forge.

### Add a text secret

`POST /v3/secrets`

```json
{"repository":"github.com/example/app","name":"BUILD_PASSWORD","generate":true}
```

Set either `generate: true` or a nonempty literal `value`, not both.
Use the same repository and bundle ID matching rules as lookup. A successful
response returns `name` and, only for generated values, the new `password`.
Password generation uses **Settings → Password generator** in Coffer. The
factory default is 56 characters, using uppercase and lowercase letters and
digits, without symbols. Changing the settings never rotates existing
passwords.

### Create and import a release keystore

1. `POST /v3/keystores/prepare` with the project selector and optional
   `filename`. The default is `keystore.release`.

   ```json
   {"repository":"github.com/example/app","filename":"keystore.release"}
   ```

   Coffer returns `{"import_id":"<one-use ID>","password":"<generated password>"}`.
2. **Create** the keystore with that password. Set the key password to the
   same value if the signing tool expects it. Verify it can be opened with
   that password. Keep the password and file outside the repository.
3. `POST /v3/keystores/store` with the import ID and up to 8 MiB of file bytes
   in standard padded base64.

   ```json
   {"import_id":"<one-use ID>","data":"<standard base64>"}
   ```

   Coffer saves the file and the exact generated password atomically as one
   vault asset, with CI mappings `ANDROID_KEYSTORE_BASE64` and
   `ANDROID_KEYSTORE_PASSWORD`. The response returns `asset_id` and
   `names`. The prepared ID expires after ten minutes and is invalidated by
   lock, quit or disabling access.

An existing keystore is not re-encrypted by importing it. Do not generate a
new password for a file that was already created with a different one. If
an upload response is lost, look up the app and check for the stored asset
before creating a new keystore.
Name/file conflicts and expired import IDs return `409`.
