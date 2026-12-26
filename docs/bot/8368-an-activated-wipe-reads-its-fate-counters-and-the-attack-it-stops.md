# An activated wipe reads its fate counters and the attack it stops (#8368, S75)

In judged83's game (seed 8383305, round 8, `judged-8ba342f9-1528-s3`), seat 3 was
at 1 life on its own turn with no creatures. The opponents held Gisela (5/5 first
strike, flying), a 4/3 and two 3/3s, all able to attack next round. Oblivion Stone's
"{5}, {T}, Sacrifice: Destroy each nonland permanent without a fate counter on it"
was priced at +1.93, below Eldrazi Displacer (+3.08), and the bot cast creatures.

There were two causes:

- **The wipe didn't say what it spares.** It was declared `Partial` and nothing
  else, so `sweepValue` charged every permanent at half (`partialShare`). #8077's
  `SweepStopsNextKill` skips a partial sweep altogether, because its survivors are
  unknown.
- **#8077's price was a cast price only.** An activated sweep paid #7090's death
  drains, as a cast one does, but never got the bonus for the lethal attack it
  stops.

**The rules.**

- `Sweep.SparesCounter` (`game`, sent as `spares_counter`) names a counter kind
  whose holders the sweep spares. Oblivion Stone's wipe declares `fate`, beside
  `Partial` for a reader that doesn't know the field.
- `Config.SweepSparesCounter` (`only_keyword_sweep.go`) reads it the way #8191 reads
  `SparesKeyword`. A permanent with the counter is not in the sweep, and every
  other one is taken whole. `SweepStopsNextKill` counts such a sweep's creatures,
  because its survivors are named.
- `Config.ActivatedSweepStopsNextKill` (`moves.go`'s activation price, the check in
  `sweep_stops_kill.go`) gives an activated sweep the same `LethalBonus` a cast one
  gets. At `DangerLife` or less, the bonus applies when the creatures the sweep
  removes are what make the next opponent's attack lethal. The crack-back is read
  by `stopsNextKill`, the read #7500 and #8077 share.

In the window, the wipe reads every creature as destroyed (+6.16 with the counter
read alone). With the stopped attack it is +31.16, and the bot activates it.
`judged-8ba342f9-1528-s3` is no longer a known miss. Its frozen view was given,
additively, the `spares_counter` the catalog now declares (#7150's practice).

`BaselineConfig()` turns both switches off.
`heuristic-without:SweepSparesCounter+ActivatedSweepStopsNextKill` seats today's
heuristic without them.
[Measurement](../bot-measurements/8368-an-activated-wipe-reads-its-fate-counters-and-the-attack-it-stops.md).
