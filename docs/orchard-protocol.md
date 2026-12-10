# Coffer–Orchard local signing bridge (v2)

Pair **Coffer and Orchard once**. No per-app Orchard connection, per-repository
token, or secret-sharing checklist is needed. Orchard uses that same pairing
for every build, and Coffer finds the app from existing vault data.

## Pair once

1. In Coffer, open **Settings → Connect Orchard → Pair Orchard**. Coffer copies
   a one-time code. Paste it into Orchard once. The code expires in three
   minutes and Coffer clears its clipboard copy after one minute.
2. Store the returned token in Orchard's OS credential store as **one Coffer
   connection**, not under individual repository keys. Save the accompanying
   TLS certificate with the connection.
3. On Build, find the canonical identity of the selected checkout's Git remote
   and look up the app. If needed, also read the app's bundle ID from its build
   configuration. Orchard requests only the credentials needed for the
   selected build, without asking the user to grant individual secrets.

Coffer must be running and unlocked. Locking, suspending, or quitting closes
the listener. Unlocking restarts it automatically for saved pairings.
**Disconnect** revokes the token. Re-pairing replaces it. A v1 per-app token
cannot use the v2 service and is **not** silently promoted. Pair once after
upgrading. A Coffer profile export does not include the bridge or its token.

## Transport and matching

- Only `https://127.0.0.1:17643` is supported. Require TLS 1.3. Do not use a
  proxy, follow redirects, or use an endpoint other than this exact origin.
- An invitation is `coffer-orchard-v2.` followed by unpadded base64url of a
  JSON object with `endpoint`, `certificate` (base64url DER), and `code`.
  Code and bearer token are 32 random bytes encoded as unpadded base64url.
- Use dedicated TLS roots containing only the invitation certificate. Keep
  normal hostname and certificate validation enabled. In Go, decode the
  DER, parse it with `x509.ParseCertificate`, and add it to an empty
  `x509.NewCertPool()`. Verify TLS before transmitting a code or token.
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

### Pair the two apps

`POST /v2/pair`

```json
{"code":"<code from the invitation>"}
```

`200 OK` returns `{"token":"<one vault-wide token>"}`. Do not retain the
invitation. If the reply is lost after redemption, create a new code rather
than reusing it.

### Discover the matched app and available signing inputs

`POST /v2/lookup` with `Authorization: Bearer <token>`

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

`POST /v2/values` with the same bearer and the same project selector:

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
| Connection refused or TLS failure | Open and unlock Coffer. If the pinned certificate changed, pair explicitly again. |
| `400`, `403`, `405`, `415` | Correct the request or local HTTP client settings. |
| `401` | Pair again using a fresh invitation. |
| `404` | No matching app. Check the repository link or bundle ID stored in Coffer. |
| `409` | Check for duplicate app matches, missing signing assets, unconfirmed profiles, or an oversized response. |
| `503` | Check that Coffer is open and unlocked, then retry. |

## Build-runner responsibilities

Only pair with an Orchard installation you trust. This connection can
retrieve signing assets for matching apps across the unlocked vault. It is
not a defense against malicious software running as the same OS user or a
compromised Orchard process.

Fetch just in time, validate that the response contains exactly what was
requested, and pass secrets only to the signing step for a trusted checkout.
A matching remote or bundle ID is not proof that untrusted build scripts
are safe. Do not log the token, invitations, or received values, and do not
cache material or write it into the project. Use isolated temporary keychains
and owner-only temporary files as appropriate. Clean up on success, failure,
and cancellation.

## Add a CI secret or import a release keystore

The same vault-wide pairing can add new secrets to the automatically matched
app. Pairings created before these write endpoints were added remain read-only.
Re-pair once in Coffer to grant write access. Imports never overwrite a
secret, shared mapping, or existing file. Coffer saves writes in its encrypted
vault. They do not automatically push to any forge.

Use the same TLS connection and bearer token as for reads.

### Add a text secret

`POST /v2/secrets`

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

1. `POST /v2/keystores/prepare` with the project selector and optional
   `filename`. The default is `keystore.release`.

   ```json
   {"repository":"github.com/example/app","filename":"keystore.release"}
   ```

   Coffer returns `{"import_id":"<one-use ID>","password":"<generated password>"}`.
2. **Create** the keystore with that password. Set the key password to the
   same value if the signing tool expects it. Verify it can be opened with
   that password. Keep the password and file outside the repository.
3. `POST /v2/keystores/store` with the import ID and up to 8 MiB of file bytes
   in standard padded base64.

   ```json
   {"import_id":"<one-use ID>","data":"<standard base64>"}
   ```

   Coffer saves the file and the exact generated password atomically as one
   vault asset, with CI mappings `ANDROID_KEYSTORE_BASE64` and
   `ANDROID_KEYSTORE_PASSWORD`. The response returns `asset_id` and
   `names`. The prepared ID expires after ten minutes and is invalidated by
   lock, disconnect, or re-pairing.

An existing keystore is not re-encrypted by importing it. Do not generate a
new password for a file that was already created with a different one. If
an upload response is lost, look up the app and check for the stored asset
before creating a new keystore. Old read-only tokens get `403` for writes.
Name/file conflicts and expired import IDs return `409`.
