# An activated wipe is priced at half of the whole wipe (#9043, S75)

In judged111's game (seed 11110307, round 7, `sweep-d437feb1-1288-s0`), seat 0 had
the best board at the table. In seat 3's end step it activated Nevinyrral's Disk
(+0.91). The Disk took its commander, three bigger creatures and Thought Vessel, and it
lost the game.

**The cause.** No loss was left out. The commander, Thought Vessel and the Disk
itself were all counted, and nothing was added for leftover mana: an end step only
lowers the bar to zero.

The Disk takes artifacts, creatures and enchantments. No declared class holds just
those, so its sweep is `Partial`, and the price took half of each permanent. But the
price also weighs the strongest opponent on its own. Half of every permanent is then
not half of the wipe:

| | the bot loses | the opponents' average loss | the strongest opponent falls | price |
|---|---|---|---|---|
| whole wipe | 37.8 | 23.9 | 41.2 to 15.5 | -1.00 |
| half of each permanent | 18.9 | 12.0 | 41.2 to 25.5 | +0.91 |

Once the whole board is gone, another seat is the strongest. By halves, that never
shows. The error always goes the same way: it makes a wipe look better.

**The rule.** `Config.ActivatedSweepNetsBoard` (`activated_sweep_net.go`) prices such
an activation at half of the whole wipe's price. A wipe that loses the bot more than
it gains is now below passing (-0.50 here). A wipe that helps the bot stays above it,
at about the old price.

It does not change:

- a wipe that isn't `Partial`, or that names what it spares (Oblivion Stone);
- a wipe that takes only the opponents' permanents;
- a cast wipe;
- the bonus for stopping a lethal attack (#8368) and the death drains, which are
  added after it.

`BaselineConfig()` turns it off. `heuristic-without:ActivatedSweepNetsBoard` seats
today's heuristic without it.
