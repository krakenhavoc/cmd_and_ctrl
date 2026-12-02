# GAP5: every remaining set-issue card

A full-set audit on 2026-12-01 (after roll-up 64) of every open "Card coverage" set issue, against `server/internal/cards` on origin/develop, found 1,271 real cards not yet catalogued Full. They are mostly the thirteen older sets Luke started on and then left (TOR, ODY, SCG, LGN, ONS, MOR, DST, DIS, 5DN, PLC, FUT, TSP, CHK). The rest are stragglers from newer sets (WHO with its Planechase planes, PIP, MH3, ACR, 2X2, 40K, MBC, LTC, CLB, LTR), nine PLST-only cards and 94 Mystery Booster 2 playtest cards (owner: build them). `s82/gap5.json` lists them in 140 batches (d001–d140) of up to ten cards, one set per batch, each card with its set issue. A card that was in an earlier batch and skipped there for a missing seam may come back here: build the seam if it is contained, else skip it again with the exact missing piece.

Planes (layout `planar`) follow the existing Planechase seams already on develop (grep docs/adding-cards.md for planes). Playtest cards follow their printed text in all-cards.json.gz.

## Worker rules

- Follow `s82/BRIEF.md` (the Full card data section and the "Older sets (set OLD)" section) exactly, except for the names below. Card data comes from `all-cards.json.gz` on this branch, by oracle_id; the split-layout rule in SPLITNOTE.md applies.
- One branch per batch: `feat/s82-old-dNNN`, made fresh from origin/develop. Subject `feat(server): older-set cards, gap batch dNNN`. Trailers `Sprint: S82 — Card coverage` and `Issue: #<set issue>` (one Issue line per distinct set issue in the batch). Push only; never open a PR.
- Before building a card, grep origin/develop for its oracle_id outside tests and testdata; skip any card develop already registers.
- Every card ends CompletenessFull with no caveats. If a card needs an engine seam develop lacks, first grep for a precedent (docs/adding-cards.md, docs/engine-seams.md). Build a small, contained seam yourself if it serves only this card's batch. Otherwise leave the card out, never weaker than printed, and in the final commit message's `## Skipped` section give the card, its oracle_id, its issue and the exact missing piece.
- Generate oracle fixtures only for your own cards (`-update-oracle -oracle-ids=...`).
- Before pushing, run go vet, the effects tests for your cards, the game package tests if you touched the engine, the coverage and oracle-fixture tests for your ids, and golangci-lint. Three whole-dump audits (TestPlanarCardListMatchesTheDump, TestOracleFixtureIsCurrent and the purpose audit) already fail on develop. Their failures do not block you, but no other test may fail.
- The final commit message is the roll-up's PR-body section for the batch: the cards built, the cards skipped and why, and the tests run.
