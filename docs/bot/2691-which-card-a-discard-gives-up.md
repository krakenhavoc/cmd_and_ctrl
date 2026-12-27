# Which card a discard gives up (#2691)

With `DiscardByDistance` on, a card the bot discards from its own hand
(the cleanup discard, a discard prompt, the cards a loot or a rummage
names) is priced by `handKeepValue` (`card_choices.go`), not
`cardValue`:

- **Spells and permanents share a scale.** An instant or sorcery is
  worth `DiscardSpellPerMana` (1.00) per mana value, about what a
  creature's body prices per mana. `cardValue` prices it at
  `SpellPerMana` (0.60), a cast-time proxy, so a cheap answer was always
  the first card out.
- **Distance to castable.** The card is multiplied by
  `DistanceDiscount` (0.60) for each mana it is short: the larger of its
  mana value less the bot's mana sources and the lands in its hand, and
  its coloured pips less the sources and lands in hand of each colour.
  On two lands with none in hand, a seven-drop is five short (×0.08) and
  a Counterspell with one blue source is one short (×0.60), so the
  seven-drop goes. `cardValue`'s flat ×0.60 for any card more than one
  mana away is not applied.
- **A land is worth what it brings the hand closer to castable**: for
  each nonland card in hand, its keep value with the land less its keep
  value without it, and never less than the land's `cardValue`. While
  the bot has fewer than `RampWantCap` (7) mana sources it is also never
  less than `DiscardLandFloor` (2.50), the land drop it will want later:
  that keeps the old order between a land and a spell on the new scale
  (a land beats a two-mana spell and loses to a three-mana one). Past
  seven sources, with everything castable or a second land in hand
  covering the same gap, a land is worth its `cardValue` and is the card
  to pitch. Without the floor, raising the spells tipped the discard onto
  lands, and the bot missed more land drops.

The cast-cost discard (`DiscardCostByCard` above), the scry, the
sacrifice and the fuel pricer still read `cardValue`.

