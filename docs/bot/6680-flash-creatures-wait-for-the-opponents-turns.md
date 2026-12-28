# Flash creatures wait for the opponents' turns (#6680, S75)

In 48 decision-logged games the bot cast 34 of its 37 flash permanents in
its own turn, 30 of them in an empty main phase (Archivist of Oghma,
Cathar Commando, Valley Floodcaller, Wan Shi Tong, Hullbreaker Horror),
and never flashed a creature in to block. The turn plan holds only ramp
and draw instants, so a lone flash creature was cast whenever it cleared
the bar.

A creature cast in the bot's own main phase is summoning sick. One cast in
the end step before its turn, with the mana it left untapped (CR 502.3),
has been under its control since that turn began, so it attacks just as
soon (CR 302.6). Waiting keeps the mana open for a counterspell, held
removal or a shield, dodges a sorcery-speed wipe, and can ambush an
attacker. With `Config.HoldFlashCreatures` (on, `flash_hold.go`), a
creature with flash, or an instant whose only purpose is creature tokens
(Secure the Wastes, Raise the Alarm), that costs only mana and picks no
target:

- **in the bot's own main phase** is a held member of the turn plan (its
  mana kept, ADR 0136 §5), and a decision whose only cast is such a card
  passes instead, with the reason `hold for an opponent's turn: <cast>`;
- **in every other instant-speed window** is held like held removal,
  except the end step before the bot's turn (ADR 0126 §5's leftover
  window), where it is cast, and a declare attackers step in which an
  opponent attacks the bot or one of its permanents, where it is cast to
  block. An opponent's spell on the stack is no reason to cast it.

A creature with haste is not held before the bot's attack. A card with
"flash, but sacrificed at cleanup" keeps its own rule (#3712,
`flash_sacrifice.go`). This narrows the [held-instants
amendment](../decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-held-instants)'s
"flash creatures are never held" for this one case, as #6680 asked.
`BaselineConfig()` turns it off; `heuristic-noflashhold` seats today's
heuristic without it. The measurement is in
[the measurement](../bot-measurements/6680-flash-creatures-held-for-the-opponents-turns.md).

**Not held against a search it would see** (#6696, `FlashBeforeSearch`,
`flash_before_search.go`). Archivist of Oghma gains a life and draws a
card "whenever an opponent searches their library" (`fires:
"opponent_search"`). Cast with an opponent's search on the stack, it
resolves first and sees it. For each stack item an opponent controls that
searches its controller's library, the cast is worth one firing of that
row and is not held. A spell says so with `searches_library`; an ability
when it declares `lands` and `searchesForLand` (`cast_own_stack.go`) reads
that it searches for them. An ability that tutors to hand is not read, so
the card stays held against one. Off in
`heuristic-without:FlashBeforeSearch`.

**Not held past a discount only this combat gives** (#8218,
`FlashHoldReleasesCombatDiscount`, `flash_combat_discount.go`). The hold
assumes the end step offers the card again. Ancient Stone Idol costs {1}
less for each attacking creature, so the end step offers it at its printed
{10}. In data91's seed 9191202 it was offered at {4} through another
seat's six-creature attack, beside 4 untapped lands, and held in every
combat step of two rounds; the seat died with it in hand. A held flash
card offered below its printed mana cost by exactly the number of
creatures attacking, at least two, is not held when the bot's available
mana pays the offered cost but not the printed one. The count tells a
discount per attacker from a standing one (Stonybrook Banneret's {1} off a
Merfolk spell), since the bot's view carries no cost modifier. A discount
the bot's mana pays past keeps the hold. Off in `BaselineConfig()` and
`heuristic-without:FlashHoldReleasesCombatDiscount`; the measurement is in
[its file](../bot-measurements/8218-the-flash-hold-and-a-combat-discount.md).

**The hold's pass keeps the sorcery-speed casts** (#7733,
`Config.FlashHoldCastsTheRest`, `flash_hold_rest.go`). The held card
keeps, but what the pass left in hand that can only be cast at sorcery
speed waited a whole turn round. In data60's games Ancient Stone Idol was
held three turns on 1 life beside six castable permanents, and the mana
the hold kept went on other instants in the opponents' turns, so 19 of
36 held cards were still in hand at the bot's next turn. When the
decision is the hold's pass, the best other cast on offer that is not an
instant and has no flash, priced above `PassThreshold`, is made first
(reason `cast before the flash hold (+v), hold for an opponent's turn: …`).
The next window decides the hold again. Off in `BaselineConfig()`, and
`heuristic-without:FlashHoldCastsTheRest` in the arena; the measurement
is in [its file](../bot-measurements/7733-the-flash-hold-casts-the-rest.md).

