# Zamok Architecture

## Status

This document defines the production-shaped architecture for **Zamok**
(`zamok.cmoka`, previously `vault.cmoka`, working name Dragon Vault), the
runtime secret system for Palac Cmoka. It is an implementation
contract, not proof that the selected hardware has already been qualified.

The owner vault and Zamok remain separate:

- the owner vault stores human admin credentials, recovery codes, account
  ownership, and emergency instructions;
- Zamok stores only minimum-rights runtime credentials, performs
  allowlisted operations for smart-home services, and releases a raw value
  only to a local caller holding an explicit release grant for that secret;
- HSS receives no third-party bearer token and calls narrow services on the
  OnLogic host;
- Git stores schemas, secret IDs, policy, and tests, never secret values.

## Goals

1. A copied disk image or encrypted backup does not reveal runtime secrets. A
   stolen complete host is treated as credential compromise unless measured
   boot, Secure Boot and physical-console controls have been qualified against
   the exact theft scenario.
2. Automation resumes unattended after a normal reboot on approved hardware.
3. Local consumers can request approved operations. A raw secret value is
   released only through `secret.release`, only on the caller's dedicated
   local release socket, only for a secret marked releasable and granted to
   that exact caller, and every release is audited. No caller can enumerate
   unrelated secret IDs. See **Secret Release**.
4. During normal service, every credential can be rotated and revoked without
   rebuilding the operating-system image. Provider or host loss uses a clean
   bootstrap and upstream credential reissue; V1 does not recover old runtime
   plaintext from portable key material.
5. Loss of the owner, hardware root, token, vendor, or primary host has a
   documented fail-closed or recovery path.
6. The design is reproducible on clean Debian-family `amd64` and `arm64`
   systems, while hardware-bound data remains non-portable by design.

## Non-Goals And Hard Limits

- Zamok is not the owner password manager.
- Zamok does not invent encryption algorithms or replace reviewed TPM,
  PKCS#11, operating-system, and cryptographic libraries.
- It does not make a bearer secret invisible to unrestricted hostile live
  `root`. Live `root` can instrument the broker, read its memory, replace its
  code, or use it as an operation oracle.
- It does not protect an upstream account after an attacker has legitimately
  taken over that upstream account.
- It does not make HSS, OnLogic, LAN, or vendor clouds trustworthy.
- It does not provide arbitrary `get-secret` or `decrypt` APIs. The bounded
  `secret.release` operation is the only raw-value path.
- V1 does not create a portable runtime-secret recovery envelope, clone a
  provider private key, or place a second DEK-unwrapping capability offline.
- It cannot simultaneously promise unattended same-host boot and resistance to
  a thief who owns that same intact host. The production claim is disk-copy
  resistance; whole-host theft triggers isolation and credential rotation.
- It does not claim ATM or HSM assurance without separately qualified hardware,
  firmware, key ceremony, tamper response, and independent audit.

## Threat Model

Assume attackers know the architecture and can acquire repository content,
service packages, public configuration, and old encrypted backups. Security
must depend on protected keys, least privilege, and recovery, not obscurity.

| Threat | Required Result | Residual Risk / Response |
| --- | --- | --- |
| Git or build artifact disclosure | no usable credential is present | metadata can still reveal system shape; keep it minimal |
| Stolen powered-off host | disk cannot reveal runtime plaintext | revoke credentials because host and attached token may be taken together |
| Copied disk image/backup | unwrap fails away from approved hardware | endpoint/account metadata may still justify rotation |
| Stolen removable token only | disk ciphertext is absent and token PIN/rate limits resist use | revoke provider identity and replace token |
| LAN caller compromise | caller can invoke only its exact allowlisted operations | attacker can abuse those operations until identity is disabled |
| One service compromise | no secret listing, raw export, or cross-service access | its permitted operation remains usable as an oracle; any secret released to it is compromised and is rotated |
| Network interception, including record-now-decrypt-later | release never crosses the network; the HSS gateway uses mTLS with hybrid post-quantum key exchange | adapter traffic to vendors and LAN devices uses whatever each endpoint supports, often classical TLS or none; a classical HSS fallback needs owner acceptance |
| Malicious vendor response | strict parser, size/time limits, no secret disclosure | vendor can deny service or return plausible bad data |
| Vendor/cloud outage | local safety continues; stale controls are not queued | remote status/notification becomes degraded |
| Rollback to vulnerable build | a qualified TPM NV gate rejects an unapproved epoch; otherwise signed checkpoints detect operator rollback only | owner authorizes a known recovery build at a new, higher epoch |
| Hostile live root | no prevention claim | isolate, rebuild, and rotate every affected credential |
| Owner unavailable/dead | successor can recover ownership without code secrets | recovery depends on current offline packet and drills |
| Fire/flood/site loss | second failure-domain backup and clean bootstrap exist | unavailable vendors may delay credential reissue |

Out of scope for the first prototype: laboratory extraction from a qualified
TPM/token, physical tamper sensors, side-channel certification, and a malicious
CPU/firmware supply chain. Provider qualification must record which hardware
attacks the selected device claims to resist; Zamok does not add claims.

## Architecture Overview

```text
                  PHYSICALLY SEPARATE RECOVERY DOMAIN
        +------------------------------------------------+
        | Owner vault + recovery escrow + trust anchors  |
        | Two encrypted backups on separate media        |
        +--------------------------+---------------------+
                                   |
                         manual recovery only
                                   |
                                   v
  UNTRUSTED/LIMITED CALLERS   APPROVED SERVICE HOST       VENDORS/LAN
+-------------------------+  +-------------------------+  +-------------+
| HSS narrow client       |  | zamokd                  |  | Telegram    |
| palac-telegram frontend |->| Unix socket broker      |->| Hikvision   |
| palac-ups scheduler     |  | operation policy        |  | Roborock    |
| iRidi adapter           |  | protocol adapters       |  | UPS/NVR/etc |
+-------------------------+  | encrypted secret store  |  +-------------+
                             | audit + rotation state  |
                             +------------+------------+
                                          |
                                unwrap/sign/decrypt only
                                          |
                            +-------------+-------------+
                            | TPM 2.0 or PKCS#11 token  |
                            | distinct wrap/sign keys   |
                            +---------------------------+
```

Normal request flow:

```text
caller -> Unix socket -> peer identity -> operation policy -> schema check
       -> adapter allowlist -> decrypt required secret in broker memory
       -> fixed vendor/LAN endpoint -> redact response -> audit result
       -> caller receives operation result, never raw secret
```

Release flow, local socket only:

```text
caller -> release socket -> peer identity -> release grant for secret ID
       -> durable audit intent -> decrypt in broker memory
       -> value in one response frame -> erase broker copy
       -> audit DELIVERED or INDETERMINATE (never the value)
```

## Components

### Owner Vault

The owner vault is a separately backed-up KeePassXC database or later approved
human-secret system. It contains:

- owner/admin credentials and upstream recovery codes;
- the mapping from public secret ID to upstream account/device;
- rotation and revocation instructions;
- recovery custodians and successor instructions;
- hardware-token serial inventory without PINs or private material;
- Zamok recovery package location and verification date;
- pinned owner-release, audit-checkpoint, backup-manifest, backup-transport, and
  independent-sink receipt-key identities needed to verify old evidence after
  provider replacement.

Zamok never opens the owner vault. Automation services never receive its
master passphrase, key file, or database.

### `zamokd`

`zamokd` is an unprivileged local daemon on the approved service host.
It owns:

- `/run/zamok/zamok.sock` - local operation socket;
- `/run/zamok/release/<caller>/release.sock` - one release socket per granted
  caller;
- `/run/zamok/owner.sock` - owner socket for `zamokctl` activation,
  rotation, and recovery. The service manager creates it `root:root 0600`
  and passes it in; it is served in every state after preflight and accepts
  only kernel peer UID 0, with the actor role audited;
- `/var/lib/zamok/store.db` - metadata and encrypted payloads;
- `/var/lib/zamok/audit/` - redacted local audit segments;
- `/etc/zamok/policy.toml` - root-owned, non-secret operation policy;
- `/etc/zamok/endpoints.toml` - approved endpoint identities and limits.

