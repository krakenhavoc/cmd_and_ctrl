# A hopeless bot concedes heads-up too (#9302): measurements

- `Config.ConcedeReadsTurnStart` (`concede.go`; off = `heuristic-without:ConcedeReadsTurnStart`), on develop `6c1a0b8d3e`.
- Decks from the `work/s82-cards` dump, its `reversible_card` printings flattened.

| run | games | switch-on wins | share (Wilson 95%) | deals won by the same policy both ways | concessions | stalls |
|---|---:|---:|---|---|---:|---:|
| head to head, two seats with the switch vs two `heuristic-without:ConcedeReadsTurnStart`, both seatings, `--rotate --lockstep --block-grace 0 --oracle-text`, turn budget 40, `GOMAXPROCS=1`: `otc-most-wanted, lcc-ahoy-mateys, dsc-endless-punishment, m3c-graveyard-overdrive` (seeds 9302000–007), `lcc-blood-rites, blc-family-matters, otc-grand-larceny, m3c-graveyard-overdrive` (9302100–107), `dsc-death-toll, mkc-blame-game, blc-squirreled-away, lcc-veloci-ramp-tor` (9302200–207) | 48 | 24 | 50.0% (36.4–63.6%) | on 0 / off 0 / split 24 | 0 | 0 |
| `boteval strength --seeds 24 --parallel 3` vs the pin `7f9090ce8b6f` | 144 | 93 | 64.6% (56.5–71.9%), Elo +104 | current 26 / pin 5 / split 41 | — | 0 |

No seat conceded in the 48 head-to-head games, with the switch on or off:
every lost seat lost on life (144 of 144). A bot meets the concede rule's
other conditions (3 life or less, no hand, no creatures) only rarely; in 104
four-seat precon games logged while auditing it, two seats ever did. So the
switch is a fix to the rule, not to a measured cost. One deal (9302100) played
a different game in its two seatings while the table ran beside a strength
run. Replayed alone, both seatings and develop play the same game (turn 19):
a decision that overran the think deadline under load, not the switch.
`boteval strength` plays the same 144 games as develop `6c1a0b8d3e`, and the
suite is 2769 / 2960 on both, with 0 new misses.
