# A triggered sweep dooms what it takes (#7803, S75)

**Found by judged56** (#3615). It played 32 all-heuristic four-seat precon games on develop `8e287ec66` (roll-up 63): four new lineups, each with precons from four different Commander sets, drawn with `random.Random(7960000)`. Seeds were 7960000 + 100·*t* + *g* (*t* = 1–4, *g* = 0–7), with `--rotate --lockstep --block-grace 0`, `GOMAXPROCS=1` and decision log `all`, and had 0 stalls and 0 draws. Decks come from the `work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| table | decks |
|---|---|
| T1 | otc-desert-bloom, lcc-veloci-ramp-tor, mkc-deadly-disguise, m3c-graveyard-overdrive |
| T2 | otc-desert-bloom, m3c-tricky-terrain, mkc-deadly-disguise, blc-peace-offering |
| T3 | mkc-deep-clue-sea, dsc-jump-scare, blc-animated-army, otc-grand-larceny |
| T4 | mkc-revenant-recon, lcc-blood-rites, otc-grand-larceny, m3c-eldrazi-incursion |

**The sample.** It used judged46's sample and quota: 66 windows, drawn with `random.Random(7960022 + t)`. Four blind passes judged them, one table each. A second review checked every clear disagreement against the rest of the turn:

| kind | judged | clear | arguable | trivial | heuristic agrees (clear) | pin agrees (clear) |
|---|---:|---:|---:|---:|---:|---:|
| target | 16 | 6 | 10 | 0 | 6 | 3 |
| activate | 12 | 6 | 6 | 0 | 6 | 6 |
| cast | 12 | 4 | 8 | 0 | 4 | 3 |
| attack | 8 | 4 | 3 | 1 | 4 | 4 |
| block | 8 | 2 | 4 | 2 | 2 | 2 |
| pass / hold | 4 | 1 | 3 | 0 | 1 | 1 |
| choice | 4 | 3 | 0 | 1 | 3 | 2 |
| land | 2 | 2 | 0 | 0 | 2 | 2 |
| **all** | **66** | **28** | **34** | **4** | **28 of 28 (88–100)** | **23 of 28** |

The blind passes named two clear misses, both on seed 7960305:

- `judged-902fbe63-1731-s0`: the judge's error. The bot had already chump-blocked Hydra Omnivore with its Wolf a moment before (seq 1730), and a second chump in front of a trampler saves nothing.
- `judged-902fbe63-1626-s0`: moved to arguable, and the cause below. With Bane of Progress's trigger read as a sweep, the bot prices Lobelia's drain at sacrificing its doomed Forger's Foundry. It still declines, because the {T} takes Lobelia off blocks for the round, and at 13 life against more than 20 power that is a fair price.

That makes **0 misses: 0% of all windows (Wilson 0–6) and 0 of 28 clear (0–12)**. `suite run` reproduced the in-game pick on all 28 clear windows. One window the blind pass called clear accepted all three moves, so it is counted as trivial. The pin misses 5 of the 28 clear windows: Withering Torment and Anguished Unmaking spent on Summon: Ixion, Pongify at its own Scion of Calamity with lethal already unblocked, Selfless Squire cast at begin combat instead of held, and a fight with its own Grothama.

## The cause (#7803)

Bane of Progress declares its sweep on the card, and its one triggered row declares nothing. Three readers took a sweep only from a spell on the stack: Layer A's value-only rule (`aiseat/rules/value_only.go`), and the heuristic's `stackSweepShare` (`sacrifice.go`) and `itemDooms` (`doomed_first_sight.go`). So while the trigger was on the stack, nothing the bot controlled read as dying anyway. Layer A then absorbed the window as "every ability is declared value".

`aiseat.TriggeredItemSweep` reads a triggered item's sweep in two ways:

- its row's own `sweep`, as on a saga chapter;
- or the source's card-level sweep. This holds only when the source has exactly one triggered row, that row declares nothing, and the item's label names it, as with Bane of Progress and Whiptongue Hydra.

Layer A escalates under such an item. With `Config.StackTriggerSweeps` (`trigger_sweep.go`), the heuristic counts the item in `stackSweepShare` and `itemDooms`. `BaselineConfig()` turns it off, and `heuristic-without:StackTriggerSweeps` seats today's heuristic without it.

Tests: `heuristic/trigger_sweep_test.go` covers four cases:

- Viscera Seer sacrifices an Ornithopter that Bane's trigger destroys, under either seat's Bane, and passes with the switch off;
- a creature the trigger doesn't take is kept;
- a second triggered row turns off the card-level reading;
- a row's own sweep is read.

`rules/value_only_test.go` checks that the rule escalates under Bane's trigger and still passes under a trigger that declares no sweep. `aiseat/trigger_sweep_test.go` covers the reader itself.

## Measured

| run | games | heuristic (on) | share | Wilson 95% | pairs same / split |
|---|---:|---:|---:|---|---|
| head to head, T3 (holds Bane of Progress, Lobelia), both seatings, seeds 7965000–7965015 | 32 | 16 | 50.0% | 33.6–66.4 | 0 / 16 |

In every deal the same chair won on the same turn in both seatings, so the switch changed no game here. The window is rare: it needs a triggered sweep on the stack and a free outlet for something it takes. The switch is kept because it removes a clearly wrong reading, which the unit tests show, at no cost in games.

`boteval strength --seeds 8` (curated) against the pin, develop `8e287ec66` and the branch on it: identical, every one of the 48 games the same winner on the same turn. 32 / 48, 66.7% (52.5–78.3), Elo +120, pairs 12 / 4 / 8, 0 stalls. The suite passes 2362 / 2752 on both (pin 821), with 0 new misses.

What the games can't show: the head to head table had one Bane of Progress and few free outlets, so 32 games are far too few to see a change this rare.
