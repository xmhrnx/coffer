# Coffer–Orchard local signing bridge, version 1

Coffer is the credential source. Orchard owns repository discovery, build
commands, signing configuration and cleanup. This is a **same-computer**
protocol, not a remote agent or CI service.

## Pair once

1. In Coffer, open an app and add CI variables for the assets the builder needs.
   These may be app-local or inherited. Confirm any “app's own provisioning
   profile” mapping for that app. For a JKS or another signing file, import it
   as a file and create a base64 CI variable for it. Use separate variables for
   passwords, aliases and other text. Coffer's Apple standard set can seed the
   Apple variables, but verify that each mapping points at the desired asset.
2. Click **Connect Orchard**, enter the Git remote's canonical repository
   identity and check only the variables Orchard may fetch. **Create pairing
   code** copies a one-use invitation. Paste it into Orchard's pairing UI once.
   The code expires after three minutes. Coffer clears its clipboard copy after
   a minute, or after pairing if the clipboard still holds that copy.
3. Once paired, clicking Build in Orchard should look up its stored pairing by
   the checked-out project's Git remote. No further user copy step is needed.
   Coffer must be running and unlocked. Auto-lock and suspend still close the
   connection. Unlocking starts it again for saved pairings.

A single Coffer app can be paired to one repository. A repository cannot be
paired to two apps in the same vault. Re-pairing replaces the app's previous
grant when the new invitation is redeemed. Disconnecting revokes the grant
immediately for subsequent requests, but cannot recover credentials already
delivered to a build. Moving or renaming a repository requires a new pairing.

## Transport and canonical repository identity

- Coffer listens on `https://127.0.0.1:17643` over TLS 1.3. Do not use an HTTP
  proxy for this connection, follow redirects, or use an endpoint other than
  this exact origin. The listener does not accept non-loopback traffic.
- The invitation is the literal prefix `coffer-orchard-v1.` followed by
  unpadded base64url of a UTF-8 JSON object. Its fields are `endpoint`,
  `certificate` (unpadded base64url of DER), `code`, and `repository`.
- Configure a dedicated TLS client with a trust pool containing **only** that
  certificate. Keep normal hostname and certificate validation enabled. Go
  clients can decode the DER, call `x509.ParseCertificate`, and add it to an
  empty `x509.NewCertPool()`. **Verify TLS before sending a code or token.**
  Save the certificate with the pairing and reject unexpected identities.
- Convert the selected Git fetch remote to `host/owner/name` (allow subgroup
  segments), without the scheme, username, default port, trailing slash or final
  case-sensitive `.git` suffix. Lowercase the hostname, and lowercase paths
  on `github.com` only. Preserve path case on other hosts. Include an explicit
  non-default port in the identity so two services on one host stay distinct. Do not use names
  read from project files to choose which credential grant to use.
- Send `Content-Type: application/json` exactly and do not send an `Origin`
  header. Endpoints are POST-only. Do not attach secrets to URLs.

## HTTP exchange

### Redeem an invitation

`POST /v1/pair`

```json
{"code":"<one-time code from the invitation>"}
```

`200 OK`:

```json
{"repository":"github.com/example/app","token":"<bearer token>","names":["BUILD_CERTIFICATE_BASE64","P12_PASSWORD"]}
```

Check that `repository` is the repository intended during pairing. Store
`token` in the OS credential store, together with or keyed by the canonical
repository identity. The certificate and approved names are not secrets.
The code and token are 32 random bytes represented as unpadded base64url.
Never persist a pairing code, log either credential, or put them in a
repository config. If pairing succeeded but Orchard did not receive or save
the token, create a new invitation rather than retrying the used code.

### Fetch values for a build

`POST /v1/values` with `Authorization: Bearer <token>`

```json
{"repository":"github.com/example/app","names":["BUILD_CERTIFICATE_BASE64","P12_PASSWORD"]}
```

`200 OK`:

```json
{"values":{"BUILD_CERTIFICATE_BASE64":"<standard base64>","P12_PASSWORD":"<text>"}}
```

Ask for the subset required by the selected platform and build target.
Coffer does not guess a profile, certificate, target or credentials. Item
file mappings return standard padded base64. Text mappings return literal
strings. Coffer does not return item paths, GitHub or GitLab account tokens,
other apps' assets, or the full vault. There is no discovery or enumeration
endpoint. The selected mapping IDs are held in the grant as well as their
names. Replacing a mapping with a different one under the same name requires
re-pairing. Editing an existing approved mapping or changing its confirmed
profile takes effect on the next fetch.

The request must contain 1–32 distinct CI variable names and fit in 16 KiB.
Responses are private and marked `Cache-Control: no-store`. Treat a mismatch
between requested and returned names as a failure. Missing or unauthorized
values fail the **entire** request. Do not start a signing build with partial or
stale values.

| Result | Orchard action |
| --- | --- |
| Connection refused or TLS failure | Open and unlock Coffer. For a changed certificate, re-pair explicitly. |
| `400` / `403` / `405` / `415` | Correct the request or local client settings. |
| `401` | Pair again for an expired code or revoked token. If the token works for this repository, check that the requested names were approved. |
| `409` | Check missing mappings, the selected provisioning profile, and payload size in Coffer. Re-pair after replacing an approved mapping. |
| `503` | Coffer is unavailable or busy. Retry after checking it is unlocked. |

## Build-runner responsibilities

- Fetch just in time and treat responses as secrets. Never cache them, write
  them into project files, log them, or pass them in command-line arguments.
- Check trust in the working tree and build scripts separately from checking
  the Git remote. A remote match does **not** make arbitrary local scripts safe
  to run with signing credentials.
- Pass only the needed values to the signing step. Use an isolated temporary
  keychain or owner-only temporary directory as appropriate, and remove
  injected files, environment state and signing material on success, failure
  and cancellation. Do not inherit these credentials into unrelated tasks.
- This local bridge is not a defense against malware running as the same OS
  user or an already-compromised Orchard process. The invitation is
  confidential during pairing. Do not share it outside the two apps.

A Coffer profile export does not include the bridge identity or grants.
The Coffer side can be tested without Orchard by running the TLS protocol
tests in `internal/orchard` and the app/vault pairing tests.
