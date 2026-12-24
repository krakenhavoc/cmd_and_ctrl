# A token maker's tap keeps its tokens at home (#7935)

**Change.** `Config.TapKeepCountsTokens` (`tap_keep_tokens.go`). `tapKeepExtra`
(#6791) now leaves the creature tokens an activation makes among the bot's
blockers: the row's `creature_tokens`, plus `tokens_per_controlled` counted from
the board. Each is the declared token body, else a 1/1. Off is
`heuristic-without:TapKeepCountsTokens`.

**Why.** In data73 (seed 7307509, turn 6, `standard-goblin-rush`) Krenko, Mob
Boss at 7 life with three Goblins was priced −25.16 in every window, though his
{T} left three blockers for the one it tapped. At seed 7307504 (1 life, two
Goblins) it was −23.96 to −31.16 through the opponent's declare-blockers step.

**Unit tests.** `TestTapKeepCountsTheTokensItMakes` is seed 7307509's board:
activated with the switch on, kept home with it off.
`TestTapKeepTokensLeavesOtherTapsAlone` checks that a loot's {T} has the same
price either way.

## Games

All on develop `30cde900d` plus this change. Lockstep, rotation,
`--block-grace 0`, turn budget 40, 20 life, `GOMAXPROCS=1`, from the
`work/s82-cards` dump with its `reversible_card` printings flattened.

| table | seeds | games | result |
|---|---|---:|---|
| `standard-goblin-rush` (switch on, then off) against `standard-overgrowth` (today's heuristic) | 7307800–927 | 128 + 128 | goblins won 33/128 both ways (25.8%, Wilson 19.0–34.0%); the same deals won both ways (33 both, 0 only on, 0 only off); 125 of 128 deals identical in winner and turns. Krenko's activation taken in 71 of 342 windows (22 games) on, 66 of 376 (21 games) off |
| goblin-rush mirror, `heuristic` against `heuristic-without:TapKeepCountsTokens`, both seatings | 7307700–763 | 64 + 64 | 64/128 (50.0%, 41.5–58.5%); every deal split by seat; 62 of 64 deals identical in length |

The change fires rarely. It doesn't move the win rate in these samples. It's
kept because it removes a clearly wrong price with no regression in games or
in the suite.

## Strength against the pin

`boteval strength --seeds 4` (curated tables, seeds 1000–1003, pin
`7f9090ce8b6f`):

| build | games vs pin | Elo | pairs (current / pinned / split) | suite |
|---|---|---|---|---|
| develop `30cde900d` | 16/24 (66.7%, 46.7–82.0%) | +120 | 5 / 1 / 6 | 2485 / 2752 (pin 825) |
| this branch | 16/24, all 24 games the same winner on the same turn as develop | +120 | 5 / 1 / 6 | 2485 / 2752, 0 new misses (pin 825) |

The games can't show the opponent's-turn case (tokens made after attackers are
declared) separately: the Krenko decks rarely reach it with Krenko untapped.
