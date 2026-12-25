# A lost blocker the bot can still use, and the hit a block stops (#7235)

Two more reads of a block, both in `block_salvage.go`:

- **`Config.BlockSpendsSaves`.** A lone new blocker the block loses is
  not charged what the bot keeps of it. A blocker with a free "sacrifice
  this" row that pays (Sakura-Tribe Elder) is priced as a creature whose
  death pays is: its body less a card, and no card traded. That holds
  only without trample and when the block does not kill the attacker,
  which is when `losingCombat` has the bot sacrifice it. And in a block
  that kills the attacker, an instant in hand that saves the blocker and
  can be paid for now (Divine Resilience) costs that card, not the
  blocker.
- **`Config.BlockStopsHits`.** A block that stops the attacker's "deals
  combat damage to a player" triggers is worth what `hitTriggerValue`
  pays for the bot's own: a Ninja's row is a card (Orochi Soul-Reaver).
  Only a block that kills the attacker or loses nothing counts it, so it
  never pays for a chump.

`BaselineConfig()` turns both off; `heuristic-without:BlockSpendsSaves+BlockStopsHits` seats
today's heuristic without them.
