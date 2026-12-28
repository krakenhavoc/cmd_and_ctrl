# The crack-back's blockers lose what an opponent's tap rows tap (#8716, S75)

`Config.CrackBackTapRows` (`crack_back_tappers.go`), on in `DefaultConfig` and
off in `BaselineConfig`. The crack-back (`crackBackSwings`) counted every
creature the bot keeps home as a blocker on each opponent's turn. With the
switch, each opponent's swing meets the home less the creatures its activated
"tap target creature" rows can tap before blocks, the biggest first:

- a row with a mana cost is paid as `activatedGrown`'s growth rows are
  (`growthTimes`, #7546);
- a row that sacrifices a permanent is paid with the fodder its sacrifice
  options list (a creature spent that way leaves the attackers), and with the
  tokens of that kind the seat makes again on its turn: the tokens a nontoken
  creature of its makes as it enters, once for each of its attack triggers that
  copies a creature (Satya, Aetherflux Genius) and each flicker row it can pay
  for (Eldrazi Displacer);
- a `{T}` row on a creature is not counted: the crack-back has that creature
  attacking.

Off: `heuristic-without:CrackBackTapRows`.

## The window

Seed 22300403 heads-up, `mkc-deadly-disguise` against `m3c-creative-energy`,
lockstep, `--oracle-text`, develop `405d940444`. Round 9 is the same window
bot223 found: the bot is on 15 with 16 commander damage from Satya (5/7
menace). Drowner of Hope's "Sacrifice an Eldrazi Scion: Tap target creature"
has no Scion yet, but on the opponent's turn Satya's attack copy of Drowner and
a Displacer flicker of the other make four.

| run | round-9 attack |
|---|---|
| develop | Boros Reckoner only, "blocked at a loss (focus)"; four creatures held home, all tapped by the Scions; Satya connects for 21 |
| branch | all five, "dead to the crack-back anyway, the swing is the only out (23 power at 9 life)" |

The game is lost either way (the opponent lives on 6), as bot223 found.
`crack_back_tappers_test.go` pins the window: four taps leave one blocker and
the swing is "dead anyway"; with no Scion and none made, or with two Scions,
it is not; with four Scions on the battlefield it is.

## Games

| run | games | branch wins | share (95% CI) | pairs same / split |
|---|---:|---:|---|---|
| heads-up, `boteval arena --seats heuristic,heuristic-without:CrackBackTapRows` and swapped, seed 22400000, 16 deals × 2 seatings each: deadly-disguise v creative-energy, eldrazi-incursion v veloci-ramp-tor, creative-energy v death-toll, eldrazi-incursion v most-wanted | 128 | 64 | 50.0% (41.5–58.5%) | 0 / 64 |
| four seats, `boteval strength --tables 'm3c-tricky-terrain,m3c-graveyard-overdrive,m3c-eldrazi-incursion,m3c-creative-energy' --seeds 8 --baseline heuristic-without:CrackBackTapRows` | 16 | 8 | 50.0% (28.0–72.0%), Elo +0 | 0 / 8 |
| `boteval strength --seeds 4` vs the pin `7f9090ce8b6f`, develop `405d940444` | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 |
| the same, branch (every game the same winner on the same turn) | 24 | 14 | 58.3% (38.8–75.5%), Elo +58 | 6 (4/2) / 6 |
| both again after rebasing on develop `ede40e876e` (roll-up 133, #8626, #8639): develop and branch | 24 each | 14 | 58.3% (38.8–75.5%), Elo +58, every game the same | 6 (4/2) / 6 |

Suite: 2762 / 2956 on both, the same misses, 0 new, on both develops. In the heads-up games every
deal split and each deal lasted the same number of turns in both seatings: no
game in these 128 reached a crack-back read with an opposing tap row that
could pay. The change is kept because it removes a clearly wrong read, four
blockers counted that could never block, and changes nothing else measured.

Left out: fodder from any other source (a Scion maker cast that turn, a token
trigger on attack), a tap row with X or no cost, and the order in which
blockers untap across several opponents' turns.
