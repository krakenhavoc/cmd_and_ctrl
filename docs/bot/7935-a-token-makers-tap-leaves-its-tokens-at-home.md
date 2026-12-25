# A token maker's tap leaves its tokens at home (#7935, S75)

`Config.TapKeepsBlockers` (#6791, `tap_keep.go`) charges an activation that
taps the bot's creatures the crack-back it lets through without them. With
`Config.TapKeepCountsTokens` (`tap_keep_tokens.go`), the creature tokens the
same activation makes stay home beside the blockers that remain: the row's
declared `creature_tokens`, plus, for a count-at-resolution row
(`tokens_per_controlled`), the creatures of that subtype the bot controls, as
`tokenPayoffValue` counts them. Each is the declared token body when there is
one, else a 1/1. A token made after attackers are declared can still block.

In data73 (seed 7307509, turn 6) Krenko, Mob Boss at 7 life with three Goblins
was priced −25.16 in every window as a lost blocker, though its {T} left three
Goblins for the one it tapped. The bot passed that turn and the next with a
lethal attack coming. `BaselineConfig()` turns it off;
`heuristic-without:TapKeepCountsTokens` seats today's heuristic without it.
[Measurement](../bot-measurements/7935-a-token-makers-tap-keeps-its-tokens.md).
