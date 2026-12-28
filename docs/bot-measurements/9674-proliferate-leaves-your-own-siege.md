# #9674: the proliferate suggestion leaves out your own Siege

An engine rule, not a switch: `game.ProliferateSuggestionForEffect` counts a
defense counter as harmful to a battle's controller (`harmfulBattleCounter`),
except on a Control Point, which opponents attack. The client pre-selects the
suggestion and the bot answers with it (`heuristic/proliferate.go`). judged119,
develop `50506e476` and the branch, 2026-12-28 UTC.

No curated or precon deck has a battle, so the games use two scratch decks that
were not committed: `atraxa-superfriends` and `mardu-vampires` with 12 Sieges
each swapped in. All runs: `boteval arena --oracle-text`, all heuristic, lockstep,
rotation, `--block-grace 0`, turn budget 40, the `work/s82-cards` dump with its
35 `reversible_card` printings flattened, decision logs on.

Table `scratch-battles-atraxa, scratch-battles-mardu, blc-family-matters,
esper-control`, seeds 11910110–117, 8 games on each build:

| measure | develop | branch |
|---|---:|---:|
| proliferate answers | 43 | 43 |
| of them, naming the proliferating bot's own battle | 32 | **0** |
| naming an opponent's battle | 0 | 40 |
| winners | — | the same deck in all 8 games |

`boteval strength --no-games`: 2787 / 2975 on both builds, 0 new misses. No suite
position or curated deck has a battle, so neither can reach the rule. The games can't show a strength
change either: the rule is kept because it removes a clearly wrong suggestion, in
`proliferate_battle_9674_test.go` (your own Siege left out, an opponent's named,
your own Control Point named, an opponent's left out).
