# Whose permanent to remove (#6699, S75)

- `Config.OpposingEntryCounters` (`opposing_yield.go`): an opposing
  permanent that puts a +1/+1 counter on each creature its controller
  casts (`creature_entry_counters`, Grumgully) is priced with those
  counters.
- `Config.ManaDenialByHand` (`mana_denial.go`): an opposing land or mana
  rock with no other ability counts half when its controller has more than
  `LandsWanted` mana sources and at most one card in hand. The leader's
  ninth land is worth less than a rock of a seat with cards to cast.
- `Config.RemovalPricesRockTurns` (`rock_removal_turns.go`, #8103): in a
  choice window, where every answer is a pick and no hold is on offer (a
  trigger's target), an opposing pure mana rock is worth at least its
  repeatable mana times `SpellPerMana` for each round before round 8. Sol
  Ring on round 4 is 4.80, over a tapped 2/2 at 4.15; it was 1.85, one
  turn's mana, and Summon: Yojimbo's chapter I exiled the 2/2
  (`judged-d4271053-510-s3`). Casts and activations keep the old price,
  because there the pick is also weighed against holding the removal. With
  the floor there, the bot fired Seal of Cleansing at a Talisman on round 2
  and Assassin's Trophy at Sol Ring, both positions that strong players
  hold. A pick also loses the value of each Aura the bot controls on it,
  since the Aura goes to the graveyard when its host leaves.
  `heuristic-without:RemovalPricesRockTurns` turns it off.