With `FlashHoldRestKeepsMana` (#8200) that cast is skipped when it would
leave the held card unpayable and half the held card's price is still
worth more than it (the share `takeSpendsHeld` uses: the card is not lost,
only the chance to cast it before the bot's next turn). With no cast left,
the pass stands. data90's seed 9090306, round 11: at 3 life, Mirko from the
command zone (+4.89) left 3 lands beside a held Ancient Stone Idol
(+16.12), and the seat died with the Idol in hand. Off in
`BaselineConfig()` and `heuristic-without:FlashHoldRestKeepsMana`.

**The land drop is not held** (#6787, `LandBeforeHold`, `land_hold.go`).
A hold for the end step turns the decision into a pass: `flashToEndStep`
holds a flash creature, and the turn plan holds members it would rather
cast at instant speed. The land drop was never that decision and was
dropped with it, so in main phase 2 the bot passed its turn with a land in
hand (Ancient Stone Idol held six times on the mkc precon table, a
Mountain at +8.01 unplayed). In the turn's last main phase a pass now
plays the land drop priced highest first, when it clears the pass
threshold; the hold is decided again with the land's mana.
`BaselineConfig()` turns it off; `heuristic-holdland` seats today's
heuristic without it.

**Casts a hold put off for nothing** (#7616, `main_phase_casts.go`). Each
hold rests on a premise. Four switches, all on, are the cases where it is
false:

- `HoldOnLastingMana`: held mana must still be there on an opponent's turn.
  The mana pool empties as the step ends (CR 500.5), so a flash creature, an
  end-step draw or a `HoldUpMana` reserve that needs pool mana is not held.
  A hold's pass that would empty the pool plays the land drop first, in
  either main phase. The turn plan's own held members are not checked.
- `RemovalPastCounter`: held removal loses by waiting when its best pick's
  controller has a counter ability on the battlefield (Siren Stormtamer) that
  it can't pay for now. When nothing else is worth casting, the removal is
  cast.
- `FreeCastFirst`: a permanent spell that costs no mana, priced above
  `LeftoverThreshold`, is cast before an activation or a pass. It keeps its
  place behind another cast, which may be its payoff, and behind an
  activation that sweeps.
- `DelveIsLeftover`: a delve cast takes the leftover window's bar. Its exiles
  are already in its price (`fuelValue`), but they read as a cost beyond
  mana, so Dig Through Time at +0.85 needed the instant bar, 1.50, in the end
  step before the bot's turn.

`BaselineConfig()` turns them off. The measurement is in
[the measurement](../bot-measurements/7616-casts-a-hold-put-off-for-nothing.md).

**What a held card's text says** (#7974). Three switches, all on, each read
from a declaration on the card:

- `FlashForSecondDraws` (`flash_second_draw.go`): a flash creature whose row
  `fires` on `opponent_second_draw` (Faerie Mastermind) is not held when the
  board has each player draw an additional card in their draw step
  (`draw_step_draws`, Howling Mine; a tapped source is not counted). It is
  cast in the bot's own end step or an opponent's upkeep, with the stack
  empty, and held in every other window as before.
- `FreeHandCastFirst` (`free_hand_cast_first.go`): a spell that lets the bot
  cast a card from its hand free (`free_cast_from_hand_max_mv`, Rishkar's
  Expertise 5) goes before that card, when it is worth casting by itself. It
  changes the order only: no price counts the free cast. `HoldUpMana` keeps
  no mana for the best held card it would free.
- `CommanderFreesHolds` (`free_with_commander.go`): `HoldUpMana` keeps no
  mana for a `free_with_commander` spell (Flawless Maneuver) against a line
  that casts the commander, or with one out. A freed shield stands in for the
  other `survive` shields in hand, unless an opponent can attack for the
  bot's life.

`BaselineConfig()` turns them off; `heuristic-without:<Switch>` seats today's
heuristic without one. [Measurement](../bot-measurements/7974-what-five-held-spells-do.md).

**An X spell waits for the land drop, unless its bigger X is worse** (#6902,
`LandBeforeX`; #7684, `LandBeforeXPricesX`; both `land_hold.go`). A cast with
X is offered at the most X the mana pays, so an untapped land drop priced
above the pass threshold is played before it. With `LandBeforeXPricesX` the
bot first prices the cast at the X the land's mana would pay for, and keeps
the cast first when that is worth less: with the land down, the smaller X is
no longer on offer. In `judged-94fcbfcd-892-s2` a Forest would have taken
Cataclysmic Prospecting from X=5 (+8.26) to X=6 (−1.54), which kills the
bot's own Moraug, Fury of Akoum. The bigger X counts the land's own mana,
not the board's landfall mana. `BaselineConfig()` turns both off.

**Landfall rows that pay by a count, a cost or a land type** (#7135,
`LandfallPayoffKinds`, `landfall_kinds.go`). lands7's audit found the land
played before Mossborn Hydra, Seer's Sundial and Titania, Nature's Force,
whose rows declared no payoff. Each now declares one with a field no
printed amount can stand in for: `doubles_counters` (the Hydra's land pays
as many +1/+1 counters as it has, one before it is cast), `cost` (the
Sundial's optional {2}, taken off its draw's price at half a token a mana)
and `land_subtype` (Titania's Forest; where the land isn't known, priced
at the share of the bot's lands that are Forests). Before the land drop
the payoff goes first only when that land has the subtype and the mana
left after the cast pays the cost. `BaselineConfig()` turns it off;
`heuristic-landfallplain` reads those three rows as no landfall row.

**A landfall payoff is cast before the land drop** (#6765,
`LandfallPayoffFirst`, `landfall_first.go`). The land drop is priced far
above most casts, so the bot played the land and cast the payoff after,
and that land paid the payoff nothing. In the bot's own main phase with
the stack empty, a decision that plays a land is replaced by the cast of a
permanent with a declared landfall row (none priced below nothing) that
is on offer above the pass threshold, when the mana left after it, with
the land's mana if it enters untapped and the board's landfall mana,
still pays for the biggest other card in hand or the command zone. The
judged17 window that found it (`judged-fcb9299d-1260-s3`, Valakut
Exploration before Blood Crypt) stays a known miss: Exploration first
leaves six mana and Lord Windgrace costs seven with its tax.
`BaselineConfig()` turns it off; `heuristic-landbeforepayoff` seats
today's heuristic without it.

With `LandfallPayoffBySpend` that last condition is the land drop's
spend search (`land_spend.go`) instead: the payoff goes first when the
turn still casts as much mana value after it, the payoff paid without the
land's mana and the land's mana added to what is left, with the board's
landfall mana both ways and the payoff's own (Lotus Cobra) when it goes
first. The biggest other card in hand is no reason to wait when the bot
would not cast it: on curated A (seed 142006, round 6) Titania's Command at six kept Tatyova,
Benthic Druid behind Rejuvenating Springs, and the bot then cast Tatyova
and Courser of Kruphix, which Tatyova first also pays for. A payoff the
search cannot price (X, an additional cost) keeps the old condition.

With `LandfallPayoffBestCast` (#7379, on; off in `BaselineConfig` and the
arena's `heuristic-landbeforebestpayoff`) neither condition holds back a
payoff that is the best-priced cast on offer, when the land makes no
hand card payable that is not payable now. The bot casts it this turn
whichever goes first, and the land's mana joins what is left. On
dsc-jump-scare's round 4 (`judged-2f651eeb-520-s0`, judged36's seed
951908) the spend search kept Island first for Fight Rigging and
Experimental Lab (+1.50, +2.30), which the bot was not going to cast
over Zimone, Mystery Unraveler (+6.65). The Island then went in before
Zimone, and its manifest dread was lost. Zimone's landfall row now
declares its body as `LandfallPayoff` `tokens: 1`. The face-down 2/2 is
not a token, but it is the creature the turn's first land makes.

With `LandfallPayoffMostSpend` (#7995, on; off in `BaselineConfig`;
`heuristic-without:LandfallPayoffMostSpend` seats today's heuristic without
it), when several payoffs may go before the land, the one whose first cast
lets the turn spend the most by that search goes first. It counts its own
landfall mana for the land it is about to see, and it only wins if it spends
more than the highest-priced payoff. A tie, or a payoff the search can't
price, keeps the price order. In bot75's seed 7507304 turn 6
(`jund-landfall`) the bot cast Bristly Bill (+4.92) and Courser of Kruphix
(+3.88) before its Forest. Nissa, Resurgent Animist (+3.70) stayed in hand
with two lands idle. With Nissa first, the Forest's Nissa mana pays for
Courser after Bill: eight mana value, not five.
[Measurement](../bot-measurements/7995-the-landfall-payoff-that-spends-most-first.md).

With `LandfallSpendCountsKicks` (#7995, `landfall_kicks.go`, on; off in
`BaselineConfig`; `heuristic-without:LandfallSpendCountsKicks`) that search
also reads a card at the kicks the bot would pay. A kick counts when it is
paid in mana alone, the turn's mana covers it, and the policy prices that cast
above every cheaper cast of the card. In seed 7507404 turn 7 (`otc-desert-bloom`,
five lands and Sol Ring) the printed costs read the Forest first as 8 mana
(Marshal's Anthem and Beast Whisperer) and Lotus Cobra first as 7. The bot then
kicked the Anthem and left Llanowar Elves in hand. With the kick read, Cobra
first spends 9: Cobra, the kicked Anthem and the Elves. The land drop's own
searches still read printed costs.
[Measurement](../bot-measurements/7995-kicked-casts-in-the-landfall-spend.md).

**A landfall payoff is cast before a land spell** (#6765,
`LandfallPayoffBeforeRamp`, `landfall_first.go`). The turn plan cast
Three Visits and then Tatyova, so Three Visits' Forest drew nothing
(`judged-af32aa6c-300-s1`), and Nature's Lore went before Tatyova the
same way (`judged-7b89f72a-1106-s0`). In the bot's own main phase with
the stack empty, a decision that casts the bot's own spell that puts
lands onto the battlefield is replaced by the cast of a permanent with a
declared landfall row above the pass threshold, when the plan's mana
model, plus one for an untapped land drop on offer, the board's landfall
mana and the payoff's own, still pays for the land spell after the
payoff. Both orders then cast the same two cards and leave the same mana.
A small creature payoff on the bot's turns 2 and 3 never goes ahead of
ramp (`RampFirstEarly`). `BaselineConfig()` turns both switches off;
`heuristic-oldpayofforder` seats today's heuristic without them.

**A spare land is looted before the land drop** (#7652,
`LandLootBeforeDrop`, `land_loot.go`). Lord Windgrace's +2 draws one more
card when the card discarded is a land. The bot played its last land first,
at +8 beside the loot's +1.4, and then had no land to throw
(`judged-21e40024-1483-s0` and three more). When the decision is a land drop,
a loot with that clause on its label and no mana cost goes first, if the
bot's sources (with the other lands in hand) already reach `RampWantCap`, no
spell in hand waits for the land, no landfall payoff is out, and the discard
would take the land. The land drop stays, for a land the loot draws.
`CreditLandLoot` prices the extra card in the discard prompt itself, at
`Weights.Unknown`. `BaselineConfig()` turns both off.

**Cultivate goes before the land loot** (#7888, `LandLootAwaitsFetch`,
`land_fetch_loot.go`). With no land in hand, the bot used Windgrace's +2
first and threw Commander's Sphere for one card, then cast Cultivate, whose
Mountain would have been the discard for two (`judged-c4cb93d7-1218-s0`,
judged54). The two rules above read only a land already in hand. Now, in
the bot's own main phase, when the decision is such a loot that costs no
mana and the hand holds no land it would throw, a cast that searches a land
into the hand (`tutors` beside `lands` in its purpose, more tutors than
`tutors_onto_battlefield`: Cultivate, Kodama's Reach) and clears
`PassThreshold` goes first, and `loyaltyBeforeCast` (#7088) no longer puts
the loot back in front of it. Once the land is in hand, the two rules above
decide. A landfall payoff changes nothing here: the spell's land enters in
either order. `BaselineConfig()` turns it off;
`heuristic-without:LandLootAwaitsFetch` seats today's heuristic without it.
Measured in
[7888-cultivate-before-the-land-loot.md](../bot-measurements/7888-cultivate-before-the-land-loot.md).

**A fetch is cracked before the casts** (#6903, `FetchBeforeCasts`,
`fetch_first.go`). The turn plan counts the mana the untapped sources
make now and the casts on offer now. A fetch land makes no mana itself,
so the untapped land it would put down was not in that mana, and a card
that one more mana makes castable was not on offer: Jegantha was cast with
Flooded Strand uncracked, one mana short of Tiamat under The Ur-Dragon's
discount, which only the engine knows (`judged-62464427-713-s2`). In the
bot's own main phase with the stack empty, a decision that casts a spell
now first cracks a fetch of its own that costs no mana, names no target,
puts a land onto the battlefield untapped and is priced above the pass
threshold (so it is cracked this turn anyway); the next window offers
what the land's mana unlocks. The cast stays first when every nonland
card in hand and in the command zone is already on offer (the mana
unlocks nothing) and when a landfall payoff is on offer (the fetch waits
to set it off). `BaselineConfig()` turns it off;
`heuristic-castbeforefetch` seats today's heuristic without it. The same
issue's other window, The Great Henge under Kalonian Hydra, was not the
plan: the Henge's discount is in its move's cost, but its trigger
declared no `fires`, so the cast was priced as a bare artifact (0.80).
It now declares #6595's `creature_enters` yield (a +1/+1 counter and a
card). Measured in
[the measurement](../bot-measurements/6903-a-fetch-before-the-casts-and-the-great-henges-yield.md).

**A rock before the activation it pays for** (#7622,
`RockFundsActivation`, `rock_funds_activation.go`). The turn plan holds
only casts, so Ransom Note's {2} was paid from Sol Ring and a Mountain
and stranded Arcane Signet. When the decision is an activation that costs
mana, and the mana model pays for a rock and then the activation but not
the other way round, the rock is cast first. Measured in
[the measurement](../bot-measurements/7622-a-rock-before-an-activation-and-a-cast-payoff-first.md).
An instant or flash card in hand keeps the old order only when the mana
left after the activation alone could pay for it (#8066,
`RockFundsPastUnpayableInstants`): Beast Within at {2}{G} had kept
Talisman of Dominance back from Skullclamp's equip {1} off two mana, and
the Talisman was discarded at cleanup. Measured in
[the measurement](../bot-measurements/8066-rock-funds-past-an-unpayable-instant.md).

**An idle rock in the first main phase** (#6835, `IdleRockFirstMain`,
`idle_rock_first_main.go`). `IdleLateRocks` casts a late mana rock with
mana nothing else wants only in the turn's last main phase, so in the
first one Fellwar Stone was passed with seven mana open, Aetherize and
Swan Song in hand and Sai, Master Thopterist out
(`judged-9aa47bd8-1220-s1`). The first main phase is now an idle-rock
window too, under the same vetoes, when the rock leaves untapped mana
(net of what it makes at once) for every instant and flash card in hand
together plus the dearest activation on offer that needs no sorcery
timing and costs only mana and taps: combat's share of the mana. This
amends [ADR 0126](../decisions/0126-bots-that-play-their-decks.md#amendment-2026-12-18-an-idle-rock-in-the-first-main-phase).
`BaselineConfig()` turns it off; `heuristic-lateidlerock` seats today's
heuristic without it. Measured in
[the measurement](../bot-measurements/6835-an-idle-rock-in-the-first-main-phase.md).

**Ramp is not held for mana the turn can't use** (#7632). Five switches:

- `IdleRockKeepsPayable` (`idle_rock_payable.go`): that rock keeps mana only
  for a held instant this turn's mana, with a land still to play, could pay
  for, or whose cast is on offer. Two open Swamps no longer wait for a
  three-mana instant.
- `IdleRockSurvivesEntry` (`idle_rock_doomed.go`): a mana creature that dies
  as it enters (Llanowar Elves under an opponent's Elesh Norn, Grand Cenobite)
  is no idle rock.
- `AnimateNeedsUntapped` (`animate_self_paid.go`): an ability that makes its
  own mana source a creature until end of turn is declined when the source is
  tapped or has to tap to pay for it, since a tapped creature neither attacks
  nor blocks.
- `PriceSearchedLandDrop` (`searched_land_drop.go`): with no land to play, the
  land Cultivate or Sylvan Scrying puts into the hand is this turn's land
  drop. `purpose.tutors_land_to_hand` says the search finds only lands, on a
  cast or an activated row (a landcycling). A cast that declares `lands` and
  `tutors` without it is still read as Cultivate was.
- `PlanSearchedLandMana` (`searched_land_drop.go`): the turn plan also counts
  that land's mana, one of any colour, for the casts after the search. Two
  searches in one plan fill one drop. Only the declared field is read, and the
  land is taken to enter untapped.

`BaselineConfig()` turns them all off, and `heuristic-without:<Switch>` seats
today's heuristic without one. Measured in
[the measurement](../bot-measurements/7632-ramp-the-bot-can-cast.md).

**A one-shot permanent is cracked with mana that would go unused**
(#6759, `CrackOneShots`, `one_shot.go`). Wayfarer's Bauble ("{2}, {T},
Sacrifice: search for a basic land, put it onto the battlefield tapped")
paid its own board value (1.20) to its row, and one land is 1.00 once the
hand's deficit is closed, so the row priced −0.20 in every window and the
Bauble was activated in 21 of the 94 seat-games it was cast in. A
permanent that does nothing but sacrifice itself (noncreature, nonland,
not a commander, attached to nothing, no mana ability, no triggered or
static row, every activated row sacrificing it) is worth no more than
that activation; waiting keeps only the mana. In ADR 0126 §5's leftover
windows (the end step before the bot's turn, its own last main phase)
its sacrifice now costs nothing, the row gets the leftover bar, and it is
taken like a mana sink: only when nothing else clears its bar, so a
Thrill of Possibility in the same window goes first. Elsewhere it keeps
its board value. Burnished Hart is a creature and keeps `PriceRampCurve`'s
rules. `BaselineConfig()` turns it off; `heuristic-keeponeshots` seats
today's heuristic without it.

**A spare land that draws** (#6765, `Config.CashSpareDrawLands`,
`cash_draw_land.go`, on; off in `BaselineConfig`). Silent Clearing's "{1}, {T},
Sacrifice this land: Draw a card" paid for a whole land (1.00) out of a
card (1.20), so it priced 0.20 in every window and was never made, as
#5085 found of Mind Stone. A land whose only use besides its mana is a row
that sacrifices it to draw now costs a surplus land's keep value plus what
its colours are worth, when the bot's other sources and one land from its
hand reach `RampWantCap`, those sources pay for the two dearest cards it
holds, and no card in hand has {X} or lacks a colour. It is made only in a
leftover window and after every other move, as a one-shot permanent is. Of
two land drops otherwise alike, the land that would be spare once played
goes first (+0.10, under every sequencing price): with six lands out and
only Silent Clearing and a Plains in hand, the Clearing is a card this turn
and the Plains is next turn's drop (`judged-de3d513d-1016-s1`).

**Not at itself (#7182).** Targets are chosen before costs are paid, so
Seal of Cleansing's "Sacrifice this enchantment: Destroy target artifact
or enchantment" is offered with the Seal as its pick. Once the cost is
paid that pick is gone, and the ability does not resolve (CR 608.2b).
With `Config.VoidSelfTargetSacrifice` (on, `self_target_sacrifice.go`) a
sacrifice-this activation whose only pick is its own source is priced at
minus the source, never above a pass. `heuristic-selftargetsac` seats
today's heuristic with it off.

**Not paid with its own target (#7264).** The mana payment can do the
same. The auto-tapper pays with whatever is untapped, a creature that
makes mana by sacrificing itself (an Eldrazi Spawn) included, so a move
aimed at that creature can lose its target to its own payment.
With every land tapped and one Eldrazi Spawn, the bot equipped Skullclamp
({1}) to the Spawn. It paid by sacrificing the Spawn, and the equip was
countered for want of a target. With `Config.PaymentKeepsTarget` (on,
`payment_target.go`), a cast or activation whose every target is such a
creature of the bot's, and whose mana only those targets can pay
(after the pool, the untapped repeatable sources and the noncreature
Treasures), is priced below a pass. A payment that must crack such a
creature is also charged for it: its sacrifice loss, or the cards a
Skullclamp of the bot's would draw from it, whichever is more. So the
same bot passes rather than equip Omo, Queen of Vesuva by cracking the
Spawn, and clamps the Spawn next turn. `heuristic-paysfromtarget` seats
today's heuristic with it off.

**A one-shot answer waits for its threat** (#6719, `OneShotAnswersWait`,
`one_shot.go`). Seal of Cleansing ("Sacrifice this enchantment: Destroy
target artifact or enchantment") is a one-shot permanent too, so the rule
above cracked it free in the bot's turn-2 postcombat main phase at an
opponent's Talisman of Curiosity (`judged-c5463711-258-s0`; the pin holds
it). A Bauble's land is the same whenever it is fetched, but an answer's
worth is its target, and keeping it is the option on a better one. A
one-shot permanent whose sacrifice-itself row targets a permanent an
opponent controls, with no Beneficial pick, now pays its board value
(`selfSacrificeCost`) in every window, so it is taken only when the pick
is worth more than the Seal. `BaselineConfig()` turns it off;
`heuristic-crackanswers` seats today's heuristic without it.
