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

## Flow

1. Start from current `main`.
2. Create a topic branch.
3. One focused change.
4. Run checks.
5. Independent review of the staged diff.
6. Commit, push, open a PR.
7. Antoś merges in the GitHub web UI.

Archive unmerged work with a tag instead of
deleting it:

```powershell
git tag archive/my-topic-20261028 my/topic
```
