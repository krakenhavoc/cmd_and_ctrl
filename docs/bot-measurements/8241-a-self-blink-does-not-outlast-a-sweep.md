# A self-blink does not outlast a sweep, and activations loop no further than casts (#8241, S75)

Two switches, both on in `DefaultConfig` and off in `BaselineConfig`:

- `Config.BlinkSurvivesTargetsOnly` (`survive_blink.go`, one branch in
  `survive_save.go`'s `surviveSave`; off =
  `heuristic-without:BlinkSurvivesTargetsOnly`). A `survive` row that
  declares `survive_blinks_self` (new, additive: Aethergeode Miner,
  Flickering Spirit, Shorecrasher Elemental, Deadeye Navigator's grant)
  saves nothing against a declared sweep that takes the creature, and the
  whole creature against an item that targets it, exile included. The
  creature comes back as a new object (CR 400.7), so the targeted item
  loses its target (CR 608.2b), but it is back before the sweep resolves.
- `Config.StopActivationLoops` (`cast_loop.go`'s `decideCapped`, beside
  data70's `StopCastLoops`; off = `heuristic-without:StopActivationLoops`).
  Past `castLoopCap` (25) activations of the same move in one turn, the
  bot no longer offers itself that activation. The move's label names the
  card and the row, not the instance, so a blink that returns a new
  object each time is still counted.

**The window.** Seed 780800 (`m3c-tricky-terrain, m3c-graveyard-overdrive,
m3c-eldrazi-incursion, m3c-creative-energy`, develop `a21c0e575e`), turn
6: Kozilek's Return on the stack, and seat 3's Aethergeode Miner blinked
102 times, two Aetherstorm Rocs refunding the {E}{E} each time, until the
decision log hit its cap. On today's develop the seed plays out
differently and finishes, so the window is the unit test
`TestSelfBlinkDoesNotAnswerASweep` (`survive_blink_test.go`): the sweep,
the Miner and two Rocs. It blinks with the switch off and passes with it
on. `TestSelfBlinkStillAnswersATargetedRemoval` still blinks against a
Murder and a targeted exile. `TestActivationLoopStopsAtTheCap` blinks 25
times against fresh removal, each time as a new instance, passes the
26th, resets on a new turn, and blinks 26 times with the switch off.

| run | games | on wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head, two seats with both switches vs two `heuristic-without:BlinkSurvivesTargetsOnly+StopActivationLoops`, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`: the seed 780800 table, seeds 8241000–015 | 32 | 17 | 53.1% (36.4–69.1%) | 1 / 15 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, `--current heuristic-without:BlinkSurvivesTargetsOnly+StopActivationLoops` (develop `da5d9c458`'s play) | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848, 0 new misses |

0 stalls and 0 draws in every run. The head to head is noise: the chair
won both seatings of 15 of 16 deals. Against the pin every game had the
same winner on the same turn with and without the switches. The games
can't show a gain, since the blink loop needs the Miner, two Rocs and a
sweep at once. The change is kept because it removes a clearly wrong
decision (energy spent for nothing, and a seat that never stopped acting)
and changes nothing else measured.
