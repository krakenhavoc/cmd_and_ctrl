# Waiting for the main phase past untargeted triggers (#6719, S75)

`judged-aa4f5409-1047-s2` (round 11, lost games on the wide tables): in its
own draw step, with two opponents' "draw an additional card" triggers on
the stack (Dictate of Kruphix and Kami of the Crescent Moon), the bot cast
Assassin's Trophy at Kaito. The judge kept the removal and the mana for the
main phase. WaitForMain held an instant only with an empty stack, so the
triggers opened the window. `Config.WaitPastTriggers` (`waitmain.go`)
holds the same casts and activations when every item on the stack is a
triggered ability that targets nothing. `judged-a8d07aa9-807-s2` (#6700,
Bite Down in the draw step under a Smothering Tithe trigger) passes with it
too. Off in `heuristic-answerstriggers`.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, Wilson 95% intervals, no stalls,
develop `eb070c56f` plus this change, 2026-12-21 UTC. The mixed tables are
#3615 round 12's M1–M8 as explicit `--tables` lineups.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-answerstriggers`, mixed M1–M8 | 84000–84007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 4 current, 2 baseline, 58 split |
| `boteval strength` against the pin, mixed M1–M8 | 84000–84007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 15 current, 13 pinned, 36 split |
| the same, develop alone | 84000–84007 | 128 | 66 / 62, 51.6% (43.0–60.0), Elo +11 | 15 current, 13 pinned, 36 split |
| strength suite | | 1038 positions | 910 against develop's 908, no new miss (pin 457) | |

Against the pin, 12 of 128 games played differently and 4 changed winner,
2 each way (to the bot: M4 seed 84000 and M7 seed 84003, both second
seatings; to the pin: both seatings of M4 seed 84005). The games cannot
tell; the change is kept for the two judged decisions it fixes.