The daemon must not accept TCP connections. HSS calls a separate narrow service
API; that service is a local Zamok caller. Only explicitly approved
remote APIs may listen on the LAN.

### HSS Remote Boundary

The HSS-facing gateway runs on OnLogic and exposes only operation-specific
endpoints over TLS 1.3 with mutual certificate authentication. Key exchange is
configured explicitly as `X25519MLKEM768` only, rather than taken from library
defaults, so there is no silent classical fallback. If HSS cannot negotiate
it, adding classical X25519 requires the owner-accepted readiness-gate item.
The offline CA
issues separate bounded-lifetime HSS client and OnLogic server identities. HSS
pins the current and explicitly staged next OnLogic server identity; OnLogic
uses an explicit current/next HSS client-key allowlist rather than depending on
online revocation service availability.

Every request carries a canonically encoded signed envelope containing:

- protocol version, HSS client key ID, and fixed OnLogic audience;
- HTTP method, fixed operation path, request ID, and canonical body hash;
- a random 128-bit nonce, persistent unsigned 64-bit sender sequence encoded as
  a canonical decimal string, UTC issue time, and expiry time;
- an operation-specific idempotency key where retry could repeat a side effect.

The HSS application signature covers every field above. OnLogic verifies it
against the allowlisted HSS request-signing key after mTLS authentication and
requires the mTLS and envelope identities to match. The request-signing key may
be the client-certificate key only when the selected HSS TLS library safely
supports both uses; otherwise it is a separate certified key. The exact
canonical encoding, algorithms, key usages, and certificate extensions are
fixed by the protocol schema and test vectors, never by implementation defaults.

HSS serializes signed requests and persists its next sequence before sending.
OnLogic requires a sequence strictly greater than the persisted high-water mark
and transactionally persists, per HSS client key ID, the accepted sequence,
nonce window, idempotency record, request digest, and dispatch state before
calling the local broker. A reboot therefore cannot reopen an old replay window.
A repeated idempotency key with the same digest returns the recorded or
indeterminate result and is never dispatched twice; reuse with a different
digest is rejected. Sequence exhaustion requires a new identity.

Both hosts must prove a valid wall clock before the gateway accepts operational
requests. During HSS's known 1970 startup interval, its client remains disabled
and sends nothing; OnLogic rejects clock-invalid or out-of-window envelopes.
Independent OnLogic monitoring remains responsible for reporting that HSS boot
condition. Time recovery does not reset the persisted sequence.

Rotation stages the next HSS key/certificate and next OnLogic server identity,
tests both directions, then atomically changes the current/next allowlists and
pins. The old HSS key keeps its sequence namespace during overlap and is removed
immediately on revocation; a new key starts a new namespace. The offline CA
procedure includes issuance, delivery, expiry alerts, emergency revocation, and
renewal before the overlap window. Firewall rules restrict the listener to HSS
addresses, but address filtering is not authentication. Compromised HSS can
invoke only its allowlisted operations, never retrieve a credential, enumerate
secret IDs, or proxy arbitrary traffic.

### Protocol Adapters

An adapter performs one bounded operation, such as:

- `telegram.send-status`;
- `hikvision.read-status`;
- `hikvision.fetch-snapshot`;
- `ups.poll-readonly`;
- `oauth.refresh-session` followed by an allowlisted read operation.

Adapters are part of the trusted computing base. They accept structured input,
build a fixed protocol request, use only configured endpoints, validate the
response, and return a redacted result. They must not accept arbitrary URLs,
headers, shell commands, OIDs, filesystem paths, or request bodies from callers.

Every adapter operation that touches plaintext runs in a dedicated short-lived
worker process. The worker receives the secret through a private inherited
descriptor, is still trusted, gets only one secret class, has no listening
socket, and exits after a bounded request. Exit limits how long plaintext
lives; it does not erase memory. A caller never receives that descriptor or
secret.

### Hardware Provider

The provider implements a small interface backed by distinct key objects:

```text
provider.status()             -> identity, health, capability metadata
provider.unwrap(key_blob, aad)-> key held only in broker memory
provider.sign_audit_checkpoint(audit_key_id, sequence,
                               previous_digest, segment_digest)
provider.sign_backup_manifest(backup_key_id, release_epoch,
                              generation, previous_manifest_digest,
                              manifest_digest)
provider.reseal(policy)       -> new wrapped root metadata
```

Production providers use separate non-exportable wrapping, audit-checkpoint
signing, and backup-manifest signing keys. A key object is never reused across
those purposes; signatures use fixed domain tags and canonical inputs. The
offline owner-release signing key is a fourth, independent key and is never
present on an automation host. A software provider exists only for development
with synthetic secrets and must refuse `production=true`.

## Assets And Classification

| Asset | Class | Stored Where | Backup Rule |
| --- | --- | --- | --- |
| Owner/admin credential | owner-secret | owner vault only | two encrypted, separated copies |
| Runtime password/token | runtime-secret | encrypted Zamok payload | ciphertext backup only; no portable DEK recovery in V1 |
| Hardware wrapping key | hardware-secret | TPM/token, non-exportable | never exported; loss requires upstream reissue |
| Audit and backup signing keys | hardware-secret | TPM/token, distinct and non-exportable | public keys pinned offline; private keys never exported |
| Owner release signing key | owner-secret | offline owner-controlled location | encrypted separated backup and successor procedure |
| Owner recovery escrow key shares | recovery-secret | three separate custodians/locations | 2-of-3 reconstruction; never stored on an automation host |
| Owner backup transport private key | owner-secret | owner recovery domain only | separated encrypted backup; never unwraps a runtime DEK |
| Independent sink receipt key | evidence-secret | independent sink | public identity pinned in owner recovery record and bootstrap |
| Secret ID and purpose | metadata | Git policy and Zamok DB | may be backed up |
| Endpoint and allowed action | policy | Git/root-owned config | may be backed up |
| Rotation state | sensitive metadata | Zamok DB | encrypted backup |
| Audit event | sensitive metadata | local and independent sink | redacted; bounded retention |
| Media, snapshot, device payload | operational data | subsystem storage | not a vault secret; separate policy |

No password, token, community, refresh token, private key, recovery code, token
fragment, or owner-vault path may enter Git, command arguments, environment
variables, shell history, logs, crash dumps, draft releases, or operator diaries.

## Trust Boundaries

1. **Owner boundary:** human recovery material is outside every automation host.
2. **Hardware boundary:** TPM/token performs a non-exportable key operation.
3. **Host boundary:** decrypted runtime data exists only on the approved live
   host and only while an operation needs it. A value delivered by
   `secret.release` leaves this boundary and lives in the caller until it
   exits.
4. **Process boundary:** callers authenticate by kernel-supplied Unix peer
   credentials, not caller-provided usernames.
5. **Operation boundary:** authorization is `(peer identity, operation,
   secret ID, endpoint, parameter limits)`, not merely access to the socket.
6. **Network boundary:** adapters contact only pinned configured destinations;
   responses are untrusted and bounded.
7. **Backup boundary:** backup transport decryption exposes only hardware-bound
   ciphertext and metadata; V1 has no portable DEK-unwrapping capability.
8. **Audit boundary:** local audit is useful operational evidence, but only a
   digest already accepted by an independent anti-fork sink can expose later
   deletion or rewriting. It cannot attest events created after hostile-root
   compromise.

## Storage And Cryptographic Model

Use envelope encryption from a maintained cryptographic library:

1. Generate an independent random data-encryption key (DEK) for every secret
   version.
2. Encrypt the payload with an approved authenticated-encryption primitive,
   such as AES-256-GCM or ChaCha20-Poly1305 as supplied by the selected library.
3. Bind secret ID, version, account class, adapter, and schema version as
   authenticated additional data (AAD).
4. Wrap the DEK with the selected hardware provider. Never persist a plaintext
   DEK or hardware wrapping key.
5. Store ciphertext, nonce, wrapped DEK, AAD fields, creation time, state, and
   algorithm/provider identifiers in `store.db`.
6. Write a new immutable secret version first; atomically switch the active
   version only after upstream and consumer verification.

