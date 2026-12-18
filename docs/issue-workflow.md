# Issue Workflow — zamok.cmoka

Pilot of per-repo issue orchestration. `zamok.cmoka`
is public: every issue, contract, commit, and PR uses
abstract IDs only. No PII, names, serials, or secret
values enter the chain (`SECURITY.md`).

## The nine-step chain

Antoś is the owner and the only source of approval.
Each step passes an abstract, PII-safe artifact to the
next. A step never widens its own authority.

1. **Lead** — Antoś opens an abstract issue; the Lead
   triages it and applies `type`, `status`, `repo`,
   `public-safe` labels.
2. **Gate** — `orchestrator-guard` checks abstraction,
   scope, and that no new power is requested.
3. **Controller** — sanitizes the issue text against
   `guardrails.json`; emits a PII-safe abstract.
4. **Issue agent** — validates abstraction, converts
   the issue into an owner-approved task contract. It
   follows the guard and cannot self-approve.
5. **Implementation agent** — runs only inside the
   contract's allowed files, commands, and stop
   conditions. Never commits or pushes.
6. **Checks** — pre-commit hook, `go test`, `go vet`,
   and secret scan run against the staged work.
7. **Proof** — diff, hook output, sanitizer output,
   and `git status --short` are captured for review.
8. **Owner word** — Antoś reviews proof and gives an
   explicit plain upper-case word (8 letters or less).
9. **Issue close** — only after the word and proof,
   the issue is closed; anywhere else is a stop.

## Authentication escalation path

- No agent approves, commits, pushes, opens a PR, or
  edits a real issue by itself.
- If a step needs a credential, root action, hardware
  touch, remote change, or any scope beyond its
  contract: stop before acting.
- Report the exact blocker with file:line and the
  minimum extra authority requested.
- Ask Antoś for the word that names the action and
  what is lost. Fail closed until it arrives.
- Name the owner as `Antoś`, never `you`.

## Public-repo rules

- Required labels: `type`, `status`, `repo`,
  `public-safe`.
- Abstract IDs only (e.g. `ISS-###`); no real
  identifiers or secret values.
- Issue template: `.github/ISSUE_TEMPLATE/issue.yml`.
- Hook: `.githooks/pre-commit`. Never `--no-verify`.
