# Counters that change a fight (#8250, S75)

Gift of the Viper ("Put a +1/+1 counter, a reach counter, and a deathtouch
counter on target creature. Untap it.") declared its answers and nothing about
its target, so its pick was worth the flat `OwnPermanentTarget` in every window
and the bot never cast it: 0 casts in 10,493 offers over 32 games. Its attacking
Goreclaw 7/6 died to a 6/6 blocker (seed 11900203), and its 4/4 blocker died to a
5/5 lifelink attacker for nothing (seed 11900403).

The target entry now declares the counters: `lasting` `"benefit"` with a `pump`
(`effects.LastingBenefit`). With `Config.PriceLastingPumps` (`lasting_pump.go`),
such a pick on the bot's own creature is worth:

- with the blocks declared and nothing on the stack, what the counters change in
  that creature's fight. An attacker is priced by `pumpAfterBlocks`, as a team pump
  that reaches it alone. A blocker is priced by the attacker its group now kills and
  the bot's blockers that now live. Damage is read in strike order, so deathtouch
  kills nothing when its creature dies first (CR 510.4), when the other creature is
  indestructible (CR 702.12b) or when it has protection from the damage
  (CR 702.16e);
- with something on the stack, the save (`grantSave`): toughness that outgrows the
  damage.

In any other window the pick keeps its old price, which casts nothing. That holds
the trick for a fight, and covers the first-strike damage step, where a first
striker's deathtouch comes too late. A creature that blocks several attackers, the
untap and what the counters are worth after this turn are not priced, so the price
is a floor. The bot does not count on a held Gift when it chooses attacks or blocks.

`BaselineConfig()` turns it off; the arena seat without it is
`heuristic-without:PriceLastingPumps`.
[Measurement](../bot-measurements/8250-counters-that-change-a-fight.md).
