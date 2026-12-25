# A sweep gives Overseer of the Damned its Zombies (#8305, S75)

`sweepAftermath` (#7090) gave back a dead creature's own `self_dies`
tokens and charged its controller's edicts. It read no row that makes
tokens when *another* player's creature dies, and Overseer of the Damned's
"whenever a nontoken creature an opponent controls dies, create a tapped
2/2 black Zombie" declared nothing. In data96's seed 9696403, round 12, the
bot was on 9 life and cast Toxic Deluge for 6 (+20.02) into heuristic2's
Overseer. Four nontoken creatures of heuristic2's opponents died, so
heuristic2 got four Zombies, and three of them killed the bot on 3 the
next round. Infernal Grasp on Mirko (+12.00) cost 2 life and gave nothing
away.

Overseer's row now declares `{fires: opponent_nontoken_creature_dies,
tokens: 1, creature_tokens: 1, creature_token_power: 2,
creature_token_toughness: 2}`, a new frequency
([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md), amendment of
2026-12-25). With `Config.PriceSweepOpposingDeathTokens` (on,
`sweep_opposing_tokens.go`; one block in `purpose.go`'s `sweepValueFor`
and one refusal in `moves.go`'s cast price):

- each seat's `opponent_creature_dies` and `opponent_nontoken_creature_dies`
  rows that declare their tokens' size fire once for each creature the
  sweep kills that one of that seat's opponents controls (tokens only for
  the first), times one plus its `death_extra_triggers`. A source the
  sweep also kills still counts (CR 603.10a). The tokens go on that seat's
  board in the sweep's price;
- a sweep that leaves the bot no creature is refused when one live
  opponent's new tokens, with that seat's creatures the sweep leaves, have
  the power to deal the bot the life it has left after the cast (less an X
  paid in life).

On that board the Deluge for 6 is refused at 9 life, and the bot holds the
Grasp for an opponent's turn. At 30 life the Deluge's price falls from
15.87 to 4.45 and it is still cast. Off
(`heuristic-without:PriceSweepOpposingDeathTokens`, and `BaselineConfig()`)
the sweep is priced without the tokens. Measured in
[8305-a-sweep-gives-overseer-of-the-damned-its-zombies](../bot-measurements/8305-a-sweep-gives-overseer-of-the-damned-its-zombies.md).
