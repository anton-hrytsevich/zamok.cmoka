# Agent Contract

## Scope

Work only inside this repository. `palac.cmoka`
and `varta.cmoka` are read-only references.

## Rules

- Read `SECURITY.md` before any change.
- `docs/architecture.md` is the contract. Change
  code and the contract in the same PR.
- Never claim hardware or live-device success
  without live evidence.
- Destructive, root, credential, and privacy
  actions stay owner-visible and fail closed.
- Name owner actions as `Antoś`, not `you`.

## Delivery

- Commit as `palac8cmoka` only, signed
  (`docs/git-workflow.md`).
- An agent never pushes or merges to `main`.
  Use a topic branch and a pull request.
- A reviewer other than the writer approves the
  staged diff (`git diff --cached`) before every
  commit. Re-staging needs a new review.
- No review marks or agent trailers in commits
  or PR text.
- Commit and dev comment lines: 40 characters
  maximum, 2 lines maximum.
- Never `--no-verify`. Never weaken CI.
- Report blockers precisely.

## Operator Scripts

- Confirm word: one plain upper-case word, 8
  letters or less (YES, ROOT, CLEAN).
- The prompt names what happens and what is
  lost, then asks for the word.

## Issue Orchestration (pilot)

- `zamok.cmoka` is public: issues, commits, and
  PRs use abstract IDs only, never PII or secret
  values (see `SECURITY.md`).
- Required issue labels: `type`, `status`, `repo`,
  `public-safe` (`.github/ISSUE_TEMPLATE/issue.yml`).
- The `issue-agent` role turns an abstract issue
  into an owner-approved contract. It follows
  `orchestrator-guard`, adds no shell, network, or
  credential power, and cannot self-approve.
- Chain: Antoś -> Lead -> gate -> controller ->
  issue agent -> implementation agent -> checks ->
  proof -> owner word -> issue close. See
  `docs/issue-workflow.md`.
- The pre-commit hook (`.githooks/pre-commit`)
  blocks secret-like strings, over-long or
  multi-line commit messages, and agent
  attribution trailers. Never bypass it.
- Auth, root, hardware, and remote actions need
  an explicit owner word. Fail closed, report the
  exact blocker, and wait for Antoś.
