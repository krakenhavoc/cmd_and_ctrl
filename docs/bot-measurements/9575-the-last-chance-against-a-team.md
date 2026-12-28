# The last-chance attack against a team (#9575, S75)

2026-12-28 UTC, develop plus #9556 (`37a4ec6394`). Switch: `Config.TeamLastChance`
(`heuristic/team_last_chance.go`; off = `heuristic-without:TeamLastChance`). On in
`DefaultConfig`, off in `BaselineConfig`.

`deadAnywayAttack` and `doomedAtHome` asked for one opponent left. An opposing
Two-Headed Giant team now counts as one: one life total and one attack back.

- The swing adds the teammate's declared attackers. Its undeclared ones count only when
  it is a bot (`mateJoins`) and has not finished declaring. The active seat declares
  first, so the second player has seen all its teammate sends.
- `doomedAtHome` adds the teammate's blockers and the creature cards its open mana casts.

## The issue's window

`lcc-explorers-of-the-deep, lcc-ahoy-mateys, mkc-blame-game, lcc-veloci-ramp-tor`, seed
9510060, turn 10, 6 life against 15, replayed from the decision log. The issue inferred
that the rule would fire here. It does.

| switch | decision |
|---|---|
| off | pass, Malcolm stays home |
| on | attack with Malcolm: "dead to the crack-back anyway, the swing is the only out (30 power at 15 life)" |

The rest of the game was not played out from there.

## The other gates on one opponent

| file | left as it is, because |
|---|---|
| `block_next_attack.go` (two gates), `block_evasive_swing.go`, `block_enter_burn.go` | The reason for the gate, a swing that may go elsewhere, does not hold for a team. But they count one opponent's creatures against the bot's own blockers, and each teammate could answer the same swing with a chump of its own. They need both opponents' swing, both teammates' blockers and a way not to chump twice. No window showed the fault. |
| `duel_burn.go`, `duel_dork_kill.go` | Measured on 20-life duels, and about a duel's pace. |
| `taxed_swing_hold.go` | An owner decision limits it to the last opponent, and it reads one player's attack tax: the other may be attacked untaxed. |

## Suite and games

The suite is 2776 / 2965 before and after. The games were played with #9576's and
#9577's switches: 24 / 48, no gain claimed
([the table](9576-the-teams-next-turn-is-the-bots.md#games)).
