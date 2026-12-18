# Git Workflow

Trunk-based: `main` plus short-lived topic
branches. Agents never push or merge to `main`.

## Identity and Signing

Commit as `palac8cmoka`, ssh-signed. Key paths
stay out of this repository. Check:

```powershell
git config --local --get-regexp 'gpg|user\.|commit\.'
```

Signing fails: stop and ask Antoś. Never disable
signing.

## Authentication

Only `palac8cmoka` reaches this private repo. A
session `GH_TOKEN` may name the wrong account, so
set it per command:

```powershell
$env:GH_TOKEN = (gh auth token --user palac8cmoka)
gh pr create --base main --title "..." --body "..."
```

Push past a wrong credential helper:

```powershell
$tok = gh auth token --user palac8cmoka
$b = [Convert]::ToBase64String(
  [Text.Encoding]::ASCII.GetBytes("x-access-token:$tok"))
git -c credential.helper= `
  -c http.extraHeader="Authorization: Basic $b" `
  push -u origin my/topic
```

Never print the token or write it to a file.

## Dependency Updates

Dependabot opens weekly PRs for Go modules and Actions. Its commits
are signed by GitHub's key and satisfy the signed-commit rule. Do
not disable that rule or relax CI to land a bot PR.

If a bot PR cannot be merged, use the manual path:

1. Review the bot diff and the version bump.
2. Apply the same update locally on a topic branch.
3. Commit signed as `palac8cmoka` and open a PR.
4. Close the bot PR only after the signed PR is open.

## Flow

1. Start from current `main`.
2. Create a topic branch (`<type>/<desc>`).
3. One focused change.
4. Install hooks: `git config core.hooksPath .githooks`
5. Run checks: `go test -race ./... && go vet ./...`
6. Independent review of the staged diff.
7. Commit, push, open a PR.
8. Wait for CI (`.github/workflows/ci.yml`) to pass.
9. Antoś merges in the GitHub web UI.

## PR checks

Every push and PR triggers automated checks:

| Check | Tool | Catches |
|-------|------|---------|
| Analyse | `go vet`, `golangci-lint`, `gosec` | Bugs, style, security smells |
| Test | `go test -race -shuffle=on` | Regression, races |
| Secret scan | `trufflehog`, `gitleaks` | Tokens/keys in code |
| Dep check | `govulncheck` | Known vulnerable dependencies |
| Enforce | git log, branch name | Unsigned commits, bad naming |

Archive unmerged work with a tag instead of
deleting it:

```powershell
git tag archive/my-topic-20261028 my/topic
```
