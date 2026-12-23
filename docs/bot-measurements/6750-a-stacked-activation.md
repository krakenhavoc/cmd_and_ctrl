# A stacked activation (#6750, S75)

From the round-11 self-play scan: 320 all-heuristic four-seat games on
develop `98c3df32e`, seeds 13000 upward on the curated, wide and precon
tables (40 games each), `--rotate --lockstep --block-grace 0`, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened. Priority comes back after each activation with the same pick at
the same price, so the bot stacked one activation on another: Scavenging
Ooze's exile at one Cathar Commando 27 times in one upkeep (B 13101 round
7), at one Emeria Angel 21 times the next round, and four Walking Ballista
pings at one 2/1 (C 13200 round 7). `Config.AbilitiesOnStack`
(`own_stack.go`) prices a graveyard exile at a card the bot's own stack
item already targets at nothing, and lets the stack-doom read count a
pending activation's declared damage or exile. A later commit prices an
activation identical to one of the bot's own still on the stack below a
pass when a second resolution adds nothing (Zacama's destroy at one
Thassa four times, G 13611 round 7; Phyrexian Reclamation at one card
five times, H 13729 round 13). The strength positions
`restack-2a08d77e-1076-s1` and `restack-d208a937-1250-s3` pin both;
`own_stack_test.go` has the unit tests.

Measured on develop `98c3df32e` plus the change, 2026-12-17 UTC, the same
dump, lockstep, turn budget 60, Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --tables all --baseline heuristic-restack` | 1000–1015 | 160 | 79 / 79, 50.0% (42.3–57.7), Elo +0, 2 draws | none: 79 split, 1 with a draw |
| `boteval strength --seeds 16`, against the pin | 1000–1015 | 96 | 57 / 39, 59.4% (49.4–68.7), Elo +66 (−4 to +136) | 12 current, 3 pinned, 33 split |
| head to head with the identical-activation commit, `boteval strength --tables precon --baseline heuristic-restack` (six precon tables) | 1000–1007 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | none: 48 split |

The head to head is an exact mirror: neither card stacked an activation on
these deals. The change is kept for the decision it fixes, with no
regression in the games or the suite: 667 of 831 on develop `92e2f6c21`
with the two new positions (665 without the change, both misses), the
pin 414.