**A surplus land is not kept over a spell (#6768, S75).** The land floor
went to every land in hand below seven sources, so at five lands with four
more in hand the bot discarded Doom Blade and kept every land. With
`Config.LandFloorCountsHand` (on, `surplus_land.go`) a land gets the floor
only while the bot's sources and the other lands in its hand stay below
`RampWantCap` without it. A surplus land is priced by what it brings the
hand closer to castable, as above seven sources. `BaselineConfig()` turns
it off; `heuristic-landfloorall` seats today's heuristic without it.
`Config.RockCoversLand` (on, `surplus_land.go`) counts a mana rock in hand
whose mana value the bot's sources already pay as one more source toward
that cap: at six lands, Frantic Search's discard kept a Mountain over
Talisman of Creativity and Thermo-Alchemist (`judged-2bbd079a-1393-s0`).
`heuristic-rocksnoland` turns it off.

`Config.DiscardSeesGraveyard` (on, #7242, `discard_graveyard.go`) prices a
nonland discard by what the card still does. A hand card whose flashback the
bot can pay (`flashback_cost`, plus `flashback_life` below its life) keeps
1 − `FuelRecast` (0.45) of its keep value, since it is cast again from the
graveyard: connive pitches Deep Analysis over Lightning Strike
(`judged-50945cb6-1177-s1`). A spell whose declared life loss to its caster
(`damages_controller`) is at least the bot's life keeps nothing: at 1 life
Anguished Unmaking (now declaring 3) goes before a Mountain
(`judged-719f0c8c-1807-s2`). With it off, a flashback that pays life is
not credited to a hand cast either. `heuristic-discardmissesgraveyard` turns
it off.
`Config.DiscardSeesCheapFlashback` (on, #6768) also credits a flashback that
is cheaper than the hand cast with the mana it saves, less the life it pays,
at the same `FuelRecast` share. Deep Analysis ({3}{U}, flashback {1}{U} and 3
life) keeps under 1.0 rather than 1.8 at a healthy life total, so it goes
before Rapid Hybridization (`judged-403ae8ad-1380-s2`). A flashback that
costs more than the hand cast (Faithless Looting) is priced as before.
`heuristic-without:DiscardSeesCheapFlashback` turns it off.

`Config.DiscardSeesUncastable` (on, #7242, `discard_uncastable.go`) reads two
more ways a card in hand can't be cast to any use, both already on the view.
A `{C}` pip can be paid only with colourless mana (CR 107.4c), so it counts
as a gap like a colour's when the bot's sources and the lands in its hand
make none: on Islands and Swamps, Eldrazi Confluence goes before the only
land (`judged-520d49c6-507-s1`). An instant or sorcery whose declared draw is
more cards than the library holds would lose the game (CR 704.5b) and keeps
nothing: Shamanic Revelation goes before Counterspell
(`judged-e772f1dc-2289-s3`). The `{C}` gap is also read by a look at the
library and the opening hand's bottom. `heuristic-without:DiscardSeesUncastable`
turns it off.

`Config.DiscardKeepsAnswers` (on, #7242, `discard_answers.go`) charges 0.5
more for discarding a card that declares the `remove` answer (removal or a
counterspell), discounted for the mana the bot is short of casting it. A
card the bot has no use for (`DiscardSeesDeadCards`) gets nothing. By
body alone, High Priest of Penance (1/1) went to Mindlash Sliver before
Elvish Healer (1/2) (`judged-d085e272-341-s2`).
`heuristic-without:DiscardKeepsAnswers` turns it off.

`Config.DiscardSeesReturn` (on, #7242, `discard_return.go`) credits a
discard with `FuelRecast` (0.55) of the card's keep value when a row of the
card declares that it returns itself from the graveyard (`self_return`) for
mana and life the bot can pay, unless a permanent exiles every discard. A
creature a held reanimation would return as well gets the larger of the two
credits, not both. Bloodghast goes to Lord Windgrace before
Aftermath Analyst (`judged-7cfe592e-755-s0`) and Abrade
(`judged-acea2fa5-832-s0`), and Master of Death before Whispering Snitch
(`judged-3f9daae6-1343-s3`); those frozen views now carry the declaration,
as #6655's and #6696's refreshes did, and leave `known-misses.txt`. The owner
decided on 2026-12-24 that the return is declared on the card, not read from
the row's label or zone. Declared so far: the landfall and upkeep returns
(Bloodghast, Squee, Master of Death, Pyre Zombie, Silvan Reveler, Hormagaunt
Horde, Ghastly Remains, Akoum Firebird) and seven with a mana cost
(Reassembling Skeleton and its kin). A return with another condition or cost
is left out. So is Anger, which works from the graveyard without returning;
`DiscardSeesIncarnation` below prices it.
`heuristic-without:DiscardSeesReturn` turns it off.

`Config.DiscardSeesIncarnation` (on, #7242, `discard_incarnation.go`) credits
the discard of an incarnation, a card that declares a team keyword from the
graveyard (`graveyard_team_with`, `graveyard_team_keyword`: Anger, Brawn,
Wonder, Valor, Filth). The credit is the card's whole keep value while the bot
controls a land of its type, since the graveyard gives the team its keyword at
once, and `FuelRecast` of it while the bot controls none. A second copy, with
one already in the bot's graveyard, earns nothing, nor does a discard a
permanent of the bot's exiles. Anger goes to hand size before Ulvenwald Hydra
with a Mountain out (`judged-42c4382e-1797-s0`) and to Disinformation Campaign
before Coram with no red source yet (`judged-7edd50c5-1208-s2`). Both frozen
views now carry Anger's declaration and leave `known-misses/`.
`heuristic-without:DiscardSeesIncarnation` turns it off.

`Config.SacrificeSeesReturn` (on, #8144, `sacrifice_self_return.go`)
gives a sacrifice the same credit. A nontoken permanent the bot owns and
controls, whose row returns it for a price the bot can pay, costs
`1 − FuelRecast` of its price to sacrifice. That covers an edict's pick and
a sacrifice choice (`sacrificeLoss`), an outlet's payment (`sacrificeCost`)
and a payoff's own sacrifice. Before it, under The Eldest Reborn the bot
gave up Viscera Seer, its only outlet, and kept Bloodghast (seed 10630002,
turn 7). `heuristic-without:SacrificeSeesReturn` turns it off.

Three more switches (`discard_board.go`, #7615), on by default and off in
`BaselineConfig`, read the bot's battlefield for what a hand card is worth to
keep. `DiscardKeepsEntryPayoffs` adds the creature-enter payoffs the bot
controls to a creature card, so with Purphoros out Big Score goes before
Person of Interest. `DiscardKeepsVehicles` keeps a Vehicle at no less than
half its crewed body while the bot controls a creature, so Ugin's Mastery
goes before Skysovereign. `DiscardKeepsScarceColor` breaks a tie between two
lands of one price: the land of the colour with fewer sources is kept.

Two more (`color_short.go`, #7615), on by default and off in
`BaselineConfig`, come from `judged-c340ace4-642-s3`. `ShortPaysPipsOnce`
lets each source pay as many coloured pips as it makes mana, so one
Spectator Seating no longer pays both the {R} and the {W} of a card held;
it changes every price that asks whether a hand card can be cast soon.
`DiscardKeepsLastLand` adds `LastLandDiscard` to the only land in hand while
the bot has fewer than `LandsWanted` sources, as a discard paid as a cost
already did. `heuristic-without:<switch>` turns each off.

`Config.DiscardSeesDeadCards` (on, #7242, `discard_dead_cards.go`) reads four
more cards the bot has no use for:

- A spell whose mana value in damage from an opponent's cast punisher
  (`damage_is_cast_mv`: Kaervek the Merciless) is at least the bot's life
  keeps nothing: at 2 life Thought Vessel goes before a Swamp
  (`judged-da80e21d-2070-s3`).
- A spell that only adds mana for each of something (`mana_counted`) keeps
  nothing while there is none on the board and none in the bot's hand or
  command zone: Brightstone Ritual with no Goblin (`judged-3f43e1c9-1821-s0`).
- An instant or sorcery that only puts lands onto the battlefield is spare
  once the bot has `RampWantCap` sources, can cast all it holds and has no
  landfall payoff. It goes after a surplus land and before a live spell:
  Farseek at 11 lands goes before Ghostly Prison (`judged-d32a21ac-1795-s0`).
- A land loses `DiscardLandFloor` when the bot can play better lands from the
  same hand through the end of its next turn, and those give it `LandsWanted`
  sources and cast everything it holds. More mana, then untapped, then the
  colours the hand needs say which land is better: a tapped dual goes before
  the Mountain and before Abrade (`judged-7833f2c6-658-s2`).

It changes every price that reads a hand card's keep value: a discard, the
cleanup, a rummage's or loot's cost, a put from hand and Sylvan Library's
pick. `heuristic-without:DiscardSeesDeadCards` turns it off.

`Config.DiscardSeesGains` (on, #7242, `discard_gains.go`) prices what a
discard gets the bot. The row asking for it may draw more for some cards:
Lord Windgrace's +2 draws one more for a land (`discard_payoff.draws`), worth
`Weights.Unknown` a card. The seat's `hand_from_graveyard` says which hand
cards are still of use in the graveyard. A land the bot could play from there
(Titania, Nature's Force), or that a permanent it can activate returns
(Windgrace's −3), keeps `FuelRecast` of its worth. The best creature a
reanimation it can pay for would return (Persist in hand) is worth its body,
less the best body that reanimation could already return; Currency
Converter's "you may exile that card" is then declined. A permanent that
exiles every discard (Bag of Holding, `exiles_discard`) takes the land's and
the creature's credit away, and one that may takes the land's.
`heuristic-without:DiscardSeesGains` turns it off.
