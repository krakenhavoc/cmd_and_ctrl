# A partial sweep counts its deaths (#9144, S75)

A sweep declared `Partial` takes `partialShare` (half) of each creature its
class holds, because the view doesn't say which ones its condition spares.
`sweepsKill` counted a creature as dead only when a sweep took it whole. So
for every reader of a sweep's deaths, a partial sweep killed nobody. In
bot129's seed 12901000, round 10 (#8272), the bot was on 14 life and priced
Kindred Dominance at +65.77 into Cauldron of Essence and 14 creatures of its
controller's. All 14 dying would have taken its whole life.

With `Config.CountPartialSweepDeaths` (on, `sweep_partial_deaths.go`), a
creature that a partial sweep may kill counts as `partialShare` of a death.
What the deaths set off is worked out twice, over the sure deaths and over the
possible ones, and the sweep is charged the first plus half of the difference.
A drain's fraction rounds up.

| Reader | A partial sweep's deaths |
|---|---|
| `sweepDrainLoss`, `sweepOwnDeathLoss` (life the bot loses) | in expectation |
| `sweepAftermath`, `sweepOpposingTokensLoss` (tokens, edicts) | in expectation |
| `ownSweepDrainValue` (the bot's own drains) | value in expectation, `LethalBonus` only on sure deaths |
| the refusal in `sweepDrainCost` and `sweepOwnDeathCost` | when the expected loss would kill the bot |
| `sweepStartsDrainLoop` | when the sweep is expected to drain at least 1 |
| `tutoredWipeKills`, `sweep_after_kill.go` | sure deaths only: they claim a kill |
| `heldSweepDeaths` | sure deaths only: it reorders a turn around them |
| `sweepTokensKill` | sure deaths only: it must know that the bot keeps no creature |

**Why the refusal reads the expected drain.** The sure drain of a partial sweep
is zero, which was the fault. The whole possible drain would refuse every
conditional sweep beside a Blood Artist at a low life total, where passing
often loses too. So #8272's board at 14 life is not refused: it is charged 7
life. At 7 life it is refused. #9123 is a separate change: it reads a sweep
that spares a type the bot names as a whole one.

`sweepDrainCost` also reads the permanents the cast spares (`SparesTarget`,
Showstopping Surprise's target), which it used to charge as deaths.

Off (`heuristic-without:CountPartialSweepDeaths`, and `BaselineConfig()`) every
reader counts only the sure deaths. Measured in
[9144-a-partial-sweep-counts-its-deaths](../bot-measurements/9144-a-partial-sweep-counts-its-deaths.md).
