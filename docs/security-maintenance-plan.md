# Security & Maintenance Plan

How zamok.cmoka stays protected, current, and
supportable across its lifecycle. Published repo
gets free GitHub tooling; private repo gets less.

## 1. Current State (2026-12-14)

| Dimension | Status | Risk |
|-----------|--------|------|
| Repo visibility | **Public** | Low — no secrets in repo |
| CI checks | 6 jobs (Analyse, Secrets, Deps, Enforce, TOML, PR Gate) | Low |
| Branch protection | **Enforced** — all 5 status checks, 1 review, signed commits | ✅ **Live** |
| Required PR reviews | 1 approval + CODEOWNERS | ✅ Live |
| Required signed commits | Enabled on `main` | ✅ Live |
| Dependabot | Configured at `.github/dependabot.yml` | Runs |
| Secret scanning (GitHub native) | Enabled + push protection | ✅ Free on public |
| Secret scanning (Gitleaks CI) | `.gitleaks.toml` allowlist | ✅ Double coverage |
| Go vuln check | `govulncheck` in CI (Go 1.23, no vulns) | Low |
| githooks | `.githooks/pre-commit` installed | Manual |
| Code review | AGENTS.md mandates review before commit | Manual + GitHub enforced |
| Architecture docs | Up-to-date | Low |

## 2. The Free-Plan Gap

GitHub Free on a **private** repo does **not** enforce:

| Feature | Public Repo | Private Repo (Free) | Risk |
|---------|------------|-------------------|------|
| Branch protection rules | ✅ Enforced | ❌ Inert UI | Anyone can push to `main` |
| Required status checks | ✅ Blocks merge | ❌ Ignored | Red CI can merge |
| CODEOWNERS | ✅ Auto-requests review | ❌ Not loaded | No mandatory reviewer |
| Required pull request reviews | ✅ Blocks merge | ❌ Ignored | Direct push possible |
| Draft PRs | ✅ | ❌ | - |
| Code scanning / secret scanning (GitHub native) | ✅ Free | ❌ | Gitleaks in CI covers this |
| Repository rulesets | ✅ Enforced | ❌ Inert | - |

What **does** work on private Free:
- CI runs (2,000 Actions min/month)
- Dependabot alerts
- Issues, Projects, Wikis
- PR templates, issue templates
- Collaboration (unlimited collaborators on private)
- githooks (local enforcement)

## 3. Options: Publish vs Pay vs Accept Risk

### Option A: Make Repo Public (Recommended)
Make `zamok.cmoka` **public** (MIT or Apache 2.0).

**Gains** on Free plan:
- ✅ Branch protection rules enforced
- ✅ Required status checks block merge
- ✅ CODEOWNERS auto-requests reviews
- ✅ GitHub native secret scanning
- ✅ GitHub native code scanning (CodeQL)
- ✅ Draft PRs
- ✅ Unlimited Actions minutes (no 2000 cap)
- ✅ Dependabot version updates + security alerts
- ✅ Community pattern: security-by-design repo

**Losses**:
- Code visible to everyone (but repo has **zero** real secrets —
  SECURITY.md already enforces this)
- Must add a license file

**Risk assessment**: Repo already contains **only** schemas,
tests with synthetic secrets, and public config examples.
The architecture explicitly says no credentials in Git.
Publishing fits the project's security-by-design philosophy.

### Option B: Upgrade to GitHub Pro ($4/month)
Personal account, not organization.

**Gains**:
- All branch protection enforced on private repo
- CODEOWNERS + required reviews
- Codespaces access
- 3,000 Actions minutes
- 2 GB Packages

**Losses**: $4/month forever.

### Option C: Accept the gap
Stay private, live with no enforcement.

**Mitigations** we already have:
- CI runs but cannot block merge
- AGENTS.md + manual review discipline
- githooks pre-commit
- Signed commits

**Residual risk**: One rogue push to `main` bypasses all checks.

## 4. Recommendation

