# "Each opponent" skips the teammate (#8747, judged108)

Branch `feat/bot-r11-judged108-2`, on develop `405d94044` (roll-up 132).
An engine fix: `effects.OpponentsInTurnOrder`
(`cards/effects/liliana_dreadhorde_general.go`) now leaves out the
controller's teammates (CR 102.3). It's the walk behind about 30 "each
opponent" cards. The "each player" and "each other player" cards that used
it for turn order move to the new `effects.OtherPlayersInTurnOrder`, which
keeps today's behaviour.

## Where it came from

The judged108 round played Emperor tables on develop `405d94044`, with
every seat `heuristic`, `--rotate --lockstep --block-grace 0 --oracle-text
--pressure`, turn budget 40, and decks from the flattened `work/s82-cards`
dump. On the table mardu-vampires, group-hug, jund-landfall /
golgari-reanimator, atraxa-superfriends, selesnya-tokens (seeds
10800500–505), the arena's Emperor report counted **77 removals at a
teammate**. The largest was seed 10800501, round 11. Seat 1
(atraxa-superfriends) activated Liliana, Dreadhorde General's −9: "Each
opponent chooses a permanent they control of each permanent type and
sacrifices the rest". Its teammate, seat 0, was asked too and sacrificed 34
permanents.

`effects.Opponent()` (the target predicate) and `PlayerIsAnOpponent`
already read `g.IsOpponent` (ADR 0248 §6, ADR 0250 §2). This walker listed
every other living seat.

## What changes

| callers | walk |
|---|---|
| "each opponent" / "an opponent" / "that player's opponents" (Liliana's −9, Professor Onyx, Akroan Horse, Benthic Anomaly, Rootweaver Druid, Boldwyr Heavyweights, Xander's Pact, Pursued Whale, Old-Growth Dryads, Peacekeeper Avatar, Stand or Fall, Maddening Cacophony, Words of Waste, Mana Max, `TargetableOpponents`, and others) | `OpponentsInTurnOrder`: the opponents only |
| "each player" / "each other player" (Plague of Vermin, Weird Harvest, Wheel of Misfortune, Jungle Wayfinder, Veteran Explorer, Noble Benefactor, Goblin Game, Menacing Ogre, Call to the Void, Mana Conference, Fortunate Few, Explosion of Riches, Sadistic Shell Game, Kynaios and Tiro's land clause) | `OtherPlayersInTurnOrder`: every other living player, as before |

Two follow-ons:

- Sadistic Shell Game, "Starting with the next opponent in turn order, each player chooses": the order now starts at the next opponent, not the next seat.
- Kynaios and Tiro, "each opponent who didn't put a land … draws": the draw now reads `IsOpponent`.

At a free-for-all table every other player is an opponent, so both walks
give the same list there.

## Tests

`liliana_team_8747_test.go` (`cards/effects/tests/l`):

- `TestOpponentsInTurnOrderLeavesOutTheTeammate`: at 2HG the opponents are the other team, while the other players include the teammate. At a free-for-all table both give every other seat.
- `TestLilianaMinusNineSparesTheTeammate`: the −9 at a 2HG table doesn't ask the teammate and leaves both of the teammate's creatures. The opponent keeps the one it chose.

Both fail with the filter taken out.

## Measurements

**Emperor arena, develop against the branch**: the same seeds and settings, all six seats `heuristic`.

| table | seeds | develop: removals at a teammate | branch | winners |
|---|---|---:|---:|---|
| mardu-vampires, group-hug, jund-landfall / golgari-reanimator, atraxa-superfriends, selesnya-tokens | 10800500–505 | **77** (Liliana's −9 alone was 34 at 10800501) | **41** | 4 of 6 games have the same winning team; 10800501 and 10800503 flip (see below) |
| blc-squirreled-away, dsc-endless-punishment, lcc-blood-rites / dsc-miracle-worker, otc-desert-bloom, mkc-deep-clue-sea | 10800200–205 | 8 | 6 | 6 of 6 have the same winning team; 2 end a round apart |

What's left in "removals at a teammate" is symmetric: Damnation, Plaguecrafter, Nevinyrral's Disk, "each player sacrifices". Those are the caster's choice to make, and the bot's wipe price already counts the teammate's board as its own (`ScoreEval`, `Teammate`). At 10800501, with the fix, Liliana's −9 no longer takes the teammate's 34 permanents. The game then runs a different course and the other team wins in round 14; develop's team won in round 13.

The branch's teammate "other life loss" on the first table is higher, 131 against 21. Almost all of it is one moment, which I replayed with a full decision log. At 10800503, round 15, seat 4's Kindred Dominance killed 52 of seat 1's tokens, and seat 2's **Massacre Wurm** made seat 1, its own teammate, lose 2 for each (132 to 29 life). Massacre Wurm's dies trigger compares the dead creature's controller with `!= source.Controller`, and its enters −2/−2 uses `effects.OpponentControls()`. Both are #8732's class (team-blind "opponent" checks outside this walker), and they're listed there. Develop's game never reached that board, so the difference comes from the games diverging, not from this change.

**`boteval strength --tables curated --seeds 4`** against the pin `7f9090ce8b6f`: 14 / 24, 58.3% (38.8–75.5%), Elo +58. **All 24 games are identical to develop's**, the same winner on the same turn: the curated tables are free-for-all, where both walks list the same players. The suite is 2762 / 2956 on both (judged 2358 / 2552), with 0 new misses.

## Checks

`go test` passes for `./internal/game/...`, `./internal/legal/...`,
`./internal/actions/...`, `./internal/protocol/...`, `./internal/cards/...`,
`./internal/aiseat/...`, `./internal/botarena/...`, `./cmd/boteval/...` and
`./internal/docsguard/...`. `go vet` is clean on the touched packages.
