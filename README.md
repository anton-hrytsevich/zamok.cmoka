# zamok.cmoka

Runtime secret broker for Palac Cmoka. Previous
name: `vault.cmoka` (working name Dragon Vault).

Zamok keeps minimum-rights runtime credentials
and runs allowlisted operations for smart-home
services. Callers get results; a raw secret goes
only to a local caller with an explicit, audited
release grant. Written in Go.
It is not the owner password manager.

## Status

Design only. No code, no real secrets.

## Layout

- `docs/architecture.md` - architecture contract,
  threat model, recovery, phased prototype.
- `docs/git-workflow.md` - branch, identity, push.
- `SECURITY.md` - secret handling rules.
- `AGENTS.md` - agent contract.
- `ops-probes.json`, `schema/ops-probes.schema.json` - shared test-data format
  from runbook.cmoka#18; synthetic, abstract data only.

## Related

- `palac.cmoka` - house server, apps, docs.
- `varta.cmoka` - service host software.
