# S82 skipped cards: brief for a cloud seam worker (umbrella #5458)

You build ONE group from `s82/skipped.json` end to end: the engine seam, then every card of the group Full with no caveats. Your prompt names the group (the `group` field, e.g. `ignore-effect-costs`). You push a branch and stop; you do not open a PR (a roll-up merges it).

The owner's rule for this pass: **every card Full, no caveats. A real printed card beats an ADR limit:** if an ADR keeps the card out, amend that ADR in the same branch and build it.

Everything in s82/BRIEF.md applies (card data from this branch, the CR file, Go flags, card rules, oracle fixtures you generate yourself, the checks, the linter, "push even if failing", "do not stop early"), with the differences below.

## 1. Read first
- `git fetch origin work/s82-cards develop`, then `git show FETCH_HEAD:s82/skipped.json` and pick the object whose `group` is yours.
- Group names are looked up in either `s82/skipped.json` (first pass) or `s82/skipped2.json` (second pass, old sets #5638-#5642); a worker never takes `still-missing-from-pass-1`. It names the seam, a design sketch, the engine files to touch, the CR rules, the tier, the cards (`name`, `oracle_id`, `setcode`, `issue`, `reason`) and, for an owner-decision group, the decision. s82/SKIPPED.md has the same in prose.
- AGENTS.md (binding: commit format, closure ratchet, snapshots additive, labels, ADR numbering) and the docs/adding-cards.md subsections your seam touches (its index is at the top; open only what you need).
- **Owner-decision groups** (`owner_decision: true`): build nothing unless your prompt states the owner's choice. If it does, record the choice in the ADR you amend or add, and build to it. If it does not, push nothing and say so in your final message.
- **`buildable-now`** has no seam step: go straight to section 3. For the cards whose `reason` says they were built on `feat/s82-old-b006` or `feat/s82-old-b584`, take those card files and tests from that branch (`git checkout origin/<branch> -- <paths>`), then fix them to today's develop instead of rewriting them.
- **`not-a-card`**: nothing to build. A worker never takes it.

## 2. Setup
- `git fetch origin && git switch -c feat/s82-seam-<group> origin/develop`.
- Data: `git show origin/work/s82-cards:all-cards.json.gz | gunzip > data/scryfall/default-cards.json` and `git show origin/work/s82-cards:cr.txt > data/cr/cr.txt` (`mkdir -p data/scryfall data/cr` first). `data/` is gitignored: never commit it.
- Before each card, grep its `oracle_id` under `server/internal/cards` on origin/develop and on the other `feat/s82-*` branches (`git ls-remote origin 'refs/heads/feat/s82-*'`). Skip it if found and say so.

## 3. The seam
- **Grep develop first.** The planner checked every claim in skipped.json, but develop moves daily: the mechanism may have landed under another name since 2026-11-30. If it has, reuse it, say so, and go to the cards.
- Build the smallest additive change the engine allows, in the files the group names (they are a starting point, not a fence):
  - Data, not a func field reachable from `Game`. The closure census in `server/internal/game/testdata/closure_fields.txt` may only fall.
  - Snapshots additive only (#522): a new field or kind, never a rename, removal or retype. Re-record the shape with `go test ./internal/game/ -run TestSnapshotShapeIsRecorded -update-shape`. Never edit or regenerate a fixture.
  - A new `PendingChoiceKind` follows "Adding a `PendingChoiceKind`" in docs/adding-cards.md. A new cost component is validated, paid, enumerated (`internal/legal`), priced by the bot and shown in the view, as its siblings are.
  - Protocol and client work is in scope when the seam needs it (a picker, a prompt without a decline, a recipient field). Follow DESIGN.md and the labels contract (`L.<key>` from `client/src/lib/labels.ts`). Keep it to what the cards need.
- **Cite the CR.** Every rule you cite in code, tests or docs: grep `data/cr/cr.txt` and quote it first. The group's `cr` list was grepped by the planner; add to it only after grepping.
- **Tests.** Engine tests in `server/internal/game` for the seam itself, each naming its CR rule: the positive case, the refusal (illegal pick, unpayable cost, wrong timing), a snapshot round-trip if state was added, and the edge cases the sketch names.
- **ADR.** A new seam that changes a rule the engine enforces gets an ADR amendment (or a new ADR when none fits). Pick the number as AGENTS.md §4 says (check every remote branch's `docs/decisions/`). Write the docs/adding-cards.md subsection for the new seam, and close or update the matching row in the seam registry (`server/internal/roadmap/registry.go`, then `go test ./internal/roadmap/ -args -update -update-closed`).

## 4. The cards
- Build every card of the group per s82/BRIEF.md "Card rules": one file per card, flat, then `scripts/split-effects.sh --place <files>` from the repository root (s82/SPLITNOTE.md); `CompletenessFull`, no `Caveats`; engine-driven tests including the clause the card was skipped for; negative tests with `Strict: true`.
- Never weaker or stronger than printed. If one card of the group still needs something the seam did not give it, leave that card out and list it under `## Skipped` with the exact clause.
- Oracle fixtures, only for your cards: from server/, `CMDCTRL_SCRYFALL_DUMP=$PWD/../data/scryfall/default-cards.json go test -p 1 ./internal/cards/coverage/ -run TestOracleFixtureIsCurrent -update-oracle -oracle-ids=<your ids>`. Never regenerate them all.
- Effect keys only through `-update-effect-keys`. Token rows: reuse the existing key.

## 5. Checks (from server/, each its own command, `GOTOOLCHAIN=go1.27.0 GOGC=30 go ... -p 1`)
- `go vet ./internal/cards/... ./internal/game/ ./internal/legal/`
- `go test ./internal/game/` (always: you touched the engine) and `go test ./internal/legal/` if you touched it
- `go test ./internal/cards/effects/...` (includes `TestEffectsTreeLayout`)
- `CMDCTRL_SCRYFALL_DUMP=$PWD/../data/scryfall/default-cards.json go test -timeout 40m ./internal/cards/coverage/`
- `go test ./internal/roadmap/` and `go test ./internal/docsguard/`
- `go test ./internal/protocol/ ./internal/aiseat/...` if you touched them; client: `npm run check` and `npm test` in client/ if you touched it
- `gofmt -l` on your files prints nothing
- `GOMEMLIMIT=6GiB go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.14.0 run ./internal/cards/... ./internal/game/` with 0 findings (add any other package you touched)
- `CMDCTRL_SCRYFALL_DUMP=$PWD/../data/scryfall/default-cards.json go test ./internal/decks/ -run RealDumpPurpose -v -count=1`: none of your cards named

## 6. Push and stop
- Commit format per AGENTS.md. Subject: `feat(server): <seam in a few words> and its S82 cards` (scope `server`; add the other top-level directories you touched only if the change is mostly there). Trailers exactly:
  Sprint: S82 — Card coverage: sets outside Standard, newest first
  Issue: #5458
- The FINAL commit message is the PR body for the roll-up: `## Summary`, `## Sprint`, `## Issues` (`Refs #5458` and one `Refs #<set issue>` line per set issue your cards belong to; no closing lines), `## Test plan` (each check and its result), then the seam (files, CR rules, ADR), the cards built, `## Skipped` with exact clauses, and one line `oracle-ids=<id>,<id>,...`.
- `git push -u origin feat/s82-seam-<group>`. Do NOT open a PR. Push even if a check fails, and say which.
- Final message: the seam, the cards built, the cards skipped with clauses, each check with its result, and any decision you could not make.
