# #9869: no burn or ping kill at a Star ally of convenience (judged125, S75)

`Config.StarSparesAllyFace` (`star_ally_face.go`) applies at a Star table
(ADR 0252 §6). It stops the bot paying finishing premiums for damage or
life loss aimed at an ally of convenience, which is an ally whose own two
enemies are both still in:

- the CR 704.5a `LethalBonus` (in `giftsValue`, `targetsValue` and
  `playerHarmValue`);
- the #6763 danger premium, `DamageToPlayer × 3` at `DangerLife` or less
  (in the same three places).

`pingFinish` also no longer picks such an ally. An ally one departure from
winning (`StarRacingAllyWeight`) keeps both premiums and the ping kill, and
nothing changes at any other table.

## The windows

These came from judged125's audit: 20 all-heuristic Star games on develop
`86e0720c4`, seeds 12500100–104, 12500200–204, 12500300–304 and
12500400–404. Settings were `--star --rotate --lockstep --block-grace 0
--decision-log --oracle-text`, turn budget 40, with cards from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened, its
2,411 art-series rows dropped and its 27 doubled `X // X` names cut).

- **Seed 12500100, turn 8.** Seat 1 (izzet-spellslinger, Veyran; its
  enemies are seats 3 and 4) cast Lightning Strike at seat 0's face (+2.51).
  Seat 0 is its ally and was on 6. Its enemies were on 22 and 18, and their
  faces scored +0.15 and −0.75. The danger premium was worth 3.6 at the
  ally's face, and the ally's half weight in ScoreEval didn't offset it.
- **Seed 12500100, turn 9.** Seat 4 (otc-quick-draw; its enemies are seats
  1 and 2) used Walking Ballista's "ping kill" on seat 0, its ally. Seat 0
  was one of seat 2's two enemies.

The same game then went to #9458's kingmaker kill: seat 4 went all-in at
seat 1, which completed seat 3's pair. bot263-1 queues the fix for that.

With the switch, a replay of the five seeds 12500100–104 has neither
window. At turn 8 seat 1 holds the Strike, and no ping kill goes at an
ally. Each game has the same winner on the same turn as on develop.

Not covered here:

- Arc Trail's 1 at an ally (12500302 turn 5). The legal moves offer that
  ally as the only second target (moves 1–12 all end "and heuristic2"),
  so the bot has no better pick.
- A burn kill at an ally in reach. The lethal search takes that one
  ("lethal line"), and #9459's `StarSparesAllies` (bot263-1) covers it.

## Measured

| run | result |
|---|---|
| Head to head at Star, `heuristic` against `heuristic-without:StarSparesAllyFace`, three chairs of one and two of the other, then reversed, on the same deals with rotation. Table A: simic-ramp, izzet-spellslinger, mono-black-aristocrats, gruul-counters, otc-quick-draw, seeds 12510000–009. Table B: wubrg-dragons, mono-red-aggro, golgari-reanimator, m3c-creative-energy, blc-squirreled-away, seeds 12520000–009 | 18/100 seat-games each, 18.0% (Wilson 11.7–26.7%). Deal pairs: 0 won by the switch in both seatings, 0 by the old policy, 20 split. 0 stalls |
| Audit replays with the switch, seeds 12500100–104 and 12500300–304 | The same winners and turns as develop on 9 of 10 games. 12500302 ended on the same turn (9) with seat 3 winning instead of seat 1. The two 12500100 windows are gone |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` | 15/24 on develop `86e0720c4` and on the branch (62.5%, 42.7–78.8%, Elo +89): **the same 24 games**, the same winners at the same turns |
| Strength suite | 2799/2988 on both (judged 2382/2571), 0 new misses |

The windows are rare: they need a burn spell or pinger, and an ally of
convenience on 10 or less. So the head to head moves no game. The change
removes a clearly wrong decision.

Tests (`star_ally_face_test.go`):

- `TestStarBurnSparesAnAllyOfConvenience` replays the turn-8 window with
  the switch on and off.
- `TestStarBurnStillAimsAtARacingAlly` checks that a racing ally on 6 is
  still the Strike's target.
- `TestStarPingKillSparesAnAllyOfConvenience` checks that the Ballista
  doesn't ping out the ally on 2 (the switch off does), and does ping out
  an enemy on 2.
