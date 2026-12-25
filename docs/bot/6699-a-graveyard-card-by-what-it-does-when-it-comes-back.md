# A graveyard card by what it does when it comes back (#6699, S75)

`Config.PriceReturnedCards` (`returned_card.go`). A graveyard card carried
no `purpose` and no `ability_rows`, so a pick of one was priced by its body
or its mana value: Metamorphosis Fanatic returned Massacre Wurm over the
Gray Merchant whose drain won the game, and Diluvian Primordial cast
Preordain over Fact or Fiction. Every face-up graveyard card now carries
both, for every seat, and the clause's target entry says where the pick
goes:

- `reanimates` (Sun Titan, Metamorphosis Fanatic, Bloodline Necromancer):
  the permanent it becomes, undiscounted, with its declared enters effect,
  its devotion drain and its engine's yield. A creature that enters as a
  0/0 (Mikaeus at X = 0) has no body.
- `to_hand` (Myr Retriever): a cast of it, times 0.6 for each turn the
  bot's mana is short of it after one more land.
- `returns_within_experience` (Meren): the first while its mana value is
  within the bot's experience counters, else the second.
- `casts_free` (Diluvian Primordial): what the spell does. A spell that
  targets only spells (`targets_spell`) is worth nothing, a removal the
  opponents' best creature (a damage spell the best its damage kills),
  and a wipe never less than nothing.
- `casts_this_turn` (Dire Fleet Daredevil): the same, when the bot's open
  mana pays for it.

A creature whose size is a count (`size_counts`: Lumra's lands, Master of
Etherium's artifacts, Old Stickfingers' creature cards in the graveyard,
Maro's hand) shows no power or toughness off the battlefield, so the bot counts
its own permanents, the creature cards left in its graveyard, or the other cards
in its hand. A row that declares no destination
keeps the old price. `BaselineConfig()` turns it off;
`heuristic-noreturnedcards` seats today's heuristic without it.

What the return does besides the card is priced too
(`return_aftermath.go`):

- `Config.DrainGainsLife`: a devotion drain (`devotion_drain`, Gray
  Merchant) gives the bot the life its opponents lose, priced over the
  bot's own life, on a cast and on a return. At 3 life that is worth more
  than a 5/3. `heuristic-nodraingain` counts only the opponents' loss.
- `Config.PriceReturnLifeLoss`: a trigger that declares
  `loses_life_target_mana_value` (Phyrexian Delver, Queen's Bay Paladin)
  is charged the pick's mana value in life, and a pick that would take the
  bot below `LifeFloor` is refused. `heuristic-freereturnlife` leaves the
  life free.
- `Config.KeepReanimationTarget`: a creature card returned to hand is
  charged what it was worth to a reanimation spell the bot already holds,
  if that spell can target it and the bot can pay for it after one more
  land. With Zombify in hand the bot takes Titania and leaves Sheoldred.
  `heuristic-takesreanimationtarget` ignores the spell.

`BaselineConfig()` turns all three off, and `heuristic-noreturnaftermath`
seats today's heuristic without any of them.

More switches read what is around the card. Each is off in `BaselineConfig()`,
and `heuristic-without:<Switch>` seats today's heuristic without it:

- `Config.LeaveForRecursion`: a creature card picked from the graveyard to
  hand is charged what leaving it is worth when a permanent of the bot's
  can return it within its experience (Meren). She takes one a turn, so it
  costs little beside a better creature. Deadly Dispute goes to hand and
  Carrion Feeder stays for her.
- `Config.ReturnBounceLand`: a bounce land put back beside a tapped land is
  worth the land it returns to hand too, unless one more untapped land
  would pay for a card in hand now.
- `Config.OutletFeedsPayoffs` (`outlet_payoffs.go`): the bot's first free
  sacrifice outlet (`sacrifice_outlet`) is worth the death payoffs it
  feeds: for each of its three cheapest creatures, the drains and edicts
  its death makes, less the creature. Carrion Feeder beside Dictate of
  Erebos and Syr Konrad. An outlet that makes mana (Ashnod's Altar) adds
  only what `PriceSacOutlets` has not paid it already.
- `Config.ReturnRemovalToHand`: a removal spell returned to hand is worth
  the best opposing creature it can target and kill, less what it gives
  back (Pongify's 3/3), instead of a flat price.
- `Config.PriceCastTriggerPicks`: a cast trigger's source is still on the
  stack (Artisan of Kozilek), so its declared row is read there.
- `size_counts: "all_graveyards_creature"` (Lhurgoyf, Mortivore) needs no
  switch: the body is the creature cards in all graveyards, where
  `"graveyard_creature"` (Old Stickfingers) reads its controller's alone.
