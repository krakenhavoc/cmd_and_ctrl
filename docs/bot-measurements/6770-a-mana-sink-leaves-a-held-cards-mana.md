# A mana sink leaves a held card's mana (#6770, S75)

`Config.SinkKeepsHeldMana` (`sink_hold.go`, described in
[bot.md](../bot.md)). Found by #3615's precon sweep (develop `ed1fd14ef`,
seed 50406, dsc-endless-punishment): Suspended Sentence was offered in 8
windows over 2 seat-games and never cast. Main phase 2 held it (`hold up:
4 mana for Suspended Sentence`), then Theater of Horrors' `{3}{R}: 1
damage to target opponent` took the same mana in the next opponent's
beginning of combat (`mana sink last`), and again in upkeep. The sink now
waits when the mana left after paying it no longer casts a held card
(held removal, a held end-step draw, a held flash creature) that the same
mana pays now; the end step before the bot's turn is exempt. Pinned by
`TestSinkKeepsHeldRemovalMana` (Lion Sash's exile on an opponent's
beginning of combat, Infernal Grasp held for Torbran on a Swamp and a
Plains: the bot passes; with the switch off it exiles) and
`TestSinkSpendsManaTheHoldDoesNotNeed` (a second Swamp: the sink is
taken). `heuristic-sinkspendsheld` turns it off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2908e671d` plus this change, 2026-12-21
UTC. The mixed tables are #3615 round 12's M1–M8 as explicit `--tables`
lineups (M4 holds dsc-endless-punishment).

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-sinkspendsheld`, mixed M1–M8 | 83000–83002 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 current, 0 baseline, 24 split |
| `boteval strength` against the pin, mixed M1–M8, this change | 80000–80003 | 64 | 41 / 23, 64.1% (51.8–74.7), Elo +100 | 14 current, 5 pinned, 13 split |
| the same deals, develop `2908e671d` | 80000–80003 | 64 | 40 / 24, 62.5% (50.3–73.3), Elo +89 | 14 current, 6 pinned, 12 split |
| strength suite | | 1036 positions | 901, as develop (no new miss); the pin 455 | |

Against the pin one game changed winner, to today's seat (M5, seed
80000, swapped), and one ended a turn later. The head to head is a
mirror. The change is kept for the clearly wrong spend it removes, with
no regression in games or the suite.