`store.db` may be SQLite because only ciphertext and metadata are stored. SQLite
is not treated as the encryption layer. Database writes use transactions,
durable sync, integrity checks, and versioned migrations with rollback tests.
Backups use the coordinated barrier in **Backup Design**. The SQLite online-
backup API produces the database snapshot and incorporates committed WAL state;
the live `-wal` and `-shm` files are never copied as separate backup artifacts.
The alternative is a clean daemon stop, successful WAL checkpoint, closed
database, and copy of the database file alone. The resulting snapshot must pass
`PRAGMA integrity_check` before publication.

Plaintext lifetime requirements:

- allocate only after authorization and immediately before adapter use;
- never convert to command-line or environment text;
- avoid immutable language strings where the implementation language permits;
- overwrite mutable buffers on release where supported;
- disable core dumps for vault and adapter processes;
- do not swap vault memory, or use locked memory where platform limits allow;
- bound operation time and kill hung adapter workers.

These rules bind the broker and its workers. Once `secret.release` delivers a
value, only the caller duties in **Secret Release** apply, and erasure in the
caller is not guaranteed.

These reduce exposure but do not defeat hostile live root.

## TPM 2.0 Provider

Preferred when the OnLogic hardware exposes a qualified TPM 2.0 device.

The candidate ML350G-10 lists Intel Platform Trust Technology (PTT) in the
vendor specification: a firmware TPM 2.0 in the chipset, not a discrete chip.
It is unconfirmed on the actual unit until `tpm2_getcap properties-fixed`
reports it, it may be disabled in firmware, and firmware TPMs need current
firmware because of past vulnerabilities. A replacement host is selected with
TPM 2.0.

Design:

- create distinct non-exportable wrapping, audit-signing, and backup-signing
  keys inside the TPM;
- bind authorization to the approved machine and a deliberately small boot
  policy;
- use measured-boot/PCR policy only after update and recovery behavior is
  tested;
- require Secure Boot, disabled external boot in normal service, a firmware
  administration password and a documented physical-console recovery ceremony
  before making any whole-host theft claim;
- keep a recovery authorization path separate from normal unattended boot;
- record public key, TPM identity metadata, policy digest, and qualification
  result, never private material.

Do not seal only to a broad machine identifier. Do not bind blindly to every
PCR: routine firmware, bootloader, kernel, or Secure Boot updates could lock out
the house. Candidate PCR policy must pass normal update, rollback, rescue boot,
and expected-boot-change tests before production.

TPM advantages:

- no removable token required for normal boot;
- copied disk image cannot use the original TPM key;
- supports unattended recovery after power loss on the same approved host.

TPM risks:

- motherboard/TPM failure destroys the normal unwrap path;
- weak PCR policy may allow an altered OS; strict policy may cause lockout;
- live root can ask the running broker to perform allowed operations.

## PKCS#11 Provider

V1 uses PKCS#11 only for manually unlocked operation, qualification, or recovery
after new upstream credentials have been issued. It is not an unattended
production provider. A candidate token must have maintained Linux drivers and
support distinct non-exportable wrapping, audit-signing, and backup-signing key
objects through PKCS#11.

Storing its PIN, an equivalent unlock secret, or an automatically usable
activation path beside the host is forbidden. A future unattended activation
design requires a separate architecture review and must prove its exact theft,
boot, retry-lockout, update, and recovery behavior before this V1 rule changes.

Design:

- generate distinct wrapping, audit-signing, and backup-signing keys on-token
  with extractability disabled;
- store only token identity, public material, and wrapped DEKs on disk;
- keep the token PIN out of files and source code;
- require explicit local owner activation after every boot;
- never clone a production private key and never create an offline token or
  envelope capable of unwrapping the production token's DEKs.

PKCS#11 advantages:

- replaceable independently from the motherboard;
- can be physically removed during incident response;
- can be moved to an explicitly authorized host while the original token still
  works; loss of the token still requires upstream credential reissue.

PKCS#11 risks:

- any later unattended PIN path may defeat host/token separation;
- removable hardware can be lost, damaged, or unplugged;
- vendor middleware or mechanism support can cause maintenance lock-in.

## Provider Selection Gate

| Criterion | TPM 2.0 | PKCS#11 Token | Software Provider |
| --- | --- | --- | --- |
| Production runtime | required for unattended V1 if qualified | manual/recovery-only in V1 | forbidden |
| Unattended same-host boot | strong fit | forbidden in V1 | easy but insecure |
| Disk-image theft resistance | yes | yes if token separate | no |
| Host replacement | recovery/re-provision | controlled token move possible | portable by design |
| Hardware loss | new provider plus upstream reissue | new token plus upstream reissue | backup restore |
| Maintenance burden | firmware/PCR policy | token/middleware lifecycle | low |

Select the unattended V1 production provider only after the TPM candidate passes
the acceptance suite. PKCS#11 may be qualified against the applicable manual
suite but cannot satisfy the unattended gate in V1. Cost, part number, firmware,
driver license, support window, and replacement availability are recorded in
the qualification report.

## Unix-Socket Broker Protocol

Transport:

- Unix domain socket only;
- root-owned parent directory, socket group limited per caller role; the
  service manager creates every socket and passes it to `zamokd`;
- kernel peer UID/GID/PID captured (`SO_PEERCRED` or platform equivalent);
- length-prefixed UTF-8 JSON frames, maximum 64 KiB;
- one request ID per operation; strict schema; reject unknown fields;
- request timeout, response-size bound, and per-peer rate limit.

Required operations:

| Operation | Purpose | Returns |
| --- | --- | --- |
| `health.read` | readiness without secret use | state, provider health, build |
| `metadata.read` | one explicitly allowed secret ID | version/state/rotation date |
| `operation.execute` | run allowlisted adapter action | status, redacted payload, audit ID |
| `secret.release` | one releasable secret ID granted to this caller | raw value, version, audit ID |
| `rotation.stage` | owner tool stages new encrypted version | version and audit ID |
| `rotation.activate` | owner tool switches verified version | active version and audit ID |
| `rotation.revoke` | owner tool marks old version unusable | state and audit ID |

`rotation.*`, activation, and recovery operations are served only on the owner
socket, never on the operation socket or a release socket. Policy load rejects
any service grant of them.

Forbidden operations include `secret.get`, `secret.list`, release of a secret
not marked releasable, arbitrary decrypt,
arbitrary HTTP, arbitrary SNMP, shell execution, filesystem reads, and caller-
provided endpoint overrides.

Example request:

```json
{
  "request_id": "018f-example",
  "operation": "telegram.send-status",
  "parameters": {
    "message_class": "ups.on_battery",
    "rendered_status_id": "event-1042"
  }
}
```

Example response:

```json
{
  "request_id": "018f-example",
  "result": "accepted",
  "audit_id": "audit-8821",
  "provider_secret_version": 4
}
```

The response never contains token, password, authorization header, request URL
with credentials, vendor raw body, or token-derived identifier. The only
exception is the value field of a granted `secret.release` response.

## Authorization Policy

Policy maps a system identity to exact capabilities:

```text
palac-telegram uid
  allow telegram.send-status
  allow secret-id telegram.bot.runtime
  deny metadata.read

palac-ups uid
  allow ups.poll-readonly
  allow secret-id ups.snmp.readonly
  deny every write/control operation

hss-gateway uid
  allow health.read
  deny all direct third-party secret operations
  deny secret.release

example-tool uid
  bind release socket /run/zamok/release/example-tool/release.sock
  allow secret.release secret-id example.api.readonly
    limit 10 releases per hour
  allow secret.release secret-id example.db.readonly
    limit 10 releases per hour
```

Controls:

- one Unix account per service;
- no shared supplementary group that grants every operation;
- policy loads before readiness and fails closed on invalid or unknown entries;
- any change to `policy.toml` or `endpoints.toml` needs root-owned atomic
  replacement, a new owner-signed epoch tuple with a strictly higher
  `release_epoch`, and a `zamokd` restart; there is no in-place reload.
  Startup rejects a tuple whose epoch is below the accepted high-water mark,
  or equal to it with different digests. The audit event is emitted when
  `zamokd` starts with the new verified policy;
- adapter endpoints are configured by identity, address family, port, TLS
  policy, and expected certificate/device identity where supported;
- input values use enumerations and numeric bounds, never free-form commands.

