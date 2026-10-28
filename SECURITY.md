# Security

## Never in Git

No secret value enters this repository, its
issues, PRs, releases, CI logs, or chats:

- passwords, tokens, token fragments, OTPs;
- private keys, key files, TPM/PKCS#11 blobs;
- SNMP communities, session caches (`*.pkl`);
- the owner KeePassXC database or its paths;
- recovery shares, escrow records, unlock data;
- device serials, owner names, user names.

Git holds schemas, secret IDs, policy, synthetic
fixtures, and tests only.

## Rules

- Tests use fake adapters and synthetic secrets.
- Code reads a secret ID, never a literal value.
- Logs carry secret IDs and PASS/FAIL only.
- No secret in command arguments, environment
  dumps, crash reports, or shell history.
- Production mode refuses the software provider,
  example policy, and debug logging.
- Credential, root, and live-device actions stay
  owner-visible and fail closed.

## Reporting

A leaked value is revoked and rotated upstream
first, then removed from history. Tell Antoś
directly. Never paste the value into an issue.
