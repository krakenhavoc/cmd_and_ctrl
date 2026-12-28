# Counter spells go on its own creatures (#9675, S75)

A spell that puts +1/+1 counters on "target creature" and says nothing about which way
that cuts had its pick of an opponent's creature priced as removal. So the bot cast Travel
Preparations on two opposing creatures at +46.56, and Incremental Growth on three at
+64.44. #9522 fixed the same mistake for activated abilities.

**The rule.** With `Config.CastReadsBeneficialClause` (`helpful_cast_pick.go`), a cast's
pick in a clause the card declares `Beneficial` is priced by whose creature it is:

- an opponent's costs a little, and the spell keeps none of its own value when every pick
  is one, unless it also does something priced (Honor draws a card);
- a teammate's is worth half of what the bot's own is;
- the bot's own keeps the price it had, so these spells are still cast.

A modal "Put a +1/+1 counter on target creature" bullet stays with `CounterBulletIsGift`,
which prices the counters themselves.

**The cards.** 83 instants and sorceries now declare the clause. A spell whose counter comes
with something worth doing to an opponent's creature declares nothing: Slip Out the Back
phases it out, and Spectacular Showdown goads it.

**Not covered.** Restorative Technique also fetches a basic land for a player, which its
clause has no way to declare. The bot used to cast it only as a gift to an opponent's
creature, and now held it on all four boards tried.

`BaselineConfig()` turns the switch off. `heuristic-without:CastReadsBeneficialClause`
seats today's heuristic without it.
