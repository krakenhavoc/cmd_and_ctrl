# A counter on its own source (#5083)

Hangarback Walker's "{1}, {T}: Put a +1/+1 counter on this creature."
declares `source_counters: 1` on the row. With `PriceSourceCounters` on
(`source_counter.go`; off by default, see below), each such counter is worth `Weights.Power` plus
`Weights.Toughness` (1.45), the price a landfall or discard payoff's
counter on its source already has, in place of the flat `ActivateBase`.
The tap is priced as before: the blocker (0.30), and before combat on
the bot's own turn the attack it gives up. So the Walker grows in the
bot's own main phase with spare mana (1.15 against `PassThreshold`
0.25), where the flat price (0.20) left it for the end step before the
bot's untap. A spell that wants the mana, or an attack worth more than
the counter, comes first. On an opponent's turn before blockers are
declared the counter is not priced, since the tap takes a blocker out of
the coming combat. The Thopters the counter becomes when the Walker dies
are not priced, so the price is a floor.

The switch ships off: in the arena the seats that grew the Walker on
their own turn lost to the seats that grew it in the end step before
their untap ([the measurement](../bot-measurements/5083-a-counter-on-its-own-source.md)).
Grown before combat, the Walker stays tapped through every opponent's
turn, and the flat blocker price undercounts that against a counter the
bot gets for nothing one window later. So the row keeps `ActivateBase`
in `DefaultConfig` and `BaselineConfig`, and the Walker grows in the end
step before the bot's untap, as before. `heuristic-sourcecounters` turns
the price on in the arena.

