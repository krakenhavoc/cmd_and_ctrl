# A block does not misread the bodies in it (#7637, S75)

Three things the block price got wrong about a card, each behind its own
switch. `BaselineConfig()` turns all three off, and `heuristic-without:<Switch>`
seats today's heuristic without one.

- **A spent enters trigger** (`Config.BlockDropsSpentEnters`,
  `block_spent_enters.go`). "When this creature enters" has fired by the time
  the creature is in combat, but Gray Merchant's drain still added a row's worth
  to what losing or killing it was worth. The row now carries `enters`
  (`ability_rows[i].enters`), and both sides of a block leave it out, with
  any other row marked `spent` (#7619).
- **Next turn's token burn** (`Config.BlockCountsEnterBurn`,
  `block_enter_burn.go`). Life the opponents' free token makers burn away next
  turn through creature-enter damage (Krenko, Mob Boss beside Purphoros) is
  counted when a block asks whether the life it saves is needed. The saved
  damage takes the desperate price when the burn kills the bot without the
  block and not with it, or, against a last opponent, when the burn and that
  player's next swing kill the bot without the block. A maker that costs mana
  is not counted.
- **A kill that comes back** (`Config.BlockKillReturns`, `block_returns.go`).
  Killing Bloodghast is not a card: a land drop returns it. Its trigger declares
  `returns_source: battlefield`, and the kill of such an attacker is worth
  nothing. A block that keeps its blocker is still made for the damage. A card
  whose return waits for more (Vengevine, Nether Spirit) declares nothing.
