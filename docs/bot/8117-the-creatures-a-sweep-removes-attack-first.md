# The creatures a sweep removes attack before it (#8117, S75)

A creature of the bot's that its own wipe removes has nothing to lose by
attacking first. A blocker that kills it only does what the wipe would, and
there is no crack-back to stay home for. The second main phase still comes
before any opponent attacks, so the wipe is as good against the board it was
for. The bot used to cast it in the first main phase and give up the damage.

With `Config.SwingBeforeSweep` (`swing_before_sweep.go`, switch in
`config_lethal.go`), a sweep picked in the first main phase waits for the
second, the land drop going first, when:

- it removes all of every creature the bot can attack with. A creature that
  lives through it wants its blockers swept first;
- those creatures are sure of 3 or more damage: power that some opponent has no
  untapped creature to block and charges no attack tax for;
- it is no instant, and its mana cost is not reduced on this board (Blasphemous
  Act's reduction goes when combat kills creatures).

A creature with a {T} ability stays home and is not counted, because its mana may
pay for the sweep. A creature whose death drains count the sweep's deaths (Syr
Konrad) attacks only a seat that can't block it.

**Why 3.** One or two damage is not worth showing the opponents the line and
giving them a combat to act in before the wipe. The number is a judgement from few
positions, not a fitted optimum: at 2, three labelled wipes wait for 2 damage each
(`judged-8e410fd4-1052-s1`, `judged-f946faf5-1108-s1`,
`plan-sweep-f1022c92-2018-s0`), and at 3 only `judged-c82c55c4-1573-s1` does,
which accepts the pass by the owner's decision of 2026-12-27.

**The wipe still follows.** Attacking and then not wiping would be worse than
wiping first. While a sweep is put off, the bot makes no move in combat that may
spend mana. In the second main phase it casts the sweep over a pass and over any
other pick that may spend mana. It keeps the sweep only if combat left it priced
at `PassThreshold` or less. A kill (the lethal search, a drain that wins) still
goes before all of this.

`BaselineConfig()` turns it off; `heuristic-without:SwingBeforeSweep` seats
today's heuristic without it. Measurements:
[8117-swing-before-sweep.md](../bot-measurements/8117-swing-before-sweep.md).
