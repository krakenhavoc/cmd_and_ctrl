# The creatures a sweep removes attack before it (#8117, S75)

`Config.SwingBeforeSweep` (`heuristic/swing_before_sweep.go`; the switch is in
`config_lethal.go`; off = `heuristic-without:SwingBeforeSweep`). On in
`DefaultConfig`, off in `BaselineConfig`. What it does is in
[../bot/8117-the-creatures-a-sweep-removes-attack-first.md](../bot/8117-the-creatures-a-sweep-removes-attack-first.md).

## Does the wipe follow the attack?

72 games with every seat on and the full decision log, six at each of the seeds
8117500, 8117510, 8117520 and 8117530, on each table:

| table | games | waits | attacked | wiped after |
|---|---:|---:|---:|---:|
| dsc-miracle-worker, lcc-veloci-ramp-tor, mkc-deadly-disguise, dsc-endless-punishment | 24 | 2 | 2 | 2 |
| mardu-vampires, atraxa-superfriends, golgari-reanimator, jund-landfall | 24 | 8 | 8 | 7 |
| lcc-blood-rites, dsc-death-toll, mkc-revenant-recon, m3c-creative-energy | 24 | 2 | 2 | 2 |
| all | 72 | 12 | 12 | 11 |

The one attack with no wipe after it won the game: Atraxa killed the last opponent
(seed 8117510). So no attack was left without its wipe, in a sample of 12.

A first run of the same games had 13 waits and one real failure. In seed 8117520
the bot put off Wakening Sun's Avatar, attacked, and then spent its mana on
Lamentation's encore from the graveyard. An encore move states no mana and its
source is no permanent, so the guard read it as free. The guard now lets a move go
first only when it surely spends nothing. In that window the bot now casts the
Avatar.

## Suite and games

| run | result |
|---|---|
| `boteval strength --no-games`, only the default switched off | 2765 / 2960; the one more miss is `judged-48b22780-1594-s2` |
| the same, with the switch | 2766 / 2960, 0 new misses |
| head to head, on against off | 24 / 48, 50.0% (Wilson 95% 36.4–63.6); all 24 deals split; 0 stalls |

The head to head is the first two tables above, 24 games each, seeds
8117000–8117003, 8117010–8117013 and 8117020–8117023, both seatings, lockstep. No
deal was won by one side in both seatings, so the switch changed no game's winner.
The games show no regression and can't show a gain this small. The Scryfall dump
held only the cards of the built-in decks.

`TestARunnerSwingsAndThenSweeps` plays a board built from
`judged-d3615cc7-748-s3` through the real runner and engine: Swamp, both creatures
at the open seat, then Damnation in the second main phase. The open seat ends 6
lower than with the switch off.

## Positions

- `judged-48b22780-1594-s2` is new: Fumigate over six creatures of the bot's.
- `judged-c82c55c4-1573-s1` also accepts the pass, by the owner's decision.
- `judged-d3615cc7-748-s3` passes on its accepted land drop. In the next window the
  bot passes to combat for 6 sure damage, a move its label rejects because it reads
  the pass as giving Damnation up. The suite asks only about the first window.

Waiting only when the wipe is not needed to survive was tried and dropped. Fumigate's
window faces 72 power at 15 life and #8130's Deadly Tempest 14 power at 16, so every
such cutoff that casts the Tempest now casts Fumigate now too.
