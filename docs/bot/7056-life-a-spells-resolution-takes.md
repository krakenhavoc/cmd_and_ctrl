# Life a spell's resolution takes (#7056, #7057, S75)

`Config.PriceResolutionLife` (`resolution_life.go`) widens the last item
above to two more shapes that lost games in #3615's data19, each charged
at `LifeCostValue` and refused below `LifeFloor`:

- **A reanimated card's mana value.** Reanimate, Grave Researcher's
  Reanimate and Command the Dreadhorde now declare
  `loses_life_target_mana_value`, and the target's mana value is read
  from the graveyard card the move names (it was read from the
  battlefield only). Reanimate on Goldspan Dragon at 9 left the bot on 4
  (56002 B, turn 16).
- **Fixed damage to the caster.** `damages_controller` on Ashes to Ashes
  (5), Notion Rain (2) and Sarkhan's Rage (2, charged even with a
  Dragon). Ashes to Ashes at 11 left the bot on 6 (55505 A, turn 40).
- **A gifted token's entering.** A removal pick whose declared `returns`
  hands an opponent creature tokens is charged, once per token, the
  damage that seat's creature-enters payoffs deal each opponent
  (`enterDamage`, #6923), the removed permanent's own aside. Rapid
  Hybridization under Purphoros at 4 (56709 A, turn 20).

`BaselineConfig()` turns it off; `heuristic-freeresolutionlife` seats
today's heuristic without it.
