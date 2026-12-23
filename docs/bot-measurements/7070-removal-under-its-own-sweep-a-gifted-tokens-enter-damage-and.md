# Removal under its own sweep, a gifted token's enter damage, and returns under your control (#7070, #7057, #7071, S75)

Two positions from #3615's data rounds, each re-played on the develop it
was found on with `boteval arena --rotate --lockstep --block-grace 0`,
decision logs `all`, the same seats as the round's driver (today's
heuristic in spec chairs 0 and 2, `heuristic-pinned` in chair 1):

- `stack-sweep-86316ab8-1348-s0` (#7070, `Config.PriceStackSweeps`):
  3-seat 56601 A, round 13, data20 on `ca9f29188` (m3c-creative-energy,
  selesnya-tokens, esper-control). With its own Wrath of God on the stack
  the bot cast Mortify at Benthic Anomaly (+12.70), which the Wrath
  destroys anyway; the label takes Doubling Season or Parallel Lives.
- `resolution-life-49140958-818-s2` (#7057, `Config.PriceResolutionLife`):
  3-seat 56709 A, turn 20 (round 7), data19 on `2908e671d`
  (dsc-miracle-worker, mono-red-aggro, izzet-spellslinger). At 4 life the
  bot cast Rapid Hybridization at Goldspan Dragon (+6.32), and the 3/3
  entered under Purphoros, God of the Forge for 2; the label passes.

Each passes with its switch and misses without it
(`TestRemovalPositionsFromData19And20`).

#7071's catalog sweep: twenty rows that put a card from any graveyard, or
an opponent's, onto the battlefield under their controller's control for
good now declare `ForTargets(Reanimates(0))`, so `reanimationValue` (under
`Config.PriceReanimation`) prices an opponent's card as the permanent it
becomes, not at the flat graveyard-target 0.40
(`TestReturnsUnderYourControlDeclareReanimation` lists them). Temporary
steals, Aura and land returns and a return that rewrites the card are left
out. Of the swept rows only Ink-Eyes (dimir-ninjas) is in an arena deck, so
the games cannot tell; they show no regression.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, 2026-12-21 UTC. The games ran on develop `47423f476`
plus `feat/bot-r11-judged16fix-2` and these positions, before roll-up 16
(#7082) merged that branch; the suite is on develop `7e6c6e377`. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups.

| measurement | seeds | games | result | deal pairs: current / baseline / split |
|---|---|---:|---|---|
| head to head against `heuristic-nofreebeforehold`, mixed M1–M8 | 93000–93003 | 64 | 32 / 32, 50.0% (38.1–61.9), Elo +0 | 0 / 0 / 32 |
| `boteval strength` against the pin, mixed M1–M8 | 74000–74003 | 64 | 37 / 27, 57.8% (45.6–69.1), Elo +55 | 9 / 4 / 19 |
| strength suite, on `7e6c6e377` | | 1042 positions | 928, the pin 464 (develop 926 of 1040); the two new positions pass, no new miss | |

Against the pin the total is the one `feat/bot-r11-judged16fix-2` measured
on the same deals on develop `ca9f29188` (37 / 64, with either switch
off too). The head to head is a mirror: the walker decks rarely reach a
held main phase with a loyalty ability on offer.
plus `feat/bot-r11-removal7-1` and this change, before roll-up 16 (#7082)
merged that branch; the suite is on develop `7e6c6e377`.

| measurement | seeds | games | result | deal pairs: current / pin / split |
|---|---|---:|---|---|
| `boteval strength` against the pin, mixed M1–M8 | 92000–92003 | 64 | 34 / 30, 53.1% (41.1–64.8), Elo +22 | 7 / 5 / 20 |
| strength suite, on `7e6c6e377` | | 1042 positions | 928, the pin 463 (develop 926 of 1040); the two new positions pass, no new miss | |

On the same deals develop `4d39eb5f7` won 34 / 64 and
`feat/bot-r11-removal7-1` alone 35 / 64.
