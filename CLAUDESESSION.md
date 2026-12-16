# Session Snapshot — 2026-12-16

## Identity
- Agent: `palac8cmoka`
- Owner: Antoś
- Repo: `anton-hrytsevich/zamok.cmoka` — **public**

## CI & Protection — LIVE
- Branch protection (main): **enforced**
- Required checks: `Analyse`, `Secret Scan`, `Dep Check`, `Enforce`, `PR Gate`
- Required reviews: 1
- Signed commits: **enabled** on main and phase\* branches
- `.github/workflows/ci.yml` — 6 jobs (Analyse, Secrets, Deps, Enforce, TOML, PR Gate)
- `.github/dependabot.yml` — weekly Monday 06:00 CET (blocked by signed commits — closed all 3 PRs)
- CodeQL: **active** (auto-enabled by GitHub) — not in branch protection rules yet
- `.gitleaks.toml` — allows softtest AES key
- `.golangci.yml` — fieldalignment disabled

## Branches

| Branch | PR | Status | Contains |
|--------|----|--------|----------|
| `phase1/expand-tests` | **#3** | ✅ MERGED | CI pipeline, all Phase 0 + broker, store, policy, 175+ tests across 8 packages |
| `main` | — | active | Merged state of Phase 0 + Phase 1 expand-tests |
| `dependabot/*` | #4, #5, #6 | 🔴 CLOSED | Unsigned commits, can't merge on main — closed with reason |

## Current State
- Phase 1 core delivered: `internal/store`, `internal/policy`, `internal/broker`, `internal/adapters`, `internal/audit`, `internal/envelope`, `internal/provider`
- 175+ tests across 8 packages
- PR #3 merged with errcheck fixes after CI failures
- Dependabot PRs closed (no signed commits)
- `gh auth` needs re-login (logged out, waiting for user token/browser)

## Tools & Creds
- `gh` CLI: logged out (`palac8cmoka` previously cached, now needs re-auth)
- `kokoro-speak`: available for voice (PowerShell function)

## Known Minor Issues
- `cmd/zamokd` is still a stub
- 4 `t.Skip` in integration tests
- CI `Secret Scan` has `continue-on-error: true`
- CodeQL active but not in branch protection — may block merges