# #8551: the bot's commander keeps hitting the seat with its damage (bot195)

**Change.** `Config.CommanderTrackFocus` (new `commander_track.go`, read in
`combat.go`'s `decideAttack` beside `nextKillValue` and at the focus bonus; the
field is in `config_lethal.go` after `NextKillBonus`; off =
`heuristic-without:CommanderTrackFocus`). `attack_next_kill.go` now reads the
commander-damage lethal from the shared `st.commanderLethal()`. For an attack
by one of the bot's commanders:

- **The track seat.** This is the open opponent (nothing there can block the
  commander) that already has some of its damage and needs the fewest of its
  hits to reach lethal commander damage (CR 704.6c, 903.10a). The lower life
  breaks a tie. That attacker's focus bonus goes there instead of to the
  table's focus.
- **A bonus for the hits saved.** An open hit at a seat that already has its
  damage is worth `NextKillBonus × (hits a fresh seat needs − hits this seat
  needs) / hits a fresh seat needs`.
- **Two gates** keep it to a commander whose damage is a plan:
  - *a faster kill, near enough*: at the seat, its hits to lethal commander
    damage must be fewer than its hits to the seat's life (unless the seat
    can't lose life), and no more than `Config.CommanderTrackHits` (6);
  - *threat close*: the focus moves only when the track seat's threat scale
    is at least `Config.CommanderTrackThreat` (0.75) of the focus seat's.

  The first build had neither gate. On the artifacts table it lost 3 strength
  games against develop. In one of them a 1-power Sai, Master Thopterist, 20
  hits from a kill, turned toward a seat with 1 of its damage. In another a
  3/3 Grumgully, the Generous left the threat leader (×1.36) on turn 5 for a
  seat at ×0.66.

**The window.** `judged-ddfd978a-1438-s0` is the issue's 9700103 round-7
window, replayed on develop `de9ffbc72` with the issue's table and flags, at
the same turn and choice. Aurelia, the Law Above is 4/4 with flying,
vigilance and haste. heuristic1 has an untapped 3/2 flier; heuristic2 and
heuristic3 have nothing that can block her.

| attack | develop | this branch |
|---|---|---|
| heuristic2: 22 life, 4 of her damage, 5 hits to go | +1.08 (`threat ×0.90`) | **+2.58** (`(focus) (its damage here: 5 of 6 hits to go)`), chosen |
| heuristic3: 37 life, none of her damage | **+2.03** (`threat ×1.05 (hit this round ×0.90) (focus)`), chosen | +1.13 |

The issue's two 9700100 windows also meet the gate: 5/5 Aurelia needs 4
hits by commander damage against 6 by life at heuristic3 (r5), and 4
against 5 at heuristic2 (r6).

| measurement | result |
|---|---|
| tests | `TestCommanderKeepsItsTrack8551` (on: heuristic2; off: heuristic3), `TestCommanderKeepsHittingItsTrack`, `TestCommanderKeepsTheThreatLeader`, `TestWeakCommanderKeepsTheTableFocus`, `TestCommanderWithNoTrackIsUnchanged` |
| head to head, two chairs on against two off (`heuristic-without:CommanderTrackFocus`), both seatings, the same deals, `--lockstep --block-grace 0`, turn budget 40 | `boros-voltron, mono-white-weenie, mono-green-stompy, simic-ramp`, deals 9800100–123: on 24 / 48, **50.0% (Wilson 36.4–63.6%)**, 0 stalls, 0 draws. All 24 deals split. The build with no gates gave 25 / 48 on the same deals |
| `boteval strength --seeds 12` against the pin `7f9090ce8b6f` | 46 / 72, 63.9% (52.4–74.0%), Elo +99, 0 stalls: **the same 72 games, game for game, as develop `de9ffbc72`** (46 / 72, seeds 1000–1011). The build with no gates gave 43 / 72: one deal on the voltron table won a turn sooner, and three games on the artifacts table were lost |
| strength suite | 2738 / 2932, with the new position passing. 0 new misses |

The games show no difference. What the change fixes is a clearly wrong
decision in the window it names. With the gates, it changes nothing in the
strength games, where no commander was both near a commander-damage kill and
at a seat whose threat was close to the leader's.
