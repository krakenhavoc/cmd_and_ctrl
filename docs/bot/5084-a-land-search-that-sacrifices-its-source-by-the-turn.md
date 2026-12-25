# A land search that sacrifices its source, by the turn (#5084)

Burnished Hart's "{3}, Sacrifice Burnished Hart: Search your library
for up to two basic land cards" was priced as two lands (`ManaSource`
each, 2.00) plus the ramp premium, which is the hand's deficit (the
largest mana value the bot holds above its sources), against the Hart's
board value (about 3.30), with the flat `tappedBlocker` (0.30) for an
untapped creature on top. A hand of cheap cards has no deficit, so the
bot cracked the Hart only while it held a card it could not yet cast.
The 0.30 was charged twice: the sacrifice already pays the creature's
whole board value, blocker and all.

With `PriceRampCurve` on (`ramp_curve.go`), the premium for an
activated row that sacrifices its own source and declares `lands`
(Burnished Hart, Sakura-Tribe Elder) is the larger of the hand's
deficit and the curve's:

```
curve = min(RampWantCap, round + RampCurveLead) − the bot's mana sources
        while round < RampWantCap, else 0
```

`RampCurveLead` is 2, so round 4 wants six mana. The two are not added
up. Such a row is also not charged `tappedBlocker` again. So on round 4
with four lands and a castable hand, the real Hart's activation is about
+0.70 rather than −1.60, and the bot cracks it once its cheaper casts
are made; on round 6 with six lands the curve adds one mana, not two;
from round 7 the curve has closed, and a Hart on a stalled board is kept
unless the hand asks for the mana. The casts of ramp spells (Cultivate,
Harrow), mana rocks and fetch lands keep their prices.

The switch **ships off**, and the double charge stays with it. In
thopter-battle the curve changed few decisions: the Hart is mostly on
the battlefield from round 7, when the curve has closed, and early its
{3} competes with casts the turn plan prices higher. The seats with the
curve won no more than the seats without
([the measurement](../bot-measurements/5084-burnished-harts-land-search-by-the-turn.md)).
`heuristic-rampcurve` turns it on in the arena; `BaselineConfig` leaves
it off too.
