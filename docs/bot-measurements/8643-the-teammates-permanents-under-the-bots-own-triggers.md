# The teammate's permanents under the bot's own triggers (#8643, S75)

judged104 (#3615 round 11) played Two-Headed Giant and Emperor arena tables on
develop `7a5b0cf71`. All seats were `heuristic`, `--rotate --lockstep
--block-grace 0 --turn-budget 40 --pressure`, with decks from the `work/s82-cards`
dump. It found two of the bot's own triggers taking a teammate's permanent.

**Change.** `Config.TeamTriggerLosses` (`team_trigger_losses.go`). A destroy,
exile or stun trigger's pick of the teammate's permanent is a loss. So is an exile
trigger's pick of the bot's own. Enters removal credits a cast only with the other
team's permanents. A cast whose enters exile must take the bot's or the teammate's
permanent is charged the cheapest of them. Without it:
`heuristic-without:TeamTriggerLosses`.

**The reported games, on the same seeds** (four or six seats of the policy, decision
logs read by target id):

| table | seeds | picks at a teammate's permanent, without the switch | with it |
|---|---|---|---|
| 2HG `boros-voltron, izzet-spellslinger, mono-black-aristocrats, simic-ramp` | 10400000–007 | 1: seed 10400003 T3, Oblivion Ring cast at +1.50 and exiling the teammate's Izzet Signet | 0: the Ring waits until T7, when the other team has a permanent to take |
| Emperor `mono-red-aggro, boros-voltron, gruul-counters, esper-control, simic-ramp, orzhov-aristocrats` | 10410000–004 | 1: seed 10410000 T9, Loran of the Third Path destroying the teammate emperor's Arcane Signet | 0 |

The other picks of a teammate in those logs are deploys (CR 804.2, "target teammate
gains control") and draws for the teammate (Deep Analysis, Sign in Blood). Both
are help, not harm.

**Head to head** (two seats with the switch against two without, both seatings on
the same seeds, rotated; 0 stalls):

| table | games | with the switch | 95% CI | same policy won both seatings |
|---|---:|---:|---|---|
| 2HG, 4 lineups × 8 seeds × 2 seatings (seeds 10443000–007) | 64 | 32 | 38.1–61.9% | 0 v 0 |
| Emperor, 6 seeds × 2 seatings (seeds 10444000–005) | 12 | 6 | 25.4–74.6% | 0 v 0 |

The head to head ran on the first commit, before the charge on a forced exile's
cast. On the 2HG seeds of the first table, the final build and the switch off give
every game the same winner on the same turn.

The same seats won every seed whichever policy sat there: the decks decide those
games, and the cases above come up rarely. The switch is kept because it removes
clearly wrong picks, each pinned by a test that fails with it off, and shows no
regression.

**Free-for-all.** `boteval strength --tables synthetic --seeds 8` against the pin: 8 of 16, 50.0% (28.0–72.0%), Elo +0, 0 stalls, the same as develop `7a5b0cf71`. The strength suite is 2756 / 2952 (judged 2352 / 2548, every other area 100%) with 0 new misses, the same as develop.
