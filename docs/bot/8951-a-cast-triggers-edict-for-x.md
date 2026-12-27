# A cast trigger's edict for X (#8951, S75)

Gluttonous Hellkite, {X}{X}{B}{R}{G}, makes each player sacrifice X creatures as
it is cast and enters with two +1/+1 counters for each one. Its row declared only
that it removes, so the bot cast it at the price of a bare 3/3 flying trampler,
whatever the X and whatever the board.

The row now declares `each_player_sacrifices_x` and `counters_per_sacrificed`
(`effects.TriggerCastEdictX`). `Config.PriceCastEdictX` (`cast_edict_x.go`) prices
a cast by:

- what each opponent gives up, its X cheapest creatures, as other edicts are
  priced;
- less the bot's own X cheapest and, at a team table, each teammate's
  ([the teammate](8521-the-teammate.md));
- the body it enters with, counters included.

The enumerator offers the largest X the mana pays. The bot also names each X worth
more than every smaller one, as it does for Thieving Skydiver, and an X that takes
nothing more than a smaller one loses a small tie-break. The charge for casting an
{X} permanent at X=0, which gives up a bigger X later (`ChargeIdleEnters`), also
applies to an X that takes nothing from an opponent. Otherwise an X that took only
the bot's own creatures would be the cheaper cast.

It reads the board only. It doesn't see a creature that can't be sacrificed, a
death trigger an opponent gets from the sacrifice, or an opponent who
answers the Hellkite itself; the trigger still resolves if it is countered.

`BaselineConfig()` has it off, and `heuristic-without:PriceCastEdictX` seats
today's heuristic without it. The games are in
[the measurement](../bot-measurements/8951-gluttonous-hellkites-x.md).
