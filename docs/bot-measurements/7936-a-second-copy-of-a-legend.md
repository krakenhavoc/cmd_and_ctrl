# A second copy of a legend the bot controls keeps no body (#7936)

**Change.** `Config.DuplicateLegendCasts` (`legend_duplicate_cast.go`). A
legendary permanent spell is priced like #7461's doomed body: no lasting body,
and no yields from a permanent that stays. This applies when a legendary
permanent the bot controls already has its name, since the legend rule
(CR 704.5j) takes one of the two. Its enters effect keeps its price. Off is
`heuristic-without:DuplicateLegendCasts`.

**Why.** In data73 (seed 7307509, turn 6, `standard-goblin-rush`, 7 life) the
bot cast a second Krenko, Mob Boss for 4 mana beside its own untapped one
(+4.62), and the legend rule put one into the graveyard.

**Unit tests.** `TestSecondCopyOfAControlledLegendKeepsNoBody` is the seed
7307509 position: the second Krenko is cast with the switch off and kept in hand
with it on. `TestDuplicateLegendCastsLeavesOtherCastsAlone` checks that the cast
is unchanged with no Krenko out, or with an opponent's Krenko out.

## Games

On develop `30cde900d` plus this change. Lockstep, rotation, `--block-grace 0`,
turn budget 40, 20 life, `GOMAXPROCS=1`, from the `work/s82-cards` dump with its
`reversible_card` printings flattened.

| table | seeds | games | result |
|---|---|---:|---|
| `standard-goblin-rush` (switch on, then off) against `standard-overgrowth` (today's heuristic) | 7307800–927 | 128 + 128 | goblins won 34/128 on (26.6%, Wilson 19.7–34.8%) and 33/128 off (25.8%, 19.0–34.0%); deals won both ways 33, only on 1, only off 0; 125 of 128 deals identical in winner and turns. Krenko was cast in 57 of 103 windows on and 64 of 82 off |

Noise in win rate, as expected for a rare decision. It's kept because it
removes a clearly wrong cast with no regression.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, seeds 1000–1003, pin
`7f9090ce8b6f`): develop `30cde900d` and this branch both win 16/24 (66.7%,
46.7–82.0%), Elo +120, pairs 5 / 1 / 6. All 24 games have the same winner on
the same turn. The suite is 2485 / 2752 on both, with 0 new misses (pin 825).

The Commander precons rarely show this: their legends are singletons, so only
copies (#7621, #7575) reach the legend rule there.