`PriceUntappedSourceCounters` (#6809, on by default) prices the counter
anyway for a row whose cost does not tap its source, and charges such a
row no flat blocker: it gives up no blocker, which is the whole of the
case against the switch above. Bristling Hydra's "Pay {E}{E}{E}: Put a
+1/+1 counter on this creature. It gains hexproof until end of turn."
declared only `pump` and `protect`, so it priced the flat 0.50 less three
energy (0.90) and the blocker (0.30), −0.70, and was offered 598 times in
320 games and never taken. It now declares its counter
(`source_counters: 1`) and prices 0.55 in the bot's own main phase: the
energy buys a lasting +1/+1. On an opponent's turn it stays under
`InstantThreshold`, so the energy is kept for hexproof against removal.
`BaselineConfig()` turns it off; `heuristic-nofreecounters` seats today's
heuristic without it.

`PurposedRowsKeepBlocker` (#7008, on by default) extends the same reading
to every row of a creature's own that has a priced purpose and whose cost
does not tap it: in the bot's own main phase it is charged no flat
blocker, because the creature stays untapped and still blocks. Ant
Queen's "{1}{G}: Create a 1/1 green Insect creature token." priced 0.50
for the token less 0.30, under the 0.25 pass bar, and was offered 88
times in 228 precon games without a use. A row with no priced purpose
keeps the charge (owner decision 6), and so does every row outside a
sorcery-speed window, where it sits beside `InstantThreshold`: without
it, Lion Sash's graveyard exile crossed that bar by 0.02 in a judged
position whose answer is to hold the mana. `BaselineConfig()` turns it
off; `heuristic-rowblocker` seats today's heuristic without it.

Monstrosity (#7010) declares its counters too: `effects.Monstrosity`
gives every "Monstrosity N." row `source_counters: N`, so Giggling
Skitterspike's "{5}: Monstrosity 5." prices five counters in the bot's
own main phase where it priced the flat 0.50 and was never used. A
monstrosity row puts its counters once (CR 701.37a): on a creature the
view marks `monstrous` it prices `idleAdapt`, under passing. Monstrosity
X keeps the flat price (its counters are the announced X). Bloodtracker's
"{B}, Pay 2 life: Put a +1/+1 counter on this creature." declares
`source_counters: 1`, and Olivia, Opulent Outlaw's "{3}, Sacrifice two
Treasures: Put two +1/+1 counters on each creature you control."
declares `team_counters: 2`, priced by `teamCountersPutValue` (where it
priced −0.50, and was offered 85 times in 12 seat-games without a use).

`PriceTokenBodies` (#7011, on by default, `token_body.go`) prices each
creature token a purpose declares with its body
(`creature_token_power`, `creature_token_toughness` and the new
`creature_token_keywords`) as the board prices a creature of that body,
summoning-sick, times `TokenBodyShare` (0.80: it has no card behind it
and a bounce ends it), never below `TokenWeight`. A token with no
declared body keeps the flat `TokenWeight` (0.50). Migratory Route's four
1/1 fliers priced 0.80 against the 2–8 a five-mana creature prices, and
were never cast in 5 precon seat-games; Migratory Route, Wolfwillow
Haven's Wolf and Ant Queen's Insect now declare their bodies. So does
Ulamog's Dreadsire's "{T}: Create a 10/10" (#8075): with no declared
body it priced +0.20 and was never activated in 39 offers at 6 life.
`BaselineConfig()` turns it off; `heuristic-flattokens` seats today's
heuristic without it.

`PriceSorcerySourceCounters` (#6665, on by default) prices it too for a
row that may be activated only as a sorcery, tap or not: outlast (Abzan
Falconer's "Outlast {W}"), whose 0.20 left it unused in every seat-game
it was offered in. A sorcery-speed row has no end step to wait for, so
the case against the switch does not apply; its tap is still charged by
`tapCreatureCost` (the attack before combat, the blocker after).
`RprB04Outlast` declares `source_counters: 1` for every outlast card.

`PriceAdapt` (#6665, on by default, `adapt.go`) prices an adapt row of
the bot's own creature by its counters, read off its "Adapt N" label (the
catalog's nineteen adapt rows declare only `answers: [pump]`): N counters
at the source-counter price, and less than passing once the creature has
a +1/+1 counter, when adapt puts none (CR 701.46a). Incubation Druid's
"{3}{G}{G}: Adapt 3" was offered in 249 windows of #3615's round 13
judged study and taken in none. `heuristic-noadapt` seats today's
heuristic without it.

Two more activated rows that declared only what they answer are priced
by what they put (#6665, #6809). Leyline of Abundance's "{6}{G}{G}: Put
a +1/+1 counter on each creature you control" declares `team_counters:
1` and, under `PriceTeamCounters` (`team_counters.go`), is worth a
counter on each of the bot's creatures that can have one, times its
counter doublers, and less than passing with no creature. Aftermath
Analyst's "{3}{G}, Sacrifice this creature: Return all land cards from
your graveyard to the battlefield tapped" declares
`lands_from_graveyard`, and under `PriceGraveyardLands`
(`graveyard_lands.go`) is priced as that many tapped lands, counted in
the bot's graveyard, less its sacrificed source, and less than passing
with none. Chivalric Alliance's Knight (`tokens: 1`) and Staff of the
Storyteller's draw (`draws: 1`) are declared amounts the existing
purpose price reads. `heuristic-noengines7` seats today's heuristic
with the outlast and graveyard-land switches off.

With `LandReturnPayoffs` (#7150, `land_return.go`) the Analyst's return also
counts what it pays besides the lands. The lands are known, so a landfall row
that pays only for a land subtype (Titania, Nature's Force's Forest) pays in
full for each returned land that has it and nothing for the others; the bot's
death payoffs (Pitiless Plunderer) pay once for the Analyst; and the Analyst
is charged without its triggered and activated rows, which it has used. The
return also goes before the turn's land drop, since a land played from the
graveyard is one fewer to return and one in hand is still there afterwards.
It must be the best other move on offer, and the mana left, an untapped land
drop's among it, must still pay for the best cast. `BaselineConfig()` turns it
off; `heuristic-without:LandReturnPayoffs` seats today's heuristic without it.

Tinybones, Bauble Burglar's "{3}{B}, {T}: Each opponent discards a card"
declares `each_opponent_discards: 1` (#6665), and under
`PriceOpponentDiscards` (`opponent_discard.go`) is priced as a targeted
discard's entry is (`giftsValue`): each opponent with a card in hand
loses `DiscardWeight`, at the opposition weights' share; with every
opponent's hand empty it is below passing. `heuristic-noengines8` seats
today's heuristic without it. Twitching Doll's Spider per counter is
left out: declared creature tokens are priced at the flat `TokenWeight`,
which knows no power or toughness, so three 2/2 Spiders priced below the
2/2 Doll they replace.

A loyalty ability that always draws its controller a fixed number of
cards declares them. Twelve did not (#6665), The Aetherspark's −5 and
Ugin, the Spirit Dragon's −10 among them, and were worth the flat
activation price less their loyalty.

**Two ultimates the heuristic can read** (#7912). Ultimates that declare
nothing are priced at the flat activation less their loyalty and never
fired. Garruk, Primal Hunter's −6 ("a 6/6 green Wurm for each land you
control") now declares `tokens_counted: lands_you_control`, 6/6, and under
`PriceLandCountedTokens` (`land_counted_tokens.go`) each Wurm is priced at
a 6/6 token's `CreatureValue`, counted by the lands the bot controls, as
Twitching Doll's Spiders are. `heuristic-without:PriceLandCountedTokens`
leaves the row at the flat price. Liliana, Death's Majesty's −7 ("destroy
all non-Zombie creatures") declares `spares_subtype: Zombie` in place of
`partial`, so the sweep no longer counts Liliana's own Zombie tokens as
lost. Emblems (Elspeth, Sun's Champion, Tezzeret, Cruel Captain, Liliana
of the Dark Realms), free casts (Ugin, Eye of the Storms) and loyalty mana
(The Aetherspark's −10) have no purpose field and stay unfired.

**Tokens made X of** (#8015). "Create X 1/1 white Warrior creature
tokens" printed no number a `tokens` could hold, so Secure the Wastes,
Grand Crescendo, Entreat the Angels and March of the Canonized declared
none. The instants were priced by the mana they spend, a 4/4 flying Angel
no higher than a 1/1, and March of the Canonized, an enchantment, was
+0.00 at every X and sat in hand. Each now declares `tokens_counted: x`
on the card with its token's body, and under `PriceXTokens`
(`x_tokens.go`) the X the cast names becomes that many tokens of the
body before the purpose is priced. `heuristic-without:PriceXTokens`
prices them as before.

**Tokens an enters effect makes per land** (#8079). Avenger of
Zendikar's enters trigger ("a 0/1 green Plant for each land you
control") declared nothing, so every cast and every tutor priced it as a
plain 5/5 (4.36) at any land count, and Finale of Devastation at about 22
lands took Rampaging Baloths over it. The card now declares
`tokens_counted: lands_you_control`, 0/1, on the card itself, as a
permanent's enters effect (the catalog check allows that count on the
card as well as on an activated row). Under `PriceEntersLandTokens`
(`enters_land_tokens.go`) the Plants are counted off the lands the bot
controls and priced as any declared token is (`tokensValue`): on the cast
and wherever else the card's enters effect is priced, and on a search
pick that puts the card onto the battlefield or into a hand that casts it
by its next main phase. `heuristic-without:PriceEntersLandTokens` prices
the body alone. A search pick still reads no other enters purpose (Old
One Eye's Tyranid), which is #8079's second part.

Loyalty a planeswalker cannot use is cheaper (#6665,
`spare_loyalty.go`). A counter is worth `Weights.Loyalty` (0.40) up to
the planeswalker's dearest fixed minus ability and one more, the counter
that keeps it on the battlefield afterwards, and never fewer than the
loyalty it enters with. Each one past that is worth
`Weights.SpareLoyalty` (0.20): it still absorbs a point of damage. A
planeswalker with a −X ability, or with no minus ability, keeps the full
price throughout. The board evaluation, a loyalty ability's cost, loyalty
paid for another cost and a proliferate share the one price, so a counter
costs what the evaluation says it is worth. The price a landing removal
charges (`landing_ability.go`) needs no change, since a planeswalker
enters with no spare loyalty. At 31 loyalty The Aetherspark's −5 is 1.40
against the +1's 1.10, where it was 0.40 against 1.30
(`judged-cb835e6b-1380-s3`). `BaselineConfig()` zeroes `SpareLoyalty`,
which prices every counter the same; `heuristic-loyaltyflat` seats
today's heuristic so.

A minus ability that leaves its planeswalker within an attacker's reach
is charged for it (#7720, `Config.PriceExposedLoyalty`,
`exposed_loyalty.go`). An opponent is in reach when one of their
creatures that can attack (no defender) has power at least the loyalty
left; the creatures the ability targets are left out. Each opponent in
reach is given `exposedChance` (0.5) of taking the walker, and the
charge is the walker's worth after the ability times the chance the
ability adds: the chance some opponent takes it afterwards less the
chance one does now. A walker already in reach, one with loyalty to
spare, and a −3 that kills the one attacker that could hit it are not
charged. Grist's −2 from 3 and Ugin, the Ineffable's −3 from 4 at a 1/3
now lose to their +1 (`judged-4781eba2-1292-s1`,
`judged-3c0bc43a-729-s1`). `BaselineConfig()` turns it off. Measured in
[7720-a-walker-out-of-reach.md](../bot-measurements/7720-a-walker-out-of-reach.md).

Marshland Bloodcaster's "{1}{B}, {T}: Rather than pay the mana cost of
the next spell you cast this turn, you may pay life equal to that
spell's mana value" declares `next_spell_for_life` (#6665). Under
`PriceNextSpellLife` (`next_spell_life.go`) it is worth the best card
in hand the bot can cast in this window and could not pay for with the
mana left after the row: `NextSpellLifeShare` (0.5) of that card's worth
(a permanent's board value, a spell's `SpellPerMana` per mana value),
less the life, and never past `LifeFloor`. With no such card it is below
passing. `heuristic-nonextlife` seats today's heuristic without it. On
the OTC precon table (12 games, seeds 148100–148111) the row was taken
twice in 1 of 4 seat-games, each time followed by a cast paid in life
(Olivia, Opulent Outlaw for 4, Orochi Soul-Reaver for 6), against 0 of
85 windows with the switch off.

**A next spell made cheaper (#7896).** Kaza, Roil Chaser's "{T}: The next
instant or sorcery spell you cast this turn costs {X} less to cast, where X
is the number of Wizards you control" declared only that it answers. The
move list offers only the spells the open mana pays for now, so the spell
the reduction would make castable was never on offer, and nothing saw the
tap as the step that unlocks it: with two Mountains, Kaza untapped and
Embrace the Unknown ({2}{R}) in hand the bot equipped Winged Boots and
passed (`judged-72fab4cc-495-s2`, judged60's `judged-53bb5a74-495-s2`
replayed). The row now declares `next_spell_reduces_per: "Wizard"` and
`next_spell_reduces_instant_sorcery` (`Purpose.NextSpellReduces`, a fixed
amount, is there for a row that takes off a number). Under
`PriceNextSpellReductions` (`next_spell_cheaper.go`) it is worth the best
card in hand the bot can cast in this window only with the reduction, off
generic mana (CR 118.7a), with the mana open after the row: that card's
whole worth (`nextSpellCheaperShare`), since without the row it is not cast
this turn at all; the tapped creature is charged as any is. With no such
card the row is below passing. `BaselineConfig()` turns it off;
`heuristic-without:PriceNextSpellReductions` seats today's heuristic
without it. Measured in
[7896-a-next-spell-made-cheaper.md](../bot-measurements/7896-a-next-spell-made-cheaper.md).

Kuldotha Forgemaster's "{T}, Sacrifice three artifacts: Search your
library for an artifact card, put it onto the battlefield" declares
`tutors: 1, tutors_onto_battlefield: 1` (#6665). A tutor to hand (1.8)
did not pay for the tapped 3/5 and three Treasures. Under
`PriceBattlefieldTutors` each card searched out onto the battlefield is
worth `BattlefieldTutorWeight` (1.0) more hands than one to hand, the
cast it skips, so three spare Treasures buy the search and three 4/4
artifact creatures do not. Only the Forgemaster declares it so far; the
other onto-the-battlefield searches (Soul of Mirrodin, Yisan, Sisay)
still declare a plain `tutors`. `heuristic-nofieldtutors` seats today's
heuristic without it.

Ghostly Pilferer's "Discard a card: This creature can't be blocked this
turn" also declares what it gives its source (`pump` with
`cant_be_blocked`), and under `PriceSelfEvasion` (`self_evasion.go`,
#6809) an untargeted row that makes its own source unblockable is worth
the attack it opens (`pumpAttackGain`), less the card it discards, in
place of the answer price of a combat grant with nothing to answer (which
kept it at −0.1 to −2.3 in every window). A creature that cannot attack
or is already unblockable gains nothing. Chatterfang, Squirrel General's
"{B}, Sacrifice X Squirrels: Target creature gets +X/-X until end of
turn" declares its pick a benefit with no amount, which read an opposing
pick as a gift; under `PricePlusMinusX` (`plus_minus_x.go`, #6809) a row
whose label gives its target "+X/-X until end of turn" is priced pick by
pick at the announced X, as `dropUnkilledShrinks` reads "+X/+X or -X/-X":
an opposing creature of toughness X or less dies (CR 704.5f) and is worth
its removal price, the bot's own that dies costs its worth, and a
survivor is worth nothing; the Squirrels are charged as sacrifices.
`heuristic-noengines9` seats today's heuristic with
`SacrificeSurplusLands`, `PriceSelfEvasion` and `PricePlusMinusX` off.

Llanowar Loamspeaker's "{T}: Target land you control becomes a 3/3
Elemental creature with haste until end of turn" declared only a benefit
to its pick, so it kept `ActivateBase` less the tapped Loamspeaker and was
never used. Its target entry now declares `animates` with the new
creature's size and keywords in its `pump` (#6665), and under
`PriceAnimateAttacks` (`animate_attack.go`) the row is worth, in the bot's
own precombat main phase or beginning of combat, the animated
permanent's best attack this turn (`attackGivenUp`, the number a crewed
Vehicle is priced by), in place of `ActivateBase`. The tapped Loamspeaker
is still charged (`tapCreatureCost`). A tapped land cannot attack and an
untapped one that entered this turn without haste is summoning-sick, so
either is worth nothing; a pick that is already a creature keeps the
row's other prices. `heuristic-noanimateattacks` seats today's heuristic
without it.
