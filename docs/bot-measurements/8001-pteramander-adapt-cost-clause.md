# Pteramander's adapt, read by its declared count (#8001, S75)

`Config.AdaptReadsCostClause` (`adapt.go`'s `adaptCount`, read by
`adaptValue` and `oneShotCounters`; off = `heuristic-without:AdaptReadsCostClause`),
plus the new additive `Purpose.Adapt` (game and protocol), declared on
Pteramander and Etherium Pteramander.

**The miss.** `adaptRe` was anchored at the end of the label, so the two
catalog adapt rows that go on after the keyword were not read as adapt:
Pteramander's `{7}{U}: Adapt 4. This ability costs {1} less to activate for
each instant and sorcery card in your graveyard.` and Etherium
Pteramander's artifact-count reduction. Such a row kept its declared
`source_counters: 4` price, +5.80, even with the four counters already on,
where adapt does nothing (CR 701.46a). `Config.SinkManaLast` also took it
last as a repeatable sink.

**The fix.** bot77's first cut (`feat/bot-r11-bot77-1`) read the clause with
a second regex. It was RETURNED: #7519's ratchet (`TestCardTextRegexesOnlyFall`)
allows `adapt.go` one. This version declares the fact on the card instead
(ADR 0126): the two rows declare `Adapt: 4`, and with the switch on
`adaptCount` takes a declared count before the label pattern. The regex
count stays at 1. `TestAdaptRowsWithACostClauseDeclareAdapt` (cards tests,
`p`) fails if a catalog adapt row whose label goes on after "Adapt N."
declares no matching `Adapt`. `PurposeView.adapt` is bot-only, so it is
listed in `docsguard/testdata/protocol_ts_missing.txt`.

**Head to head**, one binary (`heuristic` against
`heuristic-without:AdaptReadsCostClause`), two seats each, both seatings
(on,off,on,off and off,on,off,on on the same seeds), lockstep,
`--block-grace 0`, turn budget 40, 40 life, `GOMAXPROCS=1`, decision log
`all`, on develop `99ec60b66` (roll-up 80) plus this change (rebased onto roll-up 81 `8c583e70d` afterwards; heuristic, docsguard, protocol and catalog tests re-run there). Decks come
from the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Chairs: otc-quick-draw, otc-quick-draw, izzet-spellslinger,
izzet-spellslinger, so each policy holds one of each in either seating.
otc-quick-draw is the only curated or precon deck that holds Pteramander.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| otc-quick-draw ×2, izzet-spellslinger ×2 | 9101000–015 | 32 | 16 (50.0%) | 33.6–66.4 | none (16 split) |

0 stalls, 0 draws. Pteramander's adapt was offered 27 times to the switch-on
seat and 20 times to the switch-off seat. The decision logs show each take.

| side | taken | with its 4 counters on (a no-op) | taken last as a mana sink |
|---|---:|---:|---:|
| on | 2 (seeds 9101012 t7, 9101013 t14) | 0 | 0 |
| off | 5 | 3 (seed 9101013, turn 14, three times) | 5 |

With the switch off, seed 9101013's turn 14 adapts once and then spends
mana on three more adapts that put nothing.

**Strength** (`boteval strength --seeds 4`, curated, the same dump,
against the pin): develop `99ec60b66` and the branch are identical game for
game: 15 / 23 decided (65.2%, 44.9–81.2%), Elo +109, pairs 5 (4/1) / 6
split / 1 draw, 1 stall in each. Suite 2593 / 2810 in both, 217 known
misses, 0 new misses.

**What the games can't show:** one deck holds the card, and the adapt is
offered a few times a game. The change is kept because it removes a clearly
wrong decision, mana spent on a no-op adapt at +5.80, with no regression.
