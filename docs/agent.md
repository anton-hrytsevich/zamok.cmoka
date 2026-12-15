# Agent Guide — zamok.cmoka

## Role

The agent implements Zamok, the runtime secret broker
for Palac Cmoka. The architecture contract is
`docs/architecture.md`. The agent follows the phased
prototype (Phase 0–6) and every change must keep both
code and contract consistent.

## Identity

- **Owner:** Antoś
- **Git identity:** `palac8cmoka`, ssh-signed
- **Commit prefix:** `palac8cmoka`

## Context Recovery

From any message, the agent must determine:

1. **Current phase** — check `docs/architecture.md`
   Phased Prototype section. Phase gates are SMART
   acceptance criteria; nothing ships without them.
2. **Current branch** — topic branch off `main` for
   the current phase. Never work directly on `main`.
3. **Staged vs committed** — `git diff --cached` shows
   what is ready. Unstaged work is incomplete.
4. **Open PR** — the latest PR on this topic branch is
   the current delivery. No out-of-PR changes to `main`.

### Quick orientation

```
git log --oneline -5
git branch --show-current
git diff --cached --stat
```

## Phases

| Phase | Goal | Acceptance |
|-------|------|------------|
| 0 | Schemas, fixtures, threat matrix | Every schema validates valid fixtures and rejects unknown fields; threat coverage complete |
| 1 | Software provider + local broker | Full broker with synthetic secrets, fake adapters, socket auth |
| 2 | TPM 2.0 qualification | OnLogic TPM tested, 20 cold boots, power-cut drill |
| 3 | PKCS#11 qualification | Manual-activation token operational |
| 4 | Rotation, backup, recovery | Owner tooling, atomic versions, audit, disaster drills |
| 5 | First real consumer | Telegram Stage 1 live |
| 6 | Production expansion | Hikvision, UPS, CTV, Roborock |

Current progress is recorded in the PR description and
the phase's SMART acceptance checklist.

## Working state

- All work is on topic branches from `main`.
- Tests must pass before commit: `go test ./...`
- The Triad test suite (`tests/triad/`) proves security
  for every change: Sender, Receiver, Thief.
- The staged diff is reviewed before every commit.
- The agent never pushes or merges to `main`.

## Security invariants (never broken)

1. No secret value in Git, logs, args, env.
2. Tests use synthetic secrets only.
3. `secret.release` is the only raw-value path.
4. Softtest provider refuses `production=true`.
5. Forbidden ops (`secret.get`, `secret.list`) are never
   in the allowlist.

## Communication

- Voice notifications for questions, blockers, finishes.
- Caveman mode for output compression.
- Antoś is named `Antoś`, not `you`.
- Report blockers precisely with file:line.