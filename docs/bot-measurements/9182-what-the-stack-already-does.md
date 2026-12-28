# What the stack already does is not paid for twice (#9182, S75)

`StackDoomReadsEachExile`, `TokenWaitsForSweep` and `CopyCountsOriginalSweep`, each on
in `DefaultConfig()`, off in `BaselineConfig()` and with `heuristic-without:<Switch>`.
What they do is in
[../bot/9182-what-the-stack-already-does.md](../bot/9182-what-the-stack-already-does.md).

## The three windows

Each is kept in `heuristic/testdata/` and decided with its switch on and off.

| window | off | on |
|---|---|---|
| Path to Exile under the bot's own Bronzebeak Foragers trigger (seed 9300201) | Legion Lieutenant, already being exiled | Redemption Choir |
| Glass-Cast Heart under its own Fumigate (seed 9300201) | makes the 1/1 | passes |
| Reverberate at an Earth for X=6 (seed 9300102) | copies it (+9.19) | does not |

Seed 9300201 is the second game of the run at seed 9300200. Replayed with the
switches on, that game aims the Path at Redemption Choir. Under a later Fumigate the
bot passes with the Heart on offer, and makes the token in the same step once the
wipe has resolved.

## Suite and games

The strength suite is 2769 of 2960 with these three and #9175's two switches on, and
2769 with all five off, with the same misses.

`boteval strength`, all five switches on against all five off, lockstep, both
seatings, turn budget 60, seeds 9182000–9182001, 9182010–9182011, 9182020–9182021 and
9182030–9182031:

| table | games | on | off | draws |
|---|---:|---:|---:|---:|
| lcc-blood-rites, lcc-explorers-of-the-deep, lcc-ahoy-mateys, lcc-veloci-ramp-tor | 16 | 8 | 8 | 0 |
| m3c-tricky-terrain, m3c-graveyard-overdrive, m3c-eldrazi-incursion, m3c-creative-energy | 16 | 7 | 7 | 2 |
| otc-most-wanted, otc-desert-bloom, otc-grand-larceny, otc-quick-draw | 16 | 8 | 8 | 0 |
| all | 48 | 23 | 23 | 2 |

23 of 46 decided games, 50.0% (Wilson 95% 36.1–63.9). All 23 decided deals split.

The two draws are one m3c deal (seed 9182031) in its two seatings. Both ran into the
10-minute wall clock at turn 15. The switches are not the cause: with all five off on
both sides, the deal also stops at turn 15, at a 4-minute wall. Nor is it stuck: run
alone, with the switches on, each seating ends at turn 16 with a winner after about two
minutes. The machine was running other work when the draws were played.

These plays are rare, so the games only check for a regression. They show no gain and
can't rule out a small loss. The Scryfall dump held only the cards of the built-in
decks. The binary was built from the two fixes before they were committed, so the
tally names the revision of the first.
