# A counter nets the token the removal would give (#9102, S75)

Some removal pays the controller of the permanent it takes. Pongify and
Rapid Hybridization leave a 3/3, Beast Within a 3/3, Stroke of Midnight a
1/1, Swords to Plowshares life and Path to Exile a land. The catalog
declares each as the target entry's `returns` (#2679). `NetRemoval` already
took that gift off the bot's own removal. A counter the bot aimed at such
removal, to save its own permanent, was credited with the permanent's
whole price. In bot253's counterspell audit:

- Force of Negation, pitching a blue card, kept Baleful Strix (a 1/1 that
  had drawn its card) from Pongify, where the bot would have got a 3/3 Ape
  (+1.03).
- Swan Song kept Ornithopter of Paradise (0/2) from Stroke of Midnight, at
  +1.00. It handed the caster a 2/2 flier for it.

`Config.CounterNetsRemovalGift` (`counter_forgone_gift.go`) takes the gift
off the save. The gift is priced as `returnValue` prices it, and it is
never more than the save itself. Pongify at a 7/7 is still countered.
`heuristic-without:CounterNetsRemovalGift` seats the heuristic without the
switch, and `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9102-a-counter-nets-the-token-the-removal-would-give.md).