**Go public with MIT license.** Then configure:

```
Settings > Branches > Add branch protection rule (main)
  Require pull request before merging          ✅
  Require approvals: 1                          ✅
  Dismiss stale reviews                         ✅
  Require review from Code Owners               ✅
  Require status checks                         ✅
    ci / Analyse
    ci / Secret Scan
    ci / Dep Check
    ci / Enforce
    ci / PR Gate
  Require branches up-to-date                   ✅
  Require signed commits                        ✅
  Include administrators                        ✅
```

CI runs for free (unlimited minutes on public).
Secret scanning + code scanning become free.
The repo already contains zero secrets — publishing costs nothing.

## 5. Maintenance Cadence

| Task | Frequency | Who | Tool |
|------|-----------|-----|------|
| CI monitoring | Every PR | Agent | `.github/workflows/ci.yml` |
| Dependabot PR review | Weekly Monday | Antoś | `.github/dependabot.yml` |
| `govulncheck` | Weekly CI | Agent | CI Dep Check job |
| Go version bump | As needed | Agent | `go.mod` + CI |
| Secret scan review | Per PR | Agent | Gitleaks in CI |
| githooks install reminder | Per session | Agent | Makefile `make hooks` |
| Architecture doc check | Per PR | Agent | AGENTS.md contract |
| Recovery drill | Every 6 months | Antoś | docs/architecture.md |
| Backup test | Every 6 months | Antoś | docs/architecture.md |
| PR template review | When structure changes | Agent | `.github/PULL_REQUEST_TEMPLATE.md` |

## 6. Security Roadmap by Phase

| When | Action | Depends On |
|------|--------|-----------|
| Now | Add MIT license + publish repo | Antoś decides |
| Before Phase 1 merge | Configure branch protection in GitHub UI | Repo public |
| Before Phase 1 merge | Enable GitHub secret scanning (public = free) | Repo public |
| Before Phase 1 merge | Enable GitHub CodeQL (public = free) | Repo public |
| Phase 1 | Broker code — add `Trivy` container scan | Dockerfile exists |
| Phase 2 | TPM provider — add hardware-in-CI (self-hosted runner) | OnLogic available |
| Phase 3 | PKCS#11 provider — add token CI tests | Token available |
| Phase 4 | Recovery drills — record in repo | Runbook complete |
| Before Phase 5 (first live credential) | All production gates passed | docs/architecture.md checklist |

## 7. If Repo Stays Private

Enable what's available on Free plan:
- [ ] Dependabot alerts (works on private) — already configured
- [X] Gitleaks in CI — done
- [X] githooks — done
- [X] Signed commits config — done
- [ ] Manually enforce code review via AGENTS.md — already in contract
- [ ] Set `delete_branch_on_merge: true` (works on private!)
- [ ] Accept that merge button cannot be blocked by CI

## 8. Ready Checklist (GitHub UI)

Go to `Settings > Branches > Add rule`:

### If repo is public (recommended)
```
Branch name pattern: main
✔ Require a pull request before merging
  ✔ Require approvals: 1
  ✔ Dismiss stale pull request approvals
  ✔ Require review from Code Owners
✔ Require status checks to pass before merging
  ✔ ci / Analyse
  ✔ ci / Secret Scan
  ✔ ci / Dep Check
  ✔ ci / Enforce
  ✔ ci / PR Gate
✔ Require branches to be up to date
✔ Require signed commits
✔ Do not allow bypassing the above settings
✘ Allow force pushes
✘ Allow deletions

Also:
Settings > Code security & analysis:
  ✔ Secret scanning (now free for public)
  ✔ CodeQL analysis (now free for public)
  ✔ Dependabot alerts (already works)
  ✔ Dependabot security updates

Settings > General:
  ✔ Automatically delete head branches
```

### If repo stays private
```
Same settings but NOTHING is enforced.
Still set them so if you upgrade to Pro later,
protection activates immediately.

Settings > General:
  ✔ Automatically delete head branches
```