# GAP4: old-set cards the planner missed

A full-set audit on 2026-11-30 (every oracle_id of each old-set issue's set, from `sets-index.json.gz`, against `server/internal/cards` on origin/develop, leaving out basic lands, tokens and the owner's left-out cards) found 244 real cards that are in no catalog file and on no branch. The old-sets planner never planned them (most likely its oracle_id grep matched fixtures or tests). `s82/gap4.json` lists them in 25 batches (c001–c025), each card with its set issue.

## Worker rules

- Follow `s82/BRIEF.md` (the Full card data section and the "Older sets (set OLD)" section) exactly, except for the names below. Card data comes from `all-cards.json.gz` on this branch, by oracle_id; the split-layout rule in SPLITNOTE.md applies.
- One branch per batch: `feat/s82-old-cNNN`, made fresh from origin/develop. Subject `feat(server): older-set cards, gap batch cNNN`. Trailers `Sprint: S82 — Card coverage` and `Issue: #<set issue>` (one Issue line per distinct set issue in the batch). Push only; never open a PR.
- Before building a card, grep origin/develop for its oracle_id outside tests and testdata; skip any card develop already registers.
- Every card ends CompletenessFull with no caveats. If a card needs an engine seam develop lacks, first grep for a precedent (docs/adding-cards.md, docs/engine-seams.md). Build a small, contained seam yourself if it serves only this card's batch. Otherwise leave the card out, never weaker than printed, and in the final commit message's `## Skipped` section give the card, its oracle_id, its issue and the exact missing piece.
- Generate oracle fixtures only for your own cards (`-update-oracle -oracle-ids=...`).
- Before pushing, run go vet, the effects tests for your cards, the game package tests if you touched the engine, the coverage and oracle-fixture tests for your ids, and golangci-lint. Three whole-dump audits (TestPlanarCardListMatchesTheDump, TestOracleFixtureIsCurrent and the purpose audit) already fail on develop. Their failures do not block you, but no other test may fail.
- The final commit message is the roll-up's PR-body section for the batch: the cards built, the cards skipped and why, and the tests run.
