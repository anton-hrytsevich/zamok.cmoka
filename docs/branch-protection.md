# Branch Protection

These settings must be applied in the GitHub web UI:
`Settings > Branches > Add branch protection rule`.

## Rule: `main`

| Setting | Value |
|---------|-------|
| Require pull request reviews | ✅ |
| Required approvals | 1 |
| Dismiss stale reviews | ✅ |
| Require review from Code Owners | ✅ |
| Require status checks | ✅ |
| Status checks | `ci / Analyse`, `ci / Secret Scan`, `ci / Dep Check`, `ci / Enforce`, `ci / PR Gate` |
| Require branches up to date | ✅ |
| Require signed commits | ✅ |
| Include administrators | ✅ |
| Lock branch | ❌ |
| Allow deletions | ❌ |
| Allow force pushes | ❌ |

## Rule: `phase*`

| Setting | Value |
|---------|-------|
| Require signed commits | ✅ |
| Allow force pushes | ✅ (topic branch cleanup) |

## Local enforcement

Install the hook:
```powershell
git config core.hooksPath .githooks
```

Or run `make hooks`.

## CI status

All PR checks run automatically via `.github/workflows/ci.yml`.
Merge is blocked unless the `PR Gate` job passes.

## What each check protects against

| Check | Threat |
|-------|--------|
| `analyse` | Broken code, lint, format, vet errors |
| `secret scan` | Accidental commit of tokens/passwords |
| `dep check` | Known vulnerable dependencies |
| `enforce` | Unsigned commits, bad PR/branch naming