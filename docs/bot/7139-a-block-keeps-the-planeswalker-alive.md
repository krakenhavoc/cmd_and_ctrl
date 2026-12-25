# A block keeps the planeswalker alive (#7139, S75)

`Config.BlockSavesWalkers` (#6899, `block_walker.go`) prices a block in
front of an attacker at the bot's planeswalker by the share of its loyalty
the block keeps. Two gaps left walkers to die beside a cheap chump.

`Config.BlockKeepsWalkerAlive` (on) closes both:

- **Alive on little loyalty.** Teysa (2) and Elas il-Kor (4) attacked
  Lord Windgrace on 4. Lotus Cobra in front of Elas leaves him on 2, half
  a walker by the share, so the bot took no blocks. A walker on 2 still
  activates next turn. A block that turns its death off is worth the
  walker's board value at the loyalty it is left on, when that is more
  than the share. A walker that dies either way is still worth nothing.
- **The only keeper.** Blocks are declared one at a time, so the one flier
  that could stop Angelic Sell-Sword at Sorin went into a double block
  that Blood Artist could have filled. When a single creature is the only
  one whose block for a walker is worth making, its block of any other
  attacker is charged the best block another creature could make there.
  Not at a desperate total, or when the next attack is lethal: life comes
  first.

`BaselineConfig()` turns it off; `heuristic-walkershareonly` seats today's
heuristic without it.

`Config.BlockKeepsWalkerAtCost` (#7913, `block_walker_cost.go`, on) prices
the walker a block keeps at no less than what it cost. The board gives
every planeswalker the same flat part, `Permanent` (1.20), under its
loyalty. An eight-mana Ugin was worth what a three-mana Oko was worth at
the same loyalty, while a utility permanent has ADR 0126 §3's mana-value
floor. In bot68's seed 6820002, Wildsear attacked Ugin, the Spirit Dragon
on 6 loyalty (6.60), and the bot kept home the animated Forest that could
have chumped it (6.45 to lose). Now the block's price puts the floor under
the walker's flat part: the larger of `Permanent` and `PermanentPerMana`
(0.50) per point of its mana value. Ugin on 6 is 9.40 there, and the
Forest blocks. A walker of two mana or less is priced as before. Only the
block reads the floor. Pricing every walker this way everywhere (the board
evaluation, attacks, removal, loyalty costs) changed six strength-suite
positions, four of them for the worse. `BaselineConfig()` and
`heuristic-without:BlockKeepsWalkerAtCost` turn it off.
