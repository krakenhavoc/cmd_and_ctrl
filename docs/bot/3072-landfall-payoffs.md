# Landfall payoffs (#3072)

A landfall row declares a `landfall_payoff`: what it pays for each land
that enters under its controller's control (Tatyova's card and life,
Lotus Cobra's mana, Tireless Tracker's Clue, Rampaging Baloths' Beast).
With `PriceLandfallPayoffs` on (`landfall.go`), every land the bot
prices putting onto the battlefield is also worth what its own
battlefield's payoffs pay for it, per land:

```
Weights.Hand × draws
+ MarginalLife(own life) × life_gain
+ TokenWeight × tokens
+ 0.5 × TokenWeight × mana
+ (Weights.Power + Weights.Toughness) × counters
+ Weights.Energy × energy
+ DamageToOpponent × damage_each_opponent × live opponents
```

That is added to a declared purpose's `lands` (Burnished Hart's and
Sakura-Tribe Elder's activations, Harrow, Cultivate, Solemn Simulacrum),
to the lands an extra land drop lets the bot play this turn, and to a
land put from hand. The ordinary land drop is not repriced: it is
already taken before any cast. So with Tatyova out, Burnished Hart's
activation on turn 8 with seven lands is +1.44 rather than −1.20, and
the bot cracks it; with only Courser of Kruphix's life, or with an
opponent's Tatyova, it keeps the Hart.

#3146 closed three gaps, each behind its own switch:

- **Doublers** (`PriceLandfallDoublers`). A card that makes landfall
  triggers fire again declares `landfall_extra_triggers` (Ancient
  Greenwarden 1, Elesh Norn, Mother of Machines 1). Each land then pays
  the bot's payoffs once, plus once more for each such doubler it
  controls.
- **A payoff's own cast** (`PriceLandfallCasts`). A permanent with a
  landfall row or a doubler adds what it adds per land, times the lands
  the bot expects to put down this turn and over its next two turns. Those
  are its land drops, filled from the lands in hand plus 0.4 of a land
  per draw. Tireless Tracker with two lands in hand is worth two Clues
  more. The commander is not repriced, because a command-zone card
  carries no ability rows on the wire.
- **Fetch lands** (`PriceFetchLandfall`). A fetch's activation declares
  `lands` (1, or Myriad Landscape's 2). It keeps the flat `ActivateBase`,
  and each land it puts down adds what the payoffs pay. A land beyond
  the one it sacrifices is ramp. So a fetch with no payoff out is
  cracked as before.

A landfall row that always makes the same creature token declares its body
(`token_power`, `token_toughness`, `token_keywords`). With
`PriceLandfallTokenBodies` (#7684, `token_body.go`) that token is worth what
a declared token is worth elsewhere (`tokenBodyValue`, never less than
`TokenWeight`), so Omnath, Locus of Rage's 5/5 counts 5.22 a land and not
0.50. Like any declared token, it is worth nothing when the bot's own
entering damage would kill it. A token that is not a creature (Tireless
Tracker's Clue), or whose body the board decides (Scute Swarm, The
Necrobloom, Springheart Nantuko), declares none and keeps `TokenWeight`. So
does Zimone, Mystery Unraveler, whose face-down 2/2 comes from the first land
each turn only. `BaselineConfig()` turns it off.
