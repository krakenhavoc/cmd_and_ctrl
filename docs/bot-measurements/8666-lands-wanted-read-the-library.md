# A land stays wanted while the own library holds the top end (#8666, S75)

`Config.LandsWantedReadsLibrary` (`heuristic/lands_wanted_library.go`; off =
`heuristic-without:LandsWantedReadsLibrary`) is a consumer of the own-library
model of [ADR 0247 §2](../decisions/0247-draw-aware-evaluation.md), for the
owner's look-ahead request (#8362). It's off in `BaselineConfig`. It adds no
seam, no wire field and no catalog change, and reads nothing of another seat.

**What changes.** A land the bot draws or keeps was wanted (1.5 × `ManaSource`)
while its mana sources were short of `LandsWanted` (5), and a late land
(0.3 × `ManaSource`) past that, unless a card already in hand needed the mana.
`landWantedValue` and `drawFit` read that for a scry, surveil, clash, a pick into
hand, dredge and the cash-a-land prices. With the switch on, the sources wanted
are the highest mana value, at most 7, at which the model still expects 6
nonland cards of that value or more in the bot's own library, when that's above
5. The opening hand's bottom keeps its old surplus price.

The arena decks differ in exactly this (nonland cards in the 99, from the
`work/s82-cards` dump):

| deck | MV ≥ 6 | MV ≥ 7 | sources wanted at the start |
|---|---:|---:|---:|
| mono-red-aggro | 0 | 0 | 5 |
| boros-voltron, azorius-counters | 2 | 1 | 5 |
| most precons | 8 | 4 | 6 |
| wubrg-dragons | 11 | 5 | 6 |
| mono-green-stompy | 15 | 9 | 7 |

The count falls as the top end is drawn and as the library thins.

**Fair play.** `TestLandsWantedReadNothingOfAnotherSeat`: an opponent's
seven-drops in its library (which the view should never carry), hand,
graveyard, the battlefield, the stack and exile leave the count unchanged.
A list told for another seat isn't read.

**In a window.** `TestScryKeepsTheSixthLandWhileTheLibraryHoldsTheTopEnd`:
five Forests out, two Bears in hand, a Forest on top.

| library | switch | the Forest's draw value against `ScryKeep` (1.0) |
|---|---|---|
| 8 seven-drops and 4 six-drops left | on | wanted: kept |
| the same | off | late: bottomed |
| two-drops only | on | late: bottomed |

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:LandsWantedReadsLibrary --no-suite`, branch
`feat/bot-r11-look6b-1` on develop `ad95f922e` (roll-up 128), lockstep,
rotation, turn budget 60, each deal in both seatings, with the flattened
`work/s82-cards` dump (35 `reversible_card` printings flattened, art-series rows
dropped).

| tables | seeds | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---|---:|---:|---|---|---|---:|
| curated (3 tables) | 1000–1047 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 2 (1 each way) / 142 / 0 | 0 |
| precon (6 tables) | 1000–1015 | 192 | 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 96 / 0 | 0 |

On the curated tables two deals moved, one each way (simic-ramp won 17 with the
switch against 19 without, and mono-black-aristocrats 5 against 3). The mean turn
of a win was 10.5 on both. On the precon tables no deal's result moved, and the
mean turn of a win was 11.9 against 12.0.

**Against the pin.** `boteval strength --seeds 4` against `heuristic-pinned`:
develop `ad95f922e` and this branch both won 14 of 24 (58.3%, 38.8–75.5%), Elo
+58 (−79 to +196), pairs 6 (4/2) and 6 split, 0 stalls. 23 of the 24 games were
identical. In the other (table 0, seed 1001) the pin's side still won, with
simic-ramp on turn 11 instead of mono-black-aristocrats on turn 10. The suite
scored 2760 / 2956 on both, with 0 new misses.

**Verdict.** Neutral in games, as land odds were for #8362 itself: the switch
reaches games (two curated deals and one pin game played out differently)
without changing who wins. It's on in `DefaultConfig` because it removes a
clearly wrong price, a sixth land treated as a dead draw in a deck whose library
holds its six- and seven-drops, at no measured cost.
