# Declared answers (ADR 0142)

Every catalog activated row in scope declares what it can do in
response (`activated_abilities[].purpose.answers`,
[ADR 0142](../decisions/0142-declared-answers-on-catalog-abilities.md)).
With `PriceAnswers` on (`answers.go`), the bot reads it while anything
is on the stack. With `PriceAnswerOnlyRows` also on (#4318), an
untargeted row that declares only `survive`, `protect`, `prevent`,
`restrict` or `graveyard` is held when the stack is empty. In response it pays for
sacrificing its source even when its benefit has no declared amount.
A draw, pump, target entry or other declared payoff keeps its existing
price, as do fetch lands. This stops Selfless Spirit and Ranger-Captain
of Eos sacrificing themselves in an idle main phase. Proactive uses of
these defensive effects in combat or to stop future spells are not yet
valued. `heuristic-noidleanswers` turns off only this change in the arena;
`BaselineConfig` leaves it off too.

A self pump that only adds toughness and declares only `pump` (Basalt
Gargoyle's "{R}: +0/+1 until end of turn") is held the same way with
`PriceIdlePumps` (#3615, `idle_pump.go`): outside combat, or in combat
with no damage to come, and with nothing on the stack threatening its
source, it is worth `valueInResponse`. In combat before damage, or
against a threat, it keeps its price, and the save below is what the
held mana is for. A pump that adds power or a keyword is an attack and
is not held. `heuristic-noidlepumps` turns it off in the arena.

A creature whose worth is in its abilities rather than its body is
priced with `PriceUtilityBodies` (#3615, `utility_body.go`): casting a
creature with ability rows is worth no less than the same card would be
as a noncreature permanent of its cost and rows
(`utilityPermanentValue`). Priced by its 0/1 body, Blood Artist came to
less than holding the card, and the curated decks never cast it,
Thermo-Alchemist, Master of Etherium, Electrostatic Field or Phyrexian
Metamorph. A vanilla creature, and one whose body is already worth
more, keep their price. `heuristic-noutilitybodies` turns it off in the
arena.

- **Saving a creature.** When an opponent's item on the stack targets
  one of the bot's creatures, or a declared sweep would remove it, an
  untargeted row on that creature is priced by what it saves: the
  creature's value times the chance the bot loses it
  (`RemovalConfidence` for a target, the sweep's share for a sweep).
  - `survive` (regenerate, indestructible, a blink, phasing out, …)
    saves it from anything, a sweep included.
  - `protect` (hexproof, shroud, protection) saves it only from what
    targets it. A declared sweep names no target, so against one (alone
    or beside a targeted item) a `protect` row is not an answer and the
    bot passes. A row that declares both is a `survive` row.
  - `prevent` saves it only when every threat is declared damage that
    can be prevented: a target entry's `damage`, or a damage sweep.
  - `pump` saves it only when its declared `pump` keeps it alive against
    the declared damage and −N/−N. With `PriceRepeatedPumps` on (#2939),
    that may take several activations: the bot finds the fewest that
    cover the damage, counts the pumps it already has on the stack above
    the threat and the ones its mana can still pay for (a row that costs
    anything but mana counts once), and activates when they add up. Each
    activation is priced by what the creature is worth, less a flat
    `ActivateBase` for every activation still to come after it, so a
    pump that takes four is cheaper to start than one that takes two.
    With the switch off, only a pump that one activation completes is
    priced. A plain self pump that adds toughness (Evernight Shade,
    Basalt Gargoyle, Restless Apparition) declares its amounts in the
    catalog; `TestSelfPumpRowsDeclareTheirPump` holds the rest to it.

  Any other row already activated from that creature, above the threats
  on the stack, has answered them, so the bot does not stack a second
  shield.
- **A `value` row waits.** A row declared `value` is priced below a pass
  while anything is on the stack: what it buys is the same once the
  stack resolves. The exception is a row whose cost spends a permanent
  the bot is about to lose (above).
- **Outlets the cost does not name.** A purpose-priced row that
  sacrifices its own source (Sakura-Tribe Elder) pays for the source at
  the dying-anyway price, and so does the creature a `sac_outlet` row
  exiles (The Soul Stone). A self-sacrifice row with no priced purpose
  still keeps its proxy unless it declares only a defensive answer
  under `PriceAnswerOnlyRows`, or, under `ChargeGrantedSacrifice`
  (#7079, `granted_sacrifice.go`), another permanent grants it and its
  source is not a token: Gourmand's Talent's Food row ("{2}, {T},
  Sacrifice this artifact: You gain 3 life.") pays for the Sol Ring it
  is on, so the bot no longer trades Sol Ring or Lightning Greaves for 3
  life, and a Treasure or Food token still cracks it at the flat price.
  Off in `BaselineConfig` and the arena's
  `heuristic-freegrantedsacrifice`. Under `ChargeCreatureSelfSacrifice`
  (#7438, `creature_self_sacrifice.go`) a nontoken creature's own such
  row pays for the creature too, at the dying-anyway price: Whisperwood
  Elemental's "Sacrifice this creature: …" had been taken at the flat
  +0.50 with nothing threatening it, and into a Wrath it dies to it
  still is. Off in `BaselineConfig` and the arena's
  `heuristic-freecreaturesac`. Mind Stone declares its draw amount and
  is priced by that amount less the source it spends. Each clears
  `LeftoverThreshold` when that is all it costs besides mana and taps. So a targeted Elder is sacrificed
  for its land in response, and an untargeted one is not.

Layer A has a matching rule, `value-only`: a window with something on
the stack whose only alternatives to passing are rows declared `value`
(and floating mana) is a pass, with no model call. It escalates whenever
the heuristic might spend a permanent there: a move's source or cost is
a target on the stack or is in combat, a spell on the stack declares a
sweep, or the move is marked `interacts`. The heuristic tier turns the
rule off when its Config has `PriceAnswers` off, so
`heuristic-baseline` plays as before.

A second one, `hold-burn` (#7533), passes a quiet window of another
player's turn whose only alternatives to passing are plain burn instants
from hand (and floating mana). Quiet means an empty stack, no creature in
combat, and not the end step before the bot's own turn. Plain means a
fixed amount of damage to one target, for mana alone. It escalates when
the heuristic might cast: a creature with marked damage, a planeswalker,
an opponent the burn would leave at 10 life or less, more than 5 damage,
or a permanent that pays when a creature enters. The heuristic tier turns
it off when its Config does not hold instant removal or prices burn at a
face above its instant bar (`holdsIdleBurn`, `aiseat/tiers`). The MCP
seat does not absorb it: holding a burn spell is the agent's own choice.

The model tiers' prompt and the MCP seat's move list show a row's
answers after its label, "(answers: protect)".

With `PriceSaveOthers` on (#2939 gap 3), a `survive` or `protect` row
that declares `saves` (Selfless Spirit, Dauntless Escort, Boromir; Ainok
Strike Leader, Bulwark Ox and Dusk Legion Sergeant for part of the
class) is priced by the permanents of the bot's in that class that the
stack would remove: each at the creature's value times the chance it is
lost, halved for a partial class, less the dying-anyway price of the row's
own source when it is sacrificed. Only a spell counts as removal here
(declared damage, a declared sweep, or a spell that targets the
permanent): a targeted ability is not taken for one, since a row that
costs a card should not be spent on a planeswalker's "can't be blocked".
A sacrificed source's ability already above the threats on the stack
counts as having answered them, so a second Spirit is not sacrificed for
the same Wrath. `survive` is still read as saving from every kind of
removal (an exile spell is a false positive), as it is for a single
creature.

With `SurviveSavesByThreat` on (#6789, `survive_save.go`), a `survive`
row on the bot's own creature saves nothing in two cases it used to price
at the whole creature: a keyword counter the creature already has the
keyword for (`redundantKeywordCounter`, CR 122.1b), and a declared sweep
that exiles, sacrifices, bounces or shrinks it (`beyondDestroy`, the rule
`answerSaveOthers` already had). On wide table D (seed 9062, turn 6)
Mondrak, Glory Dominus answered Deadly Rollick with an indestructible
counter for a Cat and a Human, then took a second one for two Myr and 4
life (+2.16, "redundant counter": the save outweighed the penalty), and
was exiled anyway. A targeted removal with no declared damage still saves
the whole creature, so an Albino Troll still regenerates against a Murder
(ADR 0142's labelled position). A targeted spell that declares
`removes_by_exile` does not: Deadly Rollick, Swords to Plowshares, Path to
Exile, Anguished Unmaking, Despark, Utter End, Baleful Mastery, Reality
Shift and Resculpt declare it, and against one the threat is
`beyondDestroy`, for `answerSave`, `answerSaveOthers` and the grant saves
alike. A shield spell whose `survive` needs its gift (`survive_needs_gift`,
Dawn's Truce: indestructible only when the gift was promised) saves from a
wipe only on the cast that promises it; after its own Supreme Verdict the
bot cast Dawn's Truce without the gift and lost Dragonlord Ojutai and
Welcoming Vampire to it (Ds-9060, judged wrong blind). Off
(`BaselineConfig` and the arena's `heuristic-fullsurvive`) each is priced
as before.

**Ninjutsu (#6808, `ninjutsu.go`).** With `PriceNinjutsu` on, a ninjutsu or
commander ninjutsu row (CR 702.49a, 702.49c) is priced by the swap it
makes, in place of the flat `ActivateBase` that no combat window's bar
cleared (dimir-ninjas used none of 222 offers in 40 games). In the
declare-blockers step it is worth the Ninja's body as casting it would be
(`resolvedValueFor`, less the card from hand), its damage over the
returned attacker's at `DamageToOpponent` a point, and one card
(`Weights.Hand`) for each hit trigger it gains over the returned attacker
(`hitTriggers`: the triggered rows of a Ninja with power, none for any
other creature, so Yuriko sent back for a 1/1 Mistblade Shinobi gives up
her reveal), less the returned attacker
(`selfReturnCost`: half of it, all of a token), plus the mana the
ninjutsu cost saves over the Ninja's mana cost and, from the command
zone, the commander tax, at `SpellPerMana` a mana. After combat damage
the hit and the triggers are gone and the Ninja can still be cast in the
main phase, so only the mana saved and the returned attacker count. A
swap that turns a lethal unblocked attack at that player into a
non-lethal one is declined. Off (`BaselineConfig` and the arena's
`heuristic-noninjutsu`) the row keeps `ActivateBase`. Not covered:
another permanent's "whenever a Ninja deals combat damage" trigger.

**Graveyard rows that return their card (#7009, `graveyard_return.go`).**
Encore, unearth and Skeleton Crew's "{5}{B}: Return this card from your
graveyard to the battlefield tapped." declared no purpose and kept the
flat `ActivateBase` (0.50) whatever the creature was; in 228 precon games
none was used (0 of 84 offers). The row now declares `returns_source`
(`effects.Encore` and `effects.Unearth` set it for every encore and
unearth card), and with `PriceGraveyardReturns` on it is priced by the
creature it gets back: `battlefield` as a cast of the card is priced
(`resolvedValueFor`: its summoning-sick body and its enters effect);
`unearth` as a dash or blitz body is (its enters effect and the attack its
haste makes this turn, `hasteAttackValue`); `encore` as one hasty copy per
opponent, each its enters effect plus its attack at that opponent, and the
attacks only while they are still ahead in the bot's own turn. With
`ReturnsPayEnters` (#7150) each creature that enters also pays the bot's own
creature-enter payoffs (`creatureEnterPayoff`): Molten Gatekeeper's unearth is
3 damage to each opponent with Purphoros and Impact Tremors out. No card
leaves the hand; mana and energy are charged as for any activation. Off
(`BaselineConfig` and the arena's `heuristic-flatgraveyard`) the row keeps
`ActivateBase`.

**Monstrosity X, one-shot counter rows and an edict row (#7010, #3615;
`source_counter.go`, `mana_sink.go`, `edict_row.go`).** Two activated rows the precon sweeps found priced at
the flat `ActivateBase` and never used. Hydra Broodmaster's "{X}{X}{G}:
Monstrosity X." declares no counters, since X is announced: with
`PriceMonstrosityX` on it is priced as a declared Monstrosity N is, by the
X counters the move announces (`Weights.Power + Weights.Toughness` each),
and below passing once the creature is monstrous. Its becomes-monstrous
tokens are left out, so the price is a floor. With
`OneShotCountersNotSinks` on, a monstrosity or adapt row is not one of the
mana sinks `SinkManaLast` takes after every cast (`mana_sink.go`): it puts
its counters once, so it competes with the turn's casts on its price.
Taken last, Hydra Broodmaster's X=4 (5.80) lost its main phase to a 1.69
cast, and Zegana, Utopian Speaker's Adapt 4 (5.80) was never used in 4
seat-games. Professor Onyx's "−3: Each
opponent sacrifices a creature with the greatest power among creatures
that player controls." declares nothing (ADR 0142 refuses an answer on a
loyalty row): with `PriceEdictRows` on, an activated row of the bot's own
permanent whose effect, read off its label, is "Each opponent sacrifices a
creature" is priced by `edictValue`, each live opponent's least valuable
creature. Onyx's victim is the greatest power, so that is a floor too.
With `PriceGreatestPowerEdict` (#8187), such a row is priced by each opponent's
creature of the greatest power, the least valuable one when there's a tie. The floor priced
Onyx's −3 at +0.15 against a lone 16/16 Bird, and the +1 (+0.90) was taken instead.
Off (`BaselineConfig` and the arena's `heuristic-flatprecons3`, all three
switches) the rows keep `ActivateBase` and both counter rows are sinks.

**An activated row's optional sacrifice (#7081, `row_sacrifice_payoff.go`).**
Grist, the Hunger Tide's "−2: You may sacrifice a creature. When you do,
destroy target creature or planeswalker." declares
`SacrificePayoff{DestroysCreatureOrPlaneswalker}`, the field #6984's
triggered rows use (`sacrifice_payoff.go`). With `PriceRowSacrificePayoffs`
on, an activated row of the bot's own that declares one is priced at the
best creature to give up for it, the payoff less that creature's
sacrifice cost, never below nothing (the sacrifice is a "may"), and the
"you may sacrifice" prompt it asks as it resolves is answered the same
way as a triggered row's. Before, the −2 kept `ActivateBase` less two
loyalty (−0.30, 0 of 251 windows in the precons4 sweep), and the prompt
scored "unrecognised choice", so "choose nothing" won. Off
(`BaselineConfig` and the arena's `heuristic-norowsacpayoffs`) both are as
before.

**The prompt after its source has gone (#7771, `left_source_payoff.go`).**
Grist's −2 from 2 loyalty takes Grist to 0 and puts it into the graveyard
(CR 704.5i) before the ability resolves, and the ability resolves anyway
(CR 113.7a). Both sacrifice-payoff readers looked the prompt's source up on
the battlefield, so in data63's seed 7950500 the bot paid the −2 to destroy
Gisela, Blade of Goldnight and then answered "choose nothing". With
`SacrificePayoffReadsLeftSource` on, a prompt whose source has left the
battlefield is read from its last known information (CR 608.2h): the bot's
own graveyard or exile view of the card, whose ability rows keep their
declarations, while an ability the bot controls from that card is on the
stack. Off (`BaselineConfig`, `heuristic-without:SacrificePayoffReadsLeftSource`)
every answer is "unrecognised choice", as before.

**A Ninja waits in hand for ninjutsu (#6879, `ninja_hold.go`).** With
`HoldNinjas` on, the bot does not cast a Ninja in its first main phase
(or beginning of combat) when this turn's attack can bring it in by
ninjutsu for less. Cast precombat, the Ninja is summoning sick and misses
this turn's hit; kept, it can come in through an unblocked attacker for
its ninjutsu cost, and if no attacker gets through the second main phase
still casts it. The cast is held (no candidate and no turn-plan member;
the pass reads `hold for ninjutsu this combat: <cast>`) when the card has
a ninjutsu row cheaper than its mana cost, the bot has the mana for that
row now, and it controls a creature that can attack this turn (untapped,
not summoning sick unless it has haste, no defender) that some live
opponent has no untapped creature able to block (`couldBlock`: flying,
"can't be blocked", landwalk, shadow, or an empty board). The second main
phase is never held. Off (`BaselineConfig` and the arena's
`heuristic-castninjas`) the Ninja is cast whenever it clears the bar, as
before.

With `HoldNinjasPastBlockers` (#7352) the attacker that gets through may
also be one that every untapped creature of some live opponent able to
block it would die blocking alone, without killing it (strike order
read): no block profits the defender. judged34's dimir-ninjas hard-cast
Ingenious Infiltrator for {2}{U}{B} beside Yuriko, Solemn Simulacrum and
Ink-Eyes, where ninjutsu {U}{B} off an unblocked attacker would have left
{1}{U} for Sakashima's Student or Negate. A gang block is not read.
`heuristic-ninjaholdopen` seats the switch off.

The hold keeps the mana too. With `NinjutsuKeepsMana` (#8146), another
precombat cast that would leave too little for the cheapest held
ninjutsu waits for after combat. With `NinjaHoldKeepsActivations` (#8190),
so does an activation that costs mana, a mana sink included, when what
it leaves no longer pays that ninjutsu, or no longer pays the window's
best held cast and that cast is worth more than the activation. data90's
seed 9090102, round 9: at 10 life, with Gonti, Diluvian Primordial and
two Ninjas held, the bot equipped Winged Boots and animated Cactus
Preserve twice, then declined to attack and had one mana left for its
second main phase. Off (`BaselineConfig`,
`heuristic-without:NinjaHoldKeepsActivations`) activations are not held.
With `NinjaHoldKeepsCasts` (#8272), the other casts and the turn plan keep
the window's best held cast's mana the same way:
[8272-the-ninjutsu-hold-keeps-its-mana-from-other-casts.md](8272-the-ninjutsu-hold-keeps-its-mana-from-other-casts.md).

With `NinjutsuPassBar` (#6879, `ninjutsu.go`), a ninjutsu in the
declare-blockers step clears `PassThreshold`, not `InstantThreshold`: the
swap is offered once, before combat damage, so the instant bar's premium
for holding mana counted a wait that does not exist (Mistblade Shinobi's
`{U}` swap, about +1, was taken 0 of 77 times on table E). The lower bar
is only for a swap that gains a hit: the Ninja brings more hit triggers
than the attacker it returns, or enters as a copy. A swap of one Ninja's
hit for another's (Yuriko sent back for Mistblade Shinobi) gains only the
mana it saves and keeps the instant bar.

A Ninja that enters as a copy (Sakashima's Student, whose static row reads
"May enter as a copy of another permanent.") is priced as the best
creature on the battlefield it could copy, by `copyTargetValue`'s measure,
and its damage is that creature's power. It is declined when there is
nothing to copy.

Off (`BaselineConfig` and the arena's `heuristic-ninjutsubar`) the swap
keeps the instant bar and the old price.

With `BenefitsNoThreat` on (#6757, `answers.go`), an opponent's spell or
ability aimed at the bot's creature is not presumed removal when its
declared entry for that target is a benefit, until end of turn
(`until_end_of_turn: "benefit"`, a pump or a grant) or lasting
(`lasting: "benefit"`, a counter or a type change, ADR 0126's amendment of
2026-12-18), with no damage, exile or gift beside it. A triggered item's
entry is read off the source's `ability_rows` row whose label is the
stack's label less the card's name. In seed 32022 (`m3c`) Omo, Queen of
Vesuva's everything-counter trigger at Mortivore was read as removal and
answered with a regeneration shield. An item that declares nothing is
still presumed removal. Off (`BaselineConfig` and the arena's
`heuristic-benefitthreats`) every such item is a threat, as before.

With `GoadEndsNoThreat` on (#7535, `goad_ends.go`), an opponent's legacy
"goad — the goad ends" delayed trigger is no threat to the creatures it
lists. It ends nothing (every goad it names ended as the goader's turn
began, `game.StackItem.EndsOnlyExpiredGoads`) and its payload rides as
targets without being one (CR 115.1), as smart auto-pass already reads it
(#7228). The view carries no marker, so the item is a triggered one with
no ability text whose label ends "the goad ends". `targetedByAnOpponent`,
`itemDooms` and `threatsTo` skip it, so a Walking Ballista Agitator Ant
grew no longer fires its last counter as "counters dying anyway". Off
(`BaselineConfig`, `heuristic-without:GoadEndsNoThreat`) it is removal, as
before.

With `PriceBites` on (#6700, `bites.go`), a cast whose target entry
declares a biter (`bites: true`, ADR 0126's amendment of 2026-12-18 for
#6700; Bite Down and every other one-sided bite that declares
`effects.BitePurpose`, #7099) is priced by
the biter's damage. The biter's own pick costs nothing, and the other
pick is priced as damage equal to the biter's power from the biter:
removal if it kills, a chip if it does not, and nothing when the
recipient has protection from the biter (CR 702.16e). In #3615's round 9
the bot cast Bite Down with Elvish Mystic at Aurelia, the Law Above, who
has protection from creatures (`judged-a8d07aa9-807-s2`). Off
(`BaselineConfig` and the arena's `heuristic-nobites`) both picks keep the
removal price. A copied bite's own creature is picked by its power. Not
covered: two-sided fights cast as spells, a bite that grows its creature
first or deals twice its power, and a bite inside a mode, which declare
no biter.

With `DamageFeedsPayoffs` on (#7099, `damaged_payoff.go`), declared damage
that does not kill an opposing creature costs 0.6, one payoff, when that
creature has a row marked `damaged_payoff` (Boros Reckoner, an enrage
creature: its controller is paid whenever it is dealt damage). It covers a
trigger's or a spell's damage, a bite and a fight. Damage that kills, or
that protection prevents, is priced as before. A payoff on another
permanent (Wrathful Raptors) and a copied or divided damage spell are not
read. Off (`BaselineConfig` and the arena's `heuristic-without:DamageFeedsPayoffs`)
such damage is worth nothing.

Not covered: a combat grant (the combat planner's business), a `sac_outlet`
whose sacrifice is chosen at resolution (no catalog row has one), and
spells, which declare no answers yet. A targeted grant on the threatened
creature, row or spell, is priced from its target entry instead (#4312,
`grant_save.go`, above).