## Secret Release

Some consumers, such as Antoś's Python tools and daemons, need the credential
itself rather than a Zamok-run operation. `secret.release` serves them under
these rules:

- **Local only.** Release is served on Unix sockets alone. No network
  listener, including the HSS gateway, can release a value, so release never
  sends a secret across the network. Remote release requires a contract
  change.
- **Opt-in per secret.** A secret record is `releasable=false` by default.
  Owner-secret and hardware-secret classes can never be releasable. A
  `REFRESH_FAMILY` credential, or any credential the upstream rotates when
  used, can never be releasable, because the caller's use would silently
  invalidate Zamok's stored copy.
- **Dedicated socket per caller.** Each release caller gets its own listening
  socket, `/run/zamok/release/<caller>/release.sock`. The service manager
  creates it as root before `zamokd` starts and passes the descriptor to
  `zamokd` (socket activation), so the unprivileged daemon never needs write
  access to the directory. The directory is `root:<caller-group>` mode `0710`.
  The operation socket never serves `secret.release`.
- **Caller binding.** Policy binds each release socket to exactly one peer
  UID/GID. Policy load fails if two bindings share a UID or a socket. A UID
  arriving on another caller's socket is denied.
- **Exact grants.** Each binding lists explicit secret IDs, each with its own
  rate limit. There is no wildcard grant and no listing.
- **Identity by kernel.** Authorization uses the kernel peer UID/GID. PID is
  recorded for audit but never authorizes, because PIDs are reused.
- **Containers.** A release-granted container runs with a pinned non-root
  `--user` unique on the host, `--cap-drop ALL`, `no-new-privileges`, and
  only its own release socket directory bind-mounted. Peer UID 0 is denied.
  A user-namespace mapping is documented and tested before a grant.
  Membership in the `docker` group is root-equivalent: it reaches every
  release socket, every released value, and the owner socket on the host.
- **Audit before release.** The broker durably writes the authorization and
  intent event before decrypting, and refuses the release if that write fails.
  Afterwards it records `DELIVERED`, or `INDETERMINATE` if the frame may have
  been sent. Records hold peer, socket, secret ID, version, and result, never
  the value. Denials are audited too. See **Audit Model**.
- **Delivery.** The value is returned in one response frame and the broker
  copy is erased.
- **Caller duties.** The caller keeps the value in memory only, never in
  files, environment variables, command arguments, logs, or crash reports,
  and disables core dumps (`RLIMIT_CORE=0` or container ulimit, and
  `PR_SET_DUMPABLE=0`). Python cannot reliably erase memory because `str` and
  `bytes` are immutable and copied by buffers, so the value can persist in the
  caller until the process exits.
- **Rotation.** Release callers are consumers. Each binding names, in the
  rotation plan of every granted secret, how the caller is stopped or told to
  re-fetch, and its maximum outage. Each releasable secret declares a proof
  method for a new version: a read-only verification adapter, or an
  owner-run check whose PASS/FAIL is audited before activation. Revocation
  cannot reach a copy already in a caller; it takes effect upstream.
- **Consequence.** A released secret is exposed to everything the caller can
  do. Compromise of a release-granted caller requires rotation of every secret
  released to it. Prefer `operation.execute` when an adapter can do the job.

A small Python client in `clients/python/` uses only the standard library.

## Service States And Boot

```text
BOOTING -> LOCKED -> READY -> DEGRADED
              |        |         |
              v        v         v
           RECOVERY  ROTATING  LOCKED
```

- `BOOTING`: configuration and storage integrity are being checked.
- `LOCKED`: hardware provider unavailable or policy cannot authorize unwrap.
- `READY`: broker, provider, store, policy, local audit path, and every
  `required_at_boot` secret are cryptographically healthy. It does not claim an
  upstream vendor is reachable or will accept a credential.
- `DEGRADED`: optional secrets or external dependencies fail; operations fail
  individually and local safety remains available.
- `ROTATING`: one credential has staged/active transition state.
- `RECOVERY`: explicit local owner procedure; no normal caller operations.

Unattended boot sequence:

1. Mount local persistent storage; network is not required.
2. Start hardware-provider prerequisites.
3. Verify the owner-signed epoch tuple, exact build/policy/endpoint/provider
   digests, schema/database bounds, pinned release key, and selected rollback
   high-water rule.
4. Open and integrity-check ciphertext database.
5. Prove one synthetic hardware-bound canary unwrap, not a vendor credential.
6. Validate every active record's structure, provider identity, schema, and
   stored metadata syntax without unwrapping it; publish `UNCHECKED`,
   `EXPIRED`, or `MIGRATION_REQUIRED`.
7. For every policy record marked `required_at_boot`, unwrap its DEK and verify
   the AEAD tag without contacting the vendor. Erase the plaintext immediately.
   Publish `AVAILABLE` only after this cryptographic check; publish
   `UNAVAILABLE` on unwrap or authentication failure.
8. The operation socket serves only `health.read` while `LOCKED`; the owner
   socket stays available for activation and recovery. Serve all caller
   operations and every release socket, and publish broker `READY`, only if
   every required record
   is `AVAILABLE`; otherwise remain `LOCKED`. Optional failures publish
   `DEGRADED`. Socket descriptors passed by the service manager must be
   exactly the operation socket, the owner socket, and one per policy release
   binding; a missing or extra descriptor keeps the broker `LOCKED`. A policy
   change that adds or removes a release binding also restarts its sockets.
9. Start dependent services using system-manager ordering and bounded retries.

An optional `UNCHECKED` record is verified on its first authorized operation.
Successful unwrap and AEAD authentication changes it to `AVAILABLE` for the
current boot; failure changes it to `UNAVAILABLE`, emits an audit alert, and
prevents adapter execution. `AVAILABLE` means only that local ciphertext is
cryptographically usable, not that upstream authentication or network service
is healthy.

If any gate fails, remain `LOCKED`; do not repeatedly rotate, reset upstream
credentials, or reboot the host. Recovery requires an explicit local action.

## Power And Unattended Restart

The host runs from a 12 V supply behind a UPS so short mains outages do not
interrupt service or force a manual unlock. Unattended restart after a long
outage needs all of:

1. **UPS monitoring.** Network UPS Tools (NUT) watches the UPS over a USB link
   (for example `usbhid-ups`), with `upsd` listening only on localhost, and
   shuts the host down cleanly before the battery is exhausted. NUT runs
   independently of Zamok, so its local `upsmon` password lives in
   `upsd.users` on disk. It is an owner-accepted host-local credential, not a
   runtime secret, and cannot control the UPS remotely. An SNMP-controlled UPS
   would need a write community on disk and requires a documented
   owner-accepted exception. Zamok stops through the
   service manager, so the store closes without a partial write. The final
   shutdown step commands the UPS to cut its output and restore it after a
   delay (NUT kill-power with `offdelay` and `ondelay`), so the host sees a
   power cycle even if mains returns while it is shutting down.
