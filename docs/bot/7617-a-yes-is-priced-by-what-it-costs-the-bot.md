# A yes is priced by what it costs the bot (#7617, S75)

Four prompts were a flat yes whatever they took. Each now has a
switch (on; off in `BaselineConfig()`, and `heuristic-without:<Switch>` seats
today's heuristic without it):

- **`DeclineOwnLoss`** (`own_loss_prompt.go`). A "you may destroy target …"
  whose only targets are the bot's own permanents is declined when they are
  worth more than their toughness in life, which Noxious Gearhulk gains: it no
  longer destroys the bot's own 12/12. The target is read off the stack item,
  since the prompt names none.
- **`PriceTapOffers`** (`tap_offer.go`). Charismatic Conqueror's "tap it, or I
  create a Vampire" weighs what the tap costs (the blocker, the attack, the
  crack-back with it tapped, a mana source's mana) against the token. The
  prompt declares both (`accept_taps`, `decline_tokens`). A creature that could
  not block anything and live or kill it is still tapped.
- **`PriceUpkeepDraws`** (`may_pay_draw.go`). "Pay {2} to draw a card?" before
  the first main phase (`accept_draws` on a `pay_unless`) loses a card when
  refused, not the permanent asking, so it is no longer read as an upkeep cost.
  It is paid when the draw is worth more than the casts the mana makes, the
  commander included.
- **`TaxKeepsRemoval`** (`tax_held_removal.go`). On its own turn the bot does
  not pay an opponent's card or token tax (Rhystic Study) with the mana that
  keeps its instant removal castable on the opponents' turns, when the removal,
  at the share `holdUp` gives held removal, is worth more than the tax's gift.
- **`AttackTaxKeepsRemoval`** (`attack_tax_held.go`, #8101). The same for an
  attack tax (CR 508.1h: Propaganda, Baird, Summon: Yojimbo's chapter II). A
  taxed attack that is not an all-in kill is charged, for each instant the bot
  can cast now and could not after the tax, its best removal pick at that
  share. A whole swing (`attack_wide.go`) is charged the same for its members'
  taxes together, as many as the mana pays for. In data84's seed 8484302 the
  bot held three mana for Beast Within, then paid {2} each for Evolution Sage
  and Yuma; Sage's tax left Beast Within payable, and Yuma's didn't. Now Yuma
  stays home and the Beast Within is kept.
Temple Bell's shared card (`judged-eb525546-2089-s0`) is `PriceFixedSymmetricDraws`' (#7764),
and Mikokoro now declares `each_player_draws` for it too.

Three more switches read what a card declares about the board it meets:

- **`GiftDrawPayoffs`** (`gift_draw_payoffs.go`). A card given to an opponent
  is priced with what that opponent's board makes of it: its `you_draw` rows
  (Psychosis Crawler's life from each opponent, The Locust God's Insect,
  Niv-Mizzet's damage, Horizon Chimera's life) and a point of power and
  toughness for a creature whose size counts its hand (`size_counts: "hand"`).
  Every gift `giftsValue` prices reads it, a card tax and a shared draw too.
- **`UnsupportedCasts`** (`doomed_creatures.go`). A permanent whose own "when you
  control no artifacts, sacrifice this" would take it as it lands
  (`sacrificed_without`) is priced without its body, as a creature the bot's own
  entering damage kills is. An artifact still in hand doesn't count.
- **`PriceUpkeepEdicts`** (`doomed_creatures.go`). A creature cast is charged
  what the next upkeep's edicts (`player_sacrifices`: Sheoldred, Whispering
  One) take with it out less what they take without it: its whole body when it
  comes alone, nothing when a cheaper creature is there to give up. A token the
  cast makes, and a cheaper creature the mana left would also cast, count as
  there. A cast is never credited for feeding an edict.

The declarations are newer than the frozen strength views, so seven of the
judged windows stay in `known-misses.txt`; `costly_yes_test.go` adds the
declared fields to each and checks the answer.

Not read: an opponent's edict on a narrower class ("a non-Elf creature") and
Sorin, Solemn Visitor's emblem, which declare nothing, a "whenever you draw"
that puts counters on its own source, and Sheoldred, the Apocalypse's "you gain
2 life".
