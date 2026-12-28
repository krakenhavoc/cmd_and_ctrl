# A steal its row says is brief (#9417, S75)

2026-12-28 UTC, on `7eb4a4be8` (develop with #9393) plus the branch. Switch:
`Config.DeclaredThreatensAreBrief` (`heuristic/threaten_declared.go`, in
`config_answers.go`; off = `heuristic-without:DeclaredThreatensAreBrief`). On in
`DefaultConfig`, off in `BaselineConfig`. What it does:
[bot/9417](../bot/9417-a-steal-its-row-says-is-brief.md).

## The issue's game

`boteval arena --seed 9410030 --games 2`, second game, seat 1, turn 8. Replayed before
and after the change, the same three prompts came up.

| from | before | after |
|---|---|---|
| the player on 3 | Kiora's Follower, tapped | Aberrant 6/6, untapped |
| the player on 1 | Jolrael 1/2, tapped | Wildsear 6/6, untapped |
| the player on 24 | Nelly Borca 2/4, untapped | Boltbender 4/2, tapped |

The third pick changed too: the declared row is now priced by the swing it adds, not as
removal, for every opponent. That is `PriceThreatens` acting on a row it did not reach
before, so it does not go away with this switch off. Whether Boltbender's 4 power is
the better pick there is not judged.

## Games

| run | result |
|---|---|
| `strength --no-games`, before, after and with both switches off | 2773 / 2964 each, no new misses |
| this switch and #9418's on against both off, `m3c-eldrazi-incursion`, `blc-animated-army`, `mkc-blame-game`, `lcc-veloci-ramp-tor`, seeds 9417000–9417023, 48 games | 25 / 48, 52.1% (95% CI 38.3%–65.5%); 23 of 24 deals split |

**No strength result.** The rule acts on two cards, and only when an opponent is about
to die, so these games check for regressions and nothing more. The catalog
declarations are on for both sides. The suite can't show the rule: its views were
recorded before the rows declared anything.

Card data: a partial dump, not Scryfall's bulk file, whose host the machine could not
reach. It holds only the cards of the built-in decks, fetched from Scryfall's API, so
games may not replay move for move on a full dump.
