# The teammate's destroy and goad rows (#9680, #9688)

judged120, round 11. This covers two switches, `Config.StackReadsReflexiveDestroy` (#9680)
and `Config.GoadRowsReadTeams` (#9688). Both are on in `DefaultConfig` and off
in `BaselineConfig`. The design is in [the teammate](../bot/8521-the-teammate.md#the-teammates-pending-destroy-and-goad-rows-judged120-9680-9688).

## The judged games

There were **64 all-heuristic Two-Headed Giant games** on develop `8a659e1f4`, with
`--two-headed-giant --rotate --lockstep --block-grace 0 --oracle-text`, turn
budget 40, `GOMAXPROCS=1` and full decision logs. Each table played 8 games.

| table | decks (first two are one team) | seeds |
|---|---|---|
| T1 | dsc-jump-scare, mkc-blame-game / otc-grand-larceny, lcc-explorers-of-the-deep | 12012100–07 |
| T2 | m3c-graveyard-overdrive, m3c-tricky-terrain / mkc-deep-clue-sea, dsc-miracle-worker | 12012200–07 |
| T3 | selesnya-tokens, mardu-vampires / jund-landfall, dimir-ninjas | 12012300–07 |
| T4 | atraxa-superfriends, group-hug / golgari-reanimator, azorius-counters | 12012400–07 |
| T5 | otc-quick-draw, dsc-death-toll / m3c-eldrazi-incursion, blc-peace-offering | 12012500–07 |
| T6 | lcc-blood-rites, otc-most-wanted / blc-family-matters, mkc-revenant-recon | 12012600–07 |
| T7 | golgari-reanimator, mardu-vampires / atraxa-superfriends, jund-landfall | 12012700–07 |
| T8 | azorius-counters, dimir-ninjas / selesnya-tokens, group-hug | 12012800–07 |

Every game was decided, with 0 stalls, 0 rejected moves and 0 fallbacks. I judged every pick
whose target belonged to the bot's own team, every removal cast at a pick that
something already on the stack targeted, every chump block taken with less
than 60% of the team's life coming at it, and every attack at a teammate:

- **Attacks at a teammate:** 0.
- **Harmful picks at a teammate's permanent:** 4, all in seats with a goad or
  flicker row. They are Laurine's goads (#9688, fixed) and Eldrazi Displacer's
  flicker (#9691, filed).
- **Removal doubled on a pick already answered on the stack:** 3 of 9 flagged
  windows. They are Grist's reflexive destroy (#9680, fixed), and the
  Hullbreaker token bounce and the Darksteel Mutation undone by a bounce (#9690,
  filed). The other 6 were defensible. Three went at a pick the earlier item
  didn't remove for certain (a 1-damage ping at Ashcloud Phoenix, a bounce
  under Swords to Plowshares, a destroy at Bloodghast under a free exile). Three
  were no removal at all (a goad or a bounty counter already at the pick).
- **Chumps:** 8 of 243 were taken with less than 60% of the team's life coming
  at them. I read all 8, and each had a reason on the board (a gang block, a
  next-turn kill, a spare token).

## What changed in the games

I replayed each table on the branch with the same seeds.

- **T4, seed 12012405, turn 8:** with the Grist trigger on the stack at Ghalta,
  seat 3 now holds Generous Gift (`hold for an opponent's turn: … targeting
  Massacre Wurm (+6.00)`) instead of casting it at Ghalta. The same team wins
  a turn later. The other 7 games of T4 are identical.
- **T6, seed 12012601:** Laurine now passes in all 91 windows that offer her
  goad, the teammate window (seq 1013) among them. The same team wins. Across the
  8 games, Laurine's goads fall from 4 (2 at a teammate's creature) to 0.

## Head to head

The lineup was two seats with both switches against two with
`heuristic-without:StackReadsReflexiveDestroy+GoadRowsReadTeams`. Each deal was played in both
team orders (`a,a,b,b` and `b,b,a,a`) on the same seeds, with 16 deals per
table and 128 games in all, on develop `8a659e1f4`.

| table | decks | seeds | on wins / games |
|---|---|---|---:|
| H1 | atraxa-superfriends, group-hug / golgari-reanimator, azorius-counters | 12013100–15 | 16 / 32 |
| H2 | lcc-blood-rites, otc-most-wanted / blc-family-matters, mkc-revenant-recon | 12013200–15 | 15 / 32 |
| H3 | golgari-reanimator, mardu-vampires / atraxa-superfriends, jund-landfall | 12013300–15 | 16 / 32 |
| H4 | otc-most-wanted, golgari-reanimator / otc-quick-draw, dsc-death-toll | 12013400–15 | 16 / 32 |
| **all** | | | **63 / 128, 49.2% (Wilson 40.7–57.8%)** |

Of the 64 deals, the same policy won both seatings in 1 (the baseline) and 63
split. The windows are rare (one Grist trigger, a handful of Laurine
activations), so the games can't separate the switches. They are kept for
removing clearly wrong decisions, with no regression.

## Strength

I ran `boteval strength --seeds 8` against the pin `7f9090ce8b6f` on the branch
head (rebased on develop `580896f21`):

| | games | wins | share (95% CI) | Elo | suite | judged | new misses |
|---|---:|---:|---|---:|---:|---:|---:|
| switches on | 48 | 31 | 64.6% (50.4–76.6%) | +104 | 2791 / 2980 | 2378 / 2567 | 0 |
| switches off | 48 | 31 | 64.6% (50.4–76.6%) | +104 | 2789 / 2980 | 2376 / 2567 | 2 |

The 48 games are identical. The two misses with the switches off are the two
positions this change adds: `judged-4bb4d674-945-s3` (Generous Gift at the
Ghalta that Grist's trigger is destroying) and `judged-5ad17254-1013-s3` (Laurine's
goad at the teammate's Lamentation).

## Games tally

The branch adds 18 tally files for **288 games**: 64 judged, 128 head to head
and 96 strength. The two 8-game replays ran with `--no-tally`.
