# The bot's own Sower in combat (#8317, S75)

The other half of [#8307](8307-removal-at-the-sower-that-holds-the-bots-card.md).
When the bot's own Sower of Temptation holds an opponent's creature "for as long as"
it stays, the Sower's death hands that creature back. The heuristic priced the
Sower in combat as a 2/2 flier.

In bot134's seed 13400205, turn 11, seat 0's Sower held Edgar Markov, who was
already attacking Ugin, Eye of the Storms. The bot sent the Sower at Ugin too,
for 2 loyalty. `walkerAttackValue` called it undefended: Ugin's controller had
one blocker, an untapped Atraxa (4/4 flying, deathtouch), and that blocker was
read as drawn by Edgar (`len(blockers) <= declared`). Atraxa blocked the Sower
instead, since Edgar's first strike would have killed it first. The Sower died,
and Edgar went back to his owner.

With `Config.PriceOwnHolders` (`held_steals.go`; off is
`heuristic-without:PriceOwnHolders`; `BaselineConfig` leaves it off):

- **A holder of the bot's** is a permanent it controls with a row that gains
  control "for as long as" (#8307's `heldKind`). What it holds is worth the
  bot's most valuable card of that type that an opponent owns and the bot
  controls, at its board value (`ownHeldValue`).
- **Its death in combat costs that too**: the attacker's death in
  `attackValueOf` and `walkerAttackValue`, and the blocker's in `blockerLoss`.
- **An attacker that holds a card is exposed** to any free blocker that kills it
  in a block of its own (`holderExposed`), so other attackers drawing the blocks
  doesn't make it "undefended" or "outnumbers their blockers". The defender
  picks the block that costs the bot most.

The measurement is in
[../bot-measurements/8317-the-bots-own-sower-in-combat.md](../bot-measurements/8317-the-bots-own-sower-in-combat.md).
