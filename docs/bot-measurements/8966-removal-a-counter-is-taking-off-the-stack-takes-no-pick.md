# Removal a counter is taking off the stack takes no pick (#8966, S75)

`Config.DoomReadsTargetedCounters` (`doom_targeted_counter.go`), on by default,
off in the baseline and in `heuristic-without:DoomReadsTargetedCounters`.

`OwnSpellTakesPick` (#7629) prices removal at a permanent that one of the bot's
own spells on the stack already targets as wasted, and `stackHarmTo` reads
other seats' removal the same way. Both bet on the stack resolving. #7855
(`DoomSkipsCounteredSpells`) reads a trigger that names the spell it counters,
and left a targeted counterspell out on purpose. Until someone answers it,
though, the spell under it does nothing.

Seed 2410107 (precon lineup `blc-peace-offering, otc-grand-larceny,
dsc-miracle-worker, lcc-explorers-of-the-deep`, game `f45d5410`), seat 0, turn
12, heads-up at 8 life: the bot's Baleful Mastery at Ms. Bumbleflower (seat 3's
8/12 commander) is under seat 3's Access Denied, and the bot casts Beast Within
at a Brightcap Badger (+3.32). Beast Within at Bumbleflower was priced −6.42,
and +12.90 with the switch on.

With the switch on, a spell is left out of those two reads when an
opponent's counterspell above it targets it, unless a counter above that one
targets the counterspell in turn. The other doom reads, which `counteredOnStack`
feeds, are unchanged. A first version changed them too, and it broke
`TestCounterWarIsFoughtByStake`, because a counter war prices the bot's spell
as if it resolves. `TestCounteredRemovalLeavesItsPick` replays the window, and
`TestCounteredCounterLeavesTheDoom` checks that a countered counter leaves the
spell's pick taken.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| shadow scan of the round's 32 all-heuristic audit games (four lineups) | | 2410000–2410307 | 713 windows with two or more stack items | 2 decisions change, both the same shape: Beast Within at the permanent the bot's countered removal aimed at (Bumbleflower above; Niv-Mizzet, Parun under Force of Negation at the bot's Path to Exile, game `631cc1a1`, seq 1830) |
| head to head against `heuristic-without:DoomReadsTargetedCounters` | precon, tables 1–4 (the run hit its time limit there) | 241400–241407 | 62 | 30 / 30 and 2 draws; every decided pair split |
| head to head against `heuristic-without:DoomReadsTargetedCounters` | curated (three tables) | 241500–241507 | 48 | 23 / 25, 47.9% (34.5–61.7%); pairs won both ways: current 0, baseline 1 (table 1, seed 241505), split 23 |
| strength suite | | | 2958 positions | 2764, as on develop; no new miss |

Develop `f4e4bc1b9`, lockstep, rotation, turn budget 40, decks from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

The games can't tell the change from noise. It fires in about 0.3% of the
windows with a busy stack, and the one curated deal that went to the baseline
both ways wasn't replayed to see whether it fired there. It is kept because it
removes a clearly wrong decision, and every firing found was the right one.
