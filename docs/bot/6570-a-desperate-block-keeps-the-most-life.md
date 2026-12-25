# A desperate block keeps the most life (#6570, S75)

Once a hit would leave the bot at or below `BlockChumpLife` (8), each
point a block saves was worth a flat `DesperateDamage` (2.0). Every
point was alike, so a block that saved one point and killed a small
attacker could outscore one that saved five and lost the blocker. At
10 life facing exactly 10 (a 3/2, a 5/5 Kokusho and two 1/1 Spirits),
a 2/2 flier blocked a Spirit, ended combat on 1 and died to a
one-point drain; chumping Kokusho would have left 5.

With `Config.BlockLifeCurve` (on), the saved points are worth at least
what they are on the evaluation's own life curve at the total the
combat leaves (`desperateSaved`: `Weights.LifeCostValue(life,
through) − LifeCostValue(life, through − saved)`). Below `DangerLife`
(10) the curve is quadratic, so the points that keep a seat off 1 are
worth far more than those that keep it off 6. The Kokusho chump is
worth 15.6 there, the Spirit block 3.9. Above the danger zone the curve
is the flat `Weights.Life`, under `DesperateDamage`, so nothing changes.
Blocks that are not desperate keep `MarginalLife`. `BaselineConfig()`
turns it off; `heuristic-noblockcurve` seats today's heuristic with
the flat price.
