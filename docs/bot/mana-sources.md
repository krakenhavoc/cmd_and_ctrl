# Mana sources

**On the battlefield** (`permanentValue`), a non-land mana source is
worth `ManaSource` (1.00) for its first mana and `ManaPerExtra` (1.00)
for each further mana its best repeatable ability makes. Repeatable
means a tap ability with no sacrifice or exile-itself cost. The amount
is the number of symbols in `produced`, net of the ability's own mana
cost: Sol Ring makes two and is worth 2.00, and a Signet's "{1}, {T}:
Add two" makes one. A land is priced as before. A mana creature is
priced as a creature.

**At cast time only**, a ramp premium (`rampPremium`): `RampPerMana`
(1.00) times the smaller of the mana the source makes and the bot's
mana deficit.

```
want    = the largest mana value among the other cards in hand and the
          commander (with its tax), capped at RampWantCap (7)
sources = the mana the bot's own repeatable sources make, tapped or not
deficit = max(0, want − sources)
```

The premium is large while the bot cannot cast what it holds, and it
falls to nothing as the bot catches up, with no turn counter:

| Card, situation | Price |
|---|---:|
| Sol Ring, turn 1, a five-drop in hand | 2.00 + 2 × 1.00 − 1.20 = **+2.80** |
| Arcane Signet, deficit 3 | 1.00 + 1.00 − 1.20 = **+0.80** |
| Arcane Signet, deficit 0 | 1.00 − 1.20 = **−0.20**: not cast |

Rituals, Lotus Petal, Treasures and the Altars are not priced as mana
sources. Their mana is one-shot, and what it is worth is the spell it
lets the bot cast this turn, which needs a plan the heuristic does not
make. That is still so after #6666: with `Config.PriceOneShotCasts`
(`one_shot_cast.go`) the cast of a one-shot permanent (not a land, a
creature or a planeswalker; no triggered or static row; every activated
or mana ability sacrifices it: Lotus Petal, Lion's Eye Diamond, Wayfarer's
Bauble) is not charged `Weights.Hand` for the card it spends, since in
hand it does nothing and cast it keeps its use. So Lotus Petal (−0.20
before, cast in 2 of 17 seat-games) is cast and waits for a payment that
needs it, but the turn plan does not count its mana. A card in hand
carries its activated rows as `ability_rows` labels only, read for
"Sacrifice <name>" or "Sacrifice this". The row that cracks such a
permanent is #6759's `Config.CrackOneShots`. Off in `BaselineConfig` and
in the arena's `heuristic-nooneshotcasts`.
