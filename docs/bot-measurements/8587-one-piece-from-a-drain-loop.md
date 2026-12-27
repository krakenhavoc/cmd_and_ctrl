# An opponent one piece from a drain loop (#8587, S75)

`Config.OneDrawFromLoop` (`one_draw_win.go`; off =
`heuristic-without:OneDrawFromLoop`) is [ADR 0247 amendment 3](../decisions/0247-draw-aware-evaluation.md#amendment-3-2026-12-26-8587-an-opponent-one-piece-from-a-drain-loop),
#8474 piece 2. It is on in `DefaultConfig` and off in `BaselineConfig`. The
field is in `config_lethal.go`, after `DrainLoopLethal`, and it needs that
switch.

**What changes.** #8011 priced an assembled Sanguine Bond / Exquisite Blood
loop at the lethal-threat level. A seat holding one half was priced as the
card's body or an enchantment of no special worth, even when the bot had seen
the other half in that seat's hand. Now removal at the lone half, and a counter
at it as a spell, are priced at least `LethalClockFloor` × min(1, chance / 0.5),
where the chance that seat holds or draws the missing half by its next turn is
read from public information only:

| what the view shows | chance | floor (LethalClockFloor 10) |
|---|---:|---:|
| the missing half seen in its hand (`KnownByYou`) | 0.85 | 10 |
| nothing seen, hand 5, library 60, a black commander or none visible | 0.046 | 0.92 |
| the same, one missing half already in its graveyard or exile | 0.023 | 0.46 |
| its visible commanders have no black | 0 | 0 |

An unseen partner prices the half under 1, at or below most bodies' own
removal price, so in practice the switch moves a decision when the bot has
seen the piece.

**Fair play.** `TestOneDrawLoopReadsNoHiddenCard`
(`heuristic/one_draw_win_internal_test.go`): an opponent's unseen hand cards
carried with names and rows (Exquisite Blood twice), and library cards carried
in the view, leave the chance and the removal price unchanged.
`TestRemovalReadsNoUnseenPartner` (`one_draw_win_test.go`) holds that an
unseen Blood in hand does not move a removal pick.

**In a window.** `TestRemovalTakesALoneBondWhosePartnerIsSeenInHand`: four
seats, the bot holds Anguished Unmaking; seat 1 has a lone Sanguine Bond and
the bot has seen Exquisite Blood in its hand; seat 2 has a 4/4.

| Blood in hand | switch | decision |
|---|---|---|
| seen | on | Cast Anguished Unmaking targeting Sanguine Bond |
| seen | off | Cast Anguished Unmaking targeting Ravenous Beast |
| unseen | on | Cast Anguished Unmaking targeting Ravenous Beast |
| unseen | off | Cast Anguished Unmaking targeting Ravenous Beast |

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:OneDrawFromLoop --no-suite --tables
"selesnya-tokens,azorius-counters,golgari-reanimator,mardu-vampires" --seeds 96`,
on develop `831d5b612` (roll-up 123) plus `feat/bot-r11-look4-1` plus this
change. That is wide table 1, the one table whose deck (mardu-vampires) holds
both halves: Vito, Thorn of the Dusk Rose and Bloodthirsty Conqueror. The games
are lockstep, with rotation, a turn budget of 60 and each deal played in both
seatings, using the flattened `work/s82-cards` dump (35 `reversible_card`
printings flattened, art-series rows dropped).

| table | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---:|---:|---|---|---|---:|
| wide table 1, seeds 1000–1095 | 192 | 95 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 95 / 1 | 2 |

By deck the wins were the same on both sides: mardu-vampires 38 / 38,
selesnya-tokens 33 / 33, golgari-reanimator 22 / 22, azorius-counters 2 / 2.
Mean turns of a win were 13.1 on both. No deal's result moved. The two stalls
are seed 1064's two seatings, which hit the ten-minute wall clock at turn 15.
That deal is slow on develop too: played alone there it takes 8m38s and ends at
turn 15, so with four games in flight it crosses the wall.

**Against the pin.** `boteval strength --seeds 4` (24 games and the suite)
against `heuristic-pinned` at `7f9090ce8b6f`, rerun after the rebase. Develop
`2aae1a58a` (roll-up 125, which took `feat/bot-r11-look4-1`) and this branch gave
the same 24 games, with the same winner on the same turn: 14 of 24 (58.3%,
38.8–75.5%), Elo +58 (−79 to +196), pairs 6 (4/2) and 6 split, 0 stalls. The
suite scored 2755 / 2951 on both, with 0 new misses. Before the rebase, on
develop `831d5b612`, the two had also matched: 15 of 24 and a suite of
2754 / 2950.

**Kept** because it is neutral in games and fixes a price that was plainly
wrong: a lone Sanguine Bond whose Exquisite Blood the bot had seen in hand was
priced as an enchantment of no special worth.
