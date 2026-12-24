# Pteramander's adapt, read with its cost clause (#8001, S75)

`Config.AdaptReadsCostClause` (`adapt.go`'s `adaptClauseRe`, read by
`adaptValue` and `oneShotCounters`; off = `heuristic-without:AdaptReadsCostClause`).

**The miss.** `adaptRe` was anchored at the end of the label, so the two
catalog adapt rows that go on after the keyword were not read as adapt:
Pteramander's `{7}{U}: Adapt 4. This ability costs {1} less to activate for
each instant and sorcery card in your graveyard.` and Etherium
Pteramander's artifact-count reduction. Such a row kept its declared
`source_counters: 4` price, +5.80, even with the four counters already on,
where adapt does nothing (CR 701.46a). `Config.SinkManaLast` also took it
last as a repeatable sink. In bot77's audit game (seed 7700202,
otc-quick-draw, round 9), a 5/5 Pteramander with its counters had its adapt
as the top candidate at +5.80. Replayed with `SinkManaLast` off, the bot
spends 8 of its 9 mana on it. With the switch, the adapt is priced at
`idleAdapt` (−0.25). In round 8, with no counters, it is taken in the main
phase ahead of the rock-before-hold cast.

**Head to head**, two seats each, both seatings (A,B,A,B and B,A,B,A on the
same seeds), no rotation, lockstep, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, on develop `0af10d778` plus this commit. Decks come from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.
otc-quick-draw is the only curated or precon deck that holds Pteramander.
Etherium Pteramander is in none.

| table | seeds | games | switch on wins | Wilson 95% | deals won by one policy in both seatings |
|---|---|---:|---:|---|---|
| otc-quick-draw ×2, izzet-spellslinger ×2 | 8001000–015 | 32 | 16 (50.0%) | 33.6–66.4 | none (16 split) |

Pteramander's adapt: offered 19 times to each side; taken once with the
switch on, never with it off.

**Strength** (`boteval strength --seeds 4`, curated, against the pin):
identical to develop `0af10d778` game for game, 16 / 24 (66.7%, 46.7–82.0%),
Elo +120. Suite: 2547 / 2775 against develop's 2548, 0 new misses. The one
difference is `judged-5750cfee-752-s0` (Filigree Racer's crew, a known
miss). It passed in develop's run and missed in the branch's. Run alone,
both builds miss it.

**What the games can't show:** one deck holds the card, and the adapt is
offered a few times a game. The change is kept because it removes a clearly
wrong price, a no-op adapt at +5.80, with no regression.
