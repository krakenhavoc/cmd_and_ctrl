# A drawn card priced by the lands the own library holds (#8803, S75)

`Config.DrawnCardsReadLibrary` (`heuristic/drawn_cards_library.go`; on =
`heuristic-with:DrawnCardsReadLibrary`) is a consumer of the own-library model
of [ADR 0247 §2](../decisions/0247-draw-aware-evaluation.md), for the owner's
look-ahead request (#8362). It's **off** in both `DefaultConfig` and
`BaselineConfig`, because the measurement below found no difference. It adds no
seam, no wire field and no catalog change, and reads nothing of another seat.

**What changes.** Every card the bot draws (`drawsValue`: a draw spell, a
cantrip, an enter or death trigger, "you may pay to draw") was worth a flat
`Weights.Hand`, an average over a library of `drawnLandShare` (36%) lands. With
the switch, the cards are worth `Weights.Hand` times

    ((1 − ℓ) + ℓ·a) / ((1 − ℓ₀) + ℓ₀·a)

where ℓ is the share of the next draws the model expects to be lands (a known
card where it lies, then the rest of the library), ℓ₀ is `drawnLandShare` and a
is `landWantedValue` at the bot's mana sources over `Weights.Hand`. At ℓ = ℓ₀
nothing changes. Once a land is a late land (a = 0.25), a library of 60% lands
prices a draw at 0.755 of a card, and one of 16% at 1.20. While lands are still
wanted (a = 1.25), a land-rich library makes a draw worth slightly more. The lands
a reveal puts into the hand keep their price, since they're lands already.

**Why not the mulligan.** The first idea for #8803 was a mulligan that reads the
deck's land count. The arena's 44 decks run 34 to 38 lands in 99, so at the
opening hand the library's land share is within a point or two of the constant,
and such a rule would be neutral by construction. It was dropped before any code
was written.

**Fair play.** `TestDrawnCardsReadNothingOfAnotherSeat`: an opponent's lands in
its library (which the view should never carry), hand, graveyard, the stack and
exile leave the share unchanged. A list told for another seat isn't read.

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:DrawnCardsReadLibrary --no-suite`, with the switch on in the
current seats. Branch `feat/bot-r11-look8-1` on develop `ab4f50e11`, lockstep,
rotation, turn budget 60, each deal in both seatings, with the flattened
`work/s82-cards` dump (35 `reversible_card` printings flattened, art-series rows
dropped).

| tables | seeds | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both (on / off) / split / with a draw | mean turn of a win (on / off) |
|---|---|---:|---:|---|---|---|---|
| curated (3 tables) | 1000–1047 | 288 | 142 | 49.3% (43.6–55.1) | −5 (−45 to +35) | 4 (1 / 3) / 140 / 0 | 10.6 / 10.6 |
| precon (6 tables) | 1000–1015 | 192 | 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 2 (1 / 1) / 94 / 0 | 12.2 / 12.2 |

No game stalled. Per deck on the curated tables, the two sides' wins holding each
deck differ by at most one.

**Against the pin.** `boteval strength --seeds 4` against `heuristic-pinned`,
with the switch on: develop `ab4f50e11` and the branch both won 14 of 24 (58.3%,
38.8–75.5%), Elo +58 (−79 to +196), pairs 6 (4 / 2) and 6 split. Each of the
24 games had the same winner on both. Three played out differently (table 0
seed 1002, table 2 seeds 1000 and 1002, one to two turns apart). The suite
scored 2762 / 2956 on both, with 0 new misses.

**Verdict.** No difference detectable in games or in the suite. Unlike #8666's
sixth land, no judged window shows the flat price choosing badly, so there's no
clear miss to justify switching it on. It ships off. That settles this piece of
#8362 by measurement: a draw's price from the library's land share doesn't change
results on these tables. The runs were made with `--no-tally`, so they aren't in
[games-tally.md](games-tally.md).
