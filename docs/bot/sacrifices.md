# Sacrifices

With `SacrificeDyingAnyway` on, a permanent sacrificed to pay a cost
costs its value times the chance the bot would have kept it
(`sacrifice.go`):

- A target of an opponent's spell or ability on the stack is kept with
  a chance of 1 − `RemovalConfidence` (0.80).
- A permanent that a declared sweep on the stack would remove is not
  kept.
- After blockers are declared, a creature in a combat it loses without
  taking anything with it is not kept.

A move whose only non-mana cost is sacrificing such permanents clears
`LeftoverThreshold` in any window, so "sacrifice it in response" is the
bot's play.

With `DoomedLifeOutlets` on (#6961, `doomed_life_outlet.go`), a little
life in the cost does not keep such a move off that bar: at most 2 life,
none of it for a Phyrexian symbol or a target tax, and at least 10 life
left after paying. The life is still priced. Warren Soultrader's "Pay 1
life, Sacrifice another creature" used to leave a chump blocker to die
for nothing where Viscera Seer sacrificed it. `BaselineConfig()` turns
it off; `heuristic-nodoomedlife` seats today's heuristic without it.

With `DoomedAtFirstSight` on (#7372, `doomed_first_sight.go`), only a
permanent the bot already controlled when the item that dooms it was
first seen on the stack takes that bar. A token made in response was
never something the bot was about to lose, and when each sacrifice makes
the next one nothing else bounds it: under Calamity of Cinders, every
Squirrel sacrificed to Woe Strider made a Treasure (Pitiless Plunderer)
and a new Squirrel (Chatterfang), and the bot activated Woe Strider 118
times in one window until the table's wall clock ran out. Now it
sacrifices the Squirrels that were there when the sweep was cast and
stops. The sacrifice keeps its price; only the bar is withheld.
`BaselineConfig()` turns it off; `heuristic-doomedreborn` seats today's
heuristic without it.

With `OutletSacrificesLast` on (#7853, `outlet_last.go`, judged59), an
outlet whose cost is "Sacrifice a creature" sacrifices itself last. In a
dying-anyway window where the same row offers other doomed sacrifices,
the outlet's pick of itself is priced just under the cheapest of them. That
pick ends the window, and the other creatures die for nothing. With equal
prices the enumerator's order broke the tie: under its own The Night of the
Doctor, Viscera Seer scried off itself while Skeleton Pirate and Cordial
Vampire were still on offer. `BaselineConfig()` turns it off;
`heuristic-without:OutletSacrificesLast` seats today's heuristic without it.

With `DoomedCounters` on (#6682, `doomed_counters.go`), counters a cost
removes from such a permanent cost their price times the same chance of
keeping it, and a move whose only non-mana costs are such counters (and
such sacrifices) is "dying anyway" too. Walking Ballista with removal at
it used to pass at −2.52: each counter was charged the creature's power
and toughness, the last one the whole creature. A row that fires counters
off its own doomed source at nothing of the bot's own (no target is the
bot or its permanent) clears `DoomedCounterBar` (−1.00), below the
dying-anyway bar: the counters are otherwise lost for nothing, and a ping
at an opponent on 40 life prices about −0.05 (the evaluation reads one
opponent's damage as a small gift to the other two). The best of the
pings still wins, so a ping that kills a creature beats one at a player.
`BaselineConfig()` turns it off; `heuristic-keepdoomedcounters` seats
today's heuristic without it.

With `DoomedTapRows` on (#7303, `doomed_tap.go`), a row whose only costs
are mana and tapping its own source is used in response when that source
is dying anyway: `dyingAnyway` above zero, or an activated ability on the
stack whose row declares a sweep that takes it (Nevinyrral's Disk, which
`dyingAnyway` does not read). The row no longer waits for the stack under
ADR 0142's declared `value` rule, and it clears the leftover bar as a
sacrifice of a doomed permanent does: the tap spends nothing the bot
keeps. judged30 saw the bot pass with its own Disk on the stack and
Leyline Dowser's dig on offer, and the Disk took the Dowser unused.
`BaselineConfig()` turns it off; `heuristic-doomedtapwaits` seats today's
heuristic without it.

With `EntersRemovalDooms` on (#9293, `enters_removal_dooms.go`), an
opponent's enters trigger that destroys its target dooms that target for
certain, as #8054's `DeclaredRemovalDooms` does for a declared removal
spell. The trigger counts when its source declares `EntersRemovesCreature`
(Noxious Gearhulk, Ravenous Chupacabra, Meteor Golem) and its label
destroys. An exile (Amphin Mutineer, which also gives a 4/4) keeps
`RemovalConfidence`. Before, the trigger was read at 0.80, and a fifth of
Sun Titan cost more than Spawning Pit's counter, so Gearhulk destroyed it
and its controller gained 6 life. `BaselineConfig()` turns it off;
`heuristic-without:EntersRemovalDooms` seats today's heuristic without it.

With `HeldRemovalBeforeSacrifice` on (#9292, `held_removal_sacrifice.go`),
a take that sacrifices permanents to remove a target gives way to a held
instant removal aimed at the same target when the held card is worth
more. The held card is cast now in the take's place, since removing the
target now has already given up the hold's timing. Before, the bot held
Generous Gift for Avenger of Zendikar (+99.92) and exiled Avenger with
Teysa, Orzhov Scion (+87.35) instead, sacrificing its whole board,
commander included. A row that sacrifices nothing is left alone.
`BaselineConfig()` turns it off;
`heuristic-without:HeldRemovalBeforeSacrifice` seats today's heuristic
without it.

A blocker that dies in combat is dying anyway, but sacrificing it before
combat damage moves its death ahead of the damage. With
`EarlyDeathGrowth` on (#6700, `early_death_growth.go`), a sacrifice of
one of the bot's blockers in the declare attackers or declare blockers
step is not dying anyway when an opposing `death_payoff` row that sees
any creature die declares `team_counters` (Cordial Vampire) and its
controller has a matching attacker at the bot that nothing blocks (or
that tramples): the counters would land before the damage, not after.
In `judged-babdf269-1398-s1` Umbral Collar Zealot sacrificed a blocking
Meren for a surveil and put a counter on each of five unblocked Vampires
first. `BaselineConfig()` turns it off; `heuristic-earlydeaths` seats
today's heuristic without it. Yahenni's own counter (it grows when an
opponent's creature dies) is not declared, so it is not counted.

Each `death_payoff` row on a permanent the bot controls (Blood Artist,
Zulaport Cutthroat, Bastion of Remembrance) takes `DeathPayoff` (0.60)
off the cost of every creature it sacrifices. A payoff's own row does
not count towards its own sacrifice. Sacrificing a commander or a big
creature for the payoffs is still not worth it.

With `CastDeathDrainByLife` on (#7634, `cast_death_drain.go`), a cast whose
cost sacrifices a creature (Deadly Dispute, Altar's Reap) is credited with
what the declared drains take at the life each seat is on, by `giftsValue`,
when that is more than the flat `DeathPayoff`: Cauldron of Essence's 1 life
counts 3.60 with the last opponent at 5 and the flat 0.60 while nobody is in
the danger zone. An activated outlet keeps the flat credit, since it can wait
until the drains kill, and so does the bot's commander. A Treasure the spell
makes stays at `TokenWeight` (0.50). `heuristic-without:CastDeathDrainByLife`
([the measurement](../bot-measurements/7634-a-casts-sacrifice-drains-by-life.md)).

With `OneShotManaAsToken` on (#2480), a token whose every mana ability
sacrifices it (a Treasure) costs `TokenWeight` (0.50) when it is given
up to pay a cost, rather than its board value as a mana source (1.00).
It makes its mana once, and 0.50 is what the bot prices making one at.

With `PriceSpareTokens` on (#4991, `spare_token.go`; off by default,
see below), a creature token
given up to pay a cost is *spare* when, after the payment, the bot still
controls `SpareTokenKeep` (2) other creature tokens with the same body:
the same name, power, toughness and keywords. A spare token costs what
tapping it would (`tapCreatureCost`: a blocker, 0.30, and before combat
on the bot's own turn the attack it gives up), never less than the
blocker, rather than its board value (2.95 for a 1/1 flying Thopter).
So Sai, Master Thopterist, whose row declares its draw, trades two of
four Thopters for a card after combat (1.20 less 0.30 for Sai and 0.30
for each Thopter, against `PassThreshold` 0.25) and keeps two. With
three Thopters, or before the Thopters attack, it passes. A nontoken
creature, a commander, a token in combat, one with counters and one with
something attached are never spare. The switch ships off: in the arena
the seats that made this trade lost to the seats that kept their
Thopters on the synthetic deck, and did no better on the curated
`mono-blue-artifacts` deck ([the measurement](../bot-measurements/4991-spare-tokens-for-sais-draw.md)),
so the board price stands and Sai's draw is still made only with
Thopters that are dying anyway. `heuristic-sparetokens` turns it on in
the arena; `BaselineConfig` leaves it off too. Sai's row now declares
its draw (`draws: 1`), so it is priced by the card rather than the flat
`ActivateBase`.

With `PriceSpareManaSources` on (#5085, `spare_mana.go`; on by
default), a mana rock given up to pay a cost, its own row's or another's,
is *spare* when the mana the bot's other sources make, leaving out every
permanent the cost gives up, still covers what its hand and commander
want (the ramp deficit's `want`, capped at `RampWantCap`) and
`SpareManaKeep` (5). A spare rock costs `SpareManaSourceCost` (0.50)
rather than its board value as a mana source (1.00 untapped). So Mind
Stone's "{1}, {T}, Sacrifice: Draw a card", whose row declares its draw,
nets 0.70 against `PassThreshold` (0.25) once the bot has five other
sources and nothing in hand it cannot already cast, and Commander's
Sphere's the same; early, or while a card in hand still wants the
stone's mana, it costs 1.00 and the draw (1.20) does not clear the bar.
A rock is a noncreature, nonland permanent with a repeatable mana
ability: a land and a mana creature are never spare, nor a commander.
`heuristic-nosparemana` turns it off in the arena; `BaselineConfig`
leaves it off ([the measurement](../bot-measurements/5085-spare-mana-rocks-for-mind-stones-draw.md)).

With `SpareRockFullWant` on (#7265, `spare_rock_want.go`; on by
default), the spare test reads what the dearest card in the bot's hand
or command zone costs (commander tax included), without
`RampWantCap`. The cap is ramp's target: past seven mana one more source
is not what stands between a deck and its hand. It is not a reason to
give up a rock a nine-drop still needs. With seven lands, a tapped
Commander's Sphere and Zacama, Primal Calamity in hand, the bot cashed
the Sphere in for a card. Zacama then came a turn late. Ramp's own
deficit keeps the cap. `heuristic-sparerockcapped` turns it off.

With `SpareRockHandNeed` on (#7276, `spare_rock_hand.go`; on by
default), the other sources must cover the two dearest cards in hand or
the command zone together, this turn's play and next turn's, and a rock
is never spare while a mana permanent in hand can be cast in this
window: that rock comes first, and the old one may be spare in the next
window. #3615 judged27 found Mind Stone cashed in beside five lands and
three four-drops in hand, Commander's Sphere beside Izoni ({2}{B}{B}{G}{G})
and a four-drop, and a Sphere drawn with over a castable Talisman.
`heuristic-sparerockdearest` turns it off.

With `HandRockMatchesMana` on (#7412, `spare_rock_hand.go`; on by
default), that castable rock holds the draw only when it makes at least
as much mana a turn as the rock the cost gives up, since the point is
for it to take that rock's place. Without it, on the precon M3C table,
m3c-creative-energy held Dreamstone Hedron's "draw three cards" ({C}{C}{C})
for a castable Commander's Sphere ({C}). It had nine other sources and
never cast the Sphere, so it drew a turn late and a land drop short. A
Talisman or Thought Vessel against Mind Stone or a Sphere still comes
first. `heuristic-handrockanycast` turns it off.

Three more switches (#7276, on by default) cover the windows those left:

- `HandRockNextTurn` (`hand_rock_next.go`): a rock in hand that the other
  sources could cast next turn holds the draw too, since most of these
  windows come after the turn's mana is spent. Commander's Sphere was cashed
  in with Mind Stone and two lands in hand. The rock the draw waits for is
  also cast: `idleRock` no longer keeps mana from it for a row that gives
  every player cards and prices below passing (Folio of Fancies).
  `heuristic-without:HandRockNextTurn` turns it off.
- `SpareRockHoldsInstants` (`spare_rock_instants.go`): an untapped rock is
  not spare while the open mana pays for the hand's instants together only
  with it. At 7 life Mind Stone was cashed in with Heroic Intervention, Fog
  and exactly three open mana. The end step before the bot's turn is read as
  before. `heuristic-without:SpareRockHoldsInstants` turns it off.
- `LandfallTeamCounters` (`landfall_team.go`): the bot's own landfall row
  that puts +1/+1 counters on a team (Avenger of Zendikar's Plants) pays a
  counter per creature it reaches, so Rampant Growth beats Swiftfoot Boots.
  `heuristic-without:LandfallTeamCounters` turns it off.

A hand the other sources cover, with no rock in it and no instant that needs
this one's mana, still gives the rock up for a card, once the bot can use the
card (`ManaSourceWaitsForUse`, below).

With `SacrificedRockUntaps` on (#7149, `sacrificed_rock.go`; on by
default), a rock that is not spare costs its *untapped* value even when
it has been tapped for mana this turn: being tapped is a discount for
this turn only, and a sacrificed rock is gone for every turn after.
Before, a tapped Commander's Sphere cost 0.55, so its draw netted +0.65
and the bot gave up its only green source on turn 4, and its seventh
mana with a seven-drop in hand. A rock that will not untap keeps its
tapped value. `heuristic-tappedrocksac` turns it off in the arena;
`BaselineConfig` leaves it off.

With `WantedRockCostsMana` on (#7872, `wanted_rock.go`; on by default), a
rock also costs `RampPerMana` for each mana it makes that
the other sources are short of the spare test's bar (the hand's two dearest
cards, or `SpareManaKeep`), whatever the cost is paid to: its own row, another
permanent's outlet or a spell. It is the ramp premium that casting the rock
earns, charged to give it up. Its untapped value counts there too, which
`SacrificedRockUntaps` alone read only for the rock's own row. Before, a
+1/+1 counter (1.45) beat any rock, and Bartolomé del Presidio ate two
Talismans on turn 3 with Edgar Markov uncast. A spare rock, one held only for
a rock in hand or an instant, a mana creature, a rock that won't untap and one that is dying anyway are priced as before.
`heuristic-without:WantedRockCostsMana` turns it off; `BaselineConfig` leaves
it off.

**Player picks by who gains** (`Config.PricePlayerPickGains`,
`player_picks.go`, #7148). Oblivion Sower's "target opponent" goes to the
seat with the most land cards already in exile, which the bot takes too.
A "target player mills N cards" pick goes to the bot itself when its own
permanents or commander read its graveyard and its library keeps 30
cards past the mill. `heuristic-playerpickharm` turns it off in the
arena; `BaselineConfig` leaves it off.

**A "target player draws" pick is the bot's own draw**
(`Config.PricePlayerDrawPicks`, `draw_pick.go`, #7472). Dire
Undercurrents' "you may have target player draw a card" declares no
Beneficial, so its pick was priced as harm and the card went to the
opponent the bot feared most (9 of 9 picks in judged45's games). An
undeclared "target player draws N cards" pick is now worth a card each
at the bot itself, less the life the clause costs it (Bloodgift Demon),
and a little below nothing at an opponent. An opponent the draw decks or
the clause's life loss kills is the pick (CR 704.5b, 704.5a), and the bot
never draws itself out or loses its last life. A clause that also deals
damage to the player it picks (Cerebral Vortex) keeps its price.
`heuristic-drawpickharm` turns it off in the arena; `BaselineConfig`
leaves it off.

**An enters trigger with nothing to return** (`Config.ChargeIdleReturns`,
`idle_return.go`, #6655). Eternal Witness's "return target card from your
graveyard to your hand" was priced as a live row with an empty graveyard,
so the bot cast it for a 2/1 body over Three Visits. Such a card declares
what its trigger returns (`enters_returns_to_hand`: `"card"`,
`"creature"`, `"instant,sorcery"`). With no card of that kind in the
bot's graveyard the trigger is removed from the stack (CR 603.3d), and
the cast is charged the row's own value and the card the trigger would
return on a later turn, discounted one turn. A body worth playing is
still cast when nothing better is on offer, and a commander is never
charged. A clause narrower than its card types (Leonin Squire's mana
value, Barrow Witches' Knights) declares nothing and keeps its price.
`heuristic-without:ChargeIdleReturns` turns it off in the arena; `BaselineConfig`
leaves it off.

**An enters effect that does nothing yet** (`Config.ChargeIdleEnters`,
`idle_enters.go`, #6655). The same charge as above, for two more kinds of
card. Garruk's Uprising declares what its "if you control ..., draw a
card" needs (`enters_draws_with`: `"creature_power_4"` or `"artifact"`);
without it nothing triggers (CR 603.4), and the cast is charged the row
and a card discounted one turn. Any permanent with {X} in its cost, cast
from hand at X=0 (The Master of Keys), is charged the row and the X next
turn's mana would pay for. A commander is never charged, and a body worth
playing is still cast when nothing better is on offer. A mana rock on
offer goes before such a cast, even with no open ramp deficit: the rock
is as good now as later, and the other card gets better by waiting.

**Treasures counted on the table** (`Config.PriceCountedTreasures`,
`counted_treasures.go`, #6655). Dockside Extortionist and Smaug, Wicked
Worm declare what their enters trigger counts (`enters_treasures_per`).
Each Treasure is worth `TokenWeight`; with nothing to count the trigger's
row is worth nothing. A small creature that would make one is not put
behind ramp on turns 2 and 3.

**Ramp before what is less than a small creature**
(`Config.RampFirstMinor`, `ramp_first_minor.go`, #6655). `RampFirstEarly`
puts ramp ahead of a small creature, or removal at one, on turns 2 and 3.
This applies it to two weaker plays: a Vehicle with no creature of the
bot's to crew it, and removal at a trinket, a noncreature permanent whose
every ability is an activated or mana ability that sacrifices it (a Clue,
a Food). Removal at a mana rock or at a permanent with a static or
triggered ability still goes first. Cracking a
noncreature permanent that sacrifices itself for a land (Wayfarer's
Bauble) now counts as a ramp cast. `BaselineConfig` leaves all three
switches off.

**A spent enters row is no engine** (`Config.TrinketSkipsSpentRows`,
`ramp_first_minor.go`, #7711). A triggered row the view marks as having had
its one chance to fire (`spent`, #7619, or `enters`, #7637) no longer makes
a noncreature permanent an engine, so Ransom Note, a Clue whose "when this
enters, surveil 1" is long gone, is a trinket and Thought Vessel goes before
Kolaghan's Command at it. A row with any other trigger keeps the permanent
an engine. `judged-1a87e343-417-s2` passes: its frozen view carries the
marks a live view sends, stamped on Ransom Note's row additively.
`heuristic-without:TrinketSkipsSpentRows` turns it off.

**Only the enters row is idle** (`Config.IdleEntersReadsEntersMark`,
`idle_enters.go`, #7711). An {X} permanent cast at X=0 is charged the row
the view marks `enters` (#7637), not the first trigger that is not a dies
or exert row, so an {X} creature whose only trigger fires on something else
is charged the X alone. The Master of Keys's row is marked in the catalog
(`classifyEnters`, #8019) and on `judged-2eb709a2-589-s1`'s frozen view.
`heuristic-without:IdleEntersReadsEntersMark` turns it off; `BaselineConfig`
leaves it off.

**A Food's life after the next swing** (`Config.FoodReadsThreat`,
`food_treasure.go`, #7475). #6901's `FoodByLife` priced Tireless
Provisioner's Food at the 3 life it gains at the bot's life now, so above
the danger line a spare Treasure won whatever sat across the table: at 12
life against a 28-power board the bot took one it had nothing to spend
on. The Food's life is now priced at the life the bot would be on after
the biggest opposing board's next swing (every creature an opponent still
in the game controls with power above 0 and no defender), never below 1.
`heuristic-foodlifenow` turns it off in the arena; `BaselineConfig`
leaves it off.

**Gifts to a chosen opponent** (`Config.PriceOpponentGifts`,
`opponent_gifts.go`, #7148). A "target opponent" pick of the bot's own
trigger that gives that opponent cards, tokens or life (Ms. Bumbleflower,
Generous Plunderer) is priced as a gift by `giftsValue`, which weighs the
strongest opponent twice, so it goes to the seat it helps least and not
to the biggest threat. A card given to the player whose turn it is costs
half a card more, and one an opponent draws outside their turn is worth a
token beside Tataru Taru. A label that also takes something (a discard, a
loss of life) keeps its price. `heuristic-giftatthreat` turns it off in
the arena; `BaselineConfig` leaves it off.

**Sylvan Library's keep, priced by the card** (`Config.PriceSylvanKeep`,
`sylvan_keep.go`, #9039). With room in the hand, "pay 4 life to keep it?"
is priced by the card it asks about, not by the life proxy: a card put back
is the next one drawn, so the life buys it a turn early. The keep is worth
half the card's keep value (what the cleanup discard would keep it for),
against `LifeCostValue` scaled by the share of the starting life left, so 4
of 20 costs twice 4 of 40. At 40 the bot buys a Mind Stone and a castable
Avenger of Zendikar; at 20 it puts the Mind Stone back and still buys the
Avenger. `heuristic-without:PriceSylvanKeep` turns it off in the arena;
`BaselineConfig` leaves it off.

**Sylvan Library's pick** (`Config.PriceSylvanPick`, `sylvan_pick.go`,
#7302). The two cards named are put back on top or bought at 4 life each,
so the pick is priced by the cards it keeps for nothing. A land past this
turn's land drops counts at half its price, since a card put back is the
next one drawn, and a rock that makes more mana than it costs (Sol Ring)
is not cut below a land. "Pay 4 life to keep it" is declined for a land
while the other lands in hand fill the turn's land drops.
`heuristic-sylvanflat` turns it off in the arena; `BaselineConfig` leaves
it off.

**The 4 life, read against the next attack** (`Config.ConfirmLifeReadsAttack`,
`confirm_life_attack.go`, #9036). The life a confirm's accept costs
(Sylvan Library's "pay 4 life to keep it?") is charged at the total the
strongest opponent's attack leaves, as an activated row's life is
(#7117, `declared_life.go`). At 12 life facing a board that reaches 8 the
card goes back on top; at 12 facing nothing, or at 30, it is bought as
before. With the bot's own extra turn next, no attack comes first and the
price is the life now. `heuristic-without:ConfirmLifeReadsAttack` turns it
off in the arena; `BaselineConfig` leaves it off.

The Altars' mana abilities sacrifice a creature, so the bot does not
activate them for floating mana. The auto-tapper uses them when a cast
needs the mana, as it always did.

**A sacrifice in response to an exile** (`Config.SacrificeExiledAnyway`,
`sacrifice_exiled.go`, #6850). A creature an opponent's item on the stack
is about to exile never reaches the graveyard, so its own death triggers and the outlet's payoff are lost
with it. The catalog's `Purpose.RemovesByExile` (#6789) says which spells
exile: this change declares it on the instants and sorceries whose Oracle
text opens by exiling their target (Path to Exile, Anguished Unmaking,
Despark, Reality Shift and 93 more, found from the oracle fixtures).
Such a creature costs nothing to sacrifice, and each of its own `death_payoff` or `self_dies` rows is
credited at `DeathPayoff`. The Altars are mana abilities: Layer A's
`mana-only` rule passed them, so with the switch on the heuristic tier
sets `rules.Options.ManaSacrificeAnswers` and Layer A escalates a window
where a mana ability sacrifices a permanent an opponent's item targets,
and the scorer prices that mana move as the sacrifice. A destroy keeps
the dying-anyway price: the death triggers happen either way. Removal
that takes a creature without it dying in another way declares
`RemovesByExile` too, for the same reasons: Chaos Warp's shuffle into a
library, and the row of Vraska, Betrayal's Sting's −2, which turns the
creature into a Treasure (M3 30305 had Sun Titan under it).
`heuristic-noexiledsacrifice` turns it off; `BaselineConfig` leaves it
off. Two strength-suite positions pin it, both mined from a fresh M1
table run (24 all-heuristic games, seeds 64100–64123, develop
`2908e671d`; the binary also carried #6724's `DevelopAfterKill`,
which never acts in a stack response): `sacrifice-exiled-1da23e27-549-s1` (Path to Exile at
Wurmcoil Engine, Carrion Feeder on offer) and
`sacrifice-exiled-4349de2a-1480-s3` (Utter End at Syr Konrad, Phyrexian
Tower the only outlet). Both pass, and both fail with the switch off
(`TestSacrificeUnderExilePositions`). In those 24 games every one of the
5 windows with an exile on the stack and the doomed creature offered as
a sacrifice was sacrificed; round 12 counted 3 of 34.

**The doomed creature is offered first** (`Config.FuelOrderSeesDoom`,
`doomed_fuel.go`, #8143). An outlet's payments are the
`MaxExpansionPerSource` cheapest by `CostFuelPrice`, and that order priced a
permanent at its whole board value. On a token board the creature an
opponent's removal was taking was the one past the cap: Swords to
Plowshares exiled Bloodroot Apothecary while Chittering Witch was offered
nine Rats, Pitiless Plunderer, Ogre Slumlord and itself (seed 10610001,
turn 10). With the switch on the order charges a permanent of the bot's
the share of it the bot keeps, as `sacrificeCost` does: nothing under an
exile, `1 − dyingAnyway` otherwise. The payment's price is unchanged.
`heuristic-without:FuelOrderSeesDoom` turns it off; `BaselineConfig`
leaves it off.

A steal takes the creature without it dying too. An Aura spell that
takes control of what it enchants (Mind Control, Control Magic,
Treachery: any spec with an enchant target and
`ControlAttachedBySource` among its statics, `effects.StealsEnchanted`)
declares `RemovesByExile` at registration, and so does Agent of
Treachery's steal trigger. A steal that ends at end of turn (Act of
Treason) declares nothing: the creature comes back. With
`Config.SacrificeExiledTriggers` (on) a triggered item on the stack is
read by its source's row (`stackItemTrigger`), so Oblivion Ring's exile
and Agent of Treachery's steal count as a spell's exile does; before, a
trigger was read as any removal. `heuristic-noexiledtriggers` turns that
part off.

**A shrink that ends this turn is not a price** (`Config.FuelReadsLastingBody`,
`lasting_fuel.go`, #9463). `CardView.temporary_power` and `temporary_toughness`
are the part of a creature's size that resolved "gets +P/+T until end of turn"
effects give it this turn. A shrink among them is taken back out of the
enumerator's order (`CostFuelPrice`), of an `own_permanents` pick and of a
creature sacrificed as a cost; a temporary growth keeps its price. The order,
and a pick that sacrifices, also charge the bot's own commander
`CommanderBonus` and its tax. Before, Finality's -4/-4 made Ulalek the cheapest
permanent of the bot's, so all 12 pairs offered to Annihilator 2 held it. The
charges are scaled by the chance the bot keeps the permanent, so a shrunk
creature that is dying anyway still goes first.
`heuristic-without:FuelReadsLastingBody`
([the measurement](../bot-measurements/9463-a-shrunk-commander-is-not-cheap-fuel.md)).

**What it holds in exile goes back** (`Config.ChargeFreedExiles`,
`freed_exiles.go`, #9468). A permanent of the bot's with an open "until this
leaves the battlefield" return in `delayed_triggers` costs, wherever the bot
gives it up or risks it in combat, the opponents' cards that return would give
back: each at its board value on its owner's side, or one card in hand for a
return to hand. The bot's own card, a teammate's, a token (gone for good) and a
return to a graveyard add nothing. Before, The Eldest Reborn took Bronzebeak
Foragers, and Florian went home, over a Charismatic Conqueror under Darksteel
Mutation. `heuristic-without:ChargeFreedExiles`
([the measurement](../bot-measurements/9468-an-edict-spares-the-exile-holder.md)).

**A creature paid as a cost costs what it makes**
(`Config.SacrificeCostKeepsEngines`, `sacrificed_engine_cost.go`, #9470). Beside
its board value, an activation's or a spell's sacrificed creature is charged
`engineLoss`, as an edict's pick is, and a commander the bot stole for good is
charged `CommanderBonus` and one tax, as the bot's own is
(`OutletChargesCommander`). A creature the bot loses this turn anyway (Act of
Treason, a Sneak Attack) is charged neither. Before, the bot gave up a stolen
Chatterfang to kill a 2/1. `heuristic-without:SacrificeCostKeepsEngines`
([the measurement](../bot-measurements/9470-a-stolen-commander-is-not-a-cheap-cost.md)).
