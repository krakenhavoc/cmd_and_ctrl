# An opponent's revealed top and its castable exile (#9263, S75)

Two consumers of [ADR 0247 §3](../decisions/0247-draw-aware-evaluation.md),
amendment 8. Both are **off** in `DefaultConfig` and `BaselineConfig` until the
owner answers #9263's two questions. The arena seats them as
`heuristic-with:OneDrawReadsKnownTop` and `heuristic-with:SeenReadsExilePlay`.

**(1) `Config.OneDrawReadsKnownTop`** (`known_top_draw.go`). Under "play with
the top card of your library revealed" (CR 401.5: Courser of Kruphix, Oracle of
Mul Daya), the view already sends every seat that library's top card, as the one
card of an opponent's `library.cards`. It now carries `library_top: true`, a
filter stamp that is never trusted from the input. The one-draw estimates
(`oneDrawLethalChance`, `oneDrawPumpChance`, `oneDrawLoopChance`) read it as that
seat's next draw. A top that finishes the swing, or that is the missing
drain-loop half, counts as a card seen in hand (0.85). A top that doesn't takes
the next draw out of the base-rate count.

| seat B's next draw | before (base rate) | switch on |
|---|---:|---:|
| Lightning Bolt on top, swing 3 short, white commander, hand 5 | 0.167 | 0.85 |
| a land on top, same | 0.167 | 0.141 |
| Exquisite Blood on top beside its lone Sanguine Bond, hand 5, library 60 | 0.046 | 0.85 |
| a land on top, same | 0.046 | 0.039 |

**(2) `Config.SeenReadsExilePlay`** (`seen_exile.go`). This needs no wire change.
`exile_play` already reaches every seat, naming in `player` the seat its grant
lets cast the card (`TestAnOpponentsAdventureGrantIsPublic`). With the switch
on, `seenWipe` (the shield hold and a permanent's cast) and `seenFog` (the
all-in swing) read an opponent's face-up exiled card with a grant that names
it, as they read a card seen in its hand. An impulse draw's "this turn" counts
for a wipe only on that seat's own turn, and a plotted card counts only once its
`not_before_seq` comes.

**Fair play.** `known_top_draw_internal_test.go` checks that an unmarked library
card, a hidden one and a marked card under the top all leave every estimate at
its base rate. `seen_exile_internal_test.go` checks that exile with no grant,
another seat's grant, the bot's own grant, an unmet condition and a face-down
card are never read. `TestRedactionZoneByViewer` covers the new field.

## Measured

Both runs are on develop `71ec789d6` (roll-up 181) plus this branch, lockstep,
with rotation and turn budget 60. Each deal is played in both seatings, using
the flattened `work/s82-cards` dump (35 `reversible_card` printings flattened,
art-series rows dropped).

| switch | table | seeds | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split | stalls |
|---|---|---|---:|---:|---|---|---|---:|
| OneDrawReadsKnownTop | wide 2 (jund-landfall holds Courser and Oracle of Mul Daya) | 9263000–9263047 | 96 | 48 | 50.0% (40.2–59.8) | +0 (−69 to +69) | 0 / 48 | 0 |
| SeenReadsExilePlay | OTC precons (plot, impulse draws) | 9263100–9263131 | 64 | 32 | 50.0% (38.1–61.9) | +0 (−84 to +84) | 0 / 32 | 0 |

On wide table 2 every deck won the same number of games on both sides, and the
mean turn of a win was 15.2 for both. On the OTC table the switch did reach
games: Desert Bloom won 13 holding it against 14 without, and Quick Draw 7
against 6. Both totals are 32.

**Strength suite** (3055 positions): `heuristic` 2870, `heuristic-lookahead`
2870, and both switches on 2870, with 0 new misses.

**Against the pin.** With both switches off, `DefaultConfig` takes exactly
develop's code paths: `oneDrawKnownTop` and `seenExilePlays` return nil first.
So the pinned games are develop's by construction.

**Why off.** The games are neutral and the fixes are plainly right: a Bolt every
seat can see on top is not a 17% draw. But #9263 asks the owner two questions
first, and the routine's rule is to build an unanswered owner call behind a
switch that is off by default. If the owner says yes, turning these on is a
one-line change in `DefaultConfig` for each.