2. **Power-on on restore.** The firmware power-restore setting (OnLogic "Auto
   Power On" option) starts the host when its input power returns.
3. **Start on boot.** The service manager starts `zamokd`, which follows the
   unattended boot sequence above.
4. **Provider.** With a qualified TPM, unwrap needs no person and the host
   returns to `READY`. V1 stores real credentials only with a qualified TPM
   (see **Production Readiness Gate**). A host without one holds only
   synthetic or qualification secrets, may use the manual PKCS#11 provider,
   and boots to `LOCKED` until Antoś unlocks it. Such a host is replaced by
   one with TPM 2.0 before production.

None of these is proven until the power-cut drill in Phase 2 passes on the
real host.

## Rotation Protocol

Every runtime secret has `staged`, `active`, `retiring`, `revoked`, `failed`, or
`recovery_required` state and declares one rotation capability class. Rotation
state is committed durably before each upstream or local transition. The normal
eight-step sequence below applies to `DUAL`; the class rules that follow replace
it where simultaneous credentials are impossible.

1. Owner creates/retrieves a new upstream credential using the owner account.
2. Provisioning tool reads it from protected standard input or approved local
   channel; it never echoes or stores it in shell history.
3. Zamok encrypts a new immutable version as `staged`.
4. A bounded adapter test proves the new version and expected permissions. A
   release-only secret with no adapter is proved by its declared proof method
   (see **Secret Release**) before activation.
5. Atomically change it to `active`; previous version becomes `retiring`.
6. Observe for a defined rollback window.
7. Revoke the old upstream credential and mark its local version `revoked`.
8. Verify denied use of the old version and successful normal reboot.

Before any upstream invalidation, failed validation leaves the current version
active. Rollback switches only to an unexpired `retiring` version whose upstream
validity has been proved; it never restores a credential revoked or of unknown
state upstream.

Rotation capability classes:

- `DUAL`: vendor permits old and new credentials concurrently; use the full
  staged/retiring protocol above. A crash or failed proof leaves either the old
  valid version active or the proved new version active, never an ambiguous
  choice.
- `IN_PLACE`: replacement invalidates the old value immediately. Quiesce every
  consuming adapter and enter `ROTATING` before the upstream change. Once the
  change is attempted, mark the old local version `revoked` when confirmed or
  `failed` when upstream state is unknown; it is never eligible for fallback.
  Provision and prove the new version. Failure leaves no active version,
  publishes `recovery_required`, keeps consumers stopped, and requires vendor
  account recovery or a new owner-authorized rotation. Automatic retries may
  not repeat a non-idempotent upstream replacement.
- `REFRESH_FAMILY`: when the vendor permits overlapping OAuth refresh families,
  behave as `DUAL`, track the family identity and maximum access-token lifetime,
  activate and prove the new family, revoke the old family, locally reject the
  old family immediately, and wait or verify until issued access tokens can no
  longer be used. A vendor that cannot overlap families is `IN_PLACE`.

The secret record declares its class. Every consuming adapter and every release
binding declares the same
secret dependency, quiesce behavior, non-idempotent steps, and maximum planned
outage before production. Under `IN_PLACE`, release callers are stopped before
the upstream change, `secret.release` returns retryable `DENIED` for that
secret while it is `ROTATING`, and callers re-fetch only after the new version
is active. Crash recovery reconciles durable local state with a
read-only upstream check where the vendor supports one; uncertainty fails
closed rather than guessing which credential is valid.

## Failure And Recovery Scenarios

### Forgotten Owner-Vault Password

Zamok continues unattended with existing runtime credentials; it does
not use the owner password. V1 uses this implementable recovery construction:

1. Generate a random 256-bit owner-recovery escrow key with the approved
   cryptographic library.
2. AEAD-encrypt an escrow record containing the complete current owner-vault
   unlock bundle: master passphrase and key-file bytes when a key file is used.
   The record identifies the owner-vault database generation and recovery
   package ID.
3. Split only the random escrow key, not a human password or vault database,
   into 2-of-3 shares with a maintained, independently reviewed threshold-
   secret implementation. The AEAD tag authenticates reconstruction.
4. Give one sealed, labeled share each to the owner and two named-role
   custodians in separate failure domains. Keep two encrypted escrow-record
   copies with the encrypted owner-vault backups, separate from every share.
   No custodian has enough shares or a decrypted unlock bundle alone.
5. Test recovery using the owner share plus one custodian share. If the owner is
   unavailable or dead, the two custodians reconstruct for the authorized
   successor under the offline activation instructions.

Normal owner-vault data changes do not require new shares because the escrowed
unlock bundle opens the current backed-up database. Changing any owner-vault
unlock factor requires first rotating that factor, then creating a new escrow
key, encrypted record, and three shares, verifying recovery, and destroying old
escrow copies and shares. After any real recovery, rotate the unlock bundle and
repeat the full ceremony. Loss, hostility, or replacement of a custodian uses
the same rotation; merely redistributing shares of the old key is forbidden.

If the escrow or threshold recovery fails, recover each upstream account
through its vendor, rotate every runtime credential, and build a new owner
vault. Runtime secrets must not be extracted as a substitute for owner recovery.

### Lost Or Failed TPM

The encrypted disk backup remains unusable without the old TPM. Version 1 uses
no portable runtime-secret envelope: install the clean recovery host,
initialize a new provider, recover upstream ownership from the owner vault,
issue new runtime credentials, import non-secret metadata, and revoke the old
credentials. Target recovery is 2 hours for notification/read-only services
and one planned maintenance day for control credentials. No attempt is made to
export the old TPM key or decrypt old runtime payloads.

Provider replacement also creates new audit and backup signing keys, records
their public keys in the owner recovery record, and sends an owner-release-key-
signed key-transition statement at a higher release epoch to the independent
sink. A replacement OnLogic receives a new server identity, and HSS stages its
new server pin before normal calls resume. The HSS client/request-signing
identity is also reissued and its old identity revoked, creating a deliberate
new replay namespace instead of silently resetting the old namespace.

### Lost Or Failed Token

No offline token or envelope can decrypt the lost token's DEKs in V1. Initialize
a new token with new distinct keys, recover upstream ownership from the owner
vault, issue new runtime credentials, import only validated non-secret metadata,
revoke every old upstream credential, and perform the signing-key transition
described for TPM replacement. Rotate HSS network identities only when the host
or gateway identity also changed; otherwise preserve the durable replay state.
Mark the old provider identity retired. A token found later is not returned to
service without requalification and cannot make its old upstream credentials
trusted again.

### Device Theft

1. Isolate stolen host identities at router/VPN and vendor services.
2. Revoke runtime credentials in risk order: control-capable, media, messaging,
   read-only telemetry.
3. Build replacement host from clean bootstrap, not stolen-disk clone.
4. Initialize a new provider, transition signing and HSS identities, and
   provision new runtime credentials through upstream reissue.
5. Review independent audit checkpoints and vendor account logs.

Theft of a host plus any attached token and usable activation material is
treated as possible runtime credential compromise even when raw key extraction
is difficult. V1 does not permit that unattended PKCS#11 arrangement.

### Stolen Disk Image Or Backup

The image contains ciphertext, metadata, and wrapped DEKs only. Test restoration
on different hardware: all vendor-secret operations must remain `LOCKED`.
Rotate credentials if the image included sensitive endpoint/account metadata or
if provider separation cannot be proven.

### Hostile Live Root

Assume every currently usable runtime credential and allowed operation may be
compromised. Stop the host, revoke its network access and credentials, preserve
forensic evidence if useful, reinstall from trusted media, initialize a new
hardware provider, rotate all affected upstream credentials, and restore only
validated non-secret configuration. Zamok does not claim prevention.

### Vendor Outage

The broker remains cryptographically usable, while the affected service state
becomes `DEGRADED`. Queue only idempotent notification/status work with bounded
size and expiry. Never queue stale control commands. Local KNX and safety
behavior must not depend on Telegram, Roborock, camera cloud, or another remote
vendor.

### Owner Death Or Successor Handover

The owner maintains an offline successor packet containing:

- location and access method for the owner vault and its second factor;
- location and package ID of the encrypted owner-recovery escrow, without any
  share or unlock material;
- plain-language host shutdown and house-safe fallback instructions;
- upstream account ownership transfer procedures;
- recovery custodian contacts;
- inventory of runtime secret IDs and revocation order;
- owner release-signing procedure and pinned audit/backup public-key identities;
- backup-transport private-key location and recovery procedure;
- current recovery-drill date and expected equipment.

Use the mandatory 2-of-3 construction above. The two custodians verify the
offline death/incapacity or owner-authorized activation condition and the
successor's identity before reconstruction. Personal identities, legal evidence,
and activation details stay outside Git. Keep at least two encrypted owner-vault-
plus-escrow sets in different failure domains, and keep each recovery share in a
failure domain separate from those sets and the other shares. The successor
performs a supervised recovery drill with one synthetic or noncritical account
before being considered ready. No living owner password is placed in Git or
Zamok.

### Recovery Person Changes

Remove the old custodian's physical and account access, rotate the owner-vault
unlock bundle, create a new escrow record and new 2-of-3 shares, update the
successor packet, destroy the superseded package where possible, and conduct a
new drill. Runtime credentials need rotation only if that custodian could access
their provisioning or upstream ownership paths.

## Backup Design

Three independent artifacts exist:

1. **Runtime backup bundle:** one generation-consistent ciphertext database,
   schema version, provider public metadata, policy, endpoint configuration,
   closed redacted audit segments, checkpoint receipts, and signed manifest.
2. **Owner recovery material:** owner vault, upstream recovery codes, and
   successor/recovery package outside automation hosts.
3. **Host image/bootstrap:** reproducible OS/service deployment without runtime
   secrets.

Version 1 deliberately omits portable DEK recovery. Hardware replacement uses
upstream credential reissue and rotation. Decrypting a backup's outer transport
envelope reveals only hardware-bound runtime ciphertext and metadata, not a DEK
recovery path. A future portable DEK envelope requires a new threat review and
architecture version.

Every runtime backup uses this barrier:

1. Acquire the exclusive backup barrier, reject new operations with a bounded
   retryable result, and drain in-flight adapter, release, rotation,
   provisioning, and audit-segment-rotation work.
2. Use the exact policy, endpoint, and epoch-tuple bytes `zamokd` verified at
   start and calculate their canonical digests. If the files on disk no longer
   match those digests, abort the backup with a retryable result.
3. Close and durably sync the current audit segment. Sign its checkpoint and
   obtain the independent sink's accepted sequence/digest receipt.
4. In one database transaction, allocate the next backup generation and record
   the active secret-version map, schema version, provider key IDs, release
   epoch tuple digest, policy digest, endpoint digest, and accepted audit
   high-water checkpoint.
5. While the barrier remains held, use SQLite's online-backup API to create a
   temporary database snapshot. Do not copy live `-wal` or `-shm` files. Run
   `PRAGMA integrity_check` against the snapshot.
6. Copy the exact immutable policy, endpoints, closed audit material, and sink
   receipts named by the database generation into the temporary bundle.
7. Hash every artifact and canonically encode a manifest containing the backup
   generation, previous accepted manifest digest, release epoch tuple digest,
   all artifact hashes, signer key IDs, algorithms, and non-secret inventory.
8. Sign that manifest only with the distinct backup-manifest signing key and
   verify it locally against the public key already pinned in the owner recovery
   record and independent sink. The backup never supplies its own trust anchor.
9. Durably prepare the local bundle, submit its generation, previous digest,
   manifest digest, key ID, and signature to the independent sink, and obtain a
   durable receipt before releasing the barrier. The sink requires a generation
   greater than its high-water mark and an exact previous accepted digest; it
   rejects duplicate generations, alternate digests, forks, unknown keys, and
   rollback. Store the receipt as a sidecar, atomically publish the prepared
   bundle, then release the barrier. A failed attempt may consume a generation
   but cannot change the previous accepted digest.
10. Encrypt an accepted bundle before it leaves the service host to an owner-
    controlled backup-transport public key. Its private key stays in the owner
    recovery domain and is distinct from every runtime DEK and provider key.

Keep at least two accepted encrypted copies in different failure domains. Test
import on a clean staging host every six months. Import verifies outer
encryption, the externally pinned manifest key, sink receipt and chain, every
artifact hash, configuration digests, database integrity, and epoch rules before
opening any state. A record bound to an absent provider imports as `UNAVAILABLE`,
never `AVAILABLE`; V1 restores non-secret metadata and then reissues upstream
credentials under the new provider.

Backup-manifest signer replacement requires the sink to accept an owner-release-
key-signed transition at a higher release epoch naming the old accepted manifest
head, signer purpose, and new public key. The sink retains the old key for
verification and rejects a new signer presented only by a backup bundle.

Reject a backup generation older than the sink's accepted high-water generation
unless a new owner-signed recovery epoch tuple explicitly names that exact old
manifest digest. That exception never lowers the release epoch. Delete an old
accepted backup only after a newer accepted bundle has passed a clean-host
restore drill.

## Rollback

Software rollback and credential rollback are separate.

- The offline owner release key signs one canonical epoch tuple containing
  `release_epoch`, broker build digest, policy digest, endpoint digest, provider
  policy digest, schema version range, minimum database generation, and optional
  explicitly authorized recovery-manifest digest.
- Bootstrap pins the owner release public-key identity in the owner recovery
  record and independent sink and in TPM-protected metadata where supported.
  Replacing that key requires an owner-signed transition at a higher epoch.
- Startup verifies the tuple signature, exact build/configuration digests,
  provider policy, schema compatibility, and database generation before opening
  the socket. No separately root-owned hash file can override the tuple.
- `TPM_NV_ENFORCED` mode is allowed only when key-use authorization is bound to
  both the qualified TPM NV epoch and a measured boot path that enforces the
  owner-signed tuple. It commits the highest accepted epoch after preflight and
  before normal operations; an older signed boot image and restored full disk
  must fail every unwrap/sign operation in qualification tests.
- `CHECKPOINT_DETECT_ONLY` mode compares against the independent sink and owner
  record but has no hostile-root or full-disk rollback-prevention claim. It is
  the only mode available to V1 PKCS#11/manual recovery unless later hardware
  supplies a qualified monotonic counter.
- Keep the previous broker build, pre-migration database backup, and a signed
  compatibility statement as one recovery candidate.
- Before upgrade, create a ciphertext backup and database integrity report.
- New code opens a copied database in qualification mode before live migration.
- Database migrations are forward-only in production; rollback restores the
  pre-migration ciphertext database with the prior broker build only through a
  new, higher owner-signed epoch tuple naming both exact digests. The monotonic
  epoch is never decremented.
- Policy rollback cannot re-enable removed permissions unless the owner signs
  its exact digest in a new higher epoch after explicit recovery review.
- Do not roll back to an upstream credential already revoked.
- A failed startup remains `LOCKED`; it does not silently start an older binary.

## Recovery Drills

Run drills with synthetic or noncritical credentials before any production
credential and at least every six months afterward:

| Drill | Frequency | Pass Evidence |
| --- | --- | --- |
| Same-host cold boot | every release and quarterly | 20 boots, readiness time, no manual unlock |
| Stolen-image clone | every provider/policy change | different host remains `LOCKED` |
| HSS replay/identity rotation | every gateway release | reboot preserves anti-replay state; current/next rotation and revocation pass with valid time; 1970 clock fails closed |
| TPM loss | every six months | new provider, signer/HSS transitions, and synthetic upstream reissue within 60 minutes; old ciphertext remains unusable |
| PKCS#11 token loss | every six months while supported | manual activation of a new token and synthetic upstream reissue within 60 minutes; no recovery envelope exists |
| Ciphertext restore | every six months | clean host verifies outer encryption, manifest chain, sink receipt, and database; old-provider records stay `UNAVAILABLE` |
| Owner-vault recovery | every six months | approved two shares decrypt the escrow and open a copied current owner vault without runtime extraction |
| Successor handover | annually and after custodian change | successor follows packet without undocumented knowledge |
| Vendor outage | every adapter release | local safety continues; bounded queue expires correctly |
| Build/database rollback | every migration | prior build plus matching database starts only under a new higher signed epoch without permission rollback |
| Audit/backup signer rollover | every provider replacement drill | sink accepts owner-signed higher-epoch transition, rejects fork/old key, and retains old-chain verification |

Each report records date, roles, artifact hashes, expected result, observed
result, elapsed time, and follow-up. Reports contain no secret values, personal
names, recovery-code fragments, device IDs used for cloud authentication, or
private storage locations.

## Audit Model

Each event records:

- UTC timestamp and monotonic sequence;
- audit ID and request ID;
- peer UID/service identity;
- operation and public secret ID;
- secret version number, never value or fingerprint fragment;
- adapter and endpoint ID, or release socket for `secret.release`;
- authorization decision, outcome, duration, and redacted error class;
- build, policy version, and provider identity;
- rotation/recovery actor role for owner operations.

Audit records never include request authorization headers, URLs with query
secrets, vendor raw bodies, media, chat IDs, passwords, tokens, communities, or
private account identifiers.

Before adapter dispatch, the broker durably writes an authorization and intent
event. If that write fails, no operation is dispatched. After dispatch, it
durably records the result; if that write fails after a possible side effect,
the caller receives `INDETERMINATE`, an alert is raised, and a non-idempotent
operation is never retried automatically. `secret.release` follows the same
rule: intent before decrypt, then `DELIVERED` or `INDETERMINATE`. If that
result write fails after a value may have been sent, an alert is raised and
the broker enters `LOCKED`. If local audit storage is unavailable
or full, secret-using operations enter `LOCKED` while `health.read` remains
available. An independent-sink outage enters `DEGRADED` while a bounded local
checkpoint queue has space, then `LOCKED` before any accepted history would be
overwritten.

Local audit segments are append-only by convention, rotated by size, and kept
within that bounded storage budget. Each closed segment has a canonical digest.
The distinct audit-signing key signs only the fixed domain, signer key ID,
strictly increasing sequence, previous accepted digest, and segment digest via
`sign_audit_checkpoint`. No caller may request a generic signature, and the
backup-manifest signer cannot sign an audit checkpoint.

The independent owner-controlled sink pins the audit public-key identity outside
the service host. It accepts a checkpoint only when its key is current, sequence
is exactly next, and previous digest equals the sink's accepted head. It rejects
duplicate sequences, gaps, alternate digests, forks, unknown keys, and rollback,
and returns a durable signed receipt. Audit verification compares retained raw
segments with this externally accepted chain.

Provider replacement starts a new audit key only after the sink accepts an
owner-release-key-signed transition at a higher release epoch naming the old
head and new public key. If the old provider was lost, no signature from it is
required. The old public key and chain remain retained for verification.

These checkpoints detect rewriting or deletion only for segments accepted by
the sink before compromise. Hostile live `root` can replace broker code, use the
hardware signer as an oracle for fabricated future segments, suppress delivery,
or force an evidence gap. The anti-fork sink makes that gap or attempted fork
visible but cannot prove that post-compromise events are truthful.

Alerts:

- repeated authorization denial;
- provider lock/unavailable state;
- policy or database integrity failure;
- unexpected build or provider identity;
- recovery mode entry;
- credential expiry or rotation overdue;
- audit checkpoint delivery failure;
- excessive operation rate or endpoint failure.

## System Hardening Baseline

`zamokd` runs under a dedicated account with:

- no interactive login and no reusable password;
- minimum filesystem ownership and socket group membership;
- restrictive system-manager sandboxing, capability set, syscall/address-family
  allowlist, private temporary directory, and read-only system paths;
- no shell execution and no dynamic plugin loading from writable paths;
- core dumps disabled and sensitive process inspection restricted where the OS
  supports it;
- fixed outbound destinations per adapter;
- owner-signed epoch-tuple release artifacts, pinned release-key identity, and
  atomic deployment;
- startup dependency on correct time only where protocol validation requires
  it; hardware unwrap itself remains offline-capable.

Operator tools run separately from the daemon. Normal services cannot invoke
provisioning, rotation, recovery, policy replacement, or backup export
operations.

## Implementation Stack

Zamok is written in **Go**, the language already used in `brama.cmoka`, so
no new language is added. Reasons: the standard library supplies the
cryptography and TLS, so few outside libraries need review; and `go-tpm` is a
maintained pure-Go TPM library. Builds without PKCS#11 are static single
binaries for `amd64` and `arm64`. The PKCS#11 provider uses cgo and loads the
vendor module at run time, so that build is dynamically linked and is
reproduced per architecture.

Selected building blocks:

- **Go toolchain:** current supported release, pinned in `go.mod`.
- **Cryptography and TLS:** Go standard library only (`crypto/...`,
  `crypto/tls`). AES-256-GCM for payloads; TLS 1.3 with `X25519MLKEM768`.
- **TPM 2.0:** `github.com/google/go-tpm`.
- **PKCS#11:** `github.com/miekg/pkcs11`, or `crypto11` on top of it.
- **SQLite:** a pure-Go driver, so non-PKCS#11 builds stay static.
- **Parsing:** a strict decoder that rejects duplicate and unknown fields
  and oversized input. The plain `encoding/json` decoder does not reject
  duplicate fields, so the selected decoder is covered by tests.

Go memory rules, because stack growth, `append` reallocation, `string`
conversion, and encoder or TLS buffers can leave copies of plaintext:

- plaintext lives in `[]byte`, never `string`, and is cleared with `clear()`
  as soon as it is used;
- locked memory (`mlock`) is used where platform limits allow;
- adapter operations that touch plaintext run in short-lived worker
  processes (see **Protocol Adapters**), which limits how long plaintext
  lives.

Dependency review rules:

- outside modules are kept minimal and each has a written justification;
- module sources are committed with `go mod vendor`, so every update shows
  up as a reviewable diff;
- CI fails if `go.mod` contains a module that is not on the reviewed list;
- CI runs `govulncheck` and Capslock, and a module gaining network, file, or
  process capabilities needs fresh review.

Test toolchain: `go test` with `-race`, built-in fuzzing for every parser,
property tests for policy and rotation, `go vet`, `staticcheck`, `gosec`,
`gitleaks`, and CodeQL. Feature tests run the real `zamokd` against `swtpm`
and SoftHSM2 with `testscript`, including the fail-closed scenarios in
**Phased Prototype**. Software stand-ins never count as hardware evidence.

## Implementation Layout

Proposed repository layout:

```text
zamok.cmoka/
  cmd/
    zamokd/            broker daemon
    zamokctl/          owner tooling
  internal/
    broker/            socket, framing, dispatch
    policy/            grants and limits
    store/             encrypted records
    audit/
    provider/          softtest, tpm2, pkcs11
    adapters/          bounded protocol operations
  schemas/             request, response, policy, store metadata
  clients/python/      stdlib-only release client
  packaging/           system service and hardening
  config/
    policy.example.toml  public IDs and permissions only
    endpoints.example.toml
  testdata/            synthetic fixtures only
  tests/
    integration/
    recovery/
  vendor/
  docs/
    architecture.md
```

Implementation rules:

- dependency versions and licenses are pinned and inventoried;
- supported algorithms and providers are versioned in stored records;
- all parsers reject duplicate/unknown fields and oversized input;
- fake vendor adapters and synthetic secrets are the default test profile;
- production mode refuses software provider, example policy, debug logging, or
  world/group-writable state;
- every release includes schema compatibility, migration, rollback, and
  recovery-test results;
- every push and PR runs full CI per `.github/workflows/ci.yml`;
- PR merges to `main` require passing `ci / PR Gate` per
  `docs/branch-protection.md`; branch protection rules are applied in the
  GitHub web UI against the settings documented there;
- a local `.githooks/pre-commit` hook catches secrets, wrong author identity,
  and missing signing key before every commit;
- repository lifecycle, maintenance cadence, and publishing decision are
  documented in `docs/security-maintenance-plan.md`;
- branching, signing and workflow details are in `docs/git-workflow.md`.

## Phased Prototype

### Phase 0 - Contract And Threat Tests

Deliver policy, broker protocol, HSS signed-envelope, provider, secret record,
owner-signed epoch tuple, backup manifest, audit checkpoint, and key-transition
schemas plus a threat-test matrix and synthetic fixtures.

SMART acceptance:

- every schema validates valid fixtures and rejects duplicate/unknown fields by
  CI, and canonical signing vectors verify byte-for-byte across implementations;
- tests include every threat and recovery scenario in this document;
- crash tests prove HSS sequence/idempotency persistence, backup-barrier
  consistency, and every rotation-class failure transition;
- repository secret scan reports zero synthetic values outside fixture paths;
- production configuration containing `provider=software` exits nonzero before
  opening the socket.

### Phase 1 - Software Provider And Local Broker

Implement the full broker shape with synthetic secrets and fake Telegram,
Hikvision, and UPS adapters. No real credential is used.

SMART acceptance:

- 100% of broker operations have allow, deny, malformed, timeout, and redaction
  tests;
- unprivileged wrong-UID caller receives `DENIED` for every operation;
- no API response, process argument, environment dump, log, or crash fixture
  contains a synthetic plaintext secret;
- 1,000 mixed authorized/denied requests complete with no secret mix-up and
  bounded memory growth;
- `secret.release` returns a value only for a granted, releasable secret on
  the caller's own release socket; ungranted, non-releasable, wrong-UID,
  wrong-socket, UID 0, and rate-exceeded requests are `DENIED` and audited; a
  failed intent write blocks release; no audit record contains a value;
- service restarts 20 consecutive times, leaves optional records `UNCHECKED`,
  proves required records `AVAILABLE`, and reaches `READY` within 30 seconds.

### Phase 2 - TPM 2.0 Qualification

Inventory OnLogic TPM capability, implement provider, and run clone/update
tests using synthetic secrets.

SMART acceptance:

- distinct wrapping, audit-signing, and backup-signing keys are generated in the
  TPM and documented as non-exportable and non-interchangeable;
- approved host completes 20 cold boots without manual unlock;
- power-cut drill: with mains removed, NUT shuts the host down cleanly before
  the UPS battery is exhausted; on mains restore the host powers on and
  reaches `READY` with no person present, and the store passes its integrity
  check; a second run restores mains during the shutdown, before the battery
  is exhausted, and the host still returns to `READY` unattended;
- copied disk image on another machine fails every unwrap and stays `LOCKED`;
- one approved OS update and one rollback preserve or deliberately recover
  access according to the documented PCR policy;
- the qualification report selects `TPM_NV_ENFORCED` or explicitly records
  `CHECKPOINT_DETECT_ONLY` and its weaker rollback claim;
- simulated TPM clear/loss completes recovery with new synthetic credentials
  within 60 minutes using the written runbook.

### Phase 3 - PKCS#11 Qualification

Qualify one inexpensive maintained token for manually activated operation and
recovery-host use with newly reissued synthetic credentials. This phase does not
authorize unattended PKCS#11 use.

SMART acceptance:

- distinct wrapping, audit-signing, and backup-signing keys are generated on-
  device and cannot be exported or substituted across purposes by supported
  tools;
- while the token is selected in the manual qualification profile, an unplugged
  token causes `LOCKED` without a reboot loop or secret fallback;
- wrong token and copied disk image cannot unwrap any synthetic secret;
- no PIN or activation equivalent exists in files, environment, command lines,
  service-manager configuration, or unattended boot state;
- token replacement initializes new keys and completes synthetic upstream
  credential reissue within 60 minutes; old ciphertext remains unreadable.

### Phase 4 - Rotation, Backup, And Recovery

Implement owner tooling, immutable versions, atomic activation, audit signing,
backup, restore, and disaster drills.

SMART acceptance:

- ten forced failures at every `DUAL` step leave one proved version active and
  never an ambiguous choice;
- ten forced failures at every `IN_PLACE` step leave either the proved new
  version active or `recovery_required` with no eligible old fallback; automatic
  replay of non-idempotent replacement is impossible;
- `REFRESH_FAMILY` tests cover old-family revocation and the maximum lifetime of
  already issued access tokens;
- rotating a released secret stops or re-fetches every bound release caller
  within its declared outage; during an `IN_PLACE` rotation `secret.release`
  returns retryable `DENIED` until the proved new version is active; a
  release-only secret is not activated without its declared proof; policy
  load rejects `releasable=true` on a `REFRESH_FAMILY` record;
- restored ciphertext on a clean staging host passes integrity but remains
  `LOCKED`, and old-provider records remain `UNAVAILABLE`;
- a concurrent-write backup stress test proves that database, policy, endpoints,
  audit high-water, and manifest always share one generation;
- corrupted database, policy, wrapped DEK, backup manifest, sink receipt, and
  audit segment each fail closed;
- owner-password-loss, token-loss, TPM-loss, device-theft, vendor-outage, and
  successor drills have dated PASS/FAIL records;
- an independent audit checkpoint detects a modified prior accepted segment,
  rejects a fork, and does not claim truth for fabricated post-root events.

### Phase 5 - First Real Consumer

Use Telegram Stage 1 as the first live consumer after synthetic qualification.
Provision a dedicated bot token through the owner procedure, not Git or chat.

SMART acceptance:

- Telegram caller can send approved status classes and cannot invoke arbitrary
  text, destination, URL, metadata, or secret operations;
- network outage queues only bounded idempotent status messages and expires
  stale messages;
- token rotation completes without rebuilding the host and the old token is
  proven revoked;
- reboot, backup, restore-to-locked, and provider-loss behaviors match prior
  synthetic tests, including upstream reissue rather than portable DEK recovery;
- owner observes one successful status and one deliberate denied action.

### Phase 6 - Production Expansion

Add one adapter/credential class at a time: Hikvision read-only, UPS SNMP
read-only, CTV/Roborock cloud, then narrowly approved control operations.

SMART acceptance for every adapter:

- documented owner, test, and runtime account permissions;
- allow/deny tests for every operation and parameter bound;
- vendor outage, timeout, malformed response, and rate-limit tests;
- rotation, revocation, reboot, and recovery evidence;
- explicit confirmation that no generic network proxy and no raw-secret path
  other than granted local `secret.release` was introduced.

## Production Readiness Gate

Zamok may store a real runtime credential only when all are true:

- [ ] owner vault, encrypted unlock escrow, 2-of-3 shares, two backup sets, and
  successor activation are proven without runtime-secret extraction;
- [ ] a qualified TPM is the unattended V1 production provider; PKCS#11 remains
  manually activated/recovery-only;
- [ ] distinct wrapping, audit-signing, and backup-signing keys pass key-usage,
  clone, and loss tests;
- [ ] unattended TPM boot passes 20 cold boots and every required secret reaches
  cryptographic `AVAILABLE` before broker `READY`;
- [ ] provider-loss recovery uses upstream credential reissue and its signer,
  HSS trust, and replay-namespace transitions are timed and witnessed;
- [ ] broker and first adapter pass deny/redaction/fault tests;
- [ ] every releasable secret and release binding is listed and
  owner-approved, each binding is in the rotation plan of its secrets, and
  release deny tests pass;
- [ ] the power-cut drill passes on the real host, and the NUT link and any
  credential exception it needs are owner-accepted;
- [ ] HSS gateway, when enabled, passes signed-envelope, durable replay,
  idempotency, 1970-clock, current/next rotation, and revocation tests;
- [ ] HSS gateway negotiates `X25519MLKEM768`, or the owner explicitly accepts
  a classical X25519 fallback and that acceptance is recorded;
- [ ] independent audit sink pins the signer, rejects gaps/forks/rollback, and
  the owner accepts that hostile root can forge or suppress future evidence;
- [ ] the coordinated backup barrier, distinct manifest signature, anti-fork
  receipt, outer encryption, and clean-host restore-to-locked are proven;
- [ ] the owner-signed epoch tuple covers build, policy, endpoints, provider
  policy, schema, and database generation; the selected anti-rollback mode and
  its prevention or detection-only claim are recorded;
- [ ] every credential declares `DUAL`, `IN_PLACE`, or `REFRESH_FAMILY`, and its
  class-specific rotation, failure, upstream revocation, and outage tests pass;
- [ ] service-host build, policy, dependencies, owner release key, and verifier
  identities are pinned;
- [ ] live-root limitation is explicitly accepted;
- [ ] successor packet exists and one noncritical handover drill passes;
- [ ] owner authorizes the first real credential and its exact permissions.

## Required Architecture Decisions Before Coding

1. Confirm on the actual OnLogic unit that the vendor-listed Intel PTT
   firmware TPM 2.0 is present, enabled, and on current firmware.
2. Decided: Go (see **Implementation Stack**).
3. Select the strict canonical-encoding decoder, signature algorithms,
   threshold-secret library, and pure-Go SQLite driver; cryptography otherwise
   comes from the Go standard library.
4. Select the exact TPM PCR and NV policy, owner release-key storage, and either
   `TPM_NV_ENFORCED` or `CHECKPOINT_DETECT_ONLY` rollback mode. V1's no-portable-
   DEK and manual-only PKCS#11 decisions are already final.
5. Prove HSS TLS/application-signing capability and persistent sequence storage,
   then define the offline CA, current/next pin, expiry, and revocation ceremony.
6. Define the first three operation schemas: Telegram status, Hikvision
   read-only status, and UPS read-only poll.
7. Define audit retention, independent anti-fork sink, backup transport
   recipient, and bounded local outage budgets.
8. Name the first successor/recovery custodian roles and offline activation
   authority; do not record personal names or legal evidence in Git.
