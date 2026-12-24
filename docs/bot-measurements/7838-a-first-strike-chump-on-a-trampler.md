# A first-strike chump on a trampler it can't kill (#7838)

`Config.BlockFirstStrikeTramples` (`block_first_strike_trample.go`; off =
`heuristic-without:BlockFirstStrikeTramples`). In the block scorer
(`blockConnects`, and `BlockSetSurvives`' search), a blocked trampler
without first strike is held in full only when its first-strike blockers
destroy it first (`diesFirst`). Otherwise each blocker absorbs its
toughness, or 1 from a deathtouch trampler (CR 702.19b, 510.1c-d). Before,
`connects` gave any first striker the attacker's optimistic credit of the
trampler's whole power (`trampleAbsorb`).

Found by bot62 (#3615 round 11): 60 all-heuristic four-seat games on
develop `f3af525c1` (roll-up 66), lockstep, rotation, `--block-grace 0`,
turn budget 40, `GOMAXPROCS=1`, decision log `all`, `work/s82-cards` dump
with its 35 `reversible_card` printings flattened.

## Windows

| seed | turn | develop | what the block held |
|---|---|---|---|
| 6262101 | 22, seat 2 on 26 facing 24 | Thalia (2/1, first strike) on Rampaging Baloths (7/7, trample), `chump to survive (+10.05)` | 1 of 7; Thalia on Courser of Kruphix (2/4) holds 2 |
| 6262410 | 21, seat 0 on 45 facing 58 | Baneslayer Angel (5/5, first strike) on Mossborn Hydra (39/39, trample), `chump to survive (+96.73)` | 5 of 39, and Baneslayer died |
| 6262610 | 32, seat 3 on 37 facing nine attackers | Ocelot Pride (1/1, first strike) on Regal Behemoth (6/4, trample), `chump to survive (+10.80)` | 1 of 6; Coercive Recruiter (4 power, no trample) was unblocked |

`TestAFirstStrikeChumpOnATramplerItCannotKillSavesItsToughness` is the
6262101 board: Thalia goes on the Courser with the switch on, and on the
Baloths with it off. `TestAFirstStrikeBlockThatKillsTheTramplerStillHoldsItAll`
keeps the full credit when the first striker kills the trampler first.

## Head to head

Four-seat Commander at 40 life, two seats with the switch and two without,
both seatings of every deal, rotation, lockstep, `--block-grace 0`,
`GOMAXPROCS=1`, turn budget 40. Tables: `mono-green-stompy, boros-voltron,
mardu-vampires, lcc-veloci-ramp-tor` (seeds 7838000–015) and
`mono-green-stompy, boros-voltron, mono-white-weenie, gruul-counters`
(seeds 7838100–115). The head to head ran on the branch's first revision,
which read `firstStrikeTeamKills` where the final one reads `diesFirst`. The
two differ only for a damage limit on the trampler.

| games | decided | on wins | share | 95% CI | Elo | deal pairs on / off / split |
|---:|---:|---:|---:|---|---:|---|
| 64 | 64 | 32 | 50.0% | 38.1–61.9% | 0 | 0 / 0 / 32 |

There were 0 stalls. In 30 of 32 deals the same deck won on the same turn
in both seatings, so the deck decided every deal and no strength change
shows. The fix removes a clearly wrong read: a block priced at up to 39
saved where it saved 5.

## Strength

`boteval strength --seeds 8` (curated) against the pin (`7f9090ce8b6f`),
develop `f3af525c1` and the branch: identical. Both are 31 / 48, 64.6%
(50.4–76.6%), Elo +104, pairs 11 / 4 / 9, and all 48 games have the same
winner, deck and turn. Suite 2365 / 2754 on both (pin 821), 0 new misses.
