# S82 GAP6 card batches (#6479)

Ian decided on 2026-12-02 to build every remaining card. `s82/gap6.json` holds 9 batches (e001-e009) of the 88 challenge-deck and promo cards no set issue covered: Theros boss decks (tbth Hydra, tfth Face the Hydra, tdag Xenagos), Hero's Path (thp1-thp3), celebration promos (pcel), Nautilus and other promos. `s82/gap6_all.json` lists every remaining card by group for the planner.

Same rules as below (the GAP5 rules), with these differences: batch ids are eNNN, branches `feat/s82-old-eNNN`, and the trailer is `Issue: #6479`. A boss-deck card (an "Archenemy"-like Hydra head, a Xenagos god deck card) is a real card: build it with whatever seam it needs, or, if it needs a whole game mode, skip it and say exactly what mode.

## Worker rules

- Follow `s82/BRIEF.md` (the Full card data section and the "Older sets (set OLD)" section) exactly, except for the names below. Card data comes from `all-cards.json.gz` on this branch, by oracle_id; the split-layout rule in SPLITNOTE.md applies.
- One branch per batch: `feat/s82-old-eNNN`, made fresh from origin/develop. Subject `feat(server): older-set cards, gap batch eNNN`. Trailers `Sprint: S82 — Card coverage` and `Issue: #<set issue>` (one Issue line per distinct set issue in the batch). Push only; never open a PR.
- Before building a card, grep origin/develop for its oracle_id outside tests and testdata; skip any card develop already registers.
- Every card ends CompletenessFull with no caveats. If a card needs an engine seam develop lacks, first grep for a precedent (docs/adding-cards.md, docs/engine-seams.md). Build a small, contained seam yourself if it serves only this card's batch. Otherwise leave the card out, never weaker than printed, and in the final commit message's `## Skipped` section give the card, its oracle_id, its issue and the exact missing piece.
- Generate oracle fixtures only for your own cards (`-update-oracle -oracle-ids=...`).
- Before pushing, run go vet, the effects tests for your cards, the game package tests if you touched the engine, the coverage and oracle-fixture tests for your ids, and golangci-lint. Three whole-dump audits (TestPlanarCardListMatchesTheDump, TestOracleFixtureIsCurrent and the purpose audit) already fail on develop. Their failures do not block you, but no other test may fail.
- The final commit message is the roll-up's PR-body section for the batch: the cards built, the cards skipped and why, and the tests run.
