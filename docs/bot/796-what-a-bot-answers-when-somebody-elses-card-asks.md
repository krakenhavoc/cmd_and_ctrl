# What a bot answers when somebody else's card asks (#796 / #568 / #929)

Three prompt shapes reach a bot seat from a spell or ability it does
not control, and none of them is a card-from-hand pick, so the section
above does not price them.

**A free yes/no at resolution (`confirm`, #796).** `MayChoice` is the
"you may [do X]. If you do, [Y]" a resolving effect asks — Eden's
sacrifice, Mask of Memory's optional draw, Combustible Gearhulk's
question to its target. It rides the existing `confirm` kind, so the
policy is the one `confirm` already has: both branches are offered, the
accept branch carries whatever life the card charges as
`LegalMoveView.cost.life`, and the DECLINE is the kind's always-legal
answer. A bot therefore never takes a life payment it cannot see the
price of, which is the #547 rule pointed at a prompt instead of an
activated ability.

**An option pick (`option_pick`, #568).** "Choose one of the
following", addressed to any seat: Torment of Hailfire's three-way
question, and the pile a Fact or Fiction chooser takes. Every branch is
enumerated, in the card's printed order, and each carries its declared
life cost — so "lose 3 life" and "discard a card" are priced
differently and a bot at 3 life is not handed a way to kill itself for
free. **The first option is the always-legal one**, by the kind's own
contract: an effect builds its option list out of what this seat can
actually do (CR 608.2), and the branch it puts first is one that never
fails ("lose 3 life", which needs no permanent and no card in hand).
A policy with nothing better to say takes it, which terminates.
When two options read the same and each names one card (Council's
Judgment over two Sol Rings, #7591), the move's label adds whose
permanent it is and its ID, `(controlled by Bob (seat 2), [id])` or
`(yours, [id])`; a card in a graveyard gets the ID alone.

**An option pick whose options cost mana (`option_pick`, #2854).**
Winter's Chill's "its controller may pay {1} or {2}" and Lim-Dûl's
Hex's "unless they pay {B} or {3}". A costed option is offered only
when the seat can pay it now (the enumerator asks the pay-unless
probe), and its move carries the price as `cost.mana`; the free option
is still first and always legal. The heuristic pays: every costed
option is worth more than paying nothing, and among them it takes the
cheapest by mana value, keeping the most mana for the rest of the turn
(`heuristic/costed_options.go`). On Winter's Chill that is the {1}
branch: the creature survives and deals no combat damage. An option
pick with no costed option keeps the enumerator's first answer.

**A villainous choice (`option_pick` again, #3140, CR 701.55).** The
player who faces it picks one of two bad options. The enumerator offers
both whatever the seat's board, because the rules let a player pick an
option they can't carry out (CR 701.55b); each answer carries its life as
`cost.life`, and the card adds `pick_options[].harm`, what the option costs
besides life and mana in cards (a card from hand is 1, a creature 2; zero
for an option that would do nothing to this seat right now). The heuristic
takes the cheapest loss: the life through `LifeCostValue` plus the harm as
that many cards in hand, and never an option that costs its last life
(`heuristic/villainous_choice.go`). A prompt whose options carry no harm
keeps the enumerator's first answer.

The same reader answers every "lose N life unless you sacrifice a creature /
discard a card" and "exile this creature unless you pay 2 life" (#7593,
Fandaniel, Braids, Torment of Hailfire, Morgul-Knife Wound). Those cards
declare the same two prices: the life, or the damage, as `life_cost`, and
`harm` from `effects.SacrificeHarm` for a sacrifice (the cheapest thing the
player could give up: 1 for a spare token, 2 for anything else), 1 per card
discarded, and 1 for a tapped creature or a permanent back in hand. A branch
that costs this player nothing ("let them draw a card") carries none, so it
wins. `harm` is coarse: a 7/7 and a 2/2 are both 2.

**Sacrifice, or hand the creature over (`option_pick` again, #7496).**
Custody Battle asks its host's controller every upkeep: sacrifice a land,
or an opponent gains control of the creature. The options say what each
gives up (`pick_options[].sacrifices`, `pick_options[].gives_source_to`),
and with `Config.PriceControlTax` (on, `heuristic/control_tax.go`) the
heuristic takes the cheaper loss: the creature at what losing it for good
costs, against its cheapest permanent of the named type, dearer while it
has fewer than `LandsWanted` mana sources and counted twice in its own
upkeep, because the question comes back. So a seat on three lands with
spells to cast gives up Knight of Glory 2/1 and keeps the land, and pays
for a 5/5 flier or out of nine lands. An option pick without the two
fields keeps the enumerator's first answer.
`heuristic-controltaxpaid` seats today's heuristic without it.

**A venture's next room (`option_pick` again, ADR 0203, #4096, CR
701.49b).** When two arrows lead on from the bot's room, the enumerator
offers both and each option names its room (`pick_options[].room`). The
heuristic prices the room by its key against the board it can see: Forge
only with a creature of its own to take the counters (otherwise the
required target is an enemy creature), Arena only with an enemy creature
to goad, Trap! highest, then Catacombs, Archives, Stash and Lost Well
(`heuristic/venture.go`).

**A nonbasic land type for the bot's own lands (`option_pick` again,
#7442).** March from Velis Vel's "Choose a nonbasic land type. Each land
you control of that type becomes a copy of target creature you control"
asks for the type as an option pick whose options are CR 205.3i's
nonbasic land types. With `Config.LandTypePickCountsOwn`
(`heuristic/land_type_pick.go`) the heuristic names the type the most of
its own lands have, reading each land's subtypes after the dash ("Urza's"
with Urza's Mine and Urza's Tower out, where Cave animates nothing).
Only a prompt that says "nonbasic land type" is read this way: Illusionary
Presence's "choose a land type" is about the defending player's lands.
`heuristic-landtypefirst` turns it off; `BaselineConfig` leaves it off.

**A choose-a-player prompt (`option_pick` again, #929).** "Choose a
player" / "choose an opponent" — Gluntch, Skullwinder, Slithermuse —
is an option pick whose branches are SEATS, one option per eligible
player, labelled with that player's name. Nothing is hidden and
nothing costs life, so there is no price to read; what decides the
answer is the ORDER, and the order is the policy: **the eligible seats
are offered most life first**, ties by seat, so the always-legal first
offer a policy takes with nothing better to say is the player with the
highest life total. `Game.QueueChoosePlayerForEffect` does the
ordering, which is why there is no second copy of this judgement in
`internal/aiseat`.

It is a legality-and-termination policy, not a strength one, and the
weakness is worth naming: the best pick is frequently not the
highest-life seat (Slithermuse wants the opponent with the fullest
hand; Skullwinder wants the one with the worst graveyard). A card
whose clause makes that gap matter should change the ordering the
prompt is queued with, not teach a policy to special-case the card.

**A target of somebody else's spell or ability (`pick_target`, #2055).**
"Target creature of an opponent's choice" (Nova Pentacle, Evangelize,
Arena) asks the bot to choose a target for an effect it does not control;
the prompt's `pick_target.chosen_for` names the controller, and its legal
set is judged for that controller. The enumerator offers it like any
other pick_target. The heuristic gives up the least
(`opponentsChoiceValue`, `heuristic/moves.go`): a permanent of its own is
priced at what losing it costs and a card the controller would get back
from their graveyard at what it is worth, so the worst of them is chosen;
anything else (a creature or a player for a damage effect) is priced as
the bot's own pick would be, which aims the effect away from itself. When
the bot is the CONTROLLER, its enumerator names no target for such a
clause and the "which opponent" question is the choose-a-player prompt
above.

**A pick the bot makes for itself that hurts what it picks
([#4249](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4249)).**
The Abyss and Magus of the Abyss ("destroy target nonartifact creature
that player controls of their choice") are chosen by the player whose
upkeep it is. On the controller's own upkeep that is the controller, so
the prompt has no `chosen_for`, and `targetsValue` gave every permanent
the bot controls the same flat `OwnPermanentTarget`: it destroyed
whichever creature was listed first, its best one included. The clause is
now declared `Harmful` (`effects.Harmful`, `game.TargetSpec.Harmful`),
which the prompt carries as `pick_target.harmful`, and the heuristic
prices such a pick with `opponentsChoiceValue` for itself: a permanent of
its own costs what losing it does, so the least valuable creature goes,
and a legal permanent of an opponent's, when there is one, still comes
first. The opponent's-upkeep case (`chosen_for` set) is unchanged.

The flag also rides the cast-path clause views (`legal_targets` and
`clauses` of a card, an alternative cost, a mode and an activated row,
[#4314](https://github.com/krakenhavoc/cmd_and_ctrl/issues/4314)), and
`pricedTargetsHarm` (`heuristic/harmful_target.go`) prices a pick of the
bot's own permanent in such a clause with `opponentsChoiceValue`, so
Simulacrum ("deals that much damage to target creature you control")
and Plague Belcher's enters trigger (two -1/-1 counters on "target
creature you control") go at its least valuable creature. A casting that
can only hurt the bot's own permanent now scores below what it did, so
the bot casts such a spell less often. Only those three clauses use the
flag today; a new self-harm clause (one the controller must aim at their
own permanent, never one that may also be aimed at an opponent's) declares
it the same way. A blink (Cloudshift, Ephemerate) is not harmful.

**A pile split** needs no policy of its own. Its first half is an
ordinary `choose_cards` prompt over public, revealed cards, so the
existing card-set enumeration offers the subsets — including the empty
pile, which is this prompt's always-legal answer — and its second half
is the option pick above, two branches, each labelled with its pile's
size. A heuristic that takes the first offer splits and then takes
pile one; that is a weak split rather than an illegal one, and it
terminates, which is the bar this list exists to clear.

The general rule behind all four: a prompt from somebody else's card
carries nothing on the wire that says what an answer is WORTH beyond
its declared cost, so a bot prices what it can see and takes the first
offer otherwise — the same posture the paragraph above takes for a
prompt over anything but the bot's own hand.

**Which permanents untap (`untap_choice`, #826, CR 502.3).** The one
card-set pick whose sign is never in doubt. Under a Winter Orb or a
Static Orb the untap step stops and asks the active player which of
their permanents untap, and a permanent the bot names is a permanent it
gets back — so the heuristic scores an answer as the total
`permanentValue` of the cards it names and takes the best, the same
valuation the sacrifice prompt uses with the opposite sign. That
settles the count as well as the choice: untapping is never worth less
than nothing, so a bot under a cap takes a full legal set rather than a
short one, and among full sets the most valuable.

It is a greedy pick over legal sets, not a plan — the bot does not know
which colours its hand will want three spells from now, and the wire
carries nothing that would say. What it does guarantee is that the
answer is always legal and the table always moves: the enumerator
offers only sets the engine accepts (the cap solver runs inside
`ChooseCardsPickLegalLocked`), and this is the one prompt that can open
in a step where nobody holds priority, so a seat with no answer here
would stop the game outright rather than merely stall its own turn.

**Riot and unleash (`entry_riot`, and `optional_replacement` with
`entry_keyword: "unleash"`, ADR 0109 §10).** Riot takes haste when the
creature enters during the bot's own turn before attackers are declared
and could attack (it has no defender), and the +1/+1 counter otherwise.
Unleash always takes the counter, unless it is an opponent's turn and the
entering creature would be the bot's only untapped creature, which a
counter would stop from blocking (CR 702.98a). See
`aiseat/heuristic/riot.go`. With `RiotPricesHaste` (#8306), haste in the
bot's own main phase also has to buy an attack worth the counter, or a kill:
[8306-riot-takes-haste-only-for-an-attack-worth-the-counter.md](8306-riot-takes-haste-only-for-an-attack-worth-the-counter.md).

**Read ahead (`entry_read_ahead`, #2123).** The bot starts every
read-ahead Saga on chapter I, so it gets every chapter the Saga prints.
It has no measure of when trading the skipped chapters for tempo is
worth it. See `readAheadValue` in `aiseat/heuristic/choices.go`.

**What an entering attacker attacks (`entry_attack_target`, CR 508.4).**
The bot sends a creature that enters tapped and attacking (Kira Nerys,
Firebrand) at the opponent with the least life, skipping a seat that
can't lose for life, and on a tie keeps it with the attack it already
made (the first option). Planeswalkers and battles are offered but never
preferred. See `entryAttackTargetValue` in `aiseat/heuristic/choices.go`.

With `Config.PriceEntryAttacks` (#7552, `entry_attack.go`) that question is
priced as the attack it is, and so is the same question asked as an
`option_pick` with `control_purpose: "attack"` (Arthur, Marigold Knight,
Winota, Joiner of Forces and every other "put onto the battlefield attacking"
card). No rule read that one, so every answer scored 0 and the first listed
opponent was attacked: 3 of 3 in data53, once into an untapped 13/13 and 9/8
with another seat open. Each prompt now names its defenders and shows its
chooser the attacker as `subject`. A seat is worth `attackValueOf` with its
best block, a kill the attackers already sent do not make alone, the crown and
the creature's hit triggers, plus up to `FocusBonus` for how close it is to
dying; a seat already dying to those attackers scores last. A planeswalker is
worth `walkerAttackValue`. With no attacker on the wire (a token not yet made)
the least life decides, as before. Off with
`heuristic-without:PriceEntryAttacks`.

**A secretly chosen opponent (Stalking Leonin, #7553).** Its reveal exiles
an attacking creature only if the player it secretly chose controls it, so
naming a seat that never attacks wastes the card. No rule read the prompt and
the first listed opponent was named, 8 of 8 in data53. The prompt now carries
`control_purpose: "defense"` (Guardian Archon's too), and
`Config.PriceDefensePicks` (`defense_pick.go`) names the opponent with the
most power to attack with, evasive power counted again, and on level power the
one the threat model reads as closest to winning. Emissary of Grudges turns a
spell back on the player chosen, so it declares `"harm"` and
`PricePlayerChoices` names the leader. The runner narrates no answer to a
secret prompt: its label is the answer, and "the biggest attacker" is nearly
one. Off with `heuristic-without:PriceDefensePicks`.

**Sending a commander home (`commander_return`, [ADR 0115](../decisions/0115-commanders-die.md),
CR 903.9a).** When the bot's commander has been put into a graveyard or
exile, the state-based action asks its owner whether it goes to the
command zone. The bot says yes, unless the prompt's `playable_from_zone`
is set, meaning it could cast the commander from where it is (escape,
flashback, an adventure in exile). Then it says no and leaves the card
there (owner decision 2). The model prompt names the card and says when
it is castable where it is. Since ADR 0115 PR 3 this is how a destroyed,
sacrificed, countered, discarded, milled or exiled commander is asked;
the `optional_replacement` above is left for a commander headed for a
hand or a library (CR 903.9b). It also says no while the commander is owed
a return to the battlefield (`CommanderAwaitsReturn`, #7784): a delayed
trigger in `delayed_triggers` whose label is a return and whose `cards`
names it (Disorder in the Court, Otherworldly Journey, Flickerwisp), unless
an opponent's return puts it "under your control", or a waiting trigger in
`pending_triggers` from the commander itself labelled "… — return it" or
"… — return <its name>" (Supernatural Stamina, undying). Sent home, it would
be a new object (CR 400.7), the return would find nothing, and the next cast
from the command zone would cost {2} more (CR 903.8). Off with
`heuristic-without:CommanderAwaitsReturn`. One delayed record is not a
return owed (`CommanderSkipsLeavesReturns`, #8481): an "until it leaves the
battlefield" exile (CR 610.3, a record with no `at` and no `on`) whose source
is an opponent's permanent that isn't a Saga, such as Grasp of Fate. That
return waits on the opponent's own permanent leaving, so the commander goes
home. A Saga leaves after its last chapter and the bot's own source is its own
to remove, so both still wait. Off with
`heuristic-without:CommanderSkipsLeavesReturns`.

**The other "may" replacements (`optional_replacement`, `entry_pay_life`,
`copy_target`, #2390).** Until #2390 the heuristic said yes to every
optional replacement, so once dredge (#2388) used that prompt a bot with
a dredge card in its graveyard dredged on every draw. Each one now has an
answer of its own (`aiseat/heuristic/replacement.go`, `dredge.go`):

- **Dredge** (the prompt carries `dredge`, the N it mills, and the card in
  `source`). The yes is worth the card in hand, plus `DredgePlaySoon` if
  the bot could play it this turn or next, plus N milled cards at the mean
  fuel value of the bot's graveyard (so a graveyard it casts from makes
  milling worth more), less what the card was worth in the graveyard. A
  spell that declares it takes land cards back to hand
  (`returns_lands_to_hand`, Life from the Loam 3) also adds a land in hand
  for each land card in the graveyard and each the mill is expected to
  find, up to that number (`Config.DredgeCountsReturnedLands`, #6764). The
  no is the draw, priced at the mean value of the cards the bot has already
  seen from its library, so a bot short of lands values its draw higher. A
  dredge that would leave fewer than `DredgeLibraryFloor` (10) cards in the
  library is declined, whatever it returns. The Necrobloom's grant names no
  card; the bot prices it as its best land card in the graveyard.
- **A commander headed for a hand** (CR 903.9b; the prompt sets
  `playable_from_zone`): no. In hand it is cast without the commander tax,
  which is owner decision 2 of ADR 0115 applied to the one zone a commander
  can always be cast from. That includes the question asked before a cost
  is paid (ninjutsu, "return a creature you control to its owner's hand",
  Daze's alternative cost), which says where the card is going since #2420.
  Headed for a library: yes.
- **Library of Leng and Moonlit Meditation**: yes. Leng's prompt does not
  name the discarded card (it is in a hand), so the bot cannot price it, and
  keeping a card beats losing it. Moonlit Meditation enchants a permanent
  the bot chose, and the copies are the Aura's only text.
- **A "may" redirection to the bot** (#2056, Blood of the Martyr's "you may
  have that damage dealt to you instead"; the prompt carries
  `redirect_amount`, `redirect_from` and `redirect_to`): yes only when the
  damage would destroy a creature the bot controls (its toughness less the
  damage already marked) and the bot's life stays at or above
  `phyrexianLifeFloor` (10) after paying it. An opponent's creature, a
  creature that survives the hit, or a price below the floor is a no.
  Deathtouch and indestructible are not read, so it errs toward keeping the
  life.
- **Unleash**: unchanged, see riot and unleash above.
- **A shockland's "pay 2 life"** (`entry_pay_life`): the pay move now carries
  its life as `cost.life`. The bot pays only when the untapped land lets it
  cast more before the land would untap anyway (spells and its commander on
  its own turn, instants and flash otherwise), and only when the mana is
  worth more than the life at `LifeCostValue`'s price, which rises steeply
  near death. At 2 life it never pays 2. With `Config.ShockPayNeedsTarget`
  (#7378, judged36), a hand card whose spell needs a target it has none of
  now (`handCardHasNoTarget`, as the land drop reads it since #6625) buys
  nothing: on turn 1 Hallowed Fountain paid 2 life for Path to Exile with
  no creature on the table. Off is the arena's `heuristic-shockpaysblind`.
- **"Enter as a copy of"** (`copy_target`): the most valuable permanent on
  offer, as the bot's own. It used to take the first answer, which declines,
  so a Clone entered as a 0/0 and died. A legendary permanent the bot
  already controls is passed over (the legend rule keeps one), which is
  weaker than Spark Double but never a dead copy.

Mox Diamond, the reveal lands, the sacrifice lands and devour have prompt
kinds of their own (`entry_discard_from_hand`, `entry_reveal_from_hand`,
`entry_sacrifice`), priced in `choices.go`, and never reached the old
default. So does ADR 0170's `entry_choose_permanents` (Phylactery Lich's
artifact, Sin's "any number of" countered permanents): the card sends its
recommended pick as `choose_suggested`, and the bot scores overlap with it
exactly as it scores a proliferate (`proliferateValue`). The enumerator
always offers the suggested set, so it survives the subset cap.

**Devour (`entry_sacrifice` with `devour`, CR 702.82a, #2419).** "You may
sacrifice any number of creatures; it enters with N +1/+1 counters for
each" is the one sacrifice prompt whose empty answer is legal, so the
bot prices each creature on its own (`heuristic/devour.go`): N counters
at `Weights.Power + Weights.Toughness` each, plus what the creature's own
"for each creature it devoured" ability pays per creature (a card at
`drawValue` for Skullmulcher, `Weights.Life` per point for Marrow
Chomper), minus what the creature is worth on the board, a premium for a
nontoken (`DevourPermanent`), and a large one for its own commander
(`DevourCommander`). A set is the sum of its creatures, so the bot eats
every creature worth less than its counters and stops there; tokens go
first, and a 1/1 token is only eaten for N of two or more. The
enumerator orders the pool cheapest first, so the best set is always
among the offered prefixes. The fixed-count sacrifice lands carry no
`devour` and keep the cheapest-set rule.

**Whom to give it to (`entry_controller`, ADR 0102, CR 614.12a).** "This
enters under the control of an opponent of your choice" is offered as
one answer per opponent. The heuristic reads the prompt's
`control_purpose`: a harmful permanent (Captive Audience, Xantcha) goes
to the opponent with the highest `SeatEval.Strength`, a helpful one
(Pendant of Prosperity) to the lowest. It does not use `Threat`, which
ranks a seat by how close it is to dying — "your life total becomes 4"
costs a seat at 5 life almost nothing.

**What an Aura enchants (`aura_host`, #3158, CR 303.4f).** An Aura put
onto the battlefield without being cast (Sun Titan's Animate Dead,
Replenish, a fetched Aura) is offered one answer per legal host. A card
in a graveyard is priced at its creature value whoever owns it, because
every Aura with a graveyard clause returns that card under the bot's
control: Animate Dead takes the best creature in any graveyard. A
permanent or a player is read the way an Aura spell's target is: an
opponent's creature as answered, the bot's own at `OwnPermanentTarget`
with its best creature first. An Aura that declares `purpose.aura`
(`"benefit"` or `"harm"`, #3309; the prompt carries it as `aura_purpose`)
is priced by it on a battlefield permanent, in the cast and here: a buff
(Rancor) is worth a quarter of the creature's value on the bot's own
and costs all of it on an opponent's, a curse (Pacifism) costs the value
of the bot's own creature and keeps the removal price on an opponent's.
`PriceAuraPurpose` turns it off. An Aura that declares nothing keeps the
old reading. The quarter is #6612's (`ShareAuraBenefit`,
`heuristic-fullaurahost` turns it off): at the whole value, All That
Glitters at +1/+1 on Thalia outbid Inspiring Overseer in hand. The
Aura's own card value prices what it adds, and the share only ranks the
hosts. The same issue declared `AuraBenefit` on 100 catalog Auras that
only help their host (Angelic Destiny, Eldrazi Conscription, the
Runemarks), which had been going on opponents' creatures.

**A flash permanent that is sacrificed at cleanup waits for the main phase**
(#3712). A card that prints "you may cast this spell as though it had flash;
if you cast it any time a sorcery couldn't have been cast, sacrifice it at the
next cleanup step" (Necromancy, Lightning Reflexes, Parapet, the Visions Auras)
rides the wire as `purpose.flash_cleanup_sacrifice`. Outside the bot's own
sorcery-speed window the bot declines its cast unless the permanent does
something before cleanup: an Aura on its own permanent with something on the
stack, an Aura on its own attacking or blocking creature, or a non-Aura at an
opponent's declare attackers (a blocker) or at declare blockers with its own
creature in combat. `HoldFlashSacrifice` turns it off
(`flash_sacrifice.go`).

**A creature cast for evoke, warp, dash or blitz is a body that leaves**
(#3802). The bot reads the alternative-cost key off the cast move (`evoke`,
`warp`, `dash`, `blitz`, and a bound offer such as `blitz-graveyard`) and
prices the cast as what it buys: the lasting board value of the creature is
taken out, its enters effect stays (it rides the card's purpose), a creature
that will attack this turn with haste (dash and blitz, and a warped creature
that has haste) is worth that attack when it is still ahead, a blitz adds the
card its death draws, and dash and warp, which keep the card, give back the
card the cast spends. So with the mana for both, the bot hard-casts a body it
wants rather than blitzing it, and still evokes Mulldrifter when the two cards
are the point or dashes a haste attacker when the swing is lethal.
`PriceTemporaryBodies` turns it off (`temporary_body.go`).

**A reanimation target is priced as the permanent it becomes** (#3161,
[ADR 0154](../decisions/0154-auras-that-enchant-a-card-in-a-graveyard.md) Q5).
A spell that declares `reanimates` on a graveyard target entry (Reanimate,
Animate Dead, Dance of the Dead, Zombify, Beacon of Unrest, Dread Return,
Late to Dinner, Soul Exchange, Rewrite Regrets) puts the pick onto the
battlefield under its caster's control, so the pick is worth the creature's
value whoever owns the graveyard. Before, an opponent's graveyard was worth
`OwnPermanentTarget` and the bot's own `cardValue`, whose 0.6 "can't cast it
for a while" discount took 40% off exactly the expensive creature that
reanimation exists for. `PriceReanimation` turns it off (it needs
`PriceTargetPurposes`).

**A graveyard exile is priced by what it takes away** (#4559,
`PriceGraveyardExile`, `mana_sink.go`). A row that declares `exiles` on a
graveyard target entry (Lion Sash, Scavenging Ooze, Deluge of the Dead,
Feral Appetite) removes the pick, so `cardTargetValue`'s reading of a
graveyard pick as recursion is backwards for it: it priced exiling the
bot's own Baneslayer Angel at +8.09 as though the Sash returned it, and
every opposing card at the same flat `OwnPermanentTarget`. Now a card of
the bot's own costs `fuelValue`, what a cost that exiled it would charge;
an opponent's denies them `FuelIdle` (`FuelFloor` for a land), scaled by
`LeaderBoost`, since the bot cannot see what they can recast; and a pick
of the type `exile_grows` names (`permanent` for the Sash, `creature` for
the Ooze) adds a +1/+1 counter on the source at `Power + Toughness`. The
Sash then exiles an opponent's creature or land first and an instant for
next to nothing. The Ooze's life and the tokens Deluge and Feral Appetite
make are left unpriced, so their prices are floors. It needs
`PriceTargetPurposes`. Suffer the Past declares `exiles` on its card
clause (#7420): before, its picks of the bot's own graveyard were read as
recursion, and judged39 saw it cast for X=2 at the bot's own Cultivate
and Sol Ring for a net-zero drain.

**An exile that lends abilities is priced by what the bot gains** (#7588,
`PriceExileLends`, `exile_lends.go`). Hazel's Brewmaster gives every Food the
exiled creature card's activated abilities, but its pick was undeclared, so
it was read as recursion and the bot exiled its own Kopala, Warden of Waves,
over an opponent's Walking Ballista. Six cards now declare `exiles` and
`exile_lends` (the Brewmaster, Agatha's Soul Cauldron, Myr Welder, Patchwork
Crawler, Rex, Steward of the Harvest). On top of the graveyard price above,
the pick's best activated ability is worth `Power + Toughness`, each other
one a quarter of its share, and each permanent after the first that gains
them, up to four, a quarter more. An ability that declares no effect counts
half and mana 0.35. One that only changes its own body (a pump, a counter, a
keyword, a shield) counts nothing when no creature gains it. Nothing is
added when no permanent gains the abilities now or by the same effect, when
the source has left, or when a card of that name already lends. The bot's
best creature card is charged what a reanimation spell in its hand would
return. A pick that only hurts scores below no pick, but the enumerator
offers no empty answer to a trigger's one-target "up to one" prompt, so
today the bot then takes the pick that hurts least. The view shows a
graveyard card's rows without their costs, so an ability the bot can't pay
for is priced like one it can.

**A repeatable mana sink is spent last** (#4559, `SinkManaLast`,
`mana_sink.go`). A sink is an activation of the bot's own permanent whose
only cost is mana: no `{T}`, nothing sacrificed, discarded or exiled, no
life, counters, loyalty, energy or crew; equip and reconfigure are not
sinks. Nothing stops it being activated again, so each activation spends
mana a spell would use, and priced one window at a time it outbid any
cheap cast it scored above, then did so again with the next {W}. In
`decideGeneral` a sink is now taken only when no other move clears its
bar, and the turn plan is weighed against the best move that is not a
sink. Its own price and bar are unchanged: with nothing else to do it is
still taken in the main phase, and an instant-speed sink still clears
`LeftoverThreshold` in the end step before the bot's turn, with the mana
it kept up. The reason reads `…, mana sink last`. In the bot's own upkeep
and draw step, stack empty, a sink waits for the main phase as an instant
cast does under `WaitForMain`: a land tapped there stays tapped through
both main phases, and an exile priced above `InstantThreshold` (the Sash
at an opposing creature card is +1.60) would otherwise spend the turn's
mana before its spells were on offer. A sink that grows an attacker
before combat is not preferred to a cast for that, and one priced above
`InstantThreshold` in a combat step can still spend mana a postcombat
cast wanted.

**A sink worth more goes before an X spell** (#8532, `SinkBeforeXSpell`,
`sink_before_x.go`). Sink-last has the sink spend what the casts leave, and
an X spell leaves nothing: it is offered at its largest X. In the bot's own
turn, when the window's take is a cast with X of 1 or more, priced below
the best sink, and paying it would leave that sink unpayable, the take
waits and the sink goes. The X spell is offered again for the X that's
left. In data114, Stonecoil Serpent for X=8 (+15.16) had taken the seven
sources of Bristly Bill's doubling (+55.10), and Aggressive Biomancy for
X=5 (+6.40) those of Deepfathom Skulker's unblockable (+27.10). A cast with
no X is unchanged.

**A sink priced at a kill is not taken last** (#7848, `KillSinkFirst`,
`kill_sink.go`, judged59). #4559's premise is a sink worth little per
activation. A one-shot steal or unblockable priced at a kill is not that.
Thassa, God of the Sea's `{1}{U}` unblockable on a 12/12 Hakbal, facing a
seat at 12 with three blockers, was priced +50.00. It lost to a Genesis
Hydra at +5.01 that spent all six lands, and in 32 judged59 games Thassa's
row was never activated. Captivating Crew's `{3}{R}` steal (25 to 80)
waited twelve times behind a Swamp, an Arcane Signet or a Harrow. A sink
priced at `LethalBonus` or more is now in `best`, so a plan of casts must
beat it, and it is the window's `take` when it is its best move. The stack
and upkeep waits above still hold it. `heuristic-without:KillSinkFirst` turns it off;
`BaselineConfig` leaves it off.

**A mana sink waits for the stack** (#6692, `SinkWaitsForStack`,
`sink_stack.go`). With anything on the stack the sorcery-speed casts that
would have outbid a sink are not on offer, so "taken only when nothing else
clears the bar" took it in their place: Mirror Entity's `{X}` fired with the
bot's own Wild Slash on the stack and spent the lands its turn plan had kept
for Loxodon Warhammer and Boros Charm, and in the bot's draw step an
opponent's Smothering Tithe trigger on the stack let it spend the main
phase's mana (the `WaitForMain` hold above needs an empty stack). Priority
comes back once the item resolves (CR 117.3b), with the same sink on offer.
So an untargeted sink waits while the stack is not empty, with the reason
`wait for the stack to resolve: <move>`, unless an opponent's item there
threatens one of the bot's permanents (`threatsTo`), when it may be an
answer. A targeted sink (a graveyard exile) is unchanged. `BaselineConfig()`
turns it off; `heuristic-sinkonstack` seats today's heuristic without it.

**An activation waits for the same ability on the bot's own stack** (#7587,
`AnswerWaitsForOwnCopy`, `answer_own_stack.go`). With its own Wickerbough
Elder on the stack, the bot paid Steelbane Hydra's {2}{G} and a +1/+1
counter to destroy Garruk's Uprising, which the Elder does for {G} once it
resolves. A targeted activation now waits, with the reason above, while
every stack item is the bot's own and one is a permanent spell with an
activated row whose text after the cost is the same. The costs are not
compared here: the next window has both rows on offer and prices them, the
first one included if the spell was countered. An activation's price reads
what its cost takes (the Hydra's counter) but not its mana, so two rows that
differ only in mana still tie, and the one listed first is taken.
`BaselineConfig()` turns it off, `heuristic-without:AnswerWaitsForOwnCopy`
in the arena. [Measurement](../bot-measurements/7587-an-answer-waits-for-its-cheaper-copy.md).

With `Config.SinkWaitsOnOwnStack` (#7584, judged50, `sink_own_stack.go`)
a targeted sink waits too while every item on the stack is the bot's own,
since there is nothing there for it to answer. Before, with its own
Temple of Malady's scry trigger on the stack, the bot paid all 7 mana for
Ishkanah, Grafwidow's `{6}{B}` "target opponent loses 1 life for each
Spider you control" with one Spider, and Grist, Cultivate and Deluge of
Doom, offered again once the scry resolved, went uncast
(`judged-67550432-1270-s1`). `BaselineConfig()` turns it off, as does
`heuristic-without:SinkWaitsOnOwnStack`.

**A mana sink leaves a held card's mana** (#6770, `SinkKeepsHeldMana`,
`sink_hold.go`). A card held for a later window (instant removal held for
an opponent's turn, a draw held for the end step before the bot's turn, a
held flash creature) passes the window on purpose, so "taken only when
nothing else clears the bar" spent its mana: Suspended Sentence was held
through main phase 2, then Theater of Horrors' ping took its four mana in
the next opponent's beginning of combat (seed 50406). The sink now waits
when the mana left after paying it no longer casts a held card that the
same mana pays now. The end step before the bot's turn is exempt, as
everything untaps next. `BaselineConfig()` turns it off;
`heuristic-sinkspendsheld` seats today's heuristic without it.

**Held-up mana is charged for a row's cost, and kept from instant-speed
spends** (#7083 `HoldUpChargesRows`, #7084 `InstantKeepsHeldMana`,
`held_spend.go`). holdUp's check that the window's line leaves a held
shield's mana open read an activation whose move carries no stamped cost
(a Class level, Lion Sash's {W}) as free, so a "mana sink last" tapped the
lands held for Riot Control and Teferi's Protection, and both seats died
holding the shield (54001 A, 55202 B). The line now charges such an
activation its row's mana, and outside the bot's own main phase the sink
guard above also keeps a held shield's or counterspell's mana when the
sink is worth less than the hold. With `InstantKeepsHeldMana`, at instant
speed a cast or activation that would leave held instant removal
uncastable waits unless it is worth more than half the removal (Abrade
at a Bident with Terminate's only red source, 54406 A), and an opponent's
"pay {N}?" tax on its own turn is declined on the same terms against the
removal the bot's last window held (Smothering Tithe with Infernal Grasp
held, 55302 A). `BaselineConfig()` turns both off;
`heuristic-freerowsinks` and `heuristic-instantspendsheld` seat today's
heuristic without one.

**What can be activated later leaves a held answer's mana** (#6770
`LaterActivationsKeepAnswer`, `later_answer.go`). In the bot's own main
phase the turn plan's hold must win by `PassThreshold`, so a counterspell's
never outbid even a flat +0.50 activation. An instant-speed mana sink (on offer
again in the end step before the bot's turn) now waits when its mana leaves
a payable counterspell or shield uncastable and the hold is worth more. An
equip after combat (on offer again next turn) waits when the hold is worth
more than half the equip. `BaselineConfig()` turns it off.
`LaterCardFlowKeepsAnswer` reads a tapped surveil, scry or draw (Tocasia's Dig
Site, Castle Vantress), which is no mana sink, the same way.

**A held X draw keeps its X** (#6770 `InstantKeepsHeldX`,
`held_xdraw.go`). `InstantKeepsHeldMana` leaves a held draw out, because
the end step still casts it. An X draw is different: mana spent before
that end step is cards Pull from Tomorrow no longer draws, and the mana
is gone at the bot's untap. Curated 150000, game `2375e93c`, seat 0,
round 9: simic-ramp held Pull for X=9 (+7.20) through an opponent's main
phase, cast Return of the Wildspeaker's pump mode there (+1.80, over one
tapped Wurmcoil Engine), and drew 3 in the end step. Now, outside the
bot's own main phase and the end step before its turn, a cast,
activation or mana sink that leaves the held draw a smaller X waits when
the draw's price falls by more than the spend is worth. Both X values
come from the bot's own mana model. A counterspell at a wipe still goes.
`judged-2375e93c-1835-s0` is the window. `BaselineConfig()` turns it off;
`heuristic-instantshrinksx` seats today's heuristic without it.

**An activation leaves a held answer's mana** (#6770
`ActivationsKeepAnswer`, `activation_answer.go`). Outside the bot's own
main phase a counterspell's or shield's mana was kept from a mana sink and
held removal's from every move, so an activation above `InstantThreshold`
was never weighed against a counterspell: Phyrexian Reclamation at +4.61,
twice in one opponent's main phase, left Counterpoint dead for the next
opponent's turn. An activation whose mana leaves a counterspell or shield
uncastable that is payable now waits when the hold (holdUp's value times
its chance) is worth more than it (a mana sink stays with the guard
above). It also waits, whatever its price, when
the end step before the bot's turn makes the same activation: an
instant-speed row that only scries, surveils or draws, or returns a card
from the bot's own graveyard to its hand, for mana, taps and life. The mana
does not come back before the bot's untap step, so that wait costs
nothing. In the bot's own main phase holdUp still does the weighing, and
only the second kind waits, when it would spend the last of the mana with
no land drop left. Nothing waits in the end step before the bot's turn, or
for an answer that stays payable. `BaselineConfig()` turns it off;
`heuristic-without:ActivationsKeepAnswer` seats today's heuristic without it.

**A clamped creature is not charged for what it doesn't lose** (#7243
`ClampKeepsEquipment`, `clamp_equipment.go`, and `ClampDropsTemporary`,
`clamp_loss.go`). Skullclamp's equip onto a creature it kills is two cards
less what the creature is worth. That worth now leaves out what its own
Equipment grants it (the Boots stay on the battlefield) and any keyword it
has only until end of turn: Localized Destruction left a 1/1 Human token
indestructible, which added 2.20 and priced the clamp at −1.25 (56603 A).
The engine names those keywords in `CardView.temporary_keywords`
(`game.TemporaryKeywordsForEffect`). `BaselineConfig()` turns both off;
`heuristic-clampequipped` and `heuristic-clamptempkept` seat today's
heuristic without one.

**Skullclamp's draws are taken** (#7146, `clamp_loss.go`). Three rules on
top of `PriceClampDraws` and `ClampKillsFirst`:

- `ClampReplacementLoss`: a creature the clamp kills costs at most what the
  same body costs to have again, a card (`Weights.Hand`) and
  `PermanentPerMana` for each mana, plus its ability rows. The old price was
  the whole body and a card on top, so a 1/1 flier for {U} was worth more
  than two cards. An "Enters with ..." row is spent and not charged. A mana
  creature costs `ManaSource` more while the bot makes four mana or less and
  holds a card it can't cast. A token's body is charged as before.
- `CreditClampDeaths`: a creature that already wears a clamp draws as the bot
  sacrifices it, so giving it up costs that much less. (A block's credit is
  `BlockReadsClampDeaths`, #7140.) After combat the clamp also moves (+0.35,
  over a pass and under any cast) onto the cheapest creature when a trigger
  of the bot's own "may sacrifice a permanent" (Spirit-Sister's Call).
- `ImpulseNeedsMana` (`impulse.go`): an impulse that leaves the bot no mana
  is worth a land's chance (0.4) of a card, not a card, so Professional
  Face-Breaker no longer eats the last Treasure that would pay for an equip.

`BaselineConfig()` turns all four off; `heuristic-clampwholeloss`,
`heuristic-clampdeathsfree` and `heuristic-impulsenomana` seat today's
heuristic without one.

**A second clamp's kill draws for both clamps** (#8007
`ClampCountsHostDraws`, `clamp_host_draws.go`). A killing equip is priced by
the equipping clamp's draws plus those of every other clamp the bot already
has on that host, since each one's "whenever equipped creature dies" trigger
fires on the same death. judged66's 6666103 round 14: two Skullclamps, one
on Ukkima, Stalking Shadow (3/1), and a hand of five lands at 8 life. The
second clamp onto Ukkima draws four, but was priced as two at −0.40, and the
bot clamped a creature it did not kill. `BaselineConfig()` turns it off;
`heuristic-without:ClampCountsHostDraws` seats today's heuristic without it.
[Measurement](../bot-measurements/8007-a-second-clamp-draws-for-both.md).

**A token the clamp kills costs a one-mana card at most** (#7364
`ClampCapsTokens`, `clamp_loss.go`). `ClampReplacementLoss` caps a card, but
a token has no card to cast again, so its whole body was charged, and flying
made a 1/1 Thopter 2.95 against the clamp's two cards at 2.40. The bot left
six Thopters unclamped and re-equipped the clamp onto Wurmcoil Engine, its
own host, about 20 times (judged35, `judged-8ed14473-2798-s2`). A token is
now charged no more than a one-mana creature card: `Weights.Hand` plus one
`PermanentPerMana` (1.70). `BaselineConfig()` turns it off;
`heuristic-clamptokenbody` seats today's heuristic without it.

**Which creature a clamp goes on, kills, or is given up for** (#7619,
`clamp_host.go`). A clamp is an Equipment that lowers its host's toughness
and draws when the host dies. Five switches:

- `ClampHostByGain`: an equip onto a creature the clamp doesn't kill. It
  always ranks under a killing equip that clears the bar; the old cap was
  compared with `ActivateBase` alone, so Trostani at +0.90 beat a Human token
  at +0.70. Otherwise the equip is worth what it adds: this turn's attack
  with the grant (a quarter more for a commander, whose damage counts twice),
  and a chance of the draw by how little toughness the host has left, less
  half the host's worth when the point of power puts it in range of a sweep an
  opposing planeswalker can pay for (Satya under Elspeth, Sun's Champion). A
  move between two of the bot's creatures is worth only the new host's gain
  over the old one's. One unblocked damage is +0.30, under a Clue's card. With
  no attack to add to, only a host left with one toughness, or any host while
  the bot has a sacrifice outlet, is worth the mana, at +0.35; for the rest
  the equip is below passing. So is one that spends the mana that pays for an
  instant in hand, unless the pump is lethal.
- `ClampDropsSpentRows` (`clamp_loss.go`): a trigger the creature has used
  isn't charged. The row carries `spent` (`ability_rows[i].spent`) when it
  triggers only as its object is cast, enters or is turned face up and that
  object is on the battlefield. Part of the card's mana paid for that trigger,
  so the body is capped as a token's is (1.70). Cloud of Faeries went from
  −0.40 to +0.70 for the clamp. Nothing changes while the bot holds or
  controls a card that declares it flickers its own permanents.
- `ClampFodderReturns`: an X/1 that returns itself to the battlefield
  (undying, persist, or a triggered row that declares `returns_source`, as
  Bloodghast's does) costs half its body, and its rows cost nothing.
- `ClampKeepsUseful`: an X/1 whose block keeps an opponent's next swing from
  killing the bot is charged `CrackBackDeath`, with the blockers' lifelink
  counted (CR 510.2, CR 120.3f). Of two equal bodies the one that makes mana
  is killed last.
- `SacrificeReadsClamps`: a creature given up to pay a cost draws for the
  clamp it wears, and the clamp itself is worth its next kill's cards while
  the bot has a creature for it. Deadly Dispute no longer takes Skullclamp
  over the Delighted Halfling wearing it.

A sixth switch, `ClampBodyBySize` (#7146, `clamp_loss.go`): the mana part of
`ClampReplacementLoss`'s cap is at most the creature's power, and at least 1.
Cloud of Faeries' second mana bought a trigger that is spent, and a 1/1 is what
one mana buys, so the clamp takes its two cards even where the view doesn't say
`spent` ([measurement](../bot-measurements/7146-a-clamp-charges-a-body-by-its-size.md)).

Four of the suite's windows were frozen before the rows said `spent` or
`returns_source`. `TestClampPositions7619Stamped` answers them with the rows a
live view carries, and `ClampBodyBySize` answers the two Cloud of Faeries
windows as frozen.

`BaselineConfig()` turns all six off; `heuristic-without:<Switch>` seats
today's heuristic without one.

**Myr Battlesphere taps its Myr** (#7365 `PriceTapXHits`, `tap_x_hit.go`).
Its attack trigger asks "tap X untapped Myr you control" as a `choose_cards`
whose rows declare nothing, so every answer was the flat 0.50 and the first,
"choose nothing", won (`judged-6eddd497-3018-s0`). Each named permanent is
now two points of `DamageToOpponent` (the X damage and the +X/+0) less what
tapping it costs (`tapCreatureCost`). Battle Myrsphere asks the same question
of its battles. `BaselineConfig()` turns it off; `heuristic-tapxflat` seats
today's heuristic without it.

**A pick is priced by where the card goes** (#7147, `library_pick.go`).
Four picks used `cardValue`, a card's worth as a board piece:

- `LibraryPicksByHand`: a library look whose prompt puts the card into the
  bot's hand (Dragonlord Ojutai, Dig Through Time, Professor Onyx) prices it
  as a card in hand (`nonlandKeepValue`). An instant the bot can cast is
  worth at least a card (`Weights.Hand`), and one it can't cast yet is
  discounted once while it is at most two mana short (counting the lands in
  hand). Past that, `LookPickFarDiscount` (#7623) takes `DistanceDiscount`
  again for each mana, so Professor Onyx's +1 at four lands no longer takes
  an 11-mana Worldspine Wurm over a castable Nightmare Shepherd (bot48, seed
  7880005). A land or a plain mana rock is a
  spare (0.30 a mana) with seven sources, with two lands in hand, or with one
  land in hand and five sources.
- `PriceGraveyardSearch`: a search into the bot's graveyard (Entomb, Buried
  Alive) prices what the card does there. A reanimation spell cast from the
  graveyard itself (`CardView.casts_from_graveyard`: Dread Return) is worth
  half the best creature already there. A creature is worth what it adds over
  that one, a quarter of it with no reanimation to hand. A land is worth
  nothing.
- `SearchBounceLand`: a land that returns a land as it enters, searched onto
  the battlefield with a land drop open and no land in hand, earns one more
  `ManaSource`: the returned land is that drop.
- `ManifestKeepsCreature`: a creature card manifested from hand keeps half
  its keep value, since it can be turned face up for its mana cost
  (CR 701.40b).

`BaselineConfig()` turns all four off; `heuristic-librarypickflat`,
`heuristic-entombbest`, `heuristic-bouncelandflat` and
`heuristic-manifestdiscards` seat today's heuristic without one.

**A card searched into the graveyard is priced by its graveyard plans**
(#7566, `GraveyardPickByUse`, `graveyard_pick.go`). It replaces
`PriceGraveyardSearch`'s price, which it needs. A heuristic seat on the Syr
Konrad deck cast Entomb and took a five-mana sorcery: with a bigger body
already in the graveyard every creature priced at nothing over it, tied the
sorcery, and the first card listed won. Each candidate is now priced, in
order, as:

- a reanimation target: `CreatureValue` over the best creature already there,
  plus a quarter of the rest (a backup target), times how soon it can return.
  A reanimation spell in hand, a castable one in the graveyard or a
  reanimating row on the bot's battlefield is ready (all of it); one the
  search's own candidates show in the library, or a reanimating commander in
  the command zone, is soon (half); none is later (a quarter). Living Death
  (`returns_graveyard_creatures`) counts as reanimation;
- a card that works from there: `casts_from_graveyard` or
  `graveyard_uses` (unearth, embalm, eternalize, scavenge, a self-return
  trigger, dredge) keeps half its worth, and a reanimation spell cast from
  there half the best creature there, as before. A creature takes the better
  of this and its reanimation price;
- plus, for a creature card, each `death_payoff_creature_cards` row on the
  bot's battlefield (Syr Konrad): its damage to each opponent at
  `DamageToOpponent`;
- anything else is worth nothing.

It covers every search whose prompt puts the card into the bot's graveyard:
Entomb, Buried Alive (all three picks), Final Parting's second search,
Unmarked Grave, Vile Entomber, Corpse Connoisseur. Entomber Exarch has no such
pick (its modes return a creature card and make a discard), and Intuition is
not in the catalog. Threshold and delirium are not read: no card declares
either. `BaselineConfig` turns it off, and `heuristic-entombhand` seats
today's heuristic without it.

**A reanimation target is priced as its reanimation will price it**
(#8158, `GraveyardPickReturnedWorth`, `graveyard_pick_worth.go`). The
creature's worth above was its body (`CreatureValue`), but the reanimation
that returns it prices the same card with `returnedPermanentValue`: its
enters effect, its drain, its engine and its landing ability. So Vile
Entomber, shown the whole library (#8154), ranked Ghalta over Gray Merchant
with Exhume in hand, and Gray Merchant's devotion drain (33.42 against a body
of 3.80 in that window) was only paid for once it was back. Both the candidate and the best creature
already in the graveyard are now read that way, through a worth function on
`graveyardPlan`, in a search and in a look that bins the rest. A static
ability is still priced at the body (Elesh Norn's −2/−2), as it is on a
reanimation. Off is `heuristic-without:GraveyardPickReturnedWorth`.

**An escape keeps the creature cards it can bring back**
(#7899, `FuelKeepsReanimationTargets`, `reanimation_fuel.go`). `fuelValue`
priced every graveyard card the bot can't cast from there at `FuelIdle`, so
Woe Strider's escape offers tied, and the first listed exiled Butcher of
Malakir beside a spent Altar's Reap. A creature card in the bot's own
graveyard now costs a quarter of its `CreatureValue`, times the share
`GraveyardPickByUse`'s plan (`graveyardPlanFor`) gives a return (ready,
soon or later), on top of `FuelIdle`. The enumerator orders escape, delve and
exile-N payments by the same price, so the sets it offers first spend the
cards that do nothing there. `BaselineConfig()` turns it off.
**A look that bins the rest prices the bin** (#7643's audit, `LookBinsByUse`,
`look_bin.go`). A look that puts the cards it names into the hand and the rest
into the graveyard (Forbidden Alchemy, Professor Onyx's +1, Taigam, Waker of
Waves) adds the price above for every card it leaves. With Reanimate in hand
it bins the Griselbrand it can't cast and keeps the card it can. **A card
that leaves at once is worth nothing there** (`GraveyardLeaversWorthless`):
an option with `leaves_graveyard` (Worldspine Wurm, Kozilek) is no
reanimation target and no graveyard use, in a search or a look; only a
creature-card payoff (Syr Konrad) still counts.

**Whip of Erebos (#7901, `PriceReanimatingEngines`, `reanimate_engine.go`).**
Its "{2}{B}{B}, {T}: Return target creature card from your graveyard to the
battlefield. It gains haste. Exile it at the beginning of the next end step…"
declared no purpose, and a cast reads none of a permanent's activated rows, so
Whip was a four-mana enchantment that does nothing: +1.70 on all 13 offers in
bot66's games, never cast. The row now declares
`TargetPurpose.ReanimatesForTurn` (`reanimates_for_turn` beside `reanimates`,
`effects.ReanimatesForTurn`), so `rowsReanimate` above counts a Whip on the
battlefield, and a static row's keyword grants ride the wire on the card in
hand (`ability_rows[i].grants_keywords`, `AbilityRow.GrantsKeywords`). With
the switch, the activation's pick is priced as unearth is
(`graveyard_return.go`): the attack its haste makes this turn, its enters
effect and enters removal, not the permanent it keeps. The cast of a
permanent with a declared reanimating activated row adds
`reanimateEngineShare` (half) of the best creature card in the bot's
graveyard, and a static keyword grant adds each keyword's table value for
each of the bot's creatures without it. `BaselineConfig()` turns it off;
`heuristic-without:PriceReanimatingEngines` seats today's heuristic without
it. Measured in
[7901-whip-of-erebos.md](../bot-measurements/7901-whip-of-erebos.md).

**A tutor's pick reads what the board needs** (#7411, `TutorReadsBoard`,
`tutor_board.go`). A search or a look still starts from the price above,
then four corrections apply. Removal (an instant or sorcery that declares
`remove`) with nothing to hit keeps 0.3 of its price: no live opponent
controls a permanent of the class its `target_mode` names. A library card
carries no `legal_targets`, so a narrower filter is read as the wider class.
A mana dork (power 2 or less) or a plain rock keeps 0.25 once the bot has
mana to spare, by the test above. Removal that returns a body to the
removed permanent's controller (Rapid Hybridization's 3/3) gives back that
body's price, at most half its own. An X drain that kills a seat at the
bot's mana sources, plus what its cast payoffs deal (Y'shtola's 2), earns
half of `LethalBonus` per seat. So Diabolic Tutor takes Exsanguinate over
Utter End against empty boards. `heuristic-tutorflat` seats today's
heuristic without it.

**A tutored wipe counts the seats its deaths kill** (#6610,
`TutorSeesWipeKills`, `tutor_wipe_kill.go`). A declared sweep named out of
a library earns the same half of `LethalBonus` for each live opponent the
bot's own death drains then kill. The deaths and drains are the ones
[a cast wipe is charged for](6712-a-wipe-that-sets-off-the-opponents-death-drains.md)
when the drains are an opponent's, read for the bot's side. It earns
nothing unless the bot can pay the card's printed cost with the mana open
now, in its own main phase, or with next turn's. A creature an opponent
can save for free is not counted, nor is a seat whose own drains gain it
life, nor a wipe whose deaths would kill the bot. So with Syr Konrad, the
Grim and eight other creatures out, Demonic Tutor takes Damnation over
Wurmcoil Engine against a seat on 7. Only the pick changes: the cast is
priced by what the sweep removes, as before. `heuristic-tutorwipeblind`
seats today's heuristic without it.

**A looked-at card says what it does** (#7411, `ReadLookPurposes`,
`look_purposes.go`). A library search's options carried `purpose`; those of
a look (Dragonlord Ojutai's pick into hand, a hideaway) carried neither
`purpose` nor `ability_rows`, so the corrections above and the hideaway's
sweep price never applied there: Rapid Hybridization and Swords to
Plowshares both read as a blank one-mana instant. The server now stamps
both fields on those options ([protocol.md](../protocol.md)), and the bot reads
them as it reads a hand card's. So Ojutai takes Swords to Plowshares, and
Evercoat Ursine no longer hides a wipe that would exile the bot's own wide
board. `heuristic-lookpurposeflat` seats today's heuristic without it.

**A looked-at removal is worth what it would remove** (#7147,
`LookWantsAnswer`, `look_answer.go`). A look into hand priced an instant or
sorcery by its mana value and a creature by its body, so Dragonlord Ojutai
took Welcoming Vampire over Stroke of Midnight with only counterspells in
hand. The server now also stamps `legal_targets` on a look's options. A
removal spell the bot can cast next turn is worth at least its best opposing
target there (`cardTargetValue` times `RemovalConfidence`), less what it
gives back, and an instant one card more (`Weights.Hand`). It is not raised
for a permanent a removal spell in hand already answers, for damage short of
its toughness, for an indestructible one it would destroy, or when the
removal doesn't last (a flicker, a threaten). `BaselineConfig()` turns it
off; `heuristic-without:LookWantsAnswer` seats today's heuristic without it.

**Removal and life gain are credited with the lethal combat they stop**
(#7089 `CreditAttackerRemoval`, #7087 `DrawSavesFromLethal`,
`attacker_save.go`). Removal at an attacker was priced by the attacker's
body alone, so at 4 life with an unblocked 5/5 Demon token coming the bot
passed with Rapid Hybridization in hand and died (55705 B). Once blocks
are known (an opponent's declare blockers step, or its declare attackers
step when the bot has no untapped creature), a pick that destroys,
exiles, bounces or phases out an attacker, or deals it lethal damage, is
credited `shieldLethalSave`, the prevention spell's credit
(`combatDamageSave`), when the combat damage coming at the bot kills it
(by life or one commander's damage) and without that attacker no longer
does. The catalog now declares a spell's X life gain
(`Purpose.GainLifeX`, `gain_life_x`: Sphinx's Revelation, Overrule), and a
draw instant held for the end step is released and given the same credit
when its life gain at the offered X keeps the bot alive through that
damage: current0 had died at 1 life holding Revelation for 3 against a 3/3
(52014 A). `BaselineConfig()` turns both off; `heuristic-noattackersave`
and `heuristic-nolifesave` seat today's heuristic without one.
The owner's call on #7089 (2026-12-22) kept the declare attackers step
unread while one of the bot's untapped creatures could still block: it
blocks first and keeps the card.

**Amended 2026-12-30 (#10348, owner decision): a big hit counts before
blocks** (`AttackerRemovalBigHit`, `attacker_big_hit.go`). In seed
15840000 (judged158's table F4, round 12) the bot on 18, with Ulalek
(2/5) untapped, cast Beast Within at an attacking Experiment Twelve and
took 15 trample from Worldspine Wurm, whose kill was priced below zero
(its three 5/5 death tokens); a 6-counter Walking Ballista pinged the
rest. Now, in an opponent's declare attackers step with a blocker at
home, removal at an attacker is credited with the combat damage it stops
when that damage is lethal or at least 40% of the bot's life (the share
of #10137's Shredder chump, `BlockHalverChumpShare`). The damage is read
after the bot's best blocks (each untapped creature blocks the attacker
it stops the most from, one blocker each, none on a menace attacker).
A kill that turns lethal damage into damage the bot survives gets
`shieldLethalSave` plus the life it keeps on the evaluation's curve
(`Weights.LifeCostValue`); a big hit short of lethal gets the curve's
price alone; one the bot dies to either way gets nothing. Lethal counts
the opponents' ping reach on the board (`opponentPingReach`: a
Ballista's counters). Smaller hits keep #7089's rule.
`heuristic-without:AttackerRemovalBigHit` seats today's heuristic
without it.
With `LifeSaveReadsStack` (#7087, `stack_life_save.go`) the loss that
life gain must outlive also counts what opponents' items on the stack
declare at the bot: a targeted entry's damage or life loss at its X, and
a spell's damage or life loss to each opponent. Revelation cast in
response resolves first, so at 4 life under a Lava Axe it is cast, not
held for the end step. `heuristic-nostacklifesave` seats today's
heuristic without it.

**A special action pays for the mana it takes from a held answer** (#7115,
`HoldUpChargesSpecials`, `hold_specials.go`). `holdUp` weighed casts and
activations against an instant held for the opponents' turns, but a CR 116.2
special action carries no stamped cost, so it was never charged: with Pongify
held at +6.52 the bot foretold Lifestream's Blessing for +1.00 with its only
blue source (54402 B). The action's cost is now read off the card's
special-action row (its charged cost, else the printed one, with the announced
X), in the line before the opponents' turns and at instant speed. With mana
for both, or nothing held, it is taken as before. `BaselineConfig()` turns it
off; `heuristic-freespecials` seats today's heuristic without it.

**A shield is held against commander damage, and a flash creature can be
one** (#7116, `HoldCommanderShields`, `commander_shield.go`). The lethal
attack a shield is held for was read by life alone, and only instants were
held: at 17 life with 14 commander damage from an unblockable Morska the bot
tapped out for Endbringer with Selfless Squire in hand and died (54206 A). An
opposing commander whose next hit reaches lethal commander damage and that the
bot's untapped creatures cannot stop is now a lethal attack too, and a flash
permanent that declares `shields_controller` (`Purpose.ShieldsController`:
Selfless Squire, Haze Frog, Herald of Eternal Dawn, Hyperion) is held for it,
released and credited `shieldLethalSave` once the combat damage coming at the
bot kills it. A flash creature that only declares `prevent` is not held: most
of them save another creature or prevent a few points. `BaselineConfig()`
turns it off; `heuristic-shieldlifeonly` seats today's heuristic without it.

**An optional self-mill keeps the library's floor** (#7175,
`MillsKeepLibrary`, `self_mill.go`). A "you may mill" confirm was answered
"take the offer" and a row whose effect mills its controller was a mana sink
at any library: dsc-death-toll milled itself out with Cemetery Tampering and
Skola Grovedancer and lost to an empty draw at 31 life (154201). The prompt
now carries `accept_mills` (`MayChoice.Mills`, `PendingChoice.AcceptMills`)
and the row declares `self_mills` (`Purpose.SelfMills`: Skola Grovedancer,
Morgue Thrull, Molt Tender, Waterlogged Hulk, Wand of Vertebrae, Skull
Prophet, Excavated Wall). Either is declined when it would leave the library
under the floor a mill cost keeps (`libraryFloorOr`, as `mill_cost.go` does).
`BaselineConfig()` turns it off; `heuristic-millsfree` seats today's
heuristic without it.

**A declared row's life is only a cost** (#7117, `DeclaredRowsPayLife`,
`declared_life.go`). `LifePayoff` (0.35 a point) stands in for a payoff the
bot cannot read, and was added to a declared one as well, so Staff of
Compleation's "{T}, Pay 4 life: Draw a card" was +2.12 at any life above
`DangerLife`; two seats paid 8 life for two cards and died short of it
(54503 A, 54508 A). A row whose own purpose is priced keeps its payoff and is
charged the life alone, at the life total the strongest opponent's attack
would leave (`attackReach`, the reach the shield hold reads), so four life at
24 facing 30 power is refused and at 37 facing nothing is paid.
`BaselineConfig()` turns it off; `heuristic-lifeproxystack` seats today's
heuristic without it.

**A graveyard card coming to the bot's hand is worth that card** (#7071,
`PriceGraveyardToHand`, `graveyard_to_hand.go`). A graveyard card an opponent
owns was priced at the flat `OwnPermanentTarget` whatever the clause did, so
Bind to Secrecy's conjure chose among an opponent's creature cards at one
price. The catalog declares the clause
(`TargetPurpose.ToHand`, `to_hand` on the wire), and the pick is priced at
`cardValue`, as a card of the bot's own is. Nantuko Slicer's kicked clause
cannot declare it: its trigger builds its targets as it triggers
(`TargetsFrom`), where no target purpose can be checked. `BaselineConfig()` turns it off.

**A Dire Fleet Daredevil waits for the mana for its spell** (#7322,
`CastPickNeedsMana`, `cast_pick.go`). The Daredevil exiles an instant or
sorcery card from an opponent's graveyard and lets the bot cast it this turn
only; a card not cast stays in exile. On OTC 390018's turn 12 the bot cast
Cazur first and the Daredevil with its last two lands, so the spell it
exiled was stranded and the Daredevil was a 2/1. The rule reads the clause
#6699 declares (`casts_this_turn`). The cast is declined while the best
instant or sorcery in an opponent's graveyard that a turn of the bot's whole
mana could pay for after the Daredevil (untapped and tapped sources) is not
payable with what is left after it now; mana of any type pays, so the count
of units left, untapped Treasures included, is the test. Best is the price #6699 gives the trigger's pick
(`castFromGraveyardValue`), so a counterspell holds nothing back, and
neither does a spell out of reach on any such turn: the Daredevil is then
cast as the body it is. This prices only the cast; the pick is still
`PriceReturnedCards`'. A spell is read at its printed cost, since the view
does not price a graveyard card's own modifier, so Blasphemous Act counts as
nine mana whatever the board. `BaselineConfig()` turns it off;
`heuristic-strandpick` seats today's heuristic without it.

**So is a rider row's, and a Harmful row's** (#7187, `RiderRowsPayLife`,
`declared_life.go`). Once the Staff's draw was charged its life, its two
other rows still earned the proxy and outbid it: "{T}, Pay 3 life:
Proliferate." with no counter on the table at +1.19, and "{T}, Pay 1 life:
Destroy target permanent you own." at its own Forest at +1.13 (54404 B, turns
3 and 4). The catalog declares the first as a `proliferate` rider and the
second's clause `Harmful`. A row whose only declared payoff is a rider is
charged its life and is worth the rider alone, without `ActivateBase`; a row
that picks through a Harmful clause is charged its life too. Needs
`DeclaredRowsPayLife` and `PriceRiders`. `BaselineConfig()` turns it off;
`heuristic-riderlifeproxy` seats today's heuristic without it.

**Life the bot can't gain is worth nothing** (#7626, `ReadLifeGainLock`,
`gain_lock.go`). While the bot's seat has `cant_gain_life`, a token whose every
ability sacrifices it and declares `life_gain` alone (a Food) costs 0.15 to
give up, not its board value, and is not eaten: Trading Post, whose draw
row now declares its card, turns the Food into one.

**A held card's fuel price reads its alternative costs** (#7204,
`FuelReadsAltCosts`, `fuel.go`). A card in hand that a cost would spend (a
pitch, a discard) was priced by `resolvedValue` of its own purpose, so
Cyclonic Rift counted as its single-target bounce and Force of Negation
exiled it over a Divination (170015 A, turn 5). It is now priced at the best
of its own purpose and each alternative cost's declared purpose, the
overload's one-sided bounce sweep for the Rift. `BaselineConfig()` turns it
off; `heuristic-fuelprintedonly` seats today's heuristic without it.

**A counter reads an engine's yield** (#7204, `CounterReadsYield`,
`counter_threat.go`, [ADR 0243](../decisions/0243-what-an-opponents-draw-pays.md)).
A counter was priced by the board value of the permanent at stake, so a
Doom Blade at the bot's Consecrated Sphinx took a 4/6 flier, under the bar
of a pitched Force of Negation. It now adds what the permanent's declared
firing rows will yield its controller, the removal price's own number
(`yieldFor` in `opposing_yield.go`): for the bot's permanent a spell is
aimed at, and for the permanent an opponent is casting. The Sphinx declares
`{fires: opponent_draw, draws: 2}`; Ob Nixilis, the Hate-Twisted and
Razorkin Needlehead declare their `drawer_loses_life: 1`.
`BaselineConfig()` turns it off; `heuristic-counterbodyonly` seats today's
heuristic without it.

**A counter reads the life a spell takes** (#8141, `CounterPricesLifeLoss`,
`counter_life_loss.go`). A spell with no sweep and no target of the bot's
was priced at half `SpellPerMana` a mana of its mana value, so Force of
Negation was held under an Exsanguinate for 14 at 8 life (seed 10702002,
bot107) and the bot lost to it. The counter now adds the life the spell
declares the bot loses, read as `stackLossAtMe` reads it one item at a time
(`itemLossAtMe`): damage or life loss to each opponent, or at the bot, at
the item's X. The loss is priced on the `lifeLossCost` curve, with
`CrackBackDeath` added when it kills the bot, and a counter at such a spell
is never kept. `BaselineConfig()` turns it off;
`heuristic-without:CounterPricesLifeLoss` seats today's heuristic without it.

**A Food feeds a life-gain payoff** (#7080, `FoodFeedsLifePayoffs`,
`food_life.go`). A Food's "{2}, {T}, Sacrifice this artifact: You gain 3
life" declares `life_gain: 3` (owner decision, 2026-12-23), on the token, on
the Food cards with that row and on the row Gourmand's Talent grants. Each
Food the bot controls counts as one life-gain event, at most one a turn over
`engineTurns`, in the price of a level or a permanent that pays off life gain
(Gourmand's Talent's levels 2 and 3, Sanguine Bond). Eating a Food adds what
one such event pays the bot now to `ActivateBase`. When the only payoff
fires once a turn and has fired this turn, or belongs to a level the bot's
Class has yet to gain, the Food is kept for it, unless the bot is at
`DangerLife` or below or the Food is dying anyway. A Food with nothing to feed keeps the flat price. An artifact card made a Food by
another permanent is not counted: eating it gives up its own job (#7079).
`BaselineConfig()` turns it off; `heuristic-foodlifeblind` seats today's
heuristic without it.

**A +1/+1 counter pick its trigger summary names** (#7314,
`CounterPickReadsSummary`, `counter_picks.go`). #7098's undeclared counter
pick reads "put … +1/+1 counter … on target creature". Heliod, Sun-Crowned's
prompt carries its trigger summary, "heliod, sun-crowned — a +1/+1 counter on
target creature or enchantment", which has no "put", so every own permanent
kept the flat `OwnPermanentTarget` and the first offer won: Heliod took its
own counter at devotion 3, while it was not a creature, over Adeline
(#3615's judged31). The summary form ("— … +1/+1 counter … on target
creature") is now read too, so the pick is priced by what the counter adds,
and a non-creature permanent gains nothing. `BaselineConfig()` turns it off;
`heuristic-countersummaryblind` seats today's heuristic without it.

**A +1/+1 counter on each of up to two target creatures** (#7431,
`CounterPickReadsEachOf`, `counter_picks.go`). Rishkar, Peema Renegade,
Weftblade Enhancer and Miles Morales enter with "put a +1/+1 counter on each
of up to two target creatures", a clause the catalog declares neither
Beneficial nor Harmful. #7098's reader knew only "on (up to one) target
creature", so the pick was priced as removal and a counter went on an
opponent's biggest creature. The "each of up to N" form is now read too.
`BaselineConfig()` turns it off; `heuristic-countereachblind` seats today's
heuristic without it. Love Song of Night and Day's chapter III, the same
clause behind a summary with no "target" in it, is declared `Beneficial` in
the catalog instead (judged41's `judged-7ad67a21-1842-s0`: the counter went
on an opponent's Hydra Omnivore), so `PriceBeneficialPicks` prices it.

**A +1/+1 counter row the bot activates** (#7561,
`RowCounterPicksBeneficial`, `row_counter_pick.go`). #7098's reader sees a
trigger's prompt; an activated row's pick is priced in the move, where only a
declared Beneficial clause (#6715) kept an opponent's creature from the
removal price. Shambling Shell's "Sacrifice this creature: Put a +1/+1
counter on target creature" declares neither way, so the bot sacrificed a
fresh 3/1 to grow an opponent's Chief Warg's Company 5/3 (judged49). A row
whose effect, the label after its cost, puts +1/+1 counters on "target
creature" is now priced as a Beneficial row: an opponent's creature below
nothing, the bot's own at the row's usual price. `BaselineConfig()` turns it
off; `heuristic-without:RowCounterPicksBeneficial` seats today's heuristic
without it.

**A "becomes a copy of" pick by the body it copies** (#7315,
`PriceBecomeCopyPicks`, `copy_pick.go`). #7286's token-copy pick reads
"token … copy of" only, and `own_pick_gain.go` leaves any "copy" wording
alone, so Sunfrill Imitator's "become a copy of another target Dinosaur you
control" kept the flat `OwnPermanentTarget` for every candidate and copied
the first offer, Ripjaw Raptor, over Wakening Sun's Avatar (7/7) into an
empty board (#3615's judged31). A pick among the bot's own permanents whose
source becomes a copy of it is now priced as the token copy is: by the
picked body without its counters, and nothing for a legendary one (CR
704.5j). `BaselineConfig()` turns it off; `heuristic-becomecopyflat` seats
today's heuristic without it.
A reflexive "when you do" trigger has no catalog row the view can show, so
its prompt's reason has to say it: Aurora Shifter's copy pick asked only
"another target creature you control", and the bot copied its own
legendary commander, Satya, as the biggest body (#7422, judged39's
`judged-0dce49f8-1253-s3`). Its reason is now "another target creature you
control for this creature to become a copy of"; it is the only reflexive
"becomes a copy of" trigger in the catalog.

**A threaten is worth its attack** (#7025, #7118, `PriceThreatens`,
`threaten.go`). "Gain control of target creature until end of turn. Untap it.
It gains haste" was priced as removal of its pick, so Coercive Recruiter took
Yawgmoth over an Atraxa that would have attacked, a Thassa that is no creature
under the bot's devotion, and the bot's own creature that could attack
already. The catalog declares the clause (`TargetPurpose.Threatens`,
`threatens` on the wire, on 64 cards), and a trigger that declares nothing is
read from its label. The pick is worth the bot's best swing with it untapped,
hasty and on the bot's side less the swing without it, so the blocker an
opponent loses counts too; `LethalBonus` when that is the kill; and, with a
sacrifice row of the bot's that costs no mana and no tap, the removal the
sacrifice makes of it. An own permanent the untap and the haste change nothing
about is below a pass. `BaselineConfig()` turns it off;
`heuristic-threatenremoval` seats today's heuristic without it.

**An offer is weighed against what it replaces** (#7119,
`PriceReplacedValue`, `replaced_value.go`). A discover's free cast of a card
with {X} in its cost has X = 0, so it is declined and the card goes to hand; a
cascade's is still cast, since declining loses the card. A dredge that only
fetches lands (Life from the Loam) is declined for the draw when the bot has
the lands it wants and two more in hand. Mimic Vat's "you may exile that card"
is declined when the card already exiled with it (`CardView.exiled_with`) is
worth more than the creature that died. `BaselineConfig()` turns it off;
`heuristic-blindswap` seats today's heuristic without it.

**A steal is worth nothing from a seat that dies this turn** (#7022,
`StealLeavesWithOwner`, `owner_leaves.go`). A permanent leaves the game with
its owner (CR 800.4a), so, as `ReanimateLeavesWithOwner` does for a
reanimation, a steal that lasts is declined when the coming attack kills the
owner of everything it targets: a spell or an Aura that declares `steals`, and
an activated or triggered row whose label says "gain control of" with no "until
end of turn". A kill the lethal search makes with spells is cast before
anything else is priced, so it needs no rule. `BaselineConfig()` turns it off;
`heuristic-stealsdoomed` seats today's heuristic without it.

**A cast pays the life its own board takes** (#7061, `ChargeOwnCastLife`,
`own_cast_life.go`). Under the bot's own Teval, Arbiter of Virtue a cast costs
its mana value in life. That comes off its price, a cast for the last life is
declined, and no mana rock is cast before a hold when that leaves the bot at
`DangerLife` or less.
`BaselineConfig()` turns it off; `heuristic-owncastlifefree` seats today's
heuristic without it.

**Two precon rows that were priced flat** (#7081, `PricePreconRows`,
`precon_rows.go`). An Aura's "exile enchanted creature" (`exiles_host`,
Redemption Arc) is worth the creature it is on. The bot's own creature is not
exiled, nor is one the bot goads while two opponents live, since it attacks one
of them each combat (CR 701.15b). "You may put a land card from your hand onto
the battlefield" (`lands_from_hand`, Growth Spiral) counts as a land only when
the hand has one left after this turn's land drop. Without one, Growth Spiral is
a one-card draw and is cast in the end step before the bot's turn.
`BaselineConfig()` turns it off; `heuristic-preconrowsflat` seats today's
heuristic without it.

**A damage pick reads the swing and the other copies** (#7099,
`DamagePicksReadCombat`, `combat_picks.go`). A "N damage to any target" trigger
adds the kill to its price at a player when the swing falls short by no more than N, and a fifth of `LethalBonus` when
the swing is lethal with less than N to spare. A damage copy (storm) counts the
copies still to be aimed, which the view shows as prompts of their own, less the
damage they could deal a player. A trigger that puts -1/-1 counters on a creature is
worth that creature when they kill it, else the power and toughness they take. `BaselineConfig()` turns it off;
`heuristic-blindpicks` seats today's heuristic without it.

**Four rows that cheat a card out are priced by the card** (#6665, #7041,
`PriceUnusedRows`, `unused_rows.go`), in place of the flat `ActivateBase`,
which what they cost outweighed:

- a free play from exile (`free_play_exiled`, Dauthi Voidwalker and Lobelia's
  first mode), by the dearest card it reaches, in the bot's own main phase;
- a creature from the hand or the top of the library
  (`puts_creature_from_hand_or_top`, Eladamri), by the creature when the bot
  cannot pay for it, else by its mana;
- a mode that drains each opponent (`lose_life_each_opponent`, Lobelia's
  second), by the life it moves;
- a free cast off the library (`free_cast_top`, Perception Bobblehead), at a
  discover's price times the chance of a hit in the cards it looks at;
- with `Config.PriceFreeCastTopCount` (#7941), a free cast off a fixed number
  of top cards (`free_cast_top_count`, Aetherworks Marvel's six) the same way.
  With no mana-value cap a card is a hit at the library's nonland share
  (0.6), and the hit is priced at five mana. In #3615 judged62's games Marvel
  was offered 34 times and taken 0 times: six energy and the tap left it at
  −1.30 against the flat price. `heuristic-without:PriceFreeCastTopCount`
  seats today's heuristic without it.

`BaselineConfig()` turns it off; `heuristic-unusedrows` seats today's heuristic
without it.

**An activation that costs nothing is taken** (#7120,
`PriceFreeActivations`, `free_activation.go`). "{T}, Remove a +1/+1 counter
from Mikaeus: Put a +1/+1 counter on each other creature you control" is worth
the counters it puts less the one it takes, once combat is over on the turn
before the bot's own: Mikaeus untaps before it could block. In any earlier
window it keeps its flat price. A sacrifice of a tapped creature to an outlet
that grows (Carrion Feeder) is free when Meren of Clan Nel Toth's end step
returns it: its mana value is within the experience counters and the graveyard
holds no other creature card. A tapped creature that nothing returns keeps its
whole price, because it untaps on the bot's next turn. `BaselineConfig()`
turns it off; `heuristic-idlefree` seats today's heuristic without it.

**A counter moved to where it grows** (#7150, `PriceCounterMoves`,
`counter_move.go`). Benevolent Hydra's "{T}, Remove a +1/+1 counter from this
creature: Put a +1/+1 counter on another target creature you control" is
priced by the counters the target ends up with, at `Weights.Power +
Weights.Toughness` each: the bot's "that many plus one" statics and counter
doublers, and twice that on a creature that doubles its own counters in the
bot's next upkeep (Primordial Hydra). The counter given up and the tap are
charged as before. It is priced only with an empty stack, where the tap is
free, or, onto such a doubling creature, once the bot's own combat is over.
Off, and in `BaselineConfig()`, the row keeps `ActivateBase`.

With `LookBeforeDraw` (#7647, `look_before_draw.go`), a "{T}: Scry N." or
"{T}: Surveil N." row of a noncreature permanent that makes no mana is used in
the bot's upkeep, before the draw it can choose, at the main phase's bar. The
Grim Captain's Locker used to surveil in the main phase, after the draw. It
waits when the library is down to four cards.

With `FreeArtifactTeamCounters` (#7150), the same free tap covers a row that
puts a +1/+1 counter on each artifact creature the bot controls, its source
included: Steel Overseer is tapped at the end step before the bot's turn,
when it untaps before it could block. With `EquipHasteToFresh`
(`equip_haste.go`), an equip of a haste Equipment (Lightning Greaves,
Swiftfoot Boots) onto a summoning-sick creature of the bot's own, in its
precombat main phase, is worth the attack that creature then makes
(`attackGivenUp`): Greaves move from Ureni, which attacks without them, to
Teval. A host that entered this turn keeps them. `BaselineConfig()` turns
both off; `heuristic-idlefreevalue` seats today's heuristic without them.

**A cost nothing else can use is no cost** (#7150, `idle_mana.go`). ADR 0126
§5 lowers the bar in the bot's last main phase and in the end step before its
turn. Mana is idle earlier than that when, after the move is paid for, what is
left still pays for every instant and flash card in hand together and for the
dearest other activation on the bot's battlefield, and on the bot's own turn
for its biggest castable card, with no land left to play. A card the open mana
cannot reach is not counted, since the mana does not grow before the untap
step.

- `IdleManaNow`: with idle mana, a one-shot source that only draws, scries or
  surveils (a Clue) is cracked in any opponent's end step, and a sorcery-speed
  one (a Map) in the first main phase, so the creature it grows attacks with
  it. Mana floating in the pool pays before a Treasure would, and the first
  main phase's idle rock no longer keeps mana for an instant it cannot reach
  (`Config.IdleRockKeepsPayable`, #7632). A mana dork the opponents' statics
  would kill as it enters is not cast that way
  (`Config.IdleRockSurvivesEntry`), which also reads
  `Purpose.OpponentsCreaturesShrink` (Elesh Norn, Grand Cenobite 2).
- `CopyIdleTriggers`: Strionic Resonator copies the bot's own trigger that
  declares no purpose when its text creates a creature token, or destroys an
  opponent's creature and another one is left. A text that also makes the bot
  lose life, sacrifice, discard or pay is not copied.
- `IdleEnergyFree`: the energy a sorcery-speed row spends costs nothing when no
  other row of the bot's, on the battlefield or on a card in hand, spends any
  (Stone Idol Generator).

`BaselineConfig()` turns all three off; `heuristic-idlecostskept` seats today's
heuristic without them.

**What a surveil grows** (#7150, `SurveilGrowsBoard`, `surveil_growth.go`). An
instant that surveils (`surveil`) is worth the +1/+1 counters the bot's own
`you_surveil` rows put down, so Mission Briefing is cast after combat beside
Mirko and Dimir Spybug instead of held. Only in the bot's own main phase, with
its land drop made or no land to play, and only with idle mana, read as above
with the card itself left out of the hand.

**A drain counted from the board is priced by the count** (#7584,
`PriceCountedLifeLoss`). "Target opponent loses 1 life for each Spider you
control" declared no amount, so 1 life was priced like a full drain. The clause
now names the subtype (`life_loss_per_controlled`: Ishkanah `spider`, Bishop of
the Bloodstained `vampire`) and the bot counts its permanents of it. Only the
bot's own rows are counted. `BaselineConfig()` turns it off.

**A sacrifice the end step brings back** (#7150, `SacrificesRecur`,
`recurred_sacrifice.go`). A free outlet whose whole cost is one creature
(Viscera Seer, Umbral Collar Zealot, Carrion Feeder) is priced by what is left
at the end of the turn when the bot's own end-step trigger returns the
creature: the outlet's scry, surveil or +1/+1 counter, the bot's death payoffs
with Meren's experience counter among them, and the creature coming back, less
the creature now. Meren of Clan Nel Toth returns any creature card, to the
battlefield within her experience counters and otherwise to hand, where it is a
cast less that cast's mana. Mirko, Obsessive Theorist returns one with less
power than his, counting the counter the outlet's own surveil gives him. The
creature must have nothing left to do this turn (it can't attack in a combat
still to come or tap for an ability), it comes back without its counters, and
the trigger must have no other creature card it could take, so a second
sacrifice the same turn pays full price, and one made while a creature it
could take may still die attacking waits until after combat. `BaselineConfig()` turns it off;
`heuristic-without:SacrificesRecur` seats today's heuristic without it.

**Stored counters make a token at the end step** (#7150,
`StoredCountersMakeTokens`, `spent_counters.go`). Spawning Pit's "{1}, Remove
two charge counters from this artifact: Create a 2/2 colorless Spawn artifact
creature token" was the flat activation price less 0.25 a counter, 0.00, under
every bar, so the bot never made a Spawn. In the bot's own end step and in the
end step before its turn, a row that declares a token and costs only its
source's own counters, mana and the tap of a noncreature permanent gets the
counters back in its price and needs `PassThreshold` in place of
`InstantThreshold`. Nothing else on the card may spend or count those
counters: a +1/+1, loyalty, shield, time or fade counter never qualifies, and
neither does a kind another row's label uses other than to put more there. The
mana left must cover the instants in hand and the dearest other instant-speed
activation on offer. No creature is given up or tapped, so the bot keeps every
blocker it had. `BaselineConfig()` turns it off;
`heuristic-without:StoredCountersMakeTokens` seats today's heuristic without
it.

**A strip waits for something to strip** (#7112). Shadowspear's "Permanents
your opponents control lose hexproof and indestructible until end of turn"
declared `restrict`, whose answer windows are an opponent's upkeep and any
opposing spell, so its controller's client stopped there for nothing. It, and
the four other cards with that text and Arcane Lighthouse, now declare `value`
with `strips_protection`, which no window matches; the bot prices the row at
`valueInResponse` until it has a use for it.

**A cast waits for the bot's own stack items** (#6696,
`CastWaitsForOwnStack`, `cast_own_stack.go`). With only the bot's own items
on the stack there is nothing to answer, and priority comes back once they
resolve, with whatever they add. Round 9's judged windows had the bot cast
Dig Through Time before its own Mana Drain trigger added six mana (the
judge let the mana arrive and cast Consecrated Sphinx), and Beast Within at
Vile Entomber before its own Hydroid Krasis trigger drew. While one of
the bot's own abilities on the stack adds mana or draws cards, a cast is
held like a sink waiting for the stack (`wait for the stack to resolve:
<move>`). Neither trigger declares a purpose, so the item's label and
printed ability text are read ("add {C} × 6", "draw half X cards"). An
own item that adds neither holds nothing: Havoc Eater's counters trigger
would make a Showstopping Surprise aimed at it kill the bot's own
commander, so it is cast now. An opponent's item anywhere on the stack
lifts the hold, and activations are left alone (a sacrifice in response
to the bot's own trigger can be its point). `BaselineConfig()` turns it off;
`heuristic-castonownstack` seats today's heuristic without it.

`Config.CastWaitsForOwnLandSearch` (#7015) widens the hold to the bot's
own ability that searches for a land and puts it onto the battlefield (a
basic, a land card or a basic land type: fetch lands, Prismatic Vista,
Evolving Wilds, Myriad Landscape, Wood Elves's entry). `FetchBeforeCasts`
(#6903) cracks a fetch before the casts, which left the bot holding
priority with only that ability on the stack; round 14's judged study had
it cast there 6 times in 104 games, Cyclonic Rift on Rampaging Baloths
in response to its own Prismatic Vista where the plan the fetch was
cracked for was "Damnation first, hold up Cyclonic Rift". A search that
puts a creature onto the battlefield (Birthing Pod) holds nothing.
`BaselineConfig()` turns it off; `heuristic-castonownfetch` seats today's
heuristic without it.

`Config.CastWaitsForOwnManaSpell` (#8035, `own_mana_spell.go`) widens it
again, to the bot's own permanent spell whose card has a mana ability (a
rock or a dork, never a land). In #3615 judged68 (`judged-257c4622-761-s3`)
the bot cast Thran Dynamo, then Abrade in response with its Swamp and
Commander's Sphere, and the 5 mana The Lord of Pain needed once the Dynamo
resolved was gone. A spell that is no mana permanent holds nothing.
`BaselineConfig()` turns it off; `heuristic-without:CastWaitsForOwnManaSpell`
seats today's heuristic without it.

**So does an activation the bot's own items can only help** (#7671,
`ActivationWaitsForOwnStack`, `activation_own_stack.go`). On the bot's own
turn, with only its own items on the stack, an activation that costs mana
waits when its targets are all cards in the bot's own graveyard, or when it
makes creature tokens while an item adds mana or draws cards (a declared
spell or Class level counts). Not held: a row that sacrifices or exiles
another permanent, a source the stack is about to remove, and a card put on
top of the library under the bot's own draw. The rule moves the activation
later; what it is worth then is its own price.

**Two more prices for a weak activation** (#7671). `PriceCombatCounterCasts`
(`combat_counters_cast.go`): a creature cast before combat is also worth the
+1/+1 counters the bot's own `your_combat` rows put on it this turn (Hakbal's
explore on a Merfolk). `LastManaTapKept` (`last_mana_tap.go`): a permanent
that sacrifices itself costs a mana source more while it is the only card one
of the bot's other permanents can tap for mana (`tap_others_options`: the
Food under Hazel of the Rootbloom), unless the bot is in the danger zone or
the permanent is dying anyway. All three are on, and
`heuristic-without:<Switch>` seats each off.

**A Food another row sacrifices is kept** (#8193, `FoodKeptAsFuel`,
`food_fuel.go`). A Food the bot would eat for 3 life at the flat price waits,
below passing, while another of its own activated or mana abilities lists it
among the Foods its sacrifice cost takes (`sacrifice_label` names Foods and
`sacrifice_options` holds it): Insatiable Frugivore's "{3}{B}, Sacrifice X
Foods" pump beside two Foods at 34 life (`judged-44203ade-1183-s2`), or
Gilded Goose's "{T}, Sacrifice a Food: Add one mana". The life comes first in
the danger zone, for a Food that is dying anyway, and when a life-gain payoff
prices the eating (#7080). `heuristic-without:FoodKeptAsFuel` turns it off.

**An activation is not stacked on its own** (#6750, `AbilitiesOnStack`,
`own_stack.go`). A targeted sink still goes with the stack busy, and
priority comes back after each activation with the same pick at the same
price, so the bot stacked one activation on another: Scavenging Ooze's
exile went at one Cathar Commando 27 times in one upkeep, and four Walking
Ballista pings at one 2/1. The first item takes the pick and the rest do
nothing (CR 608.2b). A graveyard exile at a card the bot's own stack item
already targets is now worth nothing, and the stack-doom read
(`stack_doom.go`, below) counts a pending activated ability's declared
damage or exile pick as it counts a spell's, the row matched by its label.
An activation identical to one of the bot's own still on the stack (same
source, row and permanents or cards picked) is priced below a pass when a
second resolution adds nothing: not damage (summed as above), a pump or a
change until end of turn, nor any pick of a player. Zacama destroyed one
Thassa four times, Phyrexian Reclamation returned one card five times.
`BaselineConfig()` turns it off; `heuristic-restack` seats today's
heuristic without it.

A row with no picks that declares only a combat grant for its own source
is the same case (#7353, `GrantsOnStack`): a keyword does not stack, so
while the bot's own activation of that row of that source is on the
stack, the next one is priced below a pass. In data36 (seed 836904 B,
turn 9) Aethersphere Harvester's "Pay {E}: This Vehicle gains lifelink
until end of turn" went 26 times in a declare-attackers step, where no
pass is on offer and the flat `ActivateBase` beat the owed attacks. A row
that also declares a pump is left alone. `BaselineConfig()` turns it off;
`heuristic-restackgrants` seats today's heuristic without it.

**A trigger does not repeat a batch-mate's pick** (#7025,
`SpreadTriggerPicks`, `spread_triggers.go`). Triggers that go on the stack
together each had their target priced alone, so all three of Hullbreaker
Horror's bounces went at one Mondrak, three Omnath pings of 3 at a
1-loyalty planeswalker, and two Coercive Recruiter steals at one Thassa;
every one after the first fizzled. A trigger's targets are chosen as it is
put on the stack (CR 603.3d), so an announced batch-mate waits in
`pending_triggers` with its picks. On a `pick_target` of the bot's own
whose clause is not beneficial, an opposing permanent that an item of its
own on the stack or in that batch already targets with an effect a second
resolution adds nothing to (a bounce, a steal, an exile, a destroy, or no
declared entry; `restackPick`) is dropped from the answer's price and the
answer charged 0.5, so the next-best pick wins. The stack-doom read counts
the pending batch too, and a planeswalker whose loyalty the pending damage
already takes is worth nothing to a ping. Damage to a creature still sums,
and a player pick is never dropped. `BaselineConfig()` turns it off;
`heuristic-nospreadtriggers` seats today's heuristic without it.

**Whether to reveal (`entry_reveal_from_hand`, #1198, CR 614.1c).** The
one card-set pick whose answer is FREE, and the reason it is a branch
of its own rather than a second spelling of `choose_cards`. "As this
land enters, you may reveal an Island or Swamp card from your hand. If
you don't, it enters tapped" names a card and takes nothing: revealing
is not a zone change, so the card is still in hand afterwards, and what
it buys is an untapped land this turn. Both of the valuations this
package already has would get it backwards — the `choose_cards` branch
scores an answer by what it KEEPS, because a card named there is a card
given up, and the cost-fuel pricer (#1028) prices a card EATEN by a
cost. Through either, "reveal nothing" wins and every reveal-land in
the deck comes down tapped forever.

So the branch is flat and unambiguous: naming any card beats naming
none. The count settles itself (every printed member of the family
reveals at most one), and the enumerator offers the decline FIRST, so
this preference is exactly what breaks a tie the "take the first offer"
default would otherwise decide the wrong way.

What the bot gives up is information — the table learns one card in its
hand — and that is deliberately not priced. Against an untapped land on
curve it is the trade a human takes almost every time, and pricing it
would need an opponent model this policy does not have. A bluff (holding
a matching card and declining anyway, to keep the hand hidden) is a real
play and is out of reach for the same reason.
