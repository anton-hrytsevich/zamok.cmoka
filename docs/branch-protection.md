# Branch Protection

## Status: LIVE

All rules below are **enforced** by GitHub.
The merge button is blocked unless all pass.

Applied 2026-12-14. Repo is public — all GitHub
Free features active.

## Rule: `main`

| Setting | Value | Enforced |
|---------|-------|----------|
| Require pull request before merging | ✅ | ✅ |
| Required approvals | 1 | ✅ |
| Dismiss stale reviews | ✅ | ✅ |
| Require review from Code Owners | ✅ | ✅ |
| Require status checks to pass | ✅ | ✅ |
| Status checks | `ci / Analyse`, `ci / Secret Scan`, `ci / Dep Check`, `ci / Enforce`, `ci / PR Gate` | ✅ |
| Require branches up to date | ✅ | ✅ |
| Require signed commits | ✅ | ✅ |
| Include administrators | ✅ | ✅ (no bypass) |
| Allow force pushes | ❌ | ✅ |
| Allow deletions | ❌ | ✅ |

## Rule: `phase*`

| Setting | Value | Enforced |
|---------|-------|----------|
| Require signed commits | ✅ | ✅ |
| Allow force pushes | ✅ (topic branch cleanup) | ✅ |

## Security & Analysis

All enabled in repo Settings:

- ✅ Secret scanning
- ✅ Secret scanning push protection
- ✅ Dependabot alerts
- ✅ Dependabot security updates
- ✅ Automatically delete head branches

## CI Checks

| Check | What it catches |
|-------|-----------------|
| `ci / Analyse` | Broken code, lint, format, vet, test failures |
| `ci / Secret Scan` | Accidental commit of tokens/passwords |
| `ci / Dep Check` | Known vulnerable dependencies (govulncheck) |
| `ci / Enforce` | Unsigned commits outside range, bad branch name |
| `ci / PR Gate` | Aggregate of all above — blocks merge |

## Local Enforcement

```powershell
git config core.hooksPath .githooks
make hooks
```