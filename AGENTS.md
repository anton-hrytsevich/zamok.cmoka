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
