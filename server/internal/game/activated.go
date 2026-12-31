package game

import (
	"log/slog"
	"slices"

	"github.com/google/uuid"
)

// activated.go — S21 sub-PR 2: activated abilities in the catalog
// (CR 602), the fourth ability type after triggered (S19), static
// (S16) and replacement (S17).
//
// Before this, a catalog card's activated ability didn't exist:
// ActivateAbility put a labelled item on the stack with no cost
// check and no effect, and players resolved it in their heads. A
// sacrifice outlet ("Sacrifice a creature: deal 1 damage") can't
// work that way — the cost IS the game action.
//
// The shape mirrors the rest of the catalog surface. A card declares
// its abilities; the engine validates timing and cost, pays the
// cost, and pushes a stack item carrying the same Effect closure
// S19's triggered abilities use. Resolution is therefore already
// written: resolveTopAbilityLocked runs Effect with the live game,
// after the CR 608.2b target re-check.
//
// Mana abilities stay separate (CR 605.3b — they don't use the
// stack) and keep their own ManaAbilityShape path. An ability that
// would be a mana ability but whose cost sacrifices a DIFFERENT
// permanent (Ashnod's Altar) fits neither surface cleanly and is
// deferred; the note is in ADR 0020.

// AbilityCost is what a player pays to activate an ability
// (CR 602.1a). Every field is additive: Goblin Bombardment is
// {SacrificeOther: creature-spec}, Krenko is {Tap: true}, a
// hypothetical "{2}, {T}, Sacrifice a creature:" would set all
// three.
type AbilityCost struct {
	// Tap requires the source to be untapped, taps it, and — for a
	// creature source — enforces summoning sickness (CR 302.6).
	Tap bool
	// UntapSelf is the untap symbol {Q} (CR 107.6): "Untap this
	// permanent" as a cost. The source must be tapped (an untapped
	// permanent can't be untapped again), able to become untapped,
	// and, for a creature, past summoning sickness (CR 302.6).
	UntapSelf bool

	// TapUntapPairs is the number of further "{Q}, {T}" pairs printed
	// after the {T} of a cost that alternates the two symbols (S8-31,
	// #6479): Snow Mercy's "{T}, {Q}, {T}, {Q}, {T}" is Tap with
	// TapUntapPairs 2. It is read only with Tap set. An untapped source
	// is the only one that can pay such a cost in any order (CR 601.2h
	// via CR 602.2b: each {T} needs it untapped and each {Q} needs it
	// tapped, CR 107.5 and CR 107.6), so it pays in printed order: it
	// taps, then untaps and taps again once per pair, each step its own
	// tap or untap event, and ends tapped. A source that can't become
	// untapped, or whose untap a stun counter would replace (CR 122.1d),
	// cannot pay the {Q} that follows its first {T} and so cannot
	// activate. Zero on every other ability.
	TapUntapPairs int

	// TapOthers taps OTHER untapped permanents the activator
	// controls — Earthcraft's "tap an untapped creature you
	// control", Heritage Druid's three Elves, the station ability's
	// "tap another untapped creature you control" (CR 702.184a).
	// Nil means no such component. See TapOthersCost in
	// tap_others_cost.go, whose field name ADR 0071 §2 fixed.
	//
	// The activator names the permanents in
	// ActivateAbilityParams.TapIDs at announce, beside the crew and
	// sacrifice picks. Three rules are enforced in
	// ActivateCatalogAbility rather than asked of each card:
	//
	//	CR 302.6 / 602.5a  this is NOT the {T} symbol, so summoning
	//	                   sickness does not apply and a creature
	//	                   that arrived this turn may pay.
	//	CR 118.3           a permanent already tapped cannot pay,
	//	                   and the source cannot pay twice: when Tap
	//	                   is also set, naming the source here is
	//	                   refused rather than silently half-paid.
	//	CR 601.2h          the named permanents are kept out of the
	//	                   auto-tapper's reach, so one creature
	//	                   cannot both pay this cost and tap for the
	//	                   mana component of the same cost.
	//
	// Paid with the ability already on the stack, like the convoke
	// taps on the cast path, so a "becomes tapped" payoff
	// (Opposition into a tap-watcher) resolves above it.
	TapOthers *TapOthersCost

	// Waterbend is the CR 701.67 clause on an activated ability —
	// "Waterbend {8}: Transform Aang", Katara's "Waterbend {X}",
	// Avatar Kuruk's "Exhaust — Waterbend {20}" (#1310). Nil means no
	// such component, which is every other ability.
	//
	// The SAME game.TapPermanentsCost a spell's convoke / waterbend
	// uses (tap_cost.go), with one reading that differs and is the
	// point of the field: the waterbend mana is INSIDE Mana, and
	// Extra names the part of it the taps may cover (CR 701.67b —
	// the generic in the waterbend cost and nothing else). Every
	// reader of an ability's mana therefore sees the whole cost
	// without knowing waterbend exists; the only thing this field
	// adds is a second way to pay some of it. See waterbend_cost.go.
	//
	// The activator names the permanents in
	// ActivateAbilityParams.WaterbendIDs at announce. Tapping them is
	// not the {T} symbol (CR 302.6), so a creature that arrived this
	// turn may pay, and the source may pay for its own ability
	// unless the cost also prints {T}. Build it with
	// effects.WaterbendCost.
	Waterbend *TapPermanentsCost

	// SacrificeSelf sacrifices the source as part of the cost.
	SacrificeSelf bool

	// SacrificeOther sacrifices other permanents the activator
	// controls, chosen at announce and matched against this spec
	// ("Sacrifice a creature"). The activator names them in
	// ActivateAbilityParams.SacrificeIDs. The source itself is a
	// legal choice when the spec admits it — Carrion Feeder can eat
	// itself, as in paper.
	//
	// The spec's Min == Max is how many (#747): "Sacrifice two
	// artifacts" is a clause with a count of 2, built by
	// effects.SacrificeN. Every one-permanent constructor stamps 1.
	SacrificeOther *TargetSpec

	// SacrificeAll is "Sacrifice ALL lands you control" as part of an
	// activation cost (#6208) — Tomb of Urami's "{2}{B}{B}, {T},
	// Sacrifice all lands you control: Create Urami, a legendary 5/5
	// black Demon Spirit creature token with flying."
	//
	// AdditionalCost.SacrificeAll (#2097) one cost site over, and the
	// same shape: the SacrificeOther clause says WHICH permanents, this
	// flag says how many of them — all of them — and the clause carries
	// the "any number" bounds (Min 0, Max 0, SacrificeAnyNumber), so a
	// board with none is a legal payment of nothing (CR 118.3: there is
	// nothing the cost needs that the activator lacks).
	//
	// The activator chooses none of them (CR 601.2b via CR 602.2b
	// announces no choice here), so the set is fixed by the engine at
	// announce, by the one walk the cast path uses
	// (sacrificeAllPaymentLocked, sacrifice_all_cost.go): every matching
	// permanent the activator controls on the battlefield right then. A
	// phased-out permanent, which CR 702.26b treats as though it does
	// not exist, is not among them; an indestructible one is (CR 701.21a:
	// sacrificing is not destroying); one that can't be sacrificed is not
	// (#3275). From there it is an ordinary payment, validated and paid
	// as one simultaneous exit and recorded on PaidCost.Sacrificed and
	// SacrificedObjects.
	//
	// `sacrifice_ids` may be empty (the engine fills it, which is how the
	// client and the bot activate) or name exactly that set in any order;
	// anything else is ErrSacrificeAllMismatch. The SOURCE is among them
	// when the clause matches it — Tomb of Urami is itself a land — which
	// needs no rule of its own: SacrificeOther has always admitted the
	// source when its spec does (Carrion Feeder).
	//
	// The auto-tapper treats the set as SACRIFICE-NAMED rather than
	// untouchable (ActivationAutoTapExclusions), as the cast path's set
	// is: CR 601.2g activates mana abilities before CR 601.2h pays, so a
	// land may tap for the {2}{B}{B} and then be sacrificed.
	//
	// effects.Register allows it only beside such a clause, and never
	// beside SacrificeSelf, a printed count, a set rule or a difference
	// rule, each of which is a different number from "all". A mana
	// ability cannot carry it at all: ManaAbilityShape has no such flag,
	// so the clause there stays the one-permanent pick it was.
	SacrificeAll bool

	// Mana is a printed cost string ("{1}{B}") paid from the pool
	// under the same strict / permissive rules casting uses. Empty
	// means no mana component.
	Mana string

	// ManaFromSource is "its cost is equal to its mana cost": the mana
	// component is the mana cost of the card that has the row, not a
	// printed string. Only in an ability bundle a resolved effect gives a
	// card (Cursecloth Wrappings' embalm): the row builder
	// (activatedAbilityRows) writes that card's mana cost into Mana, so every
	// reader of a granted row sees a plain string. Mana stays empty on the
	// bundle itself.
	ManaFromSource bool

	// ManaValueFromSource is "{X}, where X is its mana value" (#5429,
	// Graywater's Fixer's encore): the mana component is generic mana equal
	// to the mana value (CR 202.3) of the card that has the row. Only in an
	// ability bundle granted to a card, as ManaFromSource is: the row
	// builder (activatedAbilityRows) writes "{N}" into Mana, so every
	// reader of a granted row sees a plain string. Mana stays empty on the
	// bundle itself.
	ManaValueFromSource bool

	// ManaFromSourceReducedBy is ManaFromSource less that much generic
	// mana: Sue, Everlasting Dinosaur's "Each creature card in your
	// graveyard has fossilize. Its fossilize cost is equal to its mana cost
	// minus {2}" (S82 seam S8-09, #6479). The row builder takes the generic
	// off the card's mana cost as it writes Mana, never below {0} and never
	// touching a coloured symbol (the reduction a granted miracle's
	// ManaCostReducedBy makes, CR 118.7, 118.7a). Zero is no reduction; read only
	// beside ManaFromSource. Additive within the snapshot version (#522).
	ManaFromSourceReducedBy int `json:",omitempty"`

	// ManaFromExiledCard is "Exile a creature card from your graveyard and
	// pay its mana cost" (#6270, Back from the Brink): the mana component
	// is the mana cost of the one card the activator names to ExileCards
	// (CR 602.2b through 601.2f: the card is chosen as the cost is
	// announced, and the total cost is then that card's cost plus any
	// printed Mana, priced through every activation cost modifier). A
	// card with no mana cost has a cost of {0} to pay (CR 202.1b).
	// ExileCards must be a one-card clause; effects.Register refuses
	// anything else. The ability's own rows and the view price it before
	// a card is chosen at its printed Mana; the activation and the
	// legal-move enumerator price it with the card
	// (AbilityWithExiledCardCostForEffect).
	ManaFromExiledCard bool

	// ManaValueOfExiledWith is "{X} … X is the mana value of the exiled
	// card" (Soul Foundry, Prototype Portal, #6240): the mana component is
	// generic mana equal to the mana value (CR 202.3) of the card exiled
	// with the permanent that has the row (its imprint, CR 607.2a), the
	// last one when there are several, and {0} when there is none. X is
	// defined by the text, so the activator doesn't choose it (CR 107.3c):
	// Mana stays empty on the declaration, nothing asks for an X, and the
	// one pricer (AbilityManaCostAtXForEffect) writes "{N}" in, so the
	// activation, the menu row, the enumerator and the auto-tap preview all
	// charge it.
	ManaValueOfExiledWith bool

	// ManaPerCounter is "Pay {1} for each <kind> counter on this creature"
	// (Skeleton Scavengers): the mana component is generic mana equal to the
	// number of counters of this kind on the ability's source as the
	// activation is announced (CR 602.2b), {0} with none. The count is
	// defined by the text, so the activator doesn't choose it and nothing
	// asks for an X; the one pricer (AbilityManaCostAtXForEffect) writes
	// "{N}" in, so the activation, the menu row, the enumerator and the
	// auto-tap preview all charge it. Empty is no such component.
	ManaPerCounter string

	// ManaPerCounterTimes is how many generic mana each ManaPerCounter
	// counter charges, for a cost that prints more than one {X} over the
	// one count (#5458, S82 defined-x-from-board): Voodoo Doll's "{X}{X},
	// {T}: … X is the number of pin counters on this artifact" is two per
	// pin counter (CR 107.3c: X is defined by the text, and each {X} is
	// that number). Zero is one per counter, every earlier card.
	ManaPerCounterTimes int `json:",omitempty"`

	// ManaFromTargetSpellManaValue is "{X} … X is N times the mana value
	// of that spell" over the spell the ability targets (#5458, S82
	// defined-x-from-board; Reflecting Mirror's "X is twice the mana value
	// of that spell"): the mana component is generic mana equal to this
	// many times the mana value of the first announced target that is a
	// spell on the stack, its announced X counted (CR 202.3e). CR 602.2b
	// runs CR 601.2c (targets) before 601.2f (the total cost), so the one
	// pricer (AbilityManaCostAtXForEffect) reads it off the targets the
	// activation names, and AbilityPriceReadsTargetsForEffect answers true
	// so the enumerator and the view price each target on its own. Before
	// a target is chosen it prices {0}. Zero is no such component.
	ManaFromTargetSpellManaValue int `json:",omitempty"`

	// DefinedX is an {X} the text defines as a count in one opponent's
	// zone, the opponent the activator's to choose (#5458, S82;
	// defined_cost_values.go): Bargaining Table's "X is the number of
	// cards in an opponent's hand". The announced X must be one of the
	// per-opponent counts (CR 107.3c). Plain data; nil is every other
	// cost.
	DefinedX *DefinedX `json:",omitempty"`

	// ManaFromAttachedHost is "Pay enchanted creature's mana cost"
	// (Merseine; #5458, S82): the mana component is the mana cost of the
	// permanent the source is attached to, read as the activation is
	// announced, {X} as 0 (CR 107.3h), written in by the one pricer
	// (AbilityManaCostAtXForEffect). A host with no mana cost, or none at
	// all, is an unpayable cost (CR 118.6): the activation refuses it.
	ManaFromAttachedHost bool `json:",omitempty"`

	// SpendOnly is the ability's printed "spend only <colour> mana"
	// clause (#1600, spend_only.go) — Throne of Eldraine's "Spend only
	// mana of the chosen color to activate this ability", Crypt Rats'
	// "Spend only black mana on X". Nil means any mana pays Mana,
	// which is every other ability.
	//
	// The pricer resolves it against the source and stamps it on the
	// ParsedCost it returns (AbilityManaCostForTargetsForEffect), so
	// the activation, the legal-move enumerator and the auto-tap
	// preview all receive it with the price and fold it at the one
	// place each already reads how a cost may be paid. Build it with
	// effects.SpendOnlyManaOfTheChosenColor / effects.SpendOnlyOnX.
	SpendOnly *ManaSpendOnly

	// Life is a life payment (CR 119.4). Paying life is legal at any
	// total above the payment; the SBA loop handles the rest.
	Life int

	// LifeFrom is a life payment whose amount the card states as a
	// rule rather than a number (#1594, ADR 0020 Decision 47) — War
	// Room's "Pay life equal to the number of colors in your
	// commanders' color identity", Murderous Betrayal's "Pay half
	// your life, rounded up". Zero means no such component, which is
	// every other ability.
	//
	// A registered KEY (LifeCount, life_cost_count.go), not a func,
	// because an AbilityCost is reachable from Game and the ADR 0041
	// closure ratchet admits no new func-typed route. The amount is
	// read ONCE, at announce (CR 601.2f–g via CR 602.2b), by
	// AbilityLifeCostLocked — the one reader the engine, the legal
	// enumerator and the view share — and is added to Life. What was
	// charged is on PaidCost.LifePaid; nothing re-reads the count.
	LifeFrom LifeCostCount

	// LifeX is "Pay X life" (CR 119.4, CR 107.3a): the announced X is
	// the amount, added to Life (normally zero) — Krumar Initiate's
	// "{X}{B}, {T}, Pay X life". The X is the one the mana's {X} announces
	// (DemandsX counts it, so the view, the enumerator and the client ask
	// for X as for any {X}), and X may not exceed the life the player can
	// pay (AbilityLifeCostAtXLocked, life_x_cost.go). EnergyX's sibling.
	LifeX bool

	// Energy is "Pay N {E}" (CR 107.14): remove N energy counters from
	// the activating player (CR 602.1a). Zero means no such component.
	// ADR 0129 §2. Checked with the other costs before anything is
	// paid, so a player short of energy pays nothing (CR 118.3,
	// CR 601.2h), and paid through payEnergyLocked (energy_cost.go).
	// Energy is never waived: strict, permissive and force_cast decide
	// only whether the MANA is charged (ADR 0129 §4).
	Energy int

	// EnergyX is "Pay X {E}": the announced X (CR 107.3a) is the
	// amount, added to Energy (normally zero). DemandsX counts it, so
	// the view, the enumerator and the client ask for X exactly as for
	// an {X} in Mana, and X may not exceed the player's energy
	// (CR 118.3). effects.Register refuses it on an ability with no use
	// for X.
	EnergyX bool

	// PlayerCounter is a cost paid with counters on the activating
	// player, both ways: "+N" gives them N counters of the kind and "−N"
	// spends N (Spark, Blood Poet; S7-12, player_counter_cost.go). Nil
	// for every other ability. Validated with the energy and paid beside
	// it, never waived.
	PlayerCounter *PlayerCounterCost `json:",omitempty"`

	// Loyalty is the loyalty-counter component of a planeswalker's
	// loyalty ability (CR 606.4): +N adds N counters to the source,
	// −N removes N, and [0] neither. Nil means "this is not a
	// loyalty ability", which is every other ability in the catalog.
	//
	// A POINTER, not a plain int, because [0] is a real printed cost
	// (Jace's [0]: Brainstorm) and has to be distinguishable from
	// "no loyalty component" — the difference decides whether the
	// activation burns the turn's once-per-turn window.
	//
	// ADR 0020 deliberately kept loyalty OUT of AbilityCost and let
	// the S13.1 ActivateLoyalty sandbox action carry it. ADR 0032 §7
	// re-audited that call: the sandbox action moves a counter and
	// runs no effect, so no planeswalker in the game could do
	// anything, which is what #329 and #334 report. Reversing the
	// exclusion is what makes a loyalty ability an ordinary CR 602
	// activation — same stack item, same Effect closure, same
	// targeting.
	//
	// Three rules ride along with a non-nil Loyalty and are enforced
	// in ActivateCatalogAbility rather than asked of each card:
	//
	//	CR 606.2  the source must be a planeswalker you control
	//	CR 606.6  a −N cost needs at least N loyalty counters
	//	CR 606.3  sorcery speed, once per turn per planeswalker
	//
	// SorcerySpeed therefore does not need to be set alongside it.
	Loyalty *int

	// LoyaltyCounterKind is the counter a loyalty cost puts on or removes
	// instead of loyalty counters, when a card's reminder text says so
	// (S8-31, #6479): Invasion Specialist's granted battle ability "-3:
	// You draw a card and lose 1 life. (Activate by removing three
	// defense counters.)" is Loyalty -3 with CounterDefense. Everything
	// else about a loyalty ability is unchanged (CR 606.3 timing and once
	// per turn, CR 606.6 read against this counter). Empty means loyalty
	// counters, which is every other loyalty ability. Read it with
	// LoyaltyCounter.
	LoyaltyCounterKind string

	// LoyaltyX is a loyalty cost of −X (CR 107.3a, CR 606.4; ADR 0032's
	// amendment of 2026-10-10, #1944): Chandra, Awakened Inferno's
	// "−X: Chandra deals X damage to target creature or planeswalker".
	// The activator announces X with the activation, and the cost
	// removes that many loyalty counters on top of Loyalty, which is
	// the printed fixed part and is always 0 on a printed card
	// (effects.LoyaltyMinusX). DemandsX counts it, so the view, the
	// enumerator and the client ask for X as for an {X} in Mana.
	//
	// CR 606.6 holds the whole cost to the counters: X may not exceed
	// the loyalty the permanent has (LoyaltyDelta, read by
	// ActivateCatalogAbility, internal/legal and the client). There is
	// no +X: no printed loyalty ability costs one, so the field is a
	// bool for the one sign that exists. effects.Register refuses it
	// without Loyalty, beside a non-zero Loyalty, and beside any other
	// component that claims the announced X.
	LoyaltyX bool

	// Crew is the crew number of a Vehicle's crew ability (CR
	// 702.122a): "Tap any number of untapped creatures you control
	// with total power N or more". Zero means "not a crew cost",
	// which is every ability that is not printed on a Vehicle.
	//
	// A plain int rather than a pointer, unlike Loyalty: crew 0 is
	// not a printed cost, so zero and absent are the same thing.
	//
	// Three things make crew different from every other cost here
	// and are enforced in ActivateCatalogAbility rather than asked of
	// each card:
	//
	//	CR 702.122b  the creatures tapped are NOT the source, so
	//	             Tap must stay false — a crewed Vehicle is
	//	             untapped and can attack.
	//	CR 702.122b  summoning sickness does not apply. Tapping a
	//	             creature to crew is not paying a {T} cost, so a
	//	             creature that arrived this turn may crew.
	//	CR 702.122a  power is read at the moment the cost is paid,
	//	             from the post-layer effective value, so an
	//	             anthem and +1/+1 counters both count.
	//
	// The activator names the creatures in
	// ActivateAbilityParams.CrewIDs. Any number is legal as long as
	// the total clears the bar, and a single 5-power creature crews a
	// Vehicle that says crew 3 — the printed text is a floor, not an
	// exact amount.
	Crew int

	// Saddle is the saddle number of a Mount's saddle ability (CR
	// 702.171a): "Tap any number of other untapped creatures you
	// control with total power N or more". Zero means "not a saddle
	// cost". Crew's cost with one difference, which is the whole
	// reason it is a field of its own and not a flag on Crew: the
	// creatures are OTHER than the source, so a Mount can never tap
	// itself to saddle itself. Everything else is Crew's, verbatim,
	// and shares its validator: the source stays untapped (Tap must
	// stay false), summoning sickness does not apply to the creatures
	// tapped, power is read at payment time from the post-layer value,
	// and the printed number is a floor. The creatures ride in the
	// same ActivateAbilityParams.CrewIDs, and what they were is
	// written onto the item's payment record (PaidCost.TappedOthers)
	// for "creatures that saddled it this turn" (CR 702.171c).
	//
	// Crew and Saddle on one ability is refused at effects.Register.
	// Sorcery timing is the ability's SorcerySpeed, which the Saddle
	// constructor sets; it is not part of the cost.
	Saddle int

	// TapPower is the same cost printed without a keyword (S82, #5458):
	// "Tap any number of untapped creatures you control other than this
	// creature with total power N or greater" (Mossbridge Troll). Zero
	// means none. It is Saddle's walk exactly — OTHER creatures, any
	// number, summoning sickness not asked (tapping a creature to pay
	// another permanent's cost is not its {T}, CR 302.6), power read at
	// payment from the post-layer value, the number a floor — with no
	// keyword behind it: the creatures neither crew nor saddle anything,
	// so no crew record is written and no crew or saddle event is
	// emitted, and every creature counts its plain power (no
	// CostPowerRule names this cost). The creatures ride the same
	// ActivateAbilityParams.CrewIDs. Never beside Crew or Saddle.
	TapPower int

	// RemoveCounters is a "remove N counters" component (#625): from
	// the source ("Remove a gold counter from this artifact"), from
	// another permanent the activator controls ("remove a loyalty
	// counter from a planeswalker you control"), or of any kind
	// ("Remove a counter from a creature you control"). Nil means no
	// counter component. See CounterRemovalCost in counter_cost.go.
	//
	// The activator names the permanent in
	// ActivateAbilityParams.CounterSourceIDs and, for the any-kind
	// form, the kind in CounterKind — both at announce, beside the
	// sacrifice and crew picks. Two rules are enforced in
	// ActivateCatalogAbility rather than asked of each card:
	//
	//	CR 118.3 / 602.2b  paid at activation, after everything
	//	                   else is validated; the removal is not a
	//	                   replaceable event, so nothing doubles or
	//	                   halves it.
	//	CR 606             removing a planeswalker's loyalty counter
	//	                   this way is not activating a loyalty
	//	                   ability — no sorcery-speed window, and the
	//	                   once-per-turn flag is left alone.
	//
	// "Rather than pay" on an activated ability (Heart of Kiran) is
	// modelled as a SECOND ability entry whose cost is this component,
	// not as an alternatives slot on AbilityCost: the client already
	// lists abilities separately, and the entry is only payable while
	// a real planeswalker holds a real counter, which is the whole of
	// what #259 asks.
	//
	// #789 added two more answers to the same component's question:
	// a count the activator announces (Variable — "Remove X storage
	// counters") and a removal split across several permanents
	// (Among — "Remove two +1/+1 counters from among artifacts you
	// control"). Both ride ActivateAbilityParams.CounterCounts.
	//
	// #943 added the last one: an any-kind removal split across
	// permanents (Counter == "" with Among — Tekuthal, Inquiry
	// Dominus), which asks the kind question once per permanent
	// instead of once per payment and rides
	// ActivateAbilityParams.CounterKinds.
	RemoveCounters *CounterRemovalCost

	// AddCounter is a cost that PUTS a counter on the source —
	// Devoted Druid's "Put a -1/-1 counter on this creature: Untap
	// this creature" (#789). Nil means no such component, which is
	// every ability but a handful.
	//
	// There is nothing to choose, so it rides no field on
	// ActivateAbilityParams. Two rules come with it and are enforced
	// in ActivateCatalogAbility rather than asked of each card:
	//
	//	CR 118.3   a cost that cannot be paid stops the activation.
	//	           canPlaceCounterLocked is the one predicate that
	//	           answers "can this permanent have that counter",
	//	           and the place a Solemnity-style prohibition
	//	           plugs in.
	//	CR 614.16  a counter-doubling replacement applies only to a
	//	           counter placed by an EFFECT, so a cost payment
	//	           isn't replaceable: Doubling Season does NOT
	//	           double the Druid's -1/-1. Same rule the loyalty
	//	           cost and the removal half already follow.
	//
	// Paid AFTER the removal half and before the sacrifices, so a
	// cost that both removes and adds (none printed yet, but the
	// order has to be decided somewhere) reads left to right.
	AddCounter *CounterAddCost

	// Blight is "Blight N" as part of the cost (#4684, CR 701.68a):
	// put N -1/-1 counters on a creature the ACTIVATOR controls, any
	// one of them and not only the source — Gristle Glutton's "{T},
	// Blight 1:", Evershrike's Gift's "{1}{W}, Blight 2:" from the
	// graveyard. Zero means no such component.
	//
	// The activator names the creature in ActivateAbilityParams.BlightIDs
	// at announce (`blight_ids`, the name the cast path's blight pick
	// rides). It is the cast path's cost one surface over: the candidates
	// are BlightOptionsForEffect, the validator is
	// validateBlightCreatureLocked, and the payment is blightLocked, which
	// marks the counters CounterFromCost so a replacement worded "if an
	// effect would put" (Doubling Season) leaves them alone while one
	// that names no effect (Vizier of Remedies) applies (CR 614.16). With
	// no creature that can take the counters the ability can't be
	// activated (CR 701.68b, CR 118.3). See blight_ability_cost.go.
	Blight int

	// BlightX is "Blight X" as part of the cost, "X can't be greater than
	// the greatest toughness among creatures you control" (Blighted
	// Nightmare, S9-12): Blight with its N the X announced with the
	// activation (CR 602.2b, ActivateAbilityParams.XValue), the cast
	// path's BlightX one surface over. X above BlightXCeilingForEffect is
	// refused; X = 0 puts nothing anywhere and accepts zero or one
	// creature on `blight_ids`, as the cast path does. Not beside Blight
	// (effects.Register refuses both), and it makes the cost DemandsX.
	BlightX bool

	// MinX is the floor the printed text puts on the announced X —
	// Helm of Obedience's "X can't be 0" is MinX: 1. Zero means the
	// ordinary floor of zero, which is what every other {X} cost
	// charges.
	//
	// There is deliberately no MaxX here. A cost has no printed
	// ceiling on X; what the activator can actually pay is the
	// ceiling, and that is the mana check's job, not the card's.
	// The legal-move enumerator's Options.MaxX is a search bound on
	// the BOT, not a rule, and lives there for that reason. The one
	// bound every announcement meets is the engine's MaxAnnouncedX
	// (x_bound.go, #3895), which is not a rule either.
	//
	// MinX is meaningless without an {X} in Mana, and Register
	// panics at boot on a spec that sets one without the other: a
	// floor on a variable that cannot vary is a card-file mistake,
	// and it would silently make the ability unactivatable.
	MinX int

	// DiscardSelf discards the SOURCE card as part of the cost —
	// cycling's "Discard this card" (CR 702.29a, #660). The source
	// leaves whatever zone the ability was activated from, which for
	// every card that prints it is the hand.
	//
	// Separate from DiscardCards below, and deliberately so
	// (ADR 0062 Decision 2): this component names no card, needs no
	// chooser and puts no options on the wire. Folding it into the
	// general one as "N = 1 matching only this card" would ask the
	// activator a question with one answer on every cycling in the
	// game, and would admit a payload naming some OTHER card.
	DiscardSelf bool

	// DiscardCards is the general discard component: "Discard a
	// card" (Cryptbreaker), "Discard a creature card" (Fauna Shaman,
	// Survival of the Fittest, Tortured Existence). Nil means no
	// discard-another component. See DiscardCost in discard_cost.go.
	//
	// The activator names the cards in
	// ActivateAbilityParams.DiscardIDs at announce, beside the
	// sacrifice and crew picks — the SAME announce-time cost pause
	// the client already opens for those, not a new one. CR 602.2b
	// activates an ability in one indivisible step, so a cost may
	// not stop to ask the server a question mid-announce.
	DiscardCards *DiscardCost

	// RevealCards is "Reveal N <quality> cards from your hand" as a
	// cost (#2598, ADR 0020's 2026-10-08 amendment) — Martyr of Bones'
	// "{1}, Reveal X black cards from your hand, Sacrifice this
	// creature:". Nil means no such component. See RevealCardsCost in
	// reveal_cards_cost.go, which shares RevealCost's candidate walk
	// with the either/or branch a spell's additional cost carries.
	//
	// The activator names the cards in ActivateAbilityParams.RevealIDs
	// at announce, beside the discard and sacrifice picks. Revealing
	// moves nothing (CR 701.20b), so the cards stay in the hand and
	// are not kept out of any other component's reach. With
	// CountFromX the count IS the announced X, and DemandsX counts it.
	RevealCards *RevealCardsCost

	// RevealHand is "Reveal your hand" as a cost (#3250, CR 602.2b /
	// 701.20a) — Sasaya, Orochi Ascendant's "Reveal your hand: If you
	// have seven or more land cards in your hand, flip Sasaya." The
	// whole hand is the clause, so there is no count to announce and no
	// card to name; the activator picks nothing. It is paid at
	// activation (CR 601.2h), so every opponent sees the hand before
	// they may respond and a countered ability has still shown it.
	// Revealing moves nothing (CR 701.20b), and an empty hand pays it
	// (CR 118.3) with nothing to show. See payRevealHandCostLocked in
	// reveal_hand_cost.go. An ACTIVATED ability only, like RevealCards.
	RevealHand bool

	// RevealThis is "Reveal this card from your hand" as a cost: Forecast
	// (CR 702.57a), Sky Hussar's "Tap two untapped white and/or blue creatures
	// you control, Reveal this card from your hand: Draw a card." The card
	// shown is the ability's own source, in the hand it is activated from; it is
	// shown to every player as the cost is paid (CR 601.2h), before anyone may
	// respond, and a countered ability has still shown it. Revealing moves
	// nothing (CR 701.20b). See payRevealThisCostLocked in reveal_this_cost.go.
	// An ACTIVATED ability only, like RevealCards and RevealHand.
	RevealThis bool

	// RevealSecretChoice is "Reveal the creature type you chose" as a
	// cost (A Killer Among Us, secret_choice.go): the word the source's
	// controller secretly chose for it is shown to the table as the cost
	// is paid. Payable only by the player who chose it.
	RevealSecretChoice bool
	// UninstallResult is "Uninstall a <n> from this creature" (Socketed
	// Sprocketer, S9-03, dice_stored.go): one result n stored on the source
	// (Card.StoredDice) is removed. Zero is no such component.
	UninstallResult int

	// ReturnToHand returns permanents the activator controls to their
	// OWNERS' hands as part of the cost (#1213) — Quirion Ranger's
	// "Return a Forest you control to its owner's hand", Master
	// Transmuter's artifact, Meloku the Clouded Mirror's land. Nil
	// means no such component. See ReturnToHandCost in
	// return_cost.go.
	//
	// The activator names the permanents in
	// ActivateAbilityParams.ReturnIDs at announce, beside the
	// sacrifice, tap and crew picks. Two rules ride along and are
	// enforced in ActivateCatalogAbility rather than asked of each
	// card:
	//
	//	CR 118.3   a board that cannot produce Count matches cannot
	//	           activate the ability at all.
	//	CR 601.2h  the move settles without a prompt, so a commander
	//	           returned this way is not offered the command zone
	//	           mid-announce — payReturnToHandCostLocked says why.
	//
	// Paid with the sacrifices, BEFORE the ability is on the stack,
	// so the leaves-the-battlefield triggers it queues are drained
	// above the ability (CR 603.3b). The source may be a legal pick
	// when the filter admits it, which is why the activation path
	// drops its `source` pointer afterwards exactly as it does after
	// a sacrifice.
	ReturnToHand *ReturnToHandCost

	// ExilePermanents exiles permanents the activator controls as part
	// of the cost (#1600) — The Soul Stone's "{6}{B}, {T}, Exile a
	// creature you control: Harness The Soul Stone", Altar of Bhaal's
	// and City of Shadows'. Nil means no such component. See
	// ExilePermanentsCost in exile_permanent_cost.go.
	//
	// ReturnToHand one destination over, sharing its candidate walk and
	// validator, and named at announce the same way, in
	// ActivateAbilityParams.ExilePermanentIDs. Paid with the returns,
	// BEFORE the ability is on the stack, so the leaves-the-battlefield
	// triggers it queues resolve above the ability (CR 603.3b). Not a
	// sacrifice — no EventSacrifice, and nothing dies — and not
	// ExileCards, which exiles cards out of a hand or a graveyard.
	ExilePermanents *ExilePermanentsCost

	// ExileSelf exiles the SOURCE CARD from the zone the ability was
	// activated from, as part of the cost — scavenge's "Exile this
	// card from your graveyard" (CR 702.97a), embalm's and
	// eternalize's (CR 702.128a / CR 702.129a). #1221.
	//
	// DiscardSelf's sibling, one zone over, and written as a second
	// bit rather than as a zone on one "the source pays" component
	// because the two are different rules: discarding is a CR 701.9
	// keyword action that puts the card in a graveyard and fires
	// EventDiscardCard (and, for cycling, EventCycle); exiling as a
	// cost is a plain CR 406 move that fires neither. A card file
	// that wanted "discard this from your graveyard" would be
	// writing a card that does not exist.
	//
	// It FOLLOWS THE ABILITY'S ZONE (#1404): from the graveyard it is
	// scavenge's and embalm's "from your graveyard", and from the
	// battlefield it is Perpetual Timepiece's "Exile this artifact" —
	// a permanent leaving the battlefield, which fires leaves-the-
	// battlefield triggers and never dies triggers. Register refuses
	// the component on an ability that functions from any other zone
	// (ExileSelfZoneSupported), exactly as it refuses DiscardSelf off
	// the hand. Paid last, with the discards, because it moves the source and
	// invalidates it; the effect that follows reads the card back
	// out of EXILE by instance ID (LookupCardForEffect), which is
	// where the cost has just put it.
	ExileSelf bool

	// ReturnSelf returns the SOURCE PERMANENT to its owner's hand as
	// part of the cost (#2028) — Gossamer Chains' "Return this
	// enchantment to its owner's hand:", Shigeki, Jukai Visionary's
	// "{1}{G}, {T}, Return Shigeki to its owner's hand:". CR 602.2b
	// runs CR 601.2h for an ability, so the return is paid at announce
	// with the rest of the cost, and the permanent is in its owner's
	// hand before anyone can respond.
	//
	// SacrificeSelf's and ExileSelf's sibling, and NOT ReturnToHand
	// with a filter: a CardPredicate cannot name the ability's source,
	// so "this enchantment" could not be told from another copy of the
	// same card. Nothing is chosen, so it rides no params and no wire
	// pick, exactly as ExileSelf rides none.
	//
	// Battlefield only: AbilityNeedsPermanentSource names it, so
	// effects.Register refuses it on an ability that functions from
	// any other zone. The source pays one component (CR 118.3), so
	// the activation refuses it as a sacrifice, return or exile pick
	// as well. Paid with ReturnToHand, through the same payer and the
	// same CR 903.9b question asked before the payment (ADR 0115): a
	// commander that returns itself is offered the command zone. The
	// permanent leaves the battlefield, so leaves-the-battlefield
	// triggers see it and its last-known information is recorded
	// (CR 608.2h); in the hand it is a new object (CR 400.7), so the
	// effect reads "this permanent" through the item's SourceObject,
	// which is stamped before the payment.
	ReturnSelf bool

	// BottomSelf puts the SOURCE PERMANENT on the bottom of its
	// owner's library as part of the cost (#2726) — Timestream
	// Navigator's "{2}{U}{U}, {T}, Put this creature on the bottom of
	// its owner's library:". ReturnSelf's sibling one zone over, with
	// the same shape: paid at announce (CR 602.2b, CR 601.2h), so the
	// permanent is gone before anyone can respond; the leaves-the-
	// battlefield triggers see it leave; the effect reads "this
	// permanent" through the item's SourceObject, stamped before the
	// payment (last-known information, CR 608.2h; the library card is
	// a new object, CR 400.7). Battlefield only
	// (AbilityNeedsPermanentSource), one component per permanent
	// (CR 118.3), and a commander is asked CR 903.9b first (ADR 0115).
	BottomSelf bool

	// GraveyardSelf puts the SOURCE CARD into its owner's graveyard as
	// part of the cost, from the top of a library (S82 GAP12, #6479):
	// owner answer Q34's reading of Stroopwafel Cafe's Food ability,
	// "Sacrifice this artifact" on a card that is not a permanent and so
	// cannot be sacrificed (CR 701.21a). It is not a sacrifice and not a
	// mill: no EventSacrifice, nothing "milled". Paid at announce with the
	// other self-moving components (CR 602.2b, 601.2h), so the card is
	// gone before anyone can respond and the ability is usable once per
	// top card. Library only (GraveyardSelfZoneSupported); one component
	// per card (CR 118.3). See graveyard_self_cost.go.
	GraveyardSelf bool `json:",omitempty"`

	// ExileGrantor exiles the permanent that GRANTED this ability as
	// part of the cost (#4000) — The Dominion Bracelet's equipped
	// creature has "{15}, Exile The Dominion Bracelet: …". The ability
	// is the recipient's (CR 113.10, ADR 0093), so ExileSelf would
	// exile the creature; this names the row's grantor instead
	// (AbilityOrigin.GrantedBy), read when the activation names the row.
	// Paid at announce like every other component (CR 602.2b, 601.2h),
	// so the grantor is gone before anyone can respond, and the ability
	// on the stack is independent of it (CR 113.7a).
	//
	// Only on a granted row: effects.Register allows it only in an
	// AbilityGrant bundle given to battlefield permanents, never on a
	// card's own ability, and never beside a component that picks
	// permanents (the grantor would be a pick no list could tell from
	// another). The activation refuses a row with no grantor, a grantor
	// no longer on the battlefield, and one the same payment already
	// moves (CR 118.3). See exile_grantor_cost.go.
	ExileGrantor bool

	// ExileNamed exiles every permanent the activator controls with a
	// card type and one of the listed names as part of the cost (#5683):
	// The Book of Vile Darkness's "{T}, Exile The Book of Vile Darkness
	// and artifacts you control named Eye of Vecna and Hand of Vecna".
	// The board decides the set, so nothing is announced, and an empty
	// set is still a payable cost. The source is never in it (ExileSelf
	// pays for the source). What it exiled is recorded on
	// PaidCost.Exiled. See exile_named_cost.go.
	ExileNamed *ExileNamedCost

	// TapGrantor taps the permanent that GRANTED this ability as part of
	// the cost: Fishing Pole's equipped creature has "{1}, {T}, Tap
	// Fishing Pole: …". Same grantor as ExileGrantor (AbilityOrigin.
	// GrantedBy), same rule that only a granted battlefield row has one,
	// but the grantor stays where it is and an already tapped grantor
	// can't pay (CR 118.3). Tapping a permanent that isn't a creature
	// isn't the {T} symbol (CR 302.6 is about the source), so no
	// summoning-sickness check is made on it. Paid with the ability on
	// the stack, so a "becomes tapped" watcher goes above it. See
	// tap_grantor_cost.go.
	TapGrantor bool
	// SacrificeGrantor sacrifices the permanent that GRANTED this ability
	// as part of the cost — Deconstruction Hammer's equipped creature has
	// "{3}, {T}, Sacrifice Deconstruction Hammer: …". ExileGrantor's
	// sibling, one verb over: the grantor goes through the ordinary
	// sacrifice payment (CR 701.21a), so it must be controlled by the
	// payer — an Equipment whose controller differs from the creature's
	// controller can't pay it. Only on a granted row; see
	// sacrifice_grantor_cost.go.
	SacrificeGrantor bool

	// UnattachEquipment is "Unattach an Equipment from <this>" as a cost
	// (#4799, ADR 0020's 2026-11-02 amendment) — Captain America, First
	// Avenger's "{3}, Unattach an Equipment from Captain America:". The
	// number of Equipment the cost unattaches; zero means no such
	// component, which is every other ability. effects.Register admits
	// only 1, the one printed count. See unattach_cost.go.
	//
	// The activator names the Equipment in
	// ActivateAbilityParams.UnattachIDs at announce, beside the other
	// picks: each must be an Equipment attached to the source right now
	// (CR 701.3d), whoever controls it. Unattaching moves nothing — the
	// Equipment stays on the battlefield — so the pick is excluded from
	// no other component. Battlefield only (AbilityNeedsPermanentSource).
	//
	// A divided amount may read the pick: DivideAmountArgs.Unattached is
	// the announced list, so "damage equal to that Equipment's mana value
	// divided as you choose" is sized from the Equipment the same
	// announcement names (CR 601.2b's "a choice that player would make
	// later" made at announce).
	UnattachEquipment int

	// UnattachThis is "Unattach this Equipment" as a cost (S82 OLD
	// batch 26, Sunforger's "{R}{W}, Unattach this Equipment:"; CR
	// 701.3d). The ability's own source is the Equipment that is
	// unattached, paid at announce with the rest of the cost through
	// UnattachForEffect, so a "becomes unattached" watcher sees it and
	// the Equipment stays on the battlefield. A cost is not partially
	// payable (CR 118.3): an Equipment attached to nothing can't pay it,
	// so activation is refused then. Battlefield only
	// (AbilityNeedsPermanentSource). Data, no pick to announce.
	UnattachThis bool

	// UnattachGrantor is "Unattach <the Equipment that granted this
	// ability>" as a cost (S82 OLD batch 67, Toralf's Hammer's equipped
	// creature has "{1}{R}, {T}, Unattach Toralf's Hammer: …"; CR 701.3d).
	// The grantor is the object that granted the row (AbilityOrigin.
	// GrantedBy, the one TapGrantor and ExileGrantor read), unattached at
	// announce through UnattachForEffect so a "becomes unattached" watcher
	// sees it, and it stays on the battlefield. A grantor attached to
	// nothing can't pay it (CR 118.3). Only a granted battlefield row has
	// one. Data, no pick to announce. See unattach_cost.go.
	UnattachGrantor bool

	// Exert is "Exert this creature" as a cost (ADR 0130 §4, owner
	// decision 3; CR 701.43a): Steward of Solidarity's "{T}, Exert this
	// creature:", Angel of Condemnation's "{2}{W}, {T}, Exert this
	// creature:". CR 602.2b runs CR 601.2h for an ability, so it is paid
	// at announce with the rest of the cost, through exertLocked, the one
	// path that exerts: the source won't untap during the ACTIVATOR's
	// next untap step, the turn's tally records it, and EventExert fires
	// with no attack target, so a "whenever you exert a creature" payoff
	// sees it and a "when you do" linked to an attack never does.
	//
	// It can always be paid while the source is on the battlefield: a
	// permanent can be exerted untapped, tapped, or already exerted this
	// turn (CR 701.43b, ruling 7), and every exert before the activator's
	// next untap step expires at that one step. Nothing is chosen, so it
	// rides no params. Battlefield only (CR 701.43c):
	// AbilityNeedsPermanentSource names it.
	Exert bool

	// ExileCards is "Exile N <kind> cards from your graveyard" or
	// "… from your hand" as a cost (#1297) — Grim Lavamancer's
	// "Exile two cards from your graveyard", Moorland Haunt's "a
	// creature card", Holistic Wisdom's "a card from your hand". Nil
	// means no such component. See ExileCost in exile_cost.go, which
	// #1283 built for the mana ability's owner (Cadaverous Bloom);
	// this is the CR 602 owner of the same component, with the same
	// candidate walk, validator and payer.
	//
	// ExileSelf's sibling and not the same thing: ExileSelf names the
	// source and asks nothing, this names OTHER cards and the
	// activator chooses them. DiscardCards' sibling and not the same
	// thing either: an exiled card is not discarded, fires no
	// EventDiscardCard, and madness never sees it.
	//
	// The activator names the cards in ActivateAbilityParams.ExileIDs
	// at announce (CR 602.2b), beside the discard picks. Paid with the
	// discards, after every component that needs the source where it
	// was, and recorded on PaidCost.Exiled so an effect that reads
	// "the exiled card" (Holistic Wisdom, Dread Defiler) finds it.
	ExileCards *ExileCost

	// PutFromHandOnLibraryTop is "Put a card from your hand on top of
	// your library" as a cost (ADR 0109 §7, #1902) — Penance,
	// Leashling, Hidden Retreat. The count of cards; zero means no
	// such component. Every printed clause says "a card", so there is
	// no predicate and no func, and the ADR 0041 closure ratchet gains
	// no route.
	//
	// The activator names the cards in ActivateAbilityParams.TopIDs
	// (`top_ids`) at announce (CR 602.2b): cards in their hand, never
	// the source and never a card the same payment discards or exiles
	// (CR 118.3). Paid with the discards, through the one exit
	// primitive, to the top of the activator's library; the activator
	// keeps knowing the card. It is not a discard, so it fires no
	// discard trigger and madness never sees it. See library_cost.go.
	PutFromHandOnLibraryTop int

	// ExileFromLibraryTop is "Exile the top N cards of your library"
	// as a cost (ADR 0109 §7, #1902) — Seasoned Tactician's four,
	// Arc-Slogger's ten, Phyrexian Devourer's one. Zero means no such
	// component. There is nothing to choose, so it rides no params or
	// wire field.
	//
	// CR 118.3: a library of fewer than N cards can't pay it, and the
	// activation is refused. CR 601.2h: a cost that moves objects from
	// the library to a public zone is paid after every other cost, so
	// it is paid last, with a random discard. The cards are recorded
	// on PaidCost.Exiled, top first, so an effect that reads "the
	// exiled card" finds it (CR 400.7j). effects.Register refuses it
	// beside PutFromHandOnLibraryTop, which no printed card has: the
	// put would change which cards are on top. See library_cost.go.
	ExileFromLibraryTop int

	// Mill is "Mill N cards" as a cost (#3845, ADR 0020's 2026-10-15
	// amendment; CR 701.17a) — The Warring Triad's and Millikin's
	// "{T}, Mill a card:", Rot Farm Skeleton's "Mill four cards:".
	// Zero means no such component. Nothing to choose, so it rides no
	// params and no wire pick.
	//
	// ExileFromLibraryTop's sibling, and NOT the same cost: an exile
	// is a plain CR 406 move to a public zone, a mill is the CR 701.17a
	// keyword action, so it goes through the mill door
	// (MillNForEffect). The CR 614 window on the amount (Bruvac the
	// Grandiloquent) and on each card (Rest in Peace, Leyline of the
	// Void) therefore applies, "whenever you mill" payoffs see it, and
	// a milled commander is offered the command zone afterwards
	// (CR 903.9a).
	//
	// CR 701.17b / 118.3: a player can't pay a cost that mills more
	// cards than their library holds, so a library of fewer than N
	// cards refuses the activation (ErrCantPayLibraryCost) and the
	// enumerator and the view never offer it. CR 601.2h: a cost that
	// moves objects from the library to a public zone is paid after
	// every other cost, so it is paid last. effects.Register refuses
	// it beside ExileFromLibraryTop, which no printed card has.
	Mill int

	// Either is an either/or part of the cost (#4566, ADR 0100's
	// 2026-10-30 amendment): Bullseye, Death Dealer's "{3}, {T},
	// Sacrifice an artifact or discard a nonland card:". The rest of
	// this cost is paid as always, and exactly ONE branch is paid with
	// it; the activator announces which as ActivateAbilityParams.
	// CostBranch (CR 602.2b runs CR 601.2b, where the intention to pay
	// a cost is announced). Nil means no such part, which is every other
	// ability.
	//
	// A branch is plain data (AbilityCostBranch): a sacrifice, a
	// discard or (forage's, #5184) a graveyard exile, and the rest of the
	// cost carries none of those clauses, which effects.Register enforces. ChosenAbilityCost builds the announced
	// branch into the ordinary clause, so the validator, the payer, the
	// enumerator and the view all see one ordinary cost
	// (ability_cost_either.go). Data rather than a nested AbilityCost,
	// whose clauses hold predicate funcs: no new route from Game to a
	// closure (ADR 0041).
	Either []AbilityCostBranch

	// Forage marks Either as the forage keyword action (CR 701.61a,
	// #5184): Camellia, the Seedmiser's "{2}, Forage:". Either is then
	// ForageAbilityBranches — exile three cards from your graveyard, or
	// sacrifice a Food — built by effects.Forage, and the activation,
	// once it has paid the branch, records PaidCost.Foraged and emits
	// EventForage (forage.go). ChosenAbilityCost keeps the mark on the
	// folded cost. A cost may have only one either/or part, so a
	// forage sits beside no other OrCost.
	Forage bool

	// RollDie is "Roll a d<RollDie>" as a cost component (#5682): Clay
	// Golem's "{6}, Roll a d8: Monstrosity X, where X is the result".
	// The number is the die's sides; zero is every other cost. Nothing
	// to choose and nothing that can make it unpayable. It is a cost
	// with a random element, so it is paid after every other component
	// (CR 601.2h, CR 602.2b), through the one dice door (dice_roll.go):
	// the roll is a replaceable event, "whenever you roll" sees it, and
	// the kept result is written to PaidCost.Rolled for the effect to
	// read (effects.RollDieCost, Context.CostRoll). See dice_cost.go.
	// Never a mana ability's cost: no such card is printed, and the
	// mana path does not pay it.
	RollDie int
}

// DemandsX reports whether the ability's mana component contains
// {X}, and is therefore an ability the activator announces a value
// for at CR 602.2b.
//
// X used to live in the MANA component and nowhere else. #1213 and
// #1421 added two cost-component owners, the same shape the cast path
// has always had: a spell grows an X outside its printed cost with Toxic
// Deluge's "pay X life" (AdditionalCost.PayLifeX) and with waterbend
// (TapPermanentsCost); Grim Hireling's "{B}, Sacrifice X Treasures"
// and Apothecary White's "Tap X untapped Foods" are that on an
// ability. So the question is asked of the COST rather than of the
// cost string, and every consumer — the view,
// the enumerator, the client — still derives "does this prompt for X"
// from the declared components rather than from a flag a card file
// could forget to set.
//
// XSlots is deliberately NOT widened with them: a sacrifice or tap
// clause's X buys permanents, not generic mana, so the mana component
// stays the same at every announced X.
//
// ADR 0129 §2: "Pay X {E}" (EnergyX) is a third such owner — Sphinx of
// the Revelation's "{W}{U}{U}, {T}, Pay X {E}: Draw X cards".
func (c AbilityCost) DemandsX() bool {
	return c.XSlots() > 0 || (c.PlayerCounter != nil && c.PlayerCounter.X) || SacrificeCountFromX(c.SacrificeOther) || TapOthersCountFromX(c.TapOthers) || c.EnergyX || c.LifeX || c.LoyaltyX || c.BlightX || SacrificeManaValueX(c.SacrificeOther) ||
		DiscardCountFromX(c.DiscardCards) || DiscardManaValueX(c.DiscardCards) || RevealCardsCountFromX(c.RevealCards) ||
		ExileTotalManaValueX(c.ExilePermanents) || ExileManaValueX(c.ExileCards)
}

// LoyaltyCounter is the counter kind a loyalty cost is paid in:
// LoyaltyCounterKind when set, otherwise loyalty (CR 606.4).
func (c AbilityCost) LoyaltyCounter() string {
	if c.LoyaltyCounterKind != "" {
		return c.LoyaltyCounterKind
	}
	return CounterLoyalty
}

// LoyaltyDelta is the loyalty counters an activation of this cost puts
// on (positive) or removes from (negative) its source when X is
// announced as x (CR 606.4): the printed amount, less x for a −X cost
// (LoyaltyX, CR 107.3a). Zero for an ability with no loyalty
// component, which is also the [0] cost — the caller asks Loyalty !=
// nil for "is this a loyalty ability".
func (c AbilityCost) LoyaltyDelta(x int) int {
	if c.Loyalty == nil {
		return 0
	}
	n := *c.Loyalty
	if c.LoyaltyX && x > 0 {
		n -= x
	}
	return n
}

// XSlots is how many {X} tokens the mana component carries. Usually
// 1; Treasure Vault's "{X}{X}" is 2, and the total generic demand is
// XSlots * the announced X. An unparseable cost reports 0 — the
// activation path rejects it separately rather than guessing.
func (c AbilityCost) XSlots() int {
	if c.Mana == "" {
		return 0
	}
	cost, err := ParseCost(c.Mana)
	if err != nil {
		return 0
	}
	return cost.XSlots
}

// FloorX is the smallest legal announcement for this cost: MinX when
// the card prints a floor, zero otherwise. Zero for a cost with no
// {X} at all, which is the only value the engine accepts there.
func (c AbilityCost) FloorX() int {
	if !c.DemandsX() || c.MinX < 0 {
		return 0
	}
	return c.MinX
}

// ActivatedAbilityShape is one activated ability on a permanent, as
// the game package consumes it. Mirrors effects.ActivatedAbility,
// which lives in the catalog package (the same import-cycle dodge
// ManaAbilityShape uses).
type ActivatedAbilityShape struct {
	// Label is the oracle text of the ability, shown in the
	// activation menu: "Sacrifice a creature: Goblin Bombardment
	// deals 1 damage to any target."
	Label string

	// DividesSacrificedKeywords marks "Distribute the sacrificed
	// creature's keyword abilities among any number of other target
	// creatures" (Some Disassembly Required, S82 GAP12): the activation
	// announces a division of the creature its sacrifice cost names
	// (ActivateAbilityParams.KeywordDivision, keyword_division.go).
	DividesSacrificedKeywords bool

	// Keyword marks the row as part of a keyword ability written as
	// rows (S82 GAP12, keyword_abilities.go): the keyword's CR 702 name,
	// lower case ("crew", "level up"). Optional: ActivatedRowKeyword also
	// reads the keyword flags below and the label. Catalog data; not
	// persisted.
	Keyword string

	Cost AbilityCost

	// Targets is the ability's target clause, validated at announce
	// and re-checked at resolution exactly as a spell's is. Nil for
	// untargeted abilities.
	Targets *TargetSpec

	// Modes is the CR 700.2 mode clause of a modal activated ability
	// ("{4}, {T}: Choose one — double the counters on target
	// permanent; double the counters you have"). The same
	// game.ModeSpec a modal spell and a modal triggered ability
	// declare — one struct, three owners (#764, ADR 0065 §3).
	//
	// Chosen at ACTIVATION with the targets (CR 602.2b), in the same
	// message, because activating an ability is one indivisible step
	// and there is nobody to prompt: the player who activates is the
	// player who chooses. Validated exactly as a cast's modes are;
	// each chosen occurrence contributes its option's target clauses
	// to the announcement, in mode order.
	//
	// Nil for every ability that is not modal, which is nearly all of
	// them. Added by #764.
	Modes *ModeSpec

	// SorcerySpeed marks "activate only as a sorcery" (CR 602.5d).
	//
	// It is the ability's OWN clause and not the verdict: since
	// #1208 a per-player statement may open the window on an ability
	// that declares this (The Wandering Emperor, Leonin Shikari) or
	// shut one that does not. `Game.ActivationTimingOpenLocked` is
	// the verdict, and it is the only thing that should be asked
	// "may this be activated right now".
	SorcerySpeed bool

	// SplitSecond is "This can't be responded to" on an activated
	// ability (S82 GAP11 seam S11-13, The Fearsome Flock's "split second
	// level up {2}{U}"). CR 702.61a defines split second for a spell; an
	// ability that has it is read the same way: as long as the ability is
	// on the stack, players can't cast other spells or activate abilities
	// that aren't mana abilities. The activation stamps
	// StackItem.SplitSecond, the one fact every split-second gate already
	// reads (split_second.go), so nothing downstream changed.
	SplitSecond bool `json:",omitempty"`

	// Equip marks the CR 702.6 equip ability. Set by
	// effects.EquipAbility and by no other card file.
	//
	// It names a keyword rather than adding a kind: equip is still
	// an ordinary activated ability with a mana cost, a target
	// clause and a sorcery-speed gate (attachments.go says so at
	// length, and that is unchanged). What this field buys is that
	// a card which speaks ABOUT equip abilities — Leonin Shikari's
	// "you may activate equip abilities any time you could cast an
	// instant" (#1208) — can find them, instead of matching on the
	// label's spelling.
	Equip bool

	// ClassLevel marks a Class's "{cost}: Level N" ability (CR 716.2a). Set by
	// effects.LevelUp. It gates nothing (the level and sorcery timing are the
	// ability's Condition); it is the ability's NAME for a spend restriction,
	// "spend this mana only to ... gain a Class level" (Sorcerer Class,
	// ManaRestrictClassLevel, matched against ManaSpendContext.ClassLevel).
	ClassLevel bool
	// ClassLevelTo is the level a ClassLevel ability makes its Class
	// (CR 716.2b, "this Class's level becomes N"): 2 for "{2}{G}: Level
	// 2". Set by effects.LevelUp beside ClassLevel; it names which of
	// the Class's gated abilities the activation turns on, for the view
	// (ClassLevelPurposesPtr, #7080). Zero on every other ability.
	ClassLevelTo int
	// LevelStatic is what a static the level turns on does, when the
	// card declares it (effects.LevelUpWithStatic, #7080): a gated static
	// has no Purpose of its own. Read by ClassLevelPurposesPtr alone.
	LevelStatic Purpose

	// Reconfigure marks both CR 702.151a reconfigure abilities, the
	// attach and the unattach. Set by effects.Reconfigure and by no
	// card file. The engine reads it for CR 702.151b (a printed
	// reconfigure Equipment stops being a creature while attached) and
	// CR 301.5c (an Equipment creature may equip only with
	// reconfigure); see reconfigure.go. Not an equip ability.
	Reconfigure bool

	// UntapSelf marks a row whose whole effect is untapping its own
	// source: Basalt Monolith's "{3}: Untap this artifact", Grim
	// Monolith's {4}. Declared by hand on the card file, like Purpose,
	// and read by nothing in the engine. The heuristic reads it to tell
	// a self-untap that pays for itself from one that only trades mana
	// for mana (#2500): it cannot see an effect, only the wire.
	UntapSelf bool

	// Zones is the set of zones this ability functions from
	// (CR 113.6 — an ability works only where it says it does).
	// Nil means the BATTLEFIELD, which is every ability written
	// before this field existed and nearly every ability there will
	// ever be.
	//
	// A slice rather than a FromHand bool, and per-ABILITY rather
	// than per-card, because the cards immediately behind cycling
	// want other zones and want them one entry at a time:
	// Reassembling Skeleton and Drownyard Temple activate from the
	// graveyard, and Eternal Dragon prints a hand ability
	// (plainscycling) and a graveyard ability on one card.
	// ADR 0062 Decision 1.
	//
	// ActivateCatalogAbility checks it AFTER the index lookup and
	// before anything is validated or paid (ErrActivationZoneNotAllowed),
	// so there is one activation path with a zone dimension rather
	// than a second entry point for hand abilities. A cost component
	// that names the source as a permanent — Tap, SacrificeSelf,
	// Crew, Loyalty — is refused at effects.Register on an ability
	// that declares a non-battlefield zone, not silently at runtime.
	Zones []ZoneKind

	// Cycling marks this ability as the card's CYCLING ability
	// (CR 702.29a). Activating it is "cycling a card" (CR 702.29b),
	// which emits EventCycle beside the cost's EventDiscardCard so
	// Astral Slide / Drake Haven-style watchers can see it.
	//
	// A declarative bit rather than a name match on the label: the
	// event has to be a fact about what the card printed, and a
	// typecycling ability ("Basic landcycling {2}") is a cycling
	// ability too even though its effect searches rather than draws.
	Cycling bool

	// Unearth marks the CR 702.84a unearth ability (S82 GAP11 seam S11-03),
	// set by effects.Unearth and effects.UnearthPaying and by no other card
	// file: "the unearth cost of the first unearth ability you activate each
	// turn" (Highway Reaver) is a fact about what the card printed or gained,
	// so it is a declarative bit, never a label match.
	Unearth bool

	// Condition is the ability's other activation instructions
	// (CR 602.1b): "Activate only if an opponent controls four or
	// more lands" (Tectonic Edge), "Activate only during your turn"
	// (Sanctum of Eternity). Nil means none, which is nearly every
	// ability. ADR 0020's #743 addendum.
	//
	// The contract is ManaAbilityShape.Condition's, word for word:
	// READ-ONLY, and it runs under g.mu — held for write by
	// ActivateCatalogAbility, for read by the view and the legal
	// enumerator — so it reads *ForEffect accessors and g.Turn /
	// g.Seats directly, never a public locking accessor
	// (g.ActivePlayer deadlocks the activation). `controller` is the
	// activating player, the "you" of the printed text; `source` is
	// the permanent's instance ID, enough to read a per-source count
	// later without changing the signature.
	//
	// Checked once, in ActivateCatalogAbility, right after the timing
	// check and before X, the loyalty checks, the costs and the
	// targets, so a false return is ErrConditionNotMet with nothing
	// paid (CR 602.5). Never re-checked at resolution: an activation
	// instruction is not part of the effect (CR 602.1b).
	//
	// Every viewer receives the view's condition_unmet flag, so a
	// condition must read only public information (board counts,
	// graveyard and hand sizes, life, the turn and the step).
	//
	// SorcerySpeed stays a separate flag: some cards print both
	// (Speaker of the Heavens), and the two fail with different
	// errors.
	Condition func(g *Game, controller, source uuid.UUID) bool

	// ActiveWhen is the CR 716 / 719 / 721 / 709.5 designation gate:
	// this ability exists only while the permanent has the
	// designation named — a Case's "Solved — {1}{B}, Sacrifice this:
	// …" is CaseSolved(). The zero value is "no gate".
	//
	// It is NOT Condition. Condition is CR 602.1b, an activation
	// instruction on an ability the permanent HAS ("activate only if
	// an opponent controls four or more lands"), and the view renders
	// it greyed with condition_unmet. A designation gate says the
	// ability is not there at all, so it is absent from
	// ActivatedAbilitiesForCard — and therefore from the activation
	// path, the legal-move enumerator and the wire — rather than
	// offered and refused.
	//
	// The level-up ability itself takes a Condition, not this: "{3}{U}:
	// Level 2" is printed on the Class from the moment it enters, and
	// CR 716.2a's "activate only if this Class is level 1" is an
	// activation instruction word for word.
	//
	// See designations.go and ADR 0071.
	ActiveWhen Designation

	// Exhaust marks an EXHAUST ability (#1181):
	//
	//	Exhaust — {4}: Earthbend 4.
	//	(Activate each exhaust ability only once.)
	//
	// One declarative bit and no per-card logic, exactly as Cycling
	// above is: the keyword IS the rule, and a card that wrote its own
	// "have I done this yet" check would be writing a rule the engine
	// has to enforce in three places anyway.
	//
	// What the bit buys, all of it in game.AbilityExhausted:
	//
	//   - per ABILITY, not per source. A card with three exhaust
	//     abilities (Loot, the Pathfinder) may activate each of them
	//     once, and activating the first must not lock the other two —
	//     which is why the record is keyed by the ability's label and
	//     not by the permanent.
	//   - for the whole GAME, not the turn. Game.Activations.Ever is
	//     never reset (activation_tally.go).
	//   - spent at the ANNOUNCE. An exhaust ability countered on the
	//     stack, or fizzled for want of a target, has been activated.
	//   - CR 400.7 all the way down: a flicker refreshes it, a phase-
	//     out would not, and a copy of the permanent has its own
	//     (CR 707.2).
	//
	// It is NOT Condition and NOT ActiveWhen. An exhausted ability is
	// still printed on the permanent and still enumerated by the card
	// — the view ships `exhausted` and greys the row, and
	// ActivateCatalogAbility refuses with ErrAbilityExhausted — where
	// a designation gate would make it absent entirely. A card that
	// prints BOTH (Bitter Work's "Exhaust — {4}: Earthbend 4. Activate
	// only during your turn.") sets this and Condition, and the two
	// are checked in that order.
	Exhaust bool

	// Boast marks a BOAST ability (CR 702.142a, #2697):
	//
	//	Boast — {1}{R}: Create a 2/1 red Dwarf Berserker creature token.
	//	(Activate only if this creature attacked this turn and only
	//	once each turn.)
	//
	// One declarative bit, built by effects.Boast, for the reason Exhaust
	// is one: the keyword IS two rules at once and a card file that wrote
	// them out would be writing a rule the engine enforces in three
	// places. Game.BoastBlock is the whole gate (boast.go), and
	// ActivateCatalogAbility, internal/legal and the view all read it.
	//
	// It is NOT Condition. A boast ability that cannot be activated is
	// still printed on the creature and still listed — the view ships
	// `boast_blocked` so the client can say WHICH half failed (it hasn't
	// attacked, or the ability has been used) — and the two halves
	// recover differently: one never until the creature attacks, the
	// other at the next turn. A card that also prints a true condition
	// sets both, checked in that order.
	Boast bool

	// PowerUp marks a POWER-UP ability (CR 702.193a, #4527):
	//
	//	Power-up — {4}{W}: Put two +1/+1 counters on this creature.
	//	(Activate each power-up ability only once. Reduce the cost by
	//	its mana cost if it entered this turn.)
	//
	// One declarative bit, built by effects.PowerUp, for the reason
	// Exhaust and Boast are: the keyword IS two rules, and the engine
	// enforces both in the places every activation is already priced
	// and gated (power_up.go):
	//
	//   - "Activate this ability only once" is Game.PowerUpUsed, read
	//     by ActivateCatalogAbility (ErrPowerUpUsed), internal/legal and
	//     the view (`power_up_used`). It reads the same per-object,
	//     per-label activation record exhaust reads, so a flicker makes
	//     a new object that may power up again (CR 400.7) and a restore
	//     keeps a spent one spent. Its own reader rather than Exhaust's,
	//     because an exhaust permission (Elvish Refueler) is not a
	//     power-up permission.
	//   - "If this permanent entered this turn, this ability's cost is
	//     reduced by this permanent's mana cost" is a reduction in the
	//     CR 601.2f pass (applyCostModifiersLocked), coloured symbols
	//     included (CR 702.193b, 118.7b–g), so the menu, the enumerator
	//     and the payment price it from one function.
	PowerUp bool

	// Ninjutsu marks a NINJUTSU ability (CR 702.49a) or a commander
	// ninjutsu ability, the variant of it (CR 702.49d), #5672. Built by
	// effects.Ninjutsu and effects.CommanderNinjutsu.
	//
	// Unlike Exhaust, Boast and PowerUp it gates nothing: the keyword's
	// rules are its cost, its zones and its effect, which the shape
	// already carries. The bit is the keyword's NAME, for a cost
	// modifier that prices "ninjutsu abilities" (Silver-Fur Master,
	// AbilityCostSubject.Ninjutsu) and must not match on label prose.
	Ninjutsu bool

	// WhileSearchingLibrary is "Activate only while searching your
	// library" (S10-17, #6479: Panglacial Shinobi's library ninjutsu): the
	// row functions from its owner's library (Zones) and may be activated
	// only while that player is answering an open search of it, for a card
	// the search can see (search_activate.go). The search prompt offers it
	// and the activation needs no priority, as a cast while searching does
	// (search_cast.go). Data; false for every other row.
	WhileSearchingLibrary bool `json:",omitempty"`

	// AnyTime is "Activate anywhere, anytime." (_____, S82 GAP12, #6479)
	// and owner answer Q34's window for Stroopwafel Cafe's Food ability
	// ("any time you could activate a mana ability", which in this engine
	// is any time the game is active: activate_mana_ability has no
	// priority gate). The row may be activated by a player who does not
	// hold priority (any_time_activation.go); "anywhere" is the row's
	// Zones. Everything else about the activation is the ordinary one:
	// costs, targets, the stack, split second (CR 702.61a still bars it).
	// Data; false for every other row.
	AnyTime bool `json:",omitempty"`

	// CommanderTax is "the commander tax applies" on an ability that
	// works from the command zone (S8-15, commander_followups.go): fixed
	// commander ninjutsu (The Multifaceted Phyrexian). Activated from the
	// command zone, the ability costs {2} more for each previous time its
	// activator has cast the card from the command zone (CR 903.8), and
	// the activation counts as one of those times for the next.
	CommanderTax bool

	// OnlyOnce is the ability's own "Activate only once." without the
	// exhaust keyword (#5221, CR 602.1b / 602.5b): Possessed Goat,
	// Haunted Screen. Once per OBJECT for as long as it stays one, read
	// from the per-object, per-label record exhaust reads, so a flicker
	// makes a new object that may activate it again (CR 400.7) and a
	// restore keeps a spent one spent.
	//
	// Its own bit rather than Exhaust, because the keyword is more than
	// the limit: "whenever you activate an exhaust ability", exhaust
	// cost modifiers and Elvish Refueler's permission all read Exhaust,
	// and none of them may see this. Game.OnlyOnceSpent is the gate
	// (activate_only_once.go); ActivateCatalogAbility
	// (ErrAbilityActivatedOnce), internal/legal and the view
	// (`once_used`) read it.
	OnlyOnce bool

	// CostModifiers are the ability's OWN cost clauses — "This ability
	// costs {1} less to activate for each legendary creature you
	// control" (Takenuma, Otawara, Boseiju), "This ability costs {1}
	// less to activate for each color of the creature it targets"
	// (Dragonfire Blade). #1296, ADR 0020 amendment 2026-09-24.
	//
	// The activation twin of CardDef.SelfCostModifiers ("THIS SPELL
	// costs …"), and for the same reason a separate slot rather than a
	// board modifier: the clause is part of the ability, so it prices
	// this ability and no other, and it functions wherever the ability
	// does (CR 113.6) — a channel land prices its discount from the
	// HAND, where a battlefield scan would never find it. Nil for
	// nearly every ability.
	//
	// Joined to the CR 601.2f pass beside the board's
	// activation-scoped modifiers (activeCostModifiersLocked), bound
	// to the ability's source with the activator as its controller, so
	// the order, the generic floor and the negative-amount refusal are
	// the same rules. A modifier here that reads the announced targets
	// sets ReadsTargets, and the price is then determined after the
	// targets (CR 602.2b → 601.2c before 601.2f) — the activation path
	// hands the targets in, and the enumerator and the view price per
	// target. CostModifier.Activations, SpecialActions and ActiveWhen
	// mean nothing in this slot; effects.Register refuses the last two.
	CostModifiers []CostModifier

	// Uncopyable is the ability's own "This ability can't be copied"
	// (Gogo, Master of Mimicry). #1574, ADR 0043 amendment
	// 2026-09-24, Decision 20.
	//
	// Stamped onto the stack item at activation (StackItem.Uncopyable)
	// and read in ONE place: CopyAbilityForEffect, the only door an
	// ability copy is made through, refuses the item. It is not a
	// targeting restriction. "Copy target activated ability" can still
	// target it, exactly as a counterspell can target a spell that
	// can't be countered: the copy simply isn't made.
	Uncopyable bool

	// AnyPlayer is the ability's own "Any player may activate this
	// ability" (CR 602.2, CR 602.1b) — Xantcha, Sleeper Agent, Feral
	// Hydra, Excavation. ADR 0106 §1, #1793.
	//
	// The permission is part of the ability: a copy or a layer-6 grant
	// of the row carries it, and losing the ability loses it. Read in
	// ONE place, MayActivate (any_player_activation.go), which the
	// activation path, the legal-move enumerator and the view share.
	// Everything downstream already reads the activator: the costs are
	// the activator's to pay (CR 602.1a), the stack item is the
	// activator's (CR 113.8), and "you" in the effect is the activator
	// (CR 109.5). "This permanent's controller" is read off the source
	// (Context.SourcePermanent), live or last-known.
	//
	// effects.Register refuses it beside a {T}, loyalty, crew or
	// sacrifice-this component, and on an ability that functions from
	// anywhere but the battlefield: no printed any-player ability has
	// one, and who may tap somebody else's permanent is a rule nobody
	// has tested.
	AnyPlayer bool

	// OpponentsOnly is "Only your opponents may activate this ability"
	// (CR 602.2, CR 602.1b; Clergy of the Holy Nimbus): every player but
	// the permanent's controller, and not the controller. OwnerOnly is
	// "Only this creature's owner may activate this ability" (Personal
	// Incarnation): the owner alone, which is not the controller once the
	// card has been stolen. Both are read in MayActivate beside AnyPlayer
	// (ADR 0106 §1 amendment 2026-10-07, #1947), so the engine, the
	// enumerator and the view agree, and the activator is "you" in the
	// effect exactly as for AnyPlayer. At most one of the three is set.
	OpponentsOnly bool
	OwnerOnly     bool

	// GrantorOnly is "Only you may activate this ability" inside a
	// GRANTED ability (Martyrdom, ADR 0106 §1 amendment 2026-10-09,
	// #1947): the one player who may activate the row is the "you" of
	// the effect that granted it, recorded on the grant when the layer
	// pass wrote it (GrantedAbility.Activator), not the permanent's
	// controller, who may be somebody else by now. MayActivate reads it
	// from the row's AbilityOrigin. Register accepts it only in an
	// AbilityGrant bundle and refuses it beside the other three.
	GrantorOnly bool

	// DefendingPlayerOnly is "Only the player this creature is attacking
	// may activate this ability" (Capricopian, #6170, ADR 0106 §1
	// amendment 2026-11-25): the one activator is the player the source
	// is attacking right now (Card.AttackingTarget naming a seat), so a
	// creature that is not attacking, or is attacking a planeswalker or
	// a battle, has nobody who may. Its controller never may: a creature
	// cannot attack its own controller (CR 508.1b). Read in MayActivate
	// beside the other named activators, and refused beside them.
	DefendingPlayerOnly bool

	// EnchantedControllerOnly is "Only the controller of the enchanted
	// creature may activate this ability" (Merseine; #5458, S82): the one
	// activator is the controller of the permanent the source is attached
	// to, read through MayActivateForEffect (defined_cost_values.go),
	// which every caller of MayActivate asks. Refused beside the other
	// named activators.
	EnchantedControllerOnly bool `json:",omitempty"`

	// Purpose is what the ability does, as printed amounts (ADR 0126
	// §6): a loot's draw and discard, a sweep. On an AnyPlayer row it is
	// also what the row buys an activator who does not control the
	// source (ADR 0106 §1 decision 8). ControllerLosesLife is the
	// controller's life there, and on any other row the life one
	// activation loses its activator (#10344). The engine never reads
	// it; see Purpose.
	Purpose Purpose

	// MayQuestion is the ability's resolution-time "you may" when its
	// whole effect is optional — "Boast — {1}: You may have Arni's base
	// power become …" (Arni Brokenbrow, #2731). The question is asked
	// as the ability resolves (CR 608.2d), by the machinery an optional
	// trigger uses (ADR 0197 §10, optional_trigger.go): the activation
	// stamps StackItem.Optional, the resolution asks a trigger_prompt,
	// and "yes" runs Effect. Empty for every ability whose effect is
	// not a "you may" as a whole. Plain data: a "you may" in the
	// middle of an effect is effects.MayChoice instead.
	MayQuestion string

	// Effect runs at resolution against the live game. Same contract
	// as TriggeredAbility's stack items: never capture a *Card,
	// read what you need off the item and the game.
	Effect func(g *Game, item *StackItem) error
}

// CatalogActivatedAbilities returns the registered activated
// abilities for an oracle ID, or nil. Populated by the effects
// package at init, alongside the other catalog hooks.
var CatalogActivatedAbilities func(oracleID string) []ActivatedAbilityShape

// ActivatedAbilitiesForCard returns the activated abilities a card
// offers right now: its OWN (the instance-carried list, else its
// catalog entry's, designation-gated), then every ability a layer-6
// effect granted it (ADR 0093), in layer-6 order. Catalog-only: unlike
// mana abilities there's no synthetic fallback, because there's no
// ability every card of some type implicitly has.
//
// This one accessor is why internal/legal needs no change of its own:
// legal.Move enumeration, the client's context menu
// (protocol.CardView), the lobby's ability lookup and
// ActivateCatalogAbility itself all read through here, so the
// enumerator can never offer a bot a move the engine will refuse — the
// #544 hung-table failure mode. A permanent a CR 613.1f removal applies
// to offers none of its OWN abilities (a Clue token's crack is an
// activated ability like any other, and Darksteel Mutation takes it as
// it takes Sol Ring's) but keeps a grant the layer pass let survive.
//
// ADR 0071: an ability gated on a designation the permanent does not
// have is not on the permanent. Because every consumer reads through
// this one accessor, a Case's "Solved — {1}{B}, Sacrifice this Case: …"
// is absent from the activation path, the legal-move enumerator, the
// lobby lookup and the wire together.
//
// The body, and each row's stable ref, is activatedAbilityRows in
// granted_abilities.go.
func ActivatedAbilitiesForCard(c Card) []ActivatedAbilityShape { return activatedAbilitiesOf(&c) }

// activatedAbilitiesOf is ActivatedAbilitiesForCard without the copy
// (#1498).
func activatedAbilitiesOf(c *Card) []ActivatedAbilityShape {
	abs, _ := activatedAbilityRows(c, false)
	return abs
}

// ActivateAbilityParams carries the announce-time choices for a
// catalog activated ability.
type ActivateAbilityParams struct {
	// Ref is the stable ref of the row the activator meant (ADR 0093
	// Decision 5): "own:<i>", "grant:<bundle>:<i>:<n>". Checked against
	// the row at the index BEFORE anything is validated or paid; a
	// mismatch is ErrStaleAbilityRef and costs nothing. Empty is
	// accepted, as every client that predates it sends.
	Ref string

	// SacrificeIDs names the permanents paid to a SacrificeOther
	// cost: exactly the clause's count (SacrificeCostCount), each
	// once. Their order does not matter — the permanents leave as
	// one simultaneous exit (#747).
	SacrificeIDs []uuid.UUID

	// CrewIDs names the creatures tapped to pay a Crew cost, in the
	// order the activator picked them. Any number is legal; what
	// matters is that their total effective power clears the crew
	// number (CR 702.122a).
	CrewIDs []uuid.UUID

	// TapIDs names the permanents tapped to pay a TapOthers cost
	// (#758, #1421): exactly the clause's fixed Count, or exactly
	// XValue when its filter says CountFromX; each once, each untapped
	// and controlled by the activator, and never the source when the
	// clause prints "another". Their order does not matter.
	//
	// On the wire as `tap_ids`, the same name the cast path's
	// convoke taps ride under (CastSpellParams.TapIDs) — the same
	// question, asked of an activation instead of a cast.
	TapIDs []uuid.UUID

	// WaterbendIDs names the permanents tapped to pay part of a
	// Waterbend cost (#1310, CR 701.67a): any number from zero up to
	// the clause's budget (WaterbendBudget), each once, each an
	// untapped artifact or creature the activator controls. Each one
	// pays {1} of the waterbend cost's generic mana; the rest is paid
	// with mana as usual.
	//
	// Its own field and its own wire name (`waterbend_ids`) rather
	// than `tap_ids`, because the two are different questions:
	// TapIDs is a count a TapOthers cost DEMANDS (fixed or announced
	// as X), this is an optional discount a waterbend cost OFFERS, and
	// an ability printing both would need to say which tap paid which.
	WaterbendIDs []uuid.UUID

	// CounterSourceIDs names the permanents a RemoveCounters cost
	// removes from (#625). Exactly one for the "from a planeswalker
	// you control" form; empty (or the source's own ID) for the
	// self form; any number for the "from among artifacts you
	// control" form (#789), which is why it was a slice from the
	// start.
	CounterSourceIDs []uuid.UUID

	// CounterCounts is the per-permanent split, parallel to
	// CounterSourceIDs (#789): how many counters come off each. It
	// is what makes ONE payment shape cover all five printed forms
	// of the component.
	//
	// Empty means "the printed count, off the one permanent named"
	// — the shape every #625 client sends, and still the whole
	// answer for a fixed single-permanent cost. An among cost sends
	// counts summing to exactly N; a variable cost sends the count
	// the activator announced, which is the payment itself (CR
	// 601.2b's "announce the value of X", one component over).
	CounterCounts []int

	// DiscardIDs names the cards paid to a DiscardCards cost
	// (#660): exactly the clause's count, each once, each in the
	// activator's hand and each matching the clause. Never the
	// source of an ability activated FROM hand — a card cannot pay
	// for its own activation twice, and cycling's "Discard this
	// card" is the separate DiscardSelf component.
	//
	// Chosen at announce with the sacrifice and crew picks
	// (CR 602.2b), on the wire as `discard_ids`, exactly as a cast's
	// additional discard cost rides CastSpellParams.DiscardIDs.
	DiscardIDs []uuid.UUID

	// RevealIDs names the cards revealed to pay a RevealCards cost
	// (#2598): exactly the clause's N, or exactly XValue when it says
	// CountFromX; each once, each in the activator's hand and each
	// matching the clause's quality. Revealing moves nothing, so a
	// card here may also be named in DiscardIDs. On the wire as
	// `reveal_ids`, the name a cast's reveal pick already rides.
	RevealIDs []uuid.UUID

	// ExileIDs names the cards paid to an ExileCards cost (#1297):
	// exactly the clause's count, each once, each in the activator's
	// own hand or graveyard (the pile the clause names), each matching
	// the clause, never the source and never a card also named in
	// DiscardIDs (CR 118.3).
	//
	// Its own field and its own wire name (`exile_ids`) rather than
	// riding `discard_ids`, because the component is not a discard —
	// the same split activate_mana_ability made in #1283.
	ExileIDs []uuid.UUID

	// TopIDs names the cards paid to a PutFromHandOnLibraryTop cost
	// (ADR 0109 §7, #1902): exactly the clause's count, each once,
	// each in the activator's hand, never the source and never a card
	// also named in DiscardIDs or ExileIDs (CR 118.3). On the wire as
	// `top_ids`. Its own field because the card is neither discarded
	// nor exiled.
	TopIDs []uuid.UUID

	// ReturnIDs names the permanents paid to a ReturnToHand cost
	// (#1213): exactly the clause's Count, each once, each on the
	// battlefield under the activator's control and each matched by
	// the clause. Their order does not matter — each takes its own
	// route to its OWNER's hand.
	//
	// On the wire as `return_ids`, beside `sacrifice_ids` and
	// `tap_ids`: the same announce-time cost pause the client
	// already opens for those, not a new one.
	ReturnIDs []uuid.UUID

	// ExilePermanentIDs names the permanents paid to an ExilePermanents
	// cost (#1600): exactly the clause's Count, each once, each on the
	// battlefield under the activator's control, each matched by the
	// clause, and none also sacrificed or returned by the same payment
	// (CR 118.3).
	//
	// On the wire as `exile_permanent_ids`. Its own field rather than
	// `exile_ids`, which names CARDS in a hand or a graveyard: an
	// ability could print both clauses, and the two are validated
	// against different zones.
	ExilePermanentIDs []uuid.UUID

	// UnattachIDs names the Equipment paid to an UnattachEquipment cost
	// (#4799): exactly the cost's count, each once, each an Equipment
	// attached to the source. On the wire as `unattach_ids`. A divided
	// amount that reads the pick (DivideAmountArgs.Unattached) is sized
	// from this list, so the client must send it with the division.
	UnattachIDs []uuid.UUID

	// BlightIDs names the creature paid to a Blight cost (#4684):
	// exactly one, a creature the activator controls that can have
	// counters put on it (BlightOptionsForEffect). On the wire as
	// `blight_ids`, the name a cast's blight pick rides.
	BlightIDs []uuid.UUID

	// CounterKind is the kind a "remove a counter" cost of ANY kind
	// removes (Fain, the Broker), chosen at announce with the
	// permanent. Optional for a cost that prints its kind — if sent,
	// it must repeat that kind. One kind for the whole payment.
	CounterKind string

	// CounterKinds is the per-permanent kind, parallel to
	// CounterSourceIDs (#943): what an any-kind AMONG cost removes
	// from each permanent, when the parts do not share a kind.
	// Tekuthal, Inquiry Dominus' "Remove three counters from among
	// other artifacts, creatures, and planeswalkers you control" is
	// the only printed cost that needs it — a loyalty counter off a
	// planeswalker and two +1/+1 counters off a creature is one legal
	// payment, and no single CounterKind can say so.
	//
	// Empty is the ordinary case, including an any-kind payment whose
	// parts happen to share a kind: CounterKind says it, and every
	// client that predates this field keeps working. When both are
	// sent they must agree.
	CounterKinds []string

	// Targets are the ability's targets, validated against the
	// ability's clause list — or, for a modal ability, against the
	// clauses of the chosen modes (#764).
	Targets []TargetRef

	// TargetsStamped says Targets name their clauses, as on
	// CastSpellParams (#4497).
	TargetsStamped bool `json:"targetsStamped,omitempty"`

	// Distribution is the announced division for an ability whose
	// clause divides ("It deals 3 damage divided as you choose among
	// one, two, or three targets"), keyed by target id — CR 601.2d
	// through CR 602.2b, validated by the same settleDistribution the
	// cast path uses. Empty for every ability that divides nothing,
	// and for a lone target, which takes the whole amount. #1563.
	Distribution map[uuid.UUID]int

	// KeywordDivision is the announced division of the sacrificed
	// creature's keyword abilities among the targets, keyword ability ID
	// → target ID, for an ability that DividesSacrificedKeywords (S82
	// GAP12, keyword_division.go). A lone target may omit it.
	KeywordDivision map[string]uuid.UUID

	// Modes are the mode indexes announced for a modal activated
	// ability (CR 602.2b, CR 700.2), in the order chosen; a repeated
	// index is legal only when the ability's ModeSpec is Repeatable
	// (CR 700.2d). Empty for every non-modal ability, and non-empty
	// for one is rejected rather than ignored. Added by #764.
	Modes []int

	// XValue is the value announced for an {X} in the ability's mana
	// component (CR 602.2b). Chosen as part of ACTIVATING the
	// ability — after the source and the mode, before any cost is
	// paid — and locked from that moment: it rides onto the stack
	// item and nothing later can change it, which is what makes an
	// X ability's effect (Helm of Obedience's mill, Treasure Vault's
	// token count) a fact about the announcement rather than about
	// the board at resolution.
	//
	// The same slot on the cast path is CastSpellParams.XValue, and
	// the two are validated the same way: non-negative, zero unless
	// the cost actually has an {X}, and at least the cost's printed
	// floor.
	XValue int

	// PhyrexianLife is how many of the mana component's Phyrexian
	// symbols the activator is paying with 2 life each instead of
	// mana (CR 107.4f, plain and hybrid Phyrexian
	// symbols) — Birthing Pod's "{1}{G/P}", Solphim's
	// "{1}{R/P}{R/P}".
	//
	// A COUNT, not a list: the engine strikes the symbols a life
	// payment can actually save first (PhyrexianLifePlan), and
	// choosing between two symbols the pool can both pay changes
	// nothing but which colour is left floating.
	//
	// CR 602.2b makes "how do you intend to pay each hybrid and
	// Phyrexian symbol" part of activating the ability, in the same
	// indivisible announcement as the modes, the targets and X — so
	// it is a parameter here rather than a PendingChoice, exactly as
	// CastSpellParams.PhyrexianLife is on the cast path (#917). It is
	// the same field name, the same wire name (`phyrexian_life`) and
	// the same strike-and-pay helper; only the announcement differs.
	// More than the cost prints, or more life than CR 119.4 allows,
	// is refused before anything is paid.
	PhyrexianLife int

	// CostBranch is the branch of an either/or cost the activator pays
	// (#4566, AbilityCost.Either): an index into Either, on the wire as
	// `cost_branch`. Required on an ability whose cost has branches and
	// refused on any other, as CastSpellParams.CostBranch is (ADR 0100
	// §2): an activation is never paid at a price the player did not
	// name.
	CostBranch *int

	// PaperPayment mirrors CastSpellParams.PaperPayment (#3855): the
	// answer to a *PaperPaymentRequiredError from a permissive
	// activation whose ability reads the mana spent on it.
	PaperPayment *PaperPayment

	// Strict / AutoTap mirror CastSpellParams: they gate the mana
	// component of the cost the same way a cast is gated.
	Strict  bool
	AutoTap bool

	// commanderAnswers are the CR 903.9 answers the owners of the
	// commanders this payment moves gave before it began (#1397,
	// cost_commander_choice.go). Unexported, so no payload can answer
	// for somebody else's commander: only the parked announcement's
	// resume sets it.
	commanderAnswers map[uuid.UUID]bool

	// randomDiscards is the draw a "Discard a card at random" cost made
	// for this announcement (ADR 0109 §7, owner decision 3). Unexported
	// for the same reason: no payload may choose a random card. Set by
	// the first run of the announcement, so a run parked on a CR 903.9
	// question and made again discards the same cards rather than
	// drawing new ones. See randomDiscardsLocked.
	randomDiscards []uuid.UUID

	// randomTargets is the draw this announcement made for its "target
	// … chosen at random" clauses (#4051), carried the same way and for
	// the same reason: unexported, so no payload may choose one, and set
	// by the first run, so a re-made run aims at the same target. See
	// announceRandomTargetsLocked.
	randomTargets []TargetRef

	// opponentPicks is CastSpellParams.opponentPicks for an activation
	// (#2055): set only by a parked announcement's resume.
	opponentPicks []opponentPick
}

// ActivateCatalogAbility activates ability `index` on a permanent
// the player controls: validates timing and cost, pays the cost,
// and pushes a stack item carrying the ability's effect (CR 602.2).
// The activator retains priority, as with any announce.
//
// Costs are validated in full before ANY of them is paid, so a
// half-paid activation can't strand the board — the same discipline
// the sacrifice-cost mana ability path uses.
//
// Caller must NOT hold g.mu.
func (g *Game) ActivateCatalogAbility(playerID, cardID uuid.UUID, index int, params ActivateAbilityParams) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	// #9885, CR 117.5: refused while triggers wait behind an open
	// prompt (choice_gate.go). Here rather than in the body, so a
	// parked announcement's resume is not asked again.
	if g.State == StateActive {
		if err := g.refuseWhileTriggersWaitLocked(); err != nil {
			return err
		}
	}
	return g.activateCatalogAbilityLocked(playerID, cardID, index, params)
}

// activateCatalogAbilityLocked is ActivateCatalogAbility's body, split
// out so a parked announcement (#1397) can make it again from the
// CR 903.9 answer's resume. Caller must hold g.mu.
func (g *Game) activateCatalogAbilityLocked(playerID, cardID uuid.UUID, index int, params ActivateAbilityParams) error {
	if g.State != StateActive {
		return ErrGameNotActive
	}
	// #4475: an equip ability's {0} twin (equip_cost_alternative.go) is
	// addressed by its own index and ref; below this line `index` and
	// `params.Ref` name the mirrored row, and `twin` says the cost is the
	// alternative. The announcement as sent is kept for a park's resume.
	wireIndex, wireParams := index, params
	index, ref, twin, err := decodeEquipTwin(index, params.Ref)
	if err != nil {
		return err
	}
	params.Ref = ref
	// #3895: the announced X is bounded first, before anything reads
	// it (x_bound.go) — the mana half, and every cost sized by X: pay X
	// life, loyalty −X, energy, remove X counters, blight, discard and
	// tap X. A negative X is refused here too (CR 107.1b).
	if !announcedXInRange(params.XValue) {
		slog.Warn("activate_ability rejected: X out of range",
			"x_value", params.XValue,
			"x_max", MaxAnnouncedX,
		)
		return ErrInvalidParam
	}
	if g.SplitSecondActive {
		return ErrSplitSecondActive
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	// S24: the CR 602.5 restriction rides on the effective
	// characteristic, so the layers have to be fresh before the
	// source is judged. Hoisted above the controller check rather
	// than tucked in beside the restriction test, because
	// Card.Controller is itself layer 2's materialised output — a
	// Mind Control that resolved a moment ago has to be visible to
	// "do you control this permanent" too. Fast-path no-op when
	// nothing has changed.
	g.RecomputeLayersIfStaleLocked()
	// #660 / ADR 0062 Decision 1: the source is found in WHATEVER
	// zone holds it, not on the battlefield alone. One activation
	// path with a zone dimension — cycling is an ordinary CR 602
	// activation whose ability happens to function from hand
	// (CR 702.29a), not a fork.
	source, srcZone := g.findCardAndZoneLocked(cardID)
	if source == nil {
		// #5868, CR 113.6 / CR 114.4: an emblem's activated ability
		// functions from the command zone. An emblem is not in the card
		// index (ADR 0064: no verb can name it), so it is found here, by
		// the one verb that may: its owner activating its ability. The
		// "else" arm below holds it to its owner (CR 114.2: the owner is
		// its controller).
		source, srcZone = g.emblemByIDLocked(cardID)
	}
	if source == nil {
		// S9-02, CR 311.4 / CR 901.7: a face-up plane's activated
		// ability functions from the command zone. The planar zones are
		// outside the card index too, so the plane is found here.
		source, srcZone = g.planarActivationSourceLocked(cardID)
	}
	if source == nil {
		return ErrCardNotFound
	}
	if srcZone == ZoneBattlefield {
		// CR 602.2: the controller, unless the ability says otherwise
		// (ADR 0106 §1). A non-controller is let past here only when the
		// permanent offers at least one "Any player may activate" row;
		// the row actually named is held to MayActivate below, after the
		// index lookup, so the answer is about THAT ability.
		if source.Controller != playerID && !HasAnyPlayerAbility(*source) &&
			// S11-13: an opponent's artifact under The Fearsome
			// Flock's permission (opponents_artifact_activation.go).
			!g.reachesOpponentsArtifactLocked(playerID, *source, srcZone) {
			return ErrCardCallerMismatch
		}
		// CR 602.5: "its activated abilities can't be activated"
		// (Arrest, Faith's Fetters). Checked before the index lookup
		// so the answer does not depend on which ability was named,
		// and before any cost validation so nothing is paid. Loyalty
		// abilities are activated abilities (CR 606.1) and are
		// covered here too. Mana abilities take the other entry
		// point and the other bit — see restrictions.go on why that
		// split exists.
		if !CanActivateAbilities(source) {
			return ErrCantActivate
		}
	} else if srcZone == ZoneStack {
		// CR 113.6 / ADR 0106 §1 amendment 2026-10-16 (#1865): an
		// ability of a SPELL, which functions on the stack only when it
		// says so (Lightning Storm). A spell has a controller (CR 112.2),
		// so the battlefield's rule applies: the spell's controller, or
		// anyone when a row says "Any player may activate this ability".
		// The row named is held to MayActivate below, as on the
		// battlefield. Arrest and its kin restrict a permanent; layer 6
		// has nothing to say about a spell, so CanActivateAbilities is
		// not asked.
		if source.Controller != playerID && !HasAnyPlayerAbility(*source) {
			return ErrCardCallerMismatch
		}
	} else if IsFaceUpPlanarActivationSource(*source, srcZone) {
		// S9-02, CR 901.6: a face-up plane is controlled by the planar
		// controller, stamped on the card, and only that player may
		// activate its abilities. Arrest and its kin restrict a
		// permanent; a plane is not one (CR 311.2).
		if source.Controller != playerID {
			return ErrCardCallerMismatch
		}
	} else if source.Owner != playerID && !g.otherRankActivationLocked(playerID, *source, srcZone) {
		// S10-04: another player's rank is let past while the activator
		// may activate another player's rank ability (First Officer
		// (Rank), other_rank_activation.go); the row is held to
		// MayActivateForEffect below like every other.
		//
		// CR 108.4: a card outside the battlefield and the stack has
		// no controller, so its owner is the "you" of the printed
		// text. Every hand in this engine holds only its owner's
		// cards, so this is the same check the battlefield arm makes,
		// asked of the field that means something here.
		//
		// CanActivateAbilities is deliberately NOT asked: Arrest and
		// Faith's Fetters apply to a permanent, and layer 6 has
		// nothing to say about a card in a hand.
		return ErrCardCallerMismatch
	}
	abilities, origins := activatedAbilityRows(source, true)
	// ADR 0093 Decision 5: the row the activator meant, named by its
	// ref, before anything else about it is asked. A grant appearing or
	// vanishing between the view and this announcement moves the rows
	// under their indexes; a stale move is REFUSED, never fired on
	// whatever sits at that index now (#544). Nothing is paid.
	if staleAbilityRef(params.Ref, index, len(abilities), origins) {
		return ErrStaleAbilityRef
	}
	if index < 0 || index >= len(abilities) {
		return ErrInvalidParam
	}
	ab := abilities[index]
	// #6148, CR 606.5: a loyalty cost modified by the board ("cost an
	// additional [+1]", Carth the Lion) is one combined cost, and every
	// check and payment below reads that one.
	ab.Cost = g.LoyaltyAdjustedCostForEffect(playerID, *source, ab.Cost)
	// #4475, CR 118.9: the twin pays the alternative instead of the
	// whole printed cost; everything else about the row is the row's.
	if twin {
		if !ab.Equip && !ab.Cycling && !ab.Unearth {
			return ErrInvalidParam
		}
		shape, ok := g.twinShapeFor(playerID, ab)
		if !ok {
			return ErrAlternativeCostUnavailable
		}
		ab = shape
	}
	// #4566, CR 602.2b / 601.2b: an either/or cost is announced with the
	// branch it pays, and from here on the row's cost IS that branch
	// folded into the rest (ChosenAbilityCost). Before every gate below,
	// so a missing or bad branch is refused with nothing paid, and every
	// validator and payer reads one ordinary cost.
	if ab.Cost, err = ChosenAbilityCost(ab.Cost, params.CostBranch); err != nil {
		return err
	}
	// #6205, CR 602.2b / 601.2f: a sacrifice another permanent adds to
	// this cost (Drought, Brutal Suppression) is folded into the row's
	// own sacrifice clause once, so every validator and payer below
	// reads one ordinary cost — the enumerator and the view fold it the
	// same way.
	var foldOK bool
	if ab.Cost, foldOK = g.ImposedSacrificeAbilityCostForEffect(playerID, *source, ab.Cost); !foldOK {
		return ErrImposedSacrificeUnfoldable
	}
	// CR 602.2 / ADR 0106 §1 decision 2: may THIS player activate THIS
	// row. The one predicate the enumerator and the view also ask.
	// Before anything is validated or paid, so a refusal costs nothing.
	if !g.MayActivateForEffect(playerID, *source, srcZone, ab, origins.At(index)) {
		return ErrCardCallerMismatch
	}
	// S10-04: an activation of another player's rank ability spends the
	// permission that allows it (other_rank_activation.go).
	otherRank := g.otherRankActivationLocked(playerID, *source, srcZone)
	// Who controlled the permanent when another player reached across
	// to it, for EventActivateAbility's Target below. Nil for the
	// ordinary activation by the controller (or owner, off the
	// battlefield).
	var anyPlayerActivatedFrom uuid.UUID
	if (srcZone == ZoneBattlefield || srcZone == ZoneStack) && source.Controller != playerID {
		anyPlayerActivatedFrom = source.Controller
	}
	// ADR 0041 P9 (#1497, tier 4): which catalog row this is, named
	// while the source is still the object that has it — a cost below
	// may move it. The item carries the name so a restore point taken
	// while it waits on the stack can rebuild it (ability_ref.go).
	abilityRef := activatedAbilityRefFor(*source, index, origins, ab)
	// CR 201.5b (ADR 0155 Decision 6): a lent row's label names the
	// borrower where it named the lender. Read here, while `source` still
	// points at the object — a cost below may move it.
	itemLabel := BorrowedLabel(ab.Label, origins.At(index), source.Name)
	// ADR 0197 §10: the standing answer's label and its face-down
	// silence, read for the same reason.
	answerCard, answerFaceDown := source.Name, source.FaceDown
	// CR 113.6: an ability functions only from the zone it says it
	// functions from. Checked after the index lookup (so the index
	// is the one the view and the enumerator published) and before
	// everything else, so a cycling ability fired from the
	// battlefield — or a sacrifice outlet fired from hand — costs
	// nothing and pays nothing.
	if !AbilityFunctionsFromZone(ab, srcZone) {
		return ErrActivationZoneNotAllowed
	}
	// S10-17: "Activate only while searching your library".
	if ab.WhileSearchingLibrary && !g.searchActivationOpenLocked(playerID, *source, srcZone) {
		return ErrNotSearchingLibrary
	}
	// #1210, CR 602.5 / CR 101.2: the board-wide "can't be
	// activated" gate — Cursed Totem, Linvala, Collector Ouphe,
	// Pithing Needle. ONE function, four callers; see
	// activation_gate.go.
	//
	// After the zone check, so the ability judged is the one the view
	// and the enumerator published, and BEFORE the timing check, X,
	// the targets and every cost — a refused activation costs
	// nothing. Before timing because "can't be activated" is the
	// answer that will still be true next turn where
	// ErrSorcerySpeedRequired will not; that order is ours, not the
	// rules'.
	//
	// Separate from CanActivateAbilities above, which is the
	// per-PERMANENT Arrest bit layer 6 already answered.
	// #1208: ONE identity, built once, for both reads below — the
	// ban and the timing. CR 606.3 rides the loyalty cost component
	// inside it, so a catalog entry still cannot forget it.
	abilityID := ActivationAbilityOf(ab)
	if err := g.ActivationGateLocked(playerID, *source, srcZone, abilityID); err != nil {
		return err
	}

	// --- timing -------------------------------------------------
	// CR 602.5d and CR 606.3, through the one read the bot
	// enumerator and the view share (#1208, activation_timing.go):
	// the ability's own clause, then any per-player statement that
	// opens the window (The Wandering Emperor, Leonin Shikari) or
	// narrows it, then the sorcery-speed gate. It replaced the
	// inline `(ab.SorcerySpeed || ab.Cost.Loyalty != nil) &&
	// !g.SorcerySpeedOpenLocked(playerID)` that used to live here
	// and in two other files.
	if !g.ActivationTimingOpenLocked(playerID, *source, srcZone, abilityID) {
		return ErrSorcerySpeedRequired
	}
	// #1181: "Activate each exhaust ability only once". The key is
	// taken HERE, before anything is paid, because a cost that moves
	// the source (SacrificeSelf, DiscardSelf) ends the object and
	// carries Card.ObjectEpoch with it — a key built at the announce
	// would be written against an object that never had the ability.
	// The same key is read now and written below, so the gate and the
	// record cannot address different things.
	activationKey := g.activationTallyKeyLocked(cardID, ab.Label)
	sourceWasArtifact := g.isArtifactOnBattlefieldLocked(cardID)
	if g.AbilityExhausted(playerID, cardID, ab) {
		return ErrAbilityExhausted
	}
	// CR 702.193a (#4527): "Activate this ability only once", read from
	// the same record and key as exhaust, before anything is paid.
	if g.PowerUpUsed(source, ab) {
		return ErrPowerUpUsed
	}
	// #5221, CR 602.5b: a plain "Activate only once", from the same
	// record and key, before anything is paid.
	if g.OnlyOnceSpentFor(playerID, *source, srcZone, ab) {
		return ErrAbilityActivatedOnce
	}
	// ADR 0155 Decision 7: "You may activate each of those abilities only
	// once each turn" (Mairsil). Keyed, like exhaust, before anything is
	// paid.
	borrowedKey := g.borrowedTallyKeyLocked(cardID, origins.At(index))
	if g.BorrowedRowSpentLocked(cardID, origins.At(index)) {
		return ErrBorrowedAbilityUsed
	}
	// CR 702.142a (#2697): a boast ability's two instructions, through
	// the one gate the enumerator and the view also read. After the
	// exhaust gate and before the printed condition, as documented on
	// ActivatedAbilityShape.Boast.
	if err := boastErr(g.BoastBlockLocked(source, ab)); err != nil {
		return err
	}
	// CR 602.1b / 602.5: the ability's "Activate only if …" and
	// "Activate only during …" instructions (#743). A player can't
	// begin to activate an ability whose instructions forbid it, so
	// this stops the activation before X, targets or any cost — and
	// it is never checked again at resolution. When both this and the
	// timing check fail, the timing error wins; that order is ours,
	// not the rules'.
	if ab.Condition != nil && !ab.Condition(g, playerID, cardID) {
		return ErrConditionNotMet
	}

	// --- validate every cost before paying any ------------------
	// CR 602.2b: X is announced as part of activating, with the
	// targets and before anything is paid. The range (0 through
	// MaxAnnouncedX) was checked on entry; the two checks the cast
	// path also makes at CR 601.2b follow.
	//
	// The "no {X}, so X must be zero" branch is rejected rather than
	// ignored on purpose, exactly as an unexpected sacrifice_ids is:
	// a client that sends an X for Krenko is confused about which
	// ability it is firing, and silently dropping the field would
	// hide that from whoever has to debug it.
	if ec := ab.Cost.ExileCards; ec != nil && ec.CountIsX && ab.Cost.DemandsX() {
		// "{X}, Exile X cards from your graveyard" (Necropolis Fiend, #5368):
		// the cards named ARE the announced X (CR 107.3a, 602.2b), so the
		// {X} of the mana cost is the number of cards the cost exiles. The
		// count the activator names decides X; an X sent beside it is
		// ignored rather than refused, so a client or a bot that prices the
		// mana from its own X and names a different number of cards still
		// pays exactly the X the cards say.
		params.XValue = len(params.ExileIDs)
	}
	if ExileManaValueX(ab.Cost.ExileCards) {
		// #5458 (S82): "{X}, …, Exile an artifact card with mana value X
		// from your graveyard" (Osgir, the Reconstructor): the card named
		// IS the announcement (CR 107.3a, 602.2b), so X is its mana value
		// (CR 202.3) and the {X} is paid at that value. A payment that
		// names no readable card keeps the X sent, and the validator
		// below refuses it.
		if mv, ok := g.exileManaValueXLocked(playerID, ab.Cost.ExileCards, params.ExileIDs); ok {
			params.XValue = mv
		}
	}
	if !ab.Cost.DemandsX() {
		if params.XValue != 0 {
			return ErrInvalidParam
		}
	} else if params.XValue < ab.Cost.FloorX() {
		// "X can't be 0" (Helm of Obedience). A floor is part of the
		// cost, so announcing under it is an illegal announcement,
		// not a cheap one.
		return ErrInvalidParam
	}
	// #5458 (S82), CR 107.3c: "X is the number of cards in an opponent's
	// hand" (Bargaining Table) — the X announced is one opponent's count.
	if err := g.checkDefinedXLocked(playerID, ab.Cost.DefinedX, params.XValue); err != nil {
		return err
	}
	// CR 118.6: "Pay enchanted creature's mana cost" with no creature, or
	// one with no mana cost, is unpayable (Merseine).
	if g.HostManaCostUnpayableForEffect(*source, ab) {
		return ErrUnpayableCost
	}
	// CR 107.4f / CR 602.2b (#917): the Phyrexian half of the
	// announcement. How many symbols the cost prints, and whether
	// CR 119.4 allows the life, are checked against the PARSED cost
	// in the payment step below — by the one strike-and-pay helper
	// the cast path also runs, before a point or a token is spent.
	// What belongs here is the case that step never reaches: an
	// ability with no mana component at all. A claim against it is a
	// client firing the wrong ability rather than a cheap
	// activation, so it is refused rather than dropped, exactly as
	// an X on a costless ability is.
	if params.PhyrexianLife != 0 && ab.Cost.Mana == "" {
		return ErrInvalidParam
	}
	// #5660: "Players can't pay life ... to activate abilities that
	// aren't mana abilities" (Karn's Sylex) reaches the life half of a
	// Phyrexian symbol and of a life-for-mana grant. This verb activates
	// no mana ability (CR 605.1a), so the claim is refused outright.
	if params.PhyrexianLife > 0 && g.cantPayLifeToCastOrActivateLocked() {
		return ErrInvalidParam
	}
	if ab.Cost.Loyalty != nil {
		// CR 606.3 / 606.5 say PERMANENT, not planeswalker, and that
		// wording is load-bearing rather than loose: a loyalty ability
		// is defined by its cost symbol (CR 606.1), and a permanent can
		// carry one without being a planeswalker — the printed case is
		// a planeswalker that a type-setting effect has stopped being
		// one while keeping its abilities (Song of the Dryads on a
		// Teferi), and the catalog can print the same shape on anything.
		// This used to refuse with ErrNotAPlaneswalker on top of the
		// controller check above, which asked a question CR 606 does not.
		// #1157 is what sent us looking: The Aetherspark is a
		// Legendary Artifact Planeswalker — Equipment, so it passed the
		// gate and the gate was never the report's cause, but a gate
		// that only happens not to fire is still a rule the engine has
		// wrong. The SANDBOX ActivateLoyalty verb keeps its own
		// IsPlaneswalker check (mutations.go): that one INVENTS a
		// loyalty ability for a card the catalog cannot read, and its
		// whole premise is the planeswalker row it is offered from.
		//
		// CR 606.3: once per turn per permanent. The flag was S13.1's
		// and only the sandbox action consulted it; this is the path
		// that matters now.
		if g.LoyaltySpentLocked(cardID) {
			return ErrLoyaltyAlreadyActivated
		}
		// CR 606.6: you can't activate a −N ability with fewer than
		// N loyalty counters. Paying down to exactly 0 is legal and
		// the 704.5i SBA sweeps the permanent afterwards — when it is
		// a planeswalker, which is the one place that rule does ask.
		// A −X cost is the same rule at the announced X (#1944): X may
		// not exceed the loyalty there.
		if n := ab.Cost.LoyaltyDelta(params.XValue); n < 0 && source.Counters[ab.Cost.LoyaltyCounter()] < -n {
			return ErrInsufficientLoyalty
		}
		// #4692, CR 118.3: a +N cost puts loyalty counters on, which a
		// permanent that can't have counters put on it can't pay.
		if n := ab.Cost.LoyaltyDelta(params.XValue); n > 0 && g.cantHaveCountersLocked(source) {
			return ErrCantPayCounterCost
		}
	}
	// #5669: a tapped source named for its own "Untap N tapped creatures
	// you control" clause is untapped by that payment first, and then
	// pays the {T} (CR 601.2h, any order). See
	// UntapOthersSourcePaysForEffect.
	untapsSourceFirst := ab.Cost.Tap && source.Tapped && TapOthersUntaps(ab.Cost.TapOthers) &&
		slices.Contains(params.TapIDs, cardID) && g.UntapOthersSourcePaysForEffect(playerID, cardID, ab.Cost.TapOthers)
	if ab.Cost.Tap {
		if source.Tapped && !untapsSourceFirst {
			return ErrAlreadyTapped
		}
		// CR 302.6: a creature's {T} ability needs it to have been
		// under your control since your most recent turn began.
		// Non-creature sources (Krenko is a creature; an artifact
		// with {T} isn't) are never sick, and an "as though those
		// creatures had haste" static of the activator's lifts it
		// (#3928, CR 609.4).
		if g.ActivationSummoningSickLocked(source, playerID) {
			return ErrSummoningSick
		}
		if !g.TapUntapPairsPayableLocked(source, ab.Cost) {
			return ErrNotTapped
		}
	}
	if ab.Cost.UntapSelf {
		if !source.Tapped || g.CantBecomeUntappedLocked(source) {
			return ErrNotTapped
		}
		if g.ActivationSummoningSickLocked(source, playerID) {
			return ErrSummoningSick
		}
	}
	// #6208, CR 601.2b / 601.2h via CR 602.2b: "Sacrifice all lands you
	// control" (Tomb of Urami) names no choice, so the set is fixed here
	// — before the validator, the auto-tapper's exclusions, the CR 903.9
	// walk and the payment read sacrifice_ids — by the one walk the cast
	// path's #2097 cost uses.
	if ab.Cost.SacrificeAll {
		ids, err := g.sacrificeAllPaymentLocked(playerID, ab.Cost.SacrificeOther, params.SacrificeIDs)
		if err != nil {
			slog.Warn("activate_ability rejected: sacrifice_ids are not every permanent a sacrifice-all cost takes",
				"card_name", source.Name,
				"oracle_id", source.OracleID,
				"sacrifices_received", len(params.SacrificeIDs),
			)
			return err
		}
		params.SacrificeIDs = ids
	}
	sacrifices, err := g.validateSacrificeCostLocked(playerID, cardID, ab.Cost, params.SacrificeIDs, params.XValue)
	if err != nil {
		return err
	}
	sacrifices, err = g.addSacrificeGrantorLocked(playerID, ab.Cost, origins.At(index), sacrifices)
	if err != nil {
		return err
	}
	crew, err := g.validateCrewCostLocked(playerID, cardID, ab.Cost, params.CrewIDs)
	if err != nil {
		return err
	}
	// #758: the tap-another component. Validated here with every
	// other cost and paid at the foot of the announce, so a refusal
	// leaves the board entirely untapped (ADR 0020 §3).
	if err := g.validateTapOthersCostWithSourceLocked(playerID, cardID, ab.Cost.TapOthers, params.TapIDs, params.XValue, ab.Cost.Tap); err != nil {
		return err
	}
	// CR 118.3: the source can only be tapped once. A cost that
	// prints both {T} and "tap N untapped permanents you control"
	// (Jaspera Sentinel) has already spent the source on the {T},
	// so naming it again would pay one of the N with a permanent
	// that is about to be tapped anyway — an underpaid cost. The
	// component itself cannot see this: ExcludeSource is the
	// printed word "another", and this is the interaction between
	// two components of one cost, which only the activation path
	// holds both halves of.
	//
	// #5669: not so for the untap form, where the source pays both in
	// either order (CR 601.2h); the validator above has judged it.
	if ab.Cost.Tap && !ab.Cost.TapOthers.Empty() && !TapOthersUntaps(ab.Cost.TapOthers) {
		for _, id := range params.TapIDs {
			if id == cardID {
				return ErrInvalidParam
			}
		}
	}
	// #1213: the return-to-hand component. Validated here with every
	// other cost and paid with the sacrifices below, so a refusal
	// leaves the board entirely untouched (ADR 0020 §3).
	if err := g.validateReturnToHandCostLocked(playerID, cardID, ab.Cost.ReturnToHand, params.ReturnIDs); err != nil {
		return err
	}
	// "Return a creature you control with mana value X": the announced X
	// is the mana value of the permanent returned (Arcanis, the
	// Omnipotent Avatar), read as a sacrifice's is (sacrifice_mv_x.go).
	if rc := ab.Cost.ReturnToHand; rc != nil && rc.Filter != nil && rc.Filter.ManaValueEqualsX {
		for _, id := range params.ReturnIDs {
			if c := findBattlefieldCard(g, id); c == nil || !sacrificeManaValueXAdmits(g, rc.Filter, *c, params.XValue) {
				return ErrIllegalTarget
			}
		}
	}
	// #1600: the exile-a-permanent component, the return's sibling one
	// destination over. Validated against every other component that
	// MOVES a permanent — the sacrifices (the source among them when
	// the cost sacrifices it), the returns, and the source when the
	// cost exiles it — because one permanent pays one component
	// (CR 118.3).
	if err := g.validateExilePermanentsCostLocked(playerID, cardID, ab.Cost.ExilePermanents, params.ExilePermanentIDs,
		movedSourceAlso(cardID, ab.Cost.ExileSelf || ab.Cost.ReturnSelf || ab.Cost.BottomSelf, sacrifices, params.ReturnIDs)); err != nil {
		return err
	}
	// #5401: "Exile one or more other artifacts you control with total
	// mana value X". X was announced with the activation (CR 601.2b via
	// CR 602.2b) and bounds the targets; the payment (CR 601.2h) must add
	// up to exactly that X, so a set worth any other total is the
	// activator announcing one number and paying another.
	if ExileTotalManaValueX(ab.Cost.ExilePermanents) {
		if total, ok := g.ExileTotalManaValueForEffect(playerID, ab.Cost.ExilePermanents, params.ExilePermanentIDs); !ok || total != params.XValue {
			return errExileTotalNotX
		}
	}
	// #2028: "Return this enchantment to its owner's hand". Nothing to
	// choose — the source IS the payment — so this is the zone check and
	// the one-permanent-one-component check (CR 118.3) against the
	// components that move permanents, made here with the rest so a
	// refusal costs nothing.
	if err := validateReturnSelfCostLocked(cardID, srcZone, ab.Cost, sacrifices, params.ReturnIDs, params.ExilePermanentIDs); err != nil {
		return err
	}
	// #2726: and the put-this-on-the-bottom twin of the same checks.
	if err := validateBottomSelfCostLocked(cardID, srcZone, ab.Cost, sacrifices, params.ReturnIDs, params.ExilePermanentIDs); err != nil {
		return err
	}
	// S82 GAP12: and "put this card into its owner's graveyard" from the
	// top of a library (graveyard_self_cost.go).
	if err := validateGraveyardSelfCostLocked(srcZone, ab.Cost); err != nil {
		return err
	}
	// #4000: "Exile <the permanent that granted this>" (The Dominion
	// Bracelet). Nothing to choose — the row's grantor IS the payment —
	// so this reads it off the row's origin and checks it is still on
	// the battlefield and pays no other component (CR 118.3).
	grantor, err := g.exileGrantorOfLocked(ab.Cost, origins.At(index))
	if err != nil {
		return err
	}
	if err := validateExileGrantorCostLocked(grantor, cardID, ab.Cost, sacrifices, params.ReturnIDs, params.ExilePermanentIDs); err != nil {
		return err
	}
	// #5683: "and artifacts you control named …" (The Book of Vile
	// Darkness). The board decides the set, read once here as the cost
	// is determined (CR 601.2f); a permanent in it pays no other
	// component (CR 118.3).
	exileNamed := g.exileNamedSetLocked(playerID, cardID, ab.Cost.ExileNamed)
	if err := validateExileNamedCostLocked(exileNamed, sacrifices, params.ReturnIDs, params.ExilePermanentIDs, []uuid.UUID{grantor}); err != nil {
		return err
	}
	// "Tap <the permanent that granted this>" (Fishing Pole): the row's
	// grantor must still be on the battlefield and untapped, and pays no
	// other component (CR 118.3).
	tapGrantor, err := g.tapGrantorOfLocked(ab.Cost, origins.At(index))
	if err != nil {
		return err
	}
	if err := validateTapGrantorCostLocked(tapGrantor, cardID, ab.Cost, sacrifices, params.ReturnIDs, params.ExilePermanentIDs, params.TapIDs); err != nil {
		return err
	}
	// #4799: "Unattach an Equipment from <this>" (Captain America, First
	// Avenger). Unattaching moves nothing, so the pick competes with no
	// other component; it is checked here with the rest so a refusal
	// costs nothing (ADR 0020 §3, CR 118.3).
	if err := g.validateUnattachCostLocked(cardID, srcZone, ab.Cost.UnattachEquipment, params.UnattachIDs); err != nil {
		return err
	}
	if err := g.validateUnattachThisCostLocked(cardID, srcZone, ab.Cost.UnattachThis); err != nil {
		return err
	}
	// Toralf's Hammer: "Unattach <the permanent that granted this>": the
	// row's grantor must still be attached to something, and pays no other
	// component (CR 118.3).
	unattachGrantor, err := g.unattachGrantorOfLocked(ab.Cost, origins.At(index))
	if err != nil {
		return err
	}
	if err := validateTapGrantorCostLocked(unattachGrantor, cardID, ab.Cost, sacrifices, params.ReturnIDs, params.ExilePermanentIDs, params.TapIDs); err != nil {
		return err
	}
	// ADR 0130 §4, CR 701.43c: only a permanent can be exerted. Nothing
	// else to check: an exert cost can be paid tapped or untapped, and
	// again after an earlier exert this turn (CR 701.43b).
	if ab.Cost.Exert && srcZone != ZoneBattlefield {
		return ErrInvalidParam
	}
	// #1310, CR 701.67: the waterbend taps. The budget is measured
	// against the PRICED mana — the same number the payment below
	// charges — so a discount that has already removed generic mana
	// leaves fewer symbols for a tap to cover. An ability with no
	// waterbend clause that arrives with waterbend_ids is refused
	// inside the validator, as a stray tap_ids or crew_ids is.
	waterbendBudget := 0
	if !ab.Cost.Waterbend.Empty() {
		// #1296: with the announced targets, so a target-keyed
		// discount sizes the budget as it sizes the payment below.
		priced, err := g.AbilityManaCostAtXForEffect(playerID, *source, srcZone, ab, params.Targets, params.XValue)
		if err != nil {
			return ErrInvalidParam
		}
		waterbendBudget = WaterbendBudget(ab.Cost.Waterbend, priced, params.XValue)
	}
	if err := g.validateAbilityWaterbendLocked(playerID, cardID, ab.Cost, params, waterbendBudget); err != nil {
		return err
	}
	// #6085: "Remove X counters" beside an {X} removes the announced X.
	// Hankyu: a Grantor cost is paid from the permanent that granted the row.
	counterHolder := CounterCostHolder(cardID, ab.Cost.RemoveCounters, origins.At(index))
	counterPay, err := counterPaymentAtX(ab.Cost.RemoveCounters, counterHolder, CounterCostPayment{
		SourceIDs: params.CounterSourceIDs,
		Counts:    params.CounterCounts,
		Kind:      params.CounterKind,
		Kinds:     params.CounterKinds,
	}, params.XValue)
	if err != nil {
		return err
	}
	counters, err := g.validateCounterRemovalCostLocked(playerID, counterHolder, ab.Cost, counterPay)
	if err != nil {
		return err
	}
	// CR 118.3 (#789): "Put a -1/-1 counter on this creature" is a
	// cost, so an activator who cannot put that counter on cannot
	// activate. Checked here, with everything else, so a refusal
	// leaves the source untapped and the pool untouched.
	if !g.canPlaceCounterLocked(playerID, cardID, ab.Cost.AddCounter) {
		return ErrCantPayCounterCost
	}
	// #4684, CR 701.68a: "Blight N" — the creature the activator names
	// for it, checked with everything else so a refusal costs nothing.
	if ab.Cost.BlightX {
		// S9-12: "Blight X", X no greater than the greatest toughness
		// among the activator's creatures.
		if err := g.validateAbilityBlightXLocked(playerID, params.XValue, params.BlightIDs); err != nil {
			return err
		}
	} else if err := g.validateAbilityBlightLocked(playerID, ab.Cost.Blight, params.BlightIDs); err != nil {
		return err
	}
	// #660: the discard components. Validated here with everything
	// else and paid last (a discard moves the source out of hand,
	// which invalidates `source` exactly as a sacrifice does).
	discards, err := g.validateDiscardCostLocked(playerID, cardID, srcZone, ab.Cost, params.DiscardIDs, params.XValue)
	if err != nil {
		return err
	}
	// #2598: "Reveal X black cards from your hand" (Martyr of Bones).
	// Validated with the rest and paid before the sacrifices; nothing
	// moves, so no other component's pick is excluded.
	if err := g.validateRevealCardsCostLocked(playerID, cardID, ab.Cost.RevealCards, params.RevealIDs, params.XValue); err != nil {
		return err
	}
	// "Reveal the creature type you chose" (A Killer Among Us).
	if err := g.validateRevealSecretChoiceCostLocked(playerID, cardID, ab.Cost); err != nil {
		return err
	}
	// S9-03: "Uninstall a 6 from this creature" (Socketed Sprocketer).
	if err := g.validateUninstallResultCostLocked(cardID, ab.Cost); err != nil {
		return err
	}
	// #1297: "Exile two cards from your graveyard" (Grim Lavamancer)
	// and "Exile a card from your hand" (Holistic Wisdom). The SAME
	// validator the mana ability's owner uses (#1283), against the
	// discards — a card named to both would pay two components
	// (CR 118.3) — and against the source, so a graveyard ability can
	// never pay its "exile another card" with itself.
	exiles, err := g.validateExileCardsCostLocked(playerID, cardID, ab.Cost.ExileCards, params.ExileIDs, discards)
	if err != nil {
		return err
	}
	// #5458 (S82): the card named for "with mana value X" has the X
	// announced (CR 202.3), or the cost is not paid.
	if ExileManaValueX(ab.Cost.ExileCards) {
		if mv, ok := g.exileManaValueXLocked(playerID, ab.Cost.ExileCards, exiles); !ok || mv != params.XValue {
			return ErrInvalidParam
		}
	}
	// #6270: "and pay its mana cost" — the card just named to the exile
	// component sets the mana half, so every reader of the price below
	// (the gate, the pricer, the payment) sees the total cost (CR 601.2f).
	ab = g.AbilityWithExiledCardCostForEffect(playerID, ab, exiles)
	// ADR 0109 §7 (#1902): "Put a card from your hand on top of your
	// library" (Penance, Leashling), named at announce beside the
	// discard and exile picks and never one of them (CR 118.3).
	handSpent := append(append([]uuid.UUID(nil), discards...), exiles...)
	tops, err := g.validatePutOnTopCostLocked(playerID, cardID, ab.Cost.PutFromHandOnLibraryTop, params.TopIDs, handSpent)
	if err != nil {
		return err
	}
	handSpent = append(handSpent, tops...)
	// ADR 0109 §7: "Exile the top N cards of your library" (Seasoned
	// Tactician, Arc-Slogger). Nothing to choose; the cards are read
	// here so the CR 903.9 gate below can ask about them, and a short
	// library refuses the activation (CR 118.3).
	libraryExiles, err := g.libraryExileCostCardsLocked(playerID, ab.Cost.ExileFromLibraryTop)
	if err != nil {
		return err
	}
	// #3845, CR 701.17b / 118.3: "Mill a card" (The Warring Triad,
	// Millikin) can't be paid from an empty library. Checked here with
	// everything else so a refusal taps nothing and mills nothing; the
	// mill itself is paid last.
	if err := g.MillCostShortfall(playerID, ab.Cost.Mill); err != nil {
		return err
	}
	// #1221: the discard component's sibling one zone over —
	// scavenge's and embalm's "Exile this card from your graveyard",
	// and since #1404 Perpetual Timepiece's "Exile this artifact" off
	// the battlefield. Nothing to resolve (the source IS the payment),
	// so this is the zone check alone, made here with the rest so a
	// refusal costs nothing.
	if err := g.validateExileSelfCostLocked(srcZone, ab.Cost); err != nil {
		return err
	}
	// #1594, CR 601.2f–g via CR 602.2b: the life component's amount
	// is determined HERE, before anything is paid, and is what the
	// payment below charges — a computed count (War Room) is read
	// once and locked in, so nothing that happens after the
	// announcement changes what was paid.
	lifeCost, lifeOK := g.AbilityLifeCostAtXLocked(playerID, cardID, ab.Cost, params.XValue)
	if !lifeOK {
		return ErrInvalidParam
	}
	// CR 119.4 forbids paying more life than you have. Paying down to
	// exactly 0 is legal; the SBA loop ends the game after. CR 119.8
	// forbids it outright while the player's life total can't change
	// (#1200, life_lock.go). #5660: and so does "players can't pay life
	// to activate abilities that aren't mana abilities"
	// (life_cost_bar.go). #9403: the sum with the life claimed for the
	// mana cost's Phyrexian symbols, which the payment step checks alone.
	if err := g.announcedLifeRefusalLocked(p, source.Name, lifeCost, params.PhyrexianLife); err != nil {
		return err
	}
	// ADR 0129 §2, CR 107.14 / 118.3: the energy component, the printed
	// amount plus the announced X for "Pay X {E}". Checked here with
	// life, so a player short of energy taps nothing and loses nothing.
	energyCost := AbilityEnergyCost(ab.Cost, params.XValue)
	if err := EnergyShortfall(p, energyCost); err != nil {
		return err
	}
	// S7-12: and the counters a "−N" spark cost spends (S9-06: plus the
	// announced X of a "Pay X {A}").
	playerCounterCost := PlayerCounterCostAtX(ab.Cost.PlayerCounter, params.XValue)
	if err := PlayerCounterShortfall(p, playerCounterCost); err != nil {
		return err
	}
	// CR 602.2b / 700.2: the modes are announced with the targets, in
	// that order — the chosen bullets are what decide which target
	// clauses the activation even has (#764).
	// S10-10: with Far Out, the printed count or one or more different
	// modes (far_out.go).
	if err := g.validateModeChoiceLocked(ab.Modes, g.modeQueryForSourceLocked(*source, playerID), params.Modes); err != nil {
		return err
	}
	if ab.Modes == nil && len(params.Modes) > 0 {
		return ErrInvalidParam
	}
	// ADR 0097: "{1}: Choose one that hasn't been chosen this turn"
	// (Kargan Intimidator). The identity is read HERE, before any cost
	// is paid, for activationKey's reason — a cost that moves the
	// source ends the object. A mode this object's ability has already
	// chosen is refused with nothing paid.
	modeAbility := ModeAbilityOf(*source, ab.Label)
	if g.anyModeChosenLocked(ab.Modes, modeAbility, params.Modes) {
		return ErrInvalidParam
	}
	steps := AnnouncedClauses(ab.Targets, ab.Modes, params.Modes)
	if len(steps) == 0 && len(params.Targets) > 0 {
		return ErrInvalidParam
	}
	xSteps := resolveStepCountsFromX(steps, params.XValue)
	// #5602: "Remove X ki counters from this creature: Tap X target
	// creatures" — the count is the counters the cost removes, validated
	// above and announced with it (CR 602.2b).
	counterSteps := resolveStepCountsFromCounters(steps, counters.total)
	// #1559: "with mana value X or less" — X is announced before
	// targets (CR 601.2b / 602.2b), so the bound is known here. ADR
	// 0109 §9: and so is the number of counters the cost removes,
	// validated above, which Simic Manipulator's power bound reads.
	bindStepsBound(steps, AnnouncedBound{X: params.XValue, CountersRemoved: counters.total})
	// #1657: a divided amount read off the board, fixed at activation.
	// #4799: and one read off the Equipment the cost unattaches, which
	// this same announcement names (validated above).
	g.bindDivideAmountsLocked(steps, DivideAmountArgs{Controller: playerID, Source: cardID, Unattached: params.UnattachIDs})
	// #2055: the payload names targets for the controller's own clauses
	// only; an "of an opponent's choice" clause is the opponent's, and
	// its answer rides params.opponentPicks (opponent_target.go).
	// #4497: a pick that names no clause is filed by what it can target.
	params.Targets = g.fitAnnouncedSlotsLocked(SourceActivating(playerID, source), StepsChosenByController(steps), params.Targets, params.TargetsStamped)
	ownTargets := params.Targets
	oppTargets, err := splitOpponentTargets(steps, params.Targets, params.opponentPicks)
	if err != nil {
		return err
	}
	params.Targets = oppTargets.targets
	// #4051, CR 602.2b / 601.2c: a "target … chosen at random" clause is
	// drawn here, as part of activating, from the clause's legal set; the
	// payload names nothing for it. A re-made run reuses the first draw.
	params.Targets, params.randomTargets, err = g.announceRandomTargetsLocked(SourceActivating(playerID, source),
		RandomDraw{Player: playerID, Source: cardID}, oppTargets.check, params.Targets, params.randomTargets)
	if err != nil {
		return err
	}
	for _, i := range xSteps {
		if _, bad := xCountMismatch(steps[i], params.Targets, params.XValue); bad {
			return ErrInvalidParam
		}
	}
	for _, i := range counterSteps {
		if stepTargetCount(steps[i], params.Targets) != counters.total {
			return ErrInvalidParam
		}
	}
	// CR 702.16b: the SOURCE of an activated ability is the permanent
	// that has it, not its controller. A red player activating a
	// colourless Equipment's ability may still target a pro-red
	// creature; a red permanent's ability may not (#662).
	if err := g.validateAnnouncedTargetsLocked(SourceActivating(playerID, source), oppTargets.check, params.Targets); err != nil {
		return err
	}
	// #6236, CR 601.2c via CR 602.2b: the Flagbearer rule.
	g.RecomputeLayersIfStaleLocked()
	if err := g.checkFlagbearerTargetsLocked(SourceActivating(playerID, source), oppTargets.check, params.Targets); err != nil {
		return err
	}
	// #1563, CR 601.2d via CR 602.2b: the division, with the targets.
	dist, err := settleDistribution(oppTargets.check, params.Targets, params.Distribution, params.XValue)
	if err != nil {
		return err
	}
	params.Distribution = dist
	// S82 GAP12, CR 601.2d via CR 602.2b: the sacrificed creature's
	// keyword abilities, divided with the targets (keyword_division.go).
	var keywordDivision []DividedKeyword
	if ab.DividesSacrificedKeywords {
		keywordDivision, err = g.settleKeywordDivisionLocked(sacrifices, params.Targets, params.KeywordDivision)
		if err != nil {
			return err
		}
	} else if len(params.KeywordDivision) > 0 {
		return ErrInvalidParam
	}

	// ADR 0109 §7, owner decision 3 (CR 701.9b): "Discard a card at
	// random". Drawn here, after everything else is validated, out of
	// the hand the other components leave — the hand CR 601.2h pays it
	// from — and carried on the announcement, so a run parked on the
	// CR 903.9 question below discards the same cards when it is made
	// again. See randomDiscardsLocked.
	randoms, err := g.randomDiscardsLocked(playerID, cardID, ab.Cost.RandomDiscardCount(), params.randomDiscards, handSpent)
	if err != nil {
		return err
	}
	params.randomDiscards = randoms

	// #1397: every card this payment is about to move, asked about
	// BEFORE anything is paid. A commander among them whose owner has
	// not answered CR 903.9 parks the announcement on that question;
	// the answer makes it again, and the payment below then settles
	// with the answer on each move. See cost_commander_choice.go.
	moving := append(append(append(append([]uuid.UUID(nil), sacrifices...), params.ReturnIDs...), discards...), exiles...)
	// #1600: and the permanents the exile-a-permanent component moves —
	// a commander exiled to The Soul Stone's harness is offered the
	// command zone (CR 903.9a) before anything is paid.
	moving = append(moving, params.ExilePermanentIDs...)
	// #5683: and the permanents an exile-by-name component moves.
	moving = append(moving, exileNamed...)
	// ADR 0109 §7: and the cards the library components move — the
	// hand card put on top (CR 903.9b), the top cards exiled and the
	// cards discarded at random (CR 903.9a).
	moving = append(append(append(moving, tops...), libraryExiles...), randoms...)
	if ab.Cost.ExileSelf || ab.Cost.ReturnSelf || ab.Cost.BottomSelf || ab.Cost.GraveyardSelf {
		moving = append(moving, cardID)
	}
	// #4000: and the grantor an exile-the-grantor cost moves.
	if grantor != uuid.Nil {
		moving = append(moving, grantor)
	}
	// #1427: every permanent the payment TAPS — the {T}, the crew,
	// the tap-another and waterbend picks. Not asked CR 903.9 (a
	// tapped card goes nowhere), only checked below.
	tapping := append(append(append([]uuid.UUID(nil), crew...), params.TapIDs...), params.WaterbendIDs...)
	if ab.Cost.Tap {
		tapping = append(tapping, cardID)
	}
	// #1474: the SOURCE, whatever the cost — a counter it removes or
	// adds, a loyalty cost, or nothing at all — and every permanent the
	// counter-removal component takes counters off. None of them moves
	// or taps, and each spends an object a paused exit has taken.
	spending := append([]uuid.UUID{cardID}, counters.cardIDs()...)
	// #4684: and the creature a blight cost puts its counters on.
	if ab.Cost.Blight > 0 || ab.Cost.BlightX {
		spending = append(spending, params.BlightIDs...)
	}
	// #1445 / #1427 / #1474: a card an EFFECT has already paused on
	// its way out cannot pay, or activate. See
	// refusePausedCostCardsLocked.
	if err := g.refusePausedCostCardsLocked(moving, tapping, spending); err != nil {
		return err
	}
	// S11-06: nor can one that can't become tapped be tapped to pay.
	if err := g.refuseCantBecomeTappedLocked(tapping); err != nil {
		return err
	}
	// ADR 0115: only the cards this payment puts into a hand or a
	// library are asked first (CR 903.9b): the returns and the card put
	// on top. A sacrificed, discarded or exiled commander is paid like
	// any other card and offered the command zone afterwards by the
	// CR 903.9a state-based action.
	// #2420: each with the zone it is headed for, so the prompt can say
	// a returned commander would stay castable from its owner's hand.
	asking := append(costCommanderMovesTo(ZoneHand, params.ReturnIDs...), costCommanderMovesTo(ZoneLibrary, tops...)...)
	// #2028: and the source a return-this cost puts into its owner's
	// hand. A commander that returns itself is asked CR 903.9b here,
	// before anything is paid, like any other returned commander.
	if ab.Cost.ReturnSelf {
		asking = append(asking, costCommanderMovesTo(ZoneHand, cardID)...)
	}
	// #2726: and the source a put-on-the-bottom cost sends to its owner's
	// library, asked the same way.
	if ab.Cost.BottomSelf {
		asking = append(asking, costCommanderMovesTo(ZoneLibrary, cardID)...)
	}
	// #8655, Oathbreaker rule 906.10: at an Oathbreaker table the
	// Oathbreaker is asked first on its way to a graveyard or exile too:
	// the sacrifices, the discards and the exiles. See
	// oathbreakerCostMovesLocked.
	graveyardBound := append(append(append([]uuid.UUID(nil), sacrifices...), discards...), randoms...)
	if ab.Cost.GraveyardSelf {
		graveyardBound = append(graveyardBound, cardID)
	}
	exileBound := append(append(append([]uuid.UUID(nil), params.ExilePermanentIDs...), exileNamed...), libraryExiles...)
	if ab.Cost.ExileSelf {
		exileBound = append(exileBound, cardID)
	}
	if grantor != uuid.Nil {
		exileBound = append(exileBound, grantor)
	}
	if ab.Cost.ExileCards != nil && ab.Cost.ExileCards.ToLibraryBottom {
		asking = append(asking, g.oathbreakerCostMovesLocked(ZoneLibrary, exiles...)...)
	} else {
		exileBound = append(exileBound, exiles...)
	}
	asking = append(asking, g.oathbreakerCostMovesLocked(ZoneGraveyard, graveyardBound...)...)
	asking = append(asking, g.oathbreakerCostMovesLocked(ZoneExile, exileBound...)...)
	// #2055: an "of an opponent's choice" clause still unanswered parks
	// the announcement here, where nothing has been paid (CR 601.2c
	// comes before CR 601.2h): the controller names an opponent and that
	// opponent picks, and each answer makes it again (opponent_target.go).
	if len(oppTargets.pending) > 0 {
		parked := params
		parked.Targets = ownTargets
		return g.parkForOpponentTargetLocked(&opponentTargetFrame{
			parkedAnnouncement: activationAnnouncement(playerID, cardID, source.Name, wireIndex, withWireRef(parked, wireParams)),
		}, SourceActivating(playerID, source), oppTargets)
	}
	// The announcement a CR 903.9b answer makes again (#4361 S13: as
	// data). The payload's own picks: the opponents' answers ride
	// opponentPicks and are merged in again (#2055). The commander
	// answers are the frame's, attached when it is answered.
	again := params
	again.Targets = ownTargets
	again.commanderAnswers = nil
	asked, answers := g.askCostCommanderLocked(asking, params.commanderAnswers, source.Name,
		activationAnnouncement(playerID, cardID, source.Name, wireIndex, withWireRef(again, wireParams)))
	if asked {
		return nil
	}
	params.commanderAnswers = answers

	// #1418: the OBJECT this ability comes from, read BEFORE any cost
	// is paid. A source sacrificed or discarded to its own ability
	// has ended that object by the time the item is built, and
	// "this permanent" at resolution is the one that paid (its
	// last-known record), not the card in its new zone. SourceEpoch
	// below keeps the post-cost reading its readers want.
	sourceObject := g.sourceObjectRefLocked(cardID)
	// ADR 0152 §3: the turn-over count, read with the object it names.
	sourceTurnOvers := g.TurnOversForEffect(cardID)

	// --- pay ----------------------------------------------------
	//
	// #789 / #761: one record of what this announcement paid, built
	// as the components are charged and stamped onto the stack item
	// below. The effect reads the paid counter count back out of it
	// (Context.CountersRemoved), the same way it reads X.
	paid := PaidCost{}
	// #4566: which branch of an either/or cost was paid, index plus one
	// (0 is "no either/or cost"), as a cast records it (ADR 0100 §2).
	if params.CostBranch != nil {
		paid.CostBranch = *params.CostBranch + 1
	}
	// #3855: what the activator declared about a waived payment, for
	// the activation's log line.
	var paper paperNote
	// #1547: the object the mana paid for, as the payment saw it —
	// taken here because a sacrifice-this cost below ends the source,
	// and the spend riders are judged on what the payment was FOR.
	var riderCtx ManaSpendContext
	var riderSource Card
	// #5382: an activation cost increase (Skyseer's Chariot) can owe
	// mana on a cost that printed none — a {T}-only ability, a crew or a
	// loyalty cost (CR 602.2b through 601.2f, CR 606.4) — so the gate is
	// the priced cost, with this activation's targets, not the printed
	// string.
	if g.AbilityChargesManaForEffect(playerID, *source, srcZone, ab, params.Targets) {
		riderCtx, riderSource = ManaSpendForAbility(*source), *source
		// ADR 0155 Decision 7: which row the mana pays for, so a
		// "spend mana as though any color to activate those abilities"
		// rider can cover the rows one borrow lent and nothing else.
		riderCtx.AbilityOrigin = origins.At(index)
		// S11-08: "activate abilities that have reminder text".
		riderCtx.ReminderTextAbility = AbilityRowHasReminderText(*source, riderCtx.AbilityOrigin, false)
		// CR 702.193 (#4571): "spend this mana only to activate power-up
		// abilities" is asked of the row being paid for.
		riderCtx.PowerUp = ab.PowerUp
		// CR 702.6 (#4600): and "...or activate equip abilities".
		riderCtx.Equip = ab.Equip
		// CR 716.2a: and "...or to gain a Class level".
		riderCtx.ClassLevel = ab.ClassLevel
		// #4834: "spend this mana only on costs that contain {X}".
		riderCtx.CostHasX = ab.Cost.XSlots() > 0
		// #6259: "…or pay a cost that contains {C}".
		riderCtx.CostHasC = CostStringHasColorless(ab.Cost.Mana)
		// #8166: the card cycling or ninjutsu moves is not held.
		riderCtx = riderCtx.WithSourceLeaving(ab, srcZone)
		// S32 (#352): "activate abilities of colorless Eldrazi" is a
		// restriction on the SOURCE permanent, so the spend context
		// is built from it.
		// The auto-tapper must not spend what this activation has already
		// spent: see AbilityAutoTapExclusions, which the legal-move
		// enumerator calls too, so the two exclude one list. #1310:
		// that includes a permanent tapped to waterbend (CR 118.3).
		// #1422: ActivationAutoTapExclusions is also what the auto-tap
		// preview's ?ability= branch excludes, so the plan it shows is
		// this one. params.ExileIDs is `exiles`: the validator above
		// refused anything else.
		excluded := ActivationAutoTapExclusions(cardID, ab.Cost, params)
		// #1184: the CR 601.2f pass over the ability's mana component
		// — "Exhaust abilities of other permanents you control cost
		// {2} less to activate" (Boom Scholar). The same function the
		// legal-move enumerator prices with, so a bot is never
		// offered an activation the engine then refuses for want of
		// mana. A board with no activation-scoped modifier on it
		// returns the printed cost and walks nothing.
		//
		// #1296: priced HERE, after the targets were announced and
		// validated above, and with them — CR 602.2b runs 601.2c
		// before 601.2f, so "{1} less for each color of the creature
		// it targets" (Dragonfire Blade) is sized against the target
		// this activation actually named.
		// S79 (#302): and with the announced X, which a one-mana floor
		// (Training Grounds) measures the total against.
		manaCost, err := g.AbilityManaCostAtXForEffect(playerID, *source, srcZone, ab, params.Targets, params.XValue)
		if err != nil {
			return ErrInvalidParam
		}
		// #1310, CR 701.67a: each waterbend tap pays {1} of the
		// waterbend cost instead of mana. Subtracted AFTER the
		// cost-modifier pass, because a discount reduces what is
		// owed and a tap pays part of what is owed — CR 601.2f
		// before 601.2h, the order the cast path already follows.
		manaCost = WaterbendReduced(manaCost, params.XValue, len(params.WaterbendIDs))
		// #7937: the life this activation pays after its mana comes off
		// the auto-tapper's pain budget. #9906: and the energy off its
		// energy budget.
		spent, note, err := g.payAbilityManaCostNoteLocked(p, cardID, source.Name, manaCost, params, riderCtx.WithLifeOwed(lifeCost).WithEnergyOwed(energyCost), excluded)
		if err != nil {
			return err
		}
		paper = note
		paid.Mana = spent.Mana
		paid.OnPaper = spent.OnPaper
		paid.PaperMana = spent.PaperMana
		// CR 107.4f (#917): the life the activator announced for the
		// cost's Phyrexian symbols. It is already paid — the helper
		// pays it with the mana half, in one indivisible step — and
		// the record carries it beside the printed Life component
		// below, because LifePaid is every point this announcement
		// paid.
		paid.LifePaid = spent.LifePaid
	}
	if ab.Cost.Tap {
		// #5669: the source's own untap clause first, when it is what
		// makes the {T} payable.
		if untapsSourceFirst {
			g.untapPermanentByLocked(source, playerID)
		}
		source.Tapped = true
		g.EmitEvent(Event{Kind: EventTapCard, Actor: playerID, CardID: cardID})
		// S8-31: Snow Mercy's further "{Q}, {T}" pairs, in printed order.
		for range ab.Cost.TapUntapPairs {
			g.untapPermanentByLocked(source, playerID)
			source.Tapped = true
			g.EmitEvent(Event{Kind: EventTapCard, Actor: playerID, CardID: cardID})
		}
	}
	// CR 107.6: the untap symbol untaps the source as a cost.
	if ab.Cost.UntapSelf {
		g.untapPermanentByLocked(source, playerID)
	}
	// ADR 0130 §4: "Exert this creature", beside the {T} and while the
	// source is certainly on the battlefield (CR 701.43c), keyed to the
	// activator's untap step (CR 701.43a). Always payable (CR 701.43b,
	// ruling 7); a "whenever you exert" trigger it causes is put on the
	// stack above this ability by the closing pass (CR 603.3b).
	if ab.Cost.Exert {
		g.exertLocked(cardID, playerID, uuid.Nil)
	}
	var saddlers []Card
	for _, id := range crew {
		// The crewing creatures tap, the Vehicle does not (CR
		// 702.122b) — which is the whole point, since a Vehicle that
		// tapped to crew itself could never attack.
		if c := findBattlefieldCard(g, id); c != nil {
			c.Tapped = true
			g.EmitEvent(Event{Kind: EventTapCard, Actor: playerID, CardID: id})
			// ADR 0186 §1: the creature crewed or saddled the source as
			// it was tapped to pay (CR 702.122b-c, CR 702.171c), so the
			// record is written here and not when the ability resolves:
			// a crew ability that is countered still had its creatures
			// crew the Vehicle.
			//
			// S82: a TapPower cost is no keyword, so the creature
			// crewed and saddled nothing: no record, no event.
			if ab.Cost.TapPower > 0 {
				continue
			}
			g.recordCrewLocked(ab.Cost.Saddle > 0,
				sourceObject,
				ObjectRef{ID: id, Epoch: c.ObjectEpoch})
			// ADR 0186 §2: the same moment, said as an event, so a
			// "whenever this creature crews a Vehicle" trigger is put
			// on the stack above this ability (CR 603.3b).
			kind := EventCrewedVehicle
			if ab.Cost.Saddle > 0 {
				kind = EventSaddledMount
			}
			g.EmitEvent(Event{Kind: kind, Actor: playerID, CardID: id, Target: cardID, Source: cardID})
			if ab.Cost.Saddle > 0 {
				// #2695: who saddled it, as the objects they were, for
				// CR 702.171c.
				saddlers = append(saddlers, *c)
			}
		}
	}
	// #793: the cost path — CR 602.2b activates an ability in one
	// indivisible step, so the payment runs the CR 614 window
	// (CR 119.4) but never stops to ask a CR 616 ordering question.
	if lifeCost > 0 {
		if err := g.PayLifeForEffect(cardID, playerID, lifeCost); err != nil {
			return err
		}
		paid.LifePaid += lifeCost
	}
	// ADR 0129 §2: the energy, beside the life (CR 601.2h lets these be
	// paid in any order). Never waived by the permissive posture or
	// force_cast, which decide only the mana (ADR 0129 §4).
	if err := g.payEnergyLocked(playerID, energyCost, cardID); err != nil {
		return err
	}
	// S7-12: the player-counter component, beside the energy.
	if err := g.payPlayerCounterCostLocked(playerID, playerCounterCost, cardID); err != nil {
		return err
	}
	if ab.Cost.Loyalty != nil {
		// payCostCounterLocked (counter_cost.go), not applyCounterLocked:
		// a counter placed by a COST isn't placed by an EFFECT (CR
		// 614.16), so Doubling Season really does nothing to a loyalty
		// ability's cost — but a replacement that names no effect
		// (Vorinclex, Monstrous Raider) does apply, which is why this
		// goes through the CR 614 window at all rather than writing the
		// map directly. ADR 0073's 2026-09-28 amendment, #1710.
		if _, err := g.payCostCounterLocked(playerID, cardID, ab.Cost.LoyaltyCounter(), ab.Cost.LoyaltyDelta(params.XValue)); err != nil {
			return err
		}
		g.recordLoyaltyActivationLocked(cardID)
	}
	// #625: a "remove N counters" component. After life and loyalty,
	// before sacrifices — a self-form removal on a source that is
	// also sacrificed has to find the source still on the
	// battlefield. Never replaceable and never a loyalty activation;
	// payCounterRemovalLocked says why.
	if err := g.payCounterRemovalLocked(counters); err != nil {
		return err
	}
	paid.CountersRemoved = counters.total
	// #789: the other direction — "Put a -1/-1 counter on this
	// creature" (Devoted Druid). After the removal so a cost that
	// did both would read left to right, and before the sacrifices
	// for the same reason the removal is: the source has to still be
	// on the battlefield.
	if ac := ab.Cost.AddCounter; ac != nil {
		added, err := g.payCounterAddLocked(playerID, cardID, ac)
		if err != nil {
			return err
		}
		paid.CountersAdded = added
	}
	// #4684: "Blight N", beside the other counter cost and before the
	// sacrifices, so Spiral into Solitude's "Blight 1, Sacrifice this
	// Aura" reads left to right. A creature that dies of the counters
	// still paid (CR 704.5f runs after the cost is paid).
	blightN := ab.Cost.Blight
	if ab.Cost.BlightX {
		blightN = params.XValue
	}
	if err := g.payAbilityBlightLocked(playerID, blightN, params.BlightIDs); err != nil {
		return err
	}
	// Sacrifices last: they move cards, which invalidates `source`.
	// One payment is one simultaneous exit (#747, CR 603.10a).
	// ADR 0113 §1: which objects they were, named before they move.
	sacrificedRefs := g.sacrificeRefsLocked(sacrifices)
	// #2598: the reveal component, before anything leaves the table — a
	// revealed card is shown while the source is still on the
	// battlefield, and nothing it shows moves.
	g.payRevealCardsCostLocked(playerID, cardID, ab.Cost.RevealCards, params.RevealIDs)
	// #3250: and "Reveal your hand", the whole of it, at the same point.
	if ab.Cost.RevealHand {
		g.payRevealHandCostLocked(playerID, cardID)
	}
	// "Reveal this card from your hand", at the same point.
	if ab.Cost.RevealThis {
		g.payRevealThisCostLocked(playerID, cardID)
	}
	// And "Reveal the creature type you chose", while the source is still
	// on the battlefield to be read.
	g.payRevealSecretChoiceCostLocked(playerID, cardID, ab.Cost)
	// S9-03: and the uninstalled result, while the source is there.
	g.payUninstallResultCostLocked(cardID, ab.Cost)
	// #4799: the unattach component, at the same point: the Equipment
	// stays on the battlefield, attached to nothing (CR 701.3d).
	g.payUnattachCostLocked(params.UnattachIDs)
	g.payUnattachThisCostLocked(cardID, ab.Cost.UnattachThis)
	g.payUnattachGrantorCostLocked(unattachGrantor)
	if err := g.payAbilityCostSacrificesLocked(cardID, sacrifices, params.commanderAnswers); err != nil {
		return err
	}
	// #1213: how many this announcement actually sacrificed, recorded
	// before the permanents are unreachable. Radiant Lotus's "for each
	// artifact sacrificed this way" reads it at resolution through
	// Context.Sacrificed(). ADR 0113 §1 (#2072): and which ones — Jarad's
	// "the sacrificed creature's power" reads them through
	// Context.SacrificedPermanents().
	paid.Sacrificed = len(sacrifices)
	paid.SacrificedObjects = sacrificedRefs
	// #1213: the return-to-hand component, beside the sacrifices and
	// for the same reason — it moves cards, so it goes after every
	// component that needs the source still on the battlefield, and
	// before the stack item is built so the leaves-triggers it queues
	// are drained ABOVE the ability by the closing state-check pass
	// (CR 603.3b).
	returnedRefs := g.sacrificeRefsLocked(params.ReturnIDs) // #5948: which, named before they move
	var returnedAttacking, returnedBlocking uuid.UUID
	if ab.Cost.ReturnToHand != nil && ab.Cost.ReturnToHand.ShuffleIntoLibrary {
		// S10-17: "Shuffle an unblocked attacker you control into its
		// owner's library" (library ninjutsu).
		returnedAttacking, err = g.payShuffleIntoLibraryCostLocked(playerID, cardID, params.ReturnIDs)
	} else {
		returnedAttacking, returnedBlocking, err = g.payReturnToHandCostCombatLocked(playerID, cardID, params.ReturnIDs, params.commanderAnswers)
	}
	if err != nil {
		return err
	}
	paid.ReturnedObjects = returnedRefs
	// #1227: what the returned permanent was attacking, read by the
	// payer BEFORE the bounce because the exit clears it and LKI
	// carries no combat state. Ninjutsu's entry reads it back through
	// Context.ReturnedAttacking(); see PaidCost.ReturnedAttacking.
	paid.ReturnedAttacking = returnedAttacking
	// S10-08: and what it was blocking (Reverse Ninja's Ustujnin).
	paid.ReturnedBlocking = returnedBlocking
	// #2028: the return-this half, beside the other returns and through
	// the same payer. The source leaves the battlefield here; the stack
	// item's SourceObject was stamped above, before any cost was paid, so
	// the effect still names the permanent that paid (CR 400.7) and reads
	// it through its last-known information (CR 608.2h).
	if err := g.payReturnSelfCostLocked(playerID, cardID, ab.Cost, params.commanderAnswers); err != nil {
		return err
	}
	// #2726: the put-this-on-the-bottom half, the same exit one zone
	// over and for the same reasons.
	if err := g.payBottomSelfCostLocked(playerID, cardID, ab.Cost, params.commanderAnswers); err != nil {
		return err
	}
	// S82 GAP12: the put-this-into-the-graveyard half, from a library.
	if err := g.payGraveyardSelfCostLocked(playerID, cardID, ab.Cost); err != nil {
		return err
	}
	// #1600: the exile-a-permanent component, beside the returns and for
	// the same reasons — it moves permanents, so it goes after every
	// component that needs the source where it was, and before the stack
	// item is built so the leaves-triggers it queues sit ABOVE the
	// ability (CR 603.3b). Not a sacrifice: no EventSacrifice, and
	// nothing dies.
	// ADR 0137: craft's materials (the only ExilePermanents clause that
	// reads a graveyard) say so on the move, for Market Gnome.
	exileKind := MoveCauseCost
	if ab.Cost.ExilePermanents != nil && ab.Cost.ExilePermanents.FromGraveyard {
		exileKind = MoveCauseCraftCost
	}
	exiledPermanents, err := g.payExilePermanentsCostKindLocked(playerID, cardID, params.ExilePermanentIDs, params.commanderAnswers, exileKind, PermissionCardRef{})
	if err != nil {
		return err
	}
	// #5683: the exile-by-name set, through the same door and for the
	// same reasons; recorded after the picked permanents.
	exiledNamed, err := g.payExilePermanentsCostKindLocked(playerID, cardID, exileNamed, params.commanderAnswers, MoveCauseCost, PermissionCardRef{})
	if err != nil {
		return err
	}
	exiledPermanents = append(exiledPermanents, exiledNamed...)
	// #4000: the exile-the-grantor half, with the other permanent-moving
	// components and for the same reasons: the source stays where it is
	// (only the grantor moves), and the grantor's leaves-triggers sit
	// above the ability (CR 603.3b).
	if err := g.payExileGrantorCostLocked(playerID, cardID, grantor, params.commanderAnswers); err != nil {
		return err
	}
	source = nil
	// Discards last (#660). They move cards out of the hand, which
	// invalidates `source` for a DiscardSelf cost, and they go
	// through the ONE discard helper with cause cost — so
	// EventDiscardCard still fires per card, the CR 614 window still
	// runs over the exit, and CR 601.2h / 602.2b's indivisible step
	// is expressed by MustSettleNow rather than by a second loop
	// that knows not to prompt. See discard.go.
	//
	// Cycling emits EventCycle here too (CR 702.29b): the ability
	// has been paid for, so the card HAS been cycled, and the
	// watchers see it with the card already in the graveyard, which
	// is where CR 702.29c says it is.
	if err := g.payAbilityDiscardsLocked(playerID, cardID, ab, discards, params.commanderAnswers, params.XValue); err != nil {
		return err
	}
	// ADR 0109 §8 (#1862), CR 400.7j: "the discarded card" — Land's
	// Edge's "if the discarded card was a land card", Volrath's "the
	// discarded card's mana value". Recorded as the spell path records
	// an additional cost's discards (PaidCost.Discarded), in the order
	// named: cycling's "Discard this card" first when the cost prints
	// it, then the cards the activator named. The cards keep their
	// instance IDs wherever the discard put them (a madness card is in
	// exile), so an effect finds them with LookupCardForEffect.
	if len(discards) > 0 {
		paid.Discarded = append([]uuid.UUID(nil), discards...)
	}
	// #1297: the exile-N-cards component, beside the discards and for
	// the same reason — it moves cards, never the source. The one exit
	// primitive with MustSettleNow (exile_cost.go), not the discard
	// door: nothing here is discarded. Recorded on the payment so an
	// effect that reads "the card exiled this way" can find it in exile
	// by instance ID, where this just put it.
	if ab.Cost.ExileCards.Processes() {
		// #5457: "Put a card an opponent owns from exile into that
		// player's graveyard" (Void Attendant). The picks leave exile,
		// so nothing is recorded as exiled.
		processed, err := g.payProcessCostLocked(playerID, cardID, exiles)
		if err != nil {
			return err
		}
		// S82 #5458: "that card" (Jester's Scepter) — the card really
		// moved, which for an anonymous face-down pick is the one drawn
		// at random from its group.
		if len(processed) > 0 {
			paid.Processed = processed
		}
		exiles = nil
	} else if ab.Cost.ExileCards != nil && ab.Cost.ExileCards.ToLibraryBottom {
		// #6121: "Put three cards from your graveyard on the bottom of
		// your library" (Battlefield Scrounger). Not an exile.
		if err := g.payGraveyardToBottomCostLocked(playerID, cardID, exiles, params.commanderAnswers); err != nil {
			return err
		}
		exiles = nil
	} else {
		// #9535: "the exiled card's power" is its power in the graveyard,
		// read before the payment moves it.
		paid.ExiledPowers = g.graveyardPowersLocked(exiles)
		if err := g.payExileCardsCostLinkedLocked(playerID, cardID, exiles, params.commanderAnswers, ab.Cost.ExileCards != nil && ab.Cost.ExileCards.LinkToSource); err != nil {
			return err
		}
	}
	paid.Exiled = exiles
	// #1600: and the permanents the exile-a-permanent component exiled,
	// after the cards — "the exiled creature" is found the same way.
	paid.Exiled = append(paid.Exiled, exiledPermanents...)
	// ADR 0109 §7 (#1902): the hand card put on top of the library,
	// with the other card-moving components. Not a discard and not an
	// exile, and nothing reads it afterwards, so it is not recorded.
	if err := g.payPutOnTopCostLocked(playerID, cardID, tops, params.commanderAnswers); err != nil {
		return err
	}
	// #1221: and the exile-this half. Last of all, because it moves
	// the source out of the zone it was activated from and the effect
	// that follows reads it back out of exile. From the battlefield
	// (#1404) it is a permanent leaving the battlefield — LTB, not
	// dies — and it lands before the stack item is built, so the
	// leaves-triggers it queues sit ABOVE the ability (CR 603.3b),
	// the sacrifice cost's order. See exile_cost.go.
	// #9535: and "this card's power" (scavenge) is its power in the
	// graveyard, read before the payment moves it.
	if ab.Cost.ExileSelf {
		paid.ExiledPowers = append(paid.ExiledPowers, g.graveyardPowersLocked([]uuid.UUID{cardID})...)
	}
	if err := g.payAbilityExileSelfLocked(playerID, cardID, ab, params.commanderAnswers); err != nil {
		return err
	}
	// ADR 0109 §7, CR 601.2h: the costs "that involve random elements
	// or moving objects from the library to a public zone" are paid
	// after all the others. The random discard goes through the one
	// discard door with cause cost, so discard triggers and madness see
	// it, and joins PaidCost.Discarded for "the discarded card"
	// (Pyromancy, Stormscale Anarch; CR 400.7j). The library exile
	// joins PaidCost.Exiled, top first, for "the exiled card"
	// (Phyrexian Devourer, Storm Elemental).
	if len(randoms) > 0 {
		g.emitChoseAtRandomLocked(EventDiscardedAtRandom, playerID, cardID, len(randoms))
		if err := g.discardCardsLocked(playerID, randoms, discardOptions{
			cause:            DiscardCauseCost,
			source:           cardID,
			commanderAnswers: params.commanderAnswers,
		}); err != nil {
			return err
		}
		paid.Discarded = append(paid.Discarded, randoms...)
	}
	if err := g.payLibraryExileCostLocked(playerID, cardID, libraryExiles, params.commanderAnswers); err != nil {
		return err
	}
	paid.Exiled = append(paid.Exiled, libraryExiles...)
	// #3845, CR 601.2h: "Mill N cards" moves cards from the library to
	// a public zone, so it is paid after everything else, through the
	// mill door so replacements and "whenever you mill" see it.
	milled, err := g.payMillCostLocked(playerID, ab.Cost.Mill)
	if err != nil {
		return err
	}
	paid.Milled = append(paid.Milled, milled...)
	// #5184, CR 701.61a: a forage branch has been paid with the rest —
	// the three cards are in exile or the Food is in the graveyard — so
	// the player has foraged: "if you foraged" reads the record, and
	// "whenever you forage" sees the event (forage.go).
	if ab.Cost.Forage {
		paid.Foraged = true
		g.noteForageLocked(playerID, cardID)
	}
	// #5223, CR 701.59a: and a "Collect evidence N" component, paid with
	// the exiles above (Forensic Researcher), is a collection that
	// "whenever you collect evidence" sees.
	if ab.Cost.ExileCards.IsCollectEvidence() {
		g.noteCollectEvidenceLocked(playerID, cardID, exiles)
	}

	// --- announce -----------------------------------------------
	itemID := uuid.New()
	if g.StackMeta == nil {
		g.StackMeta = make(map[uuid.UUID]*StackItem)
	}
	item := &StackItem{
		ID:           itemID,
		Kind:         StackItemActivated,
		Controller:   playerID,
		Owner:        playerID,
		SourceCardID: cardID,
		// CR 400.7: which OBJECT this ability came from, not just
		// which card. Read after the costs have been paid, because a
		// cost that moved the source (sacrifice, discard) has already
		// ended the object the ability belonged to and the stamp must
		// say so. See StackItem.SourceEpoch.
		SourceEpoch:  g.cardObjectEpochLocked(cardID),
		SourceObject: sourceObject,
		// CR 701.27f / 701.28e (ADR 0152 §3).
		SourceTurnOvers: sourceTurnOvers,
		// ADR 0109 §2, owner decision 2: the object that granted this
		// row, uuid.Nil for the source's own. See StackItem.GrantedBy.
		GrantedBy: origins.At(index).GrantedBy,
		Label:     itemLabel,
		Targets:   append([]TargetRef(nil), params.Targets...),
		// #2055: who chose each "of an opponent's choice" clause.
		TargetChoosers: copyTargetChoosers(oppTargets.choosers),
		Modes:          append([]int(nil), params.Modes...),
		Distribution:   cloneDistributionLocked(params.Distribution),
		// S82 GAP12: the keyword division, announced with the targets.
		KeywordDivision: keywordDivision,
		// CR 602.2b: X was announced above and is locked here. The
		// effect reads it back through Context.X(), the same
		// accessor an X spell's OnResolve uses, and the wire ships
		// it on the stack item so the table can see what was paid.
		XValue: params.XValue,
		// #789: what the activation actually paid. An announced
		// counter count is a fact about the ANNOUNCEMENT, exactly as
		// X is, so it is locked here and read back at resolution
		// through Context.CountersRemoved — the counters are off the
		// board by then, so nothing downstream could recompute it.
		Paid:       paid,
		Uncopyable: ab.Uncopyable,
		Cycling:    ab.Cycling,
		// S11-13: "This can't be responded to" (CR 702.61a, read for an
		// ability). SplitSecondActive is raised below, once the item is
		// on the stack.
		SplitSecond: ab.SplitSecond,
		Effect:      ab.Effect,
		targetSpec:  ab.Targets,
		modeSpec:    ab.Modes,
		Seq:         g.nextStackSeqLocked(),
	}
	if abilityRef != nil {
		// Data, not only a closure: the body is the refusal token for
		// an older binary, the ref is what restore looks up (P9/P10).
		item.Body = CatalogActivatedBodyKey
		item.Params = EffectParams{Ability: abilityRef}
	}
	// ADR 0197 §10 (#2731): a "you may" ability carries its question
	// onto the stack and asks it as it resolves (optional_trigger.go).
	stampOptionalActivated(item, ab, abilityRef, answerCard, answerFaceDown)
	g.StackMeta[itemID] = item
	if item.SplitSecond {
		g.SplitSecondActive = true
	}
	// #1547: what the mana did when it was spent. The cast path's
	// call, for an ability: a rider whose filter admits an activation
	// fires here, against the context the payment was solved under.
	g.applyManaSpendRidersLocked(item, riderCtx, riderSource)
	// #628: activating an ability is a player decision, so it
	// restarts the CR 732 loop run. The announce emits EventTrigger
	// rather than an event of its own — the same kind a triggered
	// ability announces with — so the notch is here rather than in
	// turnTallyListener, which cannot tell the two apart.
	//
	// #810: every run but THIS ability's. A free, repeatable
	// activation is a loop whose every iteration is a player
	// decision, and clearing its own run was what kept the breaker
	// from ever seeing it. See notePlayerActivationLocked.
	g.notePlayerActivationLocked(TallyKey(cardID, ab.Label))
	// #1181: the activation record, in both scopes, written at the
	// ANNOUNCE and not at resolution — an exhaust ability countered on
	// the stack is still spent (CR 602.2b: activating an ability is
	// one indivisible step, and it has now finished). The key was
	// taken above, before the costs ran, so a sacrifice-this cost has
	// not moved the object out from under it.
	g.noteAbilityActivationLocked(activationKey)
	g.noteActivatorLocked(activationKey, playerID)
	if otherRank {
		g.spendOtherRankActivationLocked(playerID)
	}
	g.noteArtifactActivationLocked(playerID, sourceWasArtifact)
	// #4475: "the first equip ability you activate each turn" counts
	// every equip announce, either row, resolved or not.
	if ab.Equip {
		g.bumpPlayerTally(playerID, func(p *PlayerTurnTally) { p.EquipActivations++ })
	}
	// S11-03: "the first unearth ability you activate each turn"
	// (Highway Reaver) counts every unearth announce, either row,
	// resolved or not, as the equip count above does.
	if ab.Unearth {
		g.bumpPlayerTally(playerID, func(p *PlayerTurnTally) { p.UnearthActivations++ })
	}
	// #4527: "the first power-up ability you activate during each of
	// your turns" (Advancing the Spirit) counts every power-up announce,
	// resolved or not, as the equip count above does.
	if ab.PowerUp {
		g.bumpPlayerTally(playerID, func(p *PlayerTurnTally) { p.PowerUpActivations++ })
	}
	// S8-15: a commander-taxed activation from the command zone counts
	// toward the tax of the next (commander_followups.go).
	if ab.CommanderTax && srcZone == ZoneCommand {
		g.noteCommanderTaxPaidLocked(playerID, cardID)
	}
	g.noteBorrowedActivationLocked(borrowedKey)
	// #3779: and whether it targeted a creature of the activator's own
	// — the record "the first activated ability you activate … that
	// targets a creature you control" (Professor Hojo) reads. Written
	// here for the reason the two above are: a countered activation was
	// still made, and a refused one never reaches this line.
	g.noteOwnCreatureTargetedLocked(playerID, item.Targets)
	// ADR 0097 Decision 4: the modes are used as the activation puts
	// the ability on the stack — here, after every refusal is behind
	// us, so a failed activation records nothing.
	g.recordModesChosenLocked(ab.Modes, modeAbility, params.Modes)
	// #4973: and the activator faced a dilemma (CR 700.2a).
	if ab.Modes != nil && len(params.Modes) > 0 {
		g.emitFacedDilemmaLocked(playerID, cardID)
	}
	// CardID is set here and on no trigger's EventTrigger, and the
	// public log reads it that way (ADR 0119 §5): this breadcrumb is an
	// activation, which EventActivateAbility below tells, so it gets no
	// `trigger` line. Keep CardID on it and off the trigger emits.
	g.EmitEvent(Event{
		Kind:   EventTrigger,
		Actor:  playerID,
		Source: cardID,
		CardID: cardID,
	})
	// #1184: the same announcement, said in a kind anything may
	// WATCH. The EventTrigger above is the loop breaker's and the
	// turn tally's breadcrumb and the harvester returns on it
	// immediately (triggers.go), so "whenever you activate an exhaust
	// ability" had nothing to hang on; this event carries the
	// ability's identity — its label, the key the activation record
	// uses — and the exhaust bit, read off the shape rather than
	// re-derived later from a source a SacrificeSelf cost has already
	// ended.
	//
	// Emitted AFTER the record is written, so a watcher that reads
	// Game.Activations back sees this activation counted, and after
	// the item is on StackMeta, so the ability a trigger will sit
	// above already exists.
	//
	// #1223: StackItemID names the ability ITSELF, which Source and
	// CardID cannot — both name the permanent the ability came from,
	// and that permanent stays on the battlefield with any number of
	// its abilities on the stack at once. Rings of Brighthearth's
	// "copy THAT ability" needs a handle on the one that was just
	// activated, and the announcement is the only moment it is
	// unambiguous. Same field, same reason, as the became-target emit
	// one line below (see Event.StackItemID).
	g.EmitEvent(Event{
		Kind:        EventActivateAbility,
		Actor:       playerID,
		Source:      cardID,
		CardID:      cardID,
		StackItemID: itemID,
		Label:       ab.Label,
		Exhaust:     ab.Exhaust,
		Boast:       ab.Boast,
		PowerUp:     ab.PowerUp,
		TapSymbol:   ab.Cost.Tap,
		// ADR 0109 §2: "whenever you activate a loyalty ability of
		// enchanted planeswalker" (Elspeth's and Rowan's Talents). A
		// loyalty ability is one with a loyalty symbol in its cost
		// (CR 606.2), granted or printed.
		Loyalty: ab.Cost.Loyalty != nil,
		// Neerdiv, Devious Diver: the zone the source was activated from.
		ActivatedFrom: activatedFromZone(srcZone),
		// CR 107.3a: an {X} mana symbol in the activation cost.
		XCost: ab.Cost.XSlots() > 0,
		// CR 107.5: the {T} symbol in the activation cost (Imprison).
		TapCost: ab.Cost.Tap,
		// #5662: every point of life this announcement paid, for "if
		// life was paid to activate it" (Verrak, Warped Sengir). The
		// life costs are all paid above; nothing below pays life.
		LifePaid: paid.LifePaid,
		// #3855: what the activator declared about a waived payment
		// is public, as a cast's is.
		Unpaid:        paper.Free,
		PaperPaid:     declaredSymbols(paper),
		PaperDeclared: paper.Declared && !paper.Free,
		// ADR 0106 §1 decision 6: the permanent's controller, set only
		// when somebody else activated its "Any player may activate"
		// row — the log's "Bob activated Alice's Xantcha". Read before
		// the costs ran, because a cost may have moved the source.
		Target: anyPlayerActivatedFrom,
	})
	// CR 602.2b / 115.3: the ability's targets were chosen as it was
	// put on the stack. S22, for "whenever ~ becomes the target of a
	// spell or ability" (Monk Gyatso) — the clause names abilities as
	// well as spells, so the activated path has to emit too. #4051:
	// first the log line for a target the announcement drew at random,
	// now that the ability it aims is on the stack.
	g.emitAnnouncedRandomTargetsLocked(playerID, cardID, steps, params.randomTargets)
	g.emitAnnouncedTargetsLocked(playerID, cardID, itemID, params.Targets)
	// #758: the tap-another component's board half, paid HERE
	// rather than in the payment block above and for the reason the
	// cast path pays its convoke taps after the spell is on the
	// stack — a "whenever a permanent becomes tapped" payoff
	// (Opposition feeding a tap-watcher) has to sit ABOVE this
	// ability and resolve first (ADR 0020 §4, CR 603.3b). Every
	// named permanent was validated before anything was paid, so
	// there is nothing left that can fail.
	//
	// #759: and what it tapped is written onto the item's payment
	// record — here, after the item exists, because this is where the
	// taps are paid — so station's effect can read the tapped
	// creature back at resolution (CR 702.184a). See PaidTap.
	//
	// #5669: the untap form is paid at the same place for the same
	// reason ("whenever a creature becomes untapped"), and records
	// nothing on TappedOthers: no permanent was tapped. #6208: WHICH
	// permanents it untapped is on UntappedOthers, read before the
	// untap, for an effect that reads the object its cost used
	// (CR 400.7j).
	if TapOthersUntaps(ab.Cost.TapOthers) {
		paidFirst := uuid.Nil
		if untapsSourceFirst {
			paidFirst = cardID
		}
		item.Paid.UntappedOthers = g.untappedRefsLocked(params.TapIDs)
		g.payUntapOthersCostLocked(playerID, params.TapIDs, paidFirst)
	} else {
		item.Paid.TappedOthers = paidTapsFrom(g.payTapOthersCostLocked(playerID, params.TapIDs))
		// #6217: which permanents paid this source's ability this turn.
		g.noteTappedToPayLocked(cardID, item.Paid.TappedOthers)
	}
	// Fishing Pole: and the tap-the-grantor half, for the same reason.
	g.payTapGrantorCostLocked(playerID, tapGrantor)
	// #2695: a saddle ability's tapped creatures are the "creatures
	// that saddled it" (CR 702.171c); the effect hands them to
	// SaddleForEffect from this record. No printed cost has both a
	// tap-another component and a saddle one.
	if len(saddlers) > 0 {
		item.Paid.TappedOthers = paidTapsFrom(saddlers)
	}
	// #1310: the waterbend taps, paid here for the same reason and
	// through the same payer the cast path's convoke / waterbend taps
	// use. Validated above with every other component; the mana they
	// stood in for was already subtracted from the mana component.
	g.payTapPermanentsCostLocked(playerID, params.WaterbendIDs)
	// #5276, CR 701.67c: the waterbend cost is paid, however much of it
	// the taps covered, so the activator has waterbent.
	if !ab.Cost.Waterbend.Empty() && ab.Cost.Waterbend.Key == "waterbend" {
		g.noteBendLocked(EventWaterbend, playerID, cardID)
	}
	// #5682, CR 601.2h: "Roll a d8" is a cost with a random element, so
	// it is paid last, and here rather than in the payment block for the
	// reason the taps above are: the result is written onto the item,
	// and a "whenever you roll one or more dice" trigger sits above the
	// ability. See dice_cost.go.
	if err := g.payRollDieCostLocked(playerID, cardID, itemID, ab.Cost.RollDie); err != nil {
		return err
	}
	// The cost may have queued dies-triggers (a sacrifice outlet
	// feeding Blood Artist). Drain them so they sit ABOVE the
	// ability on the stack, which is where paying a cost puts them.
	g.runStateChecksLocked()
	return nil
}

// validateCrewCostLocked resolves a Crew cost into the concrete list
// of creatures to tap, without tapping anything (CR 702.122a).
//
// What it enforces, and what it deliberately does not:
//
//   - Every named card must be an untapped creature the activator
//     controls, and must be named once. Naming the same creature
//     twice would let one 3-power creature crew a 6.
//   - Total EFFECTIVE power must reach the crew number. Effective,
//     so an anthem and +1/+1 counters both count (CurrentPower), and
//     read at payment time (CR 702.122a) rather than at declaration.
//     Each creature counts for CountedPower, which is its power unless a
//     CostPowerRule says it counts for more (Pilot tokens, ADR 0186).
//   - Summoning sickness is NOT checked. Tapping a creature to crew
//     is not paying a {T} cost, so a creature that arrived this turn
//     may crew (CR 702.122b). This is the rule most implementations
//     get wrong in the strict direction; getting it wrong the other
//     way is impossible here, because the check simply isn't made.
//   - Overshooting is legal. The printed number is a floor.
//   - A creature that "can't crew Vehicles" can't be tapped to pay a
//     crew cost (CR 702.122d, CanCrewVehicles), and naming one refuses
//     the whole payment with ErrCantCrew. A saddle cost still takes it.
//
// The clause is "creatures you control", with no "another", so a
// Vehicle that something else has already animated is a legal
// crewer — of a different Vehicle, or in principle of itself. That
// is deliberately not special-cased: the rule says what it says, and
// self-crewing taps the Vehicle and strands it, which is a bad play
// rather than an illegal one.
//
// Caller must hold g.mu.
//
// A Saddle cost (CR 702.171a) runs through the same walk with one extra
// rule: "other" creatures, so the source itself is refused
// (ErrInvalidParam) wherever it is named.
func (g *Game) validateCrewCostLocked(playerID, sourceID uuid.UUID, cost AbilityCost, chosen []uuid.UUID) ([]uuid.UUID, error) {
	need, saddle := cost.Crew, false
	use := CostPowerCrew
	if cost.Saddle > 0 {
		need, saddle = cost.Saddle, true
		use = CostPowerSaddle
	}
	// S82: TapPower is saddle's walk ("other" creatures, any of them) with
	// plain power and no keyword.
	if cost.TapPower > 0 {
		need, saddle = cost.TapPower, true
		use = 0
	}
	if need <= 0 {
		if len(chosen) > 0 {
			return nil, ErrInvalidParam
		}
		return nil, nil
	}
	if len(chosen) == 0 {
		return nil, ErrInsufficientCrew
	}
	// Effective characteristics have to be fresh: a creature that
	// gained +2/+2 this turn crews for its current power, not its
	// printed one.
	g.RecomputeLayersIfStaleLocked()
	seen := make(map[uuid.UUID]bool, len(chosen))
	total := 0
	out := make([]uuid.UUID, 0, len(chosen))
	for _, id := range chosen {
		if seen[id] {
			return nil, ErrInvalidParam
		}
		seen[id] = true
		if saddle && id == sourceID {
			return nil, ErrInvalidParam
		}
		c := findBattlefieldCard(g, id)
		if c == nil {
			return nil, ErrCardNotFound
		}
		if c.Controller != playerID {
			return nil, ErrCardCallerMismatch
		}
		if !c.IsCreature() {
			return nil, ErrNotACreature
		}
		if c.Tapped {
			return nil, ErrAlreadyTapped
		}
		if !saddle && !CanCrewVehicles(c) {
			return nil, ErrCantCrew
		}
		// CountedPower, not CurrentPower: "crews Vehicles as though its
		// power were 2 greater" changes what the creature counts for
		// here and nothing else (ADR 0186 Decision 4).
		total += c.CountedPower(use)
		out = append(out, id)
	}
	if total < need {
		return nil, ErrInsufficientCrew
	}
	return out, nil
}

// validateSacrificeCostLocked resolves the SacrificeSelf /
// SacrificeOther components into the concrete list of permanents to
// sacrifice, without moving anything. Caller must hold g.mu.
//
// #747 (ADR 0020 addendum §13): the clause's count is the spec's
// Min == Max — "Sacrifice two artifacts" is a clause with Max 2 — and
// the payment must name exactly that many permanents, each once, each
// on the battlefield under the payer's control (CR 701.21a) and each
// matching the clause. None may be the source when SacrificeSelf pays
// the source too. Any failure refuses the whole payment with nothing
// moved; all three cost sites (an activated ability, a mana ability,
// an additional cost to cast) share this one check.
//
// #1213: `x` is the value announced with the activation or the cast,
// and the count is read through SacrificeCostBounds rather than off
// the clause — so "Sacrifice one or more artifacts" accepts any number
// at or above its floor, and "Sacrifice X Treasures" accepts exactly
// the X that was announced. A FIXED clause reads exactly as it did and
// ignores `x` entirely; pass 0 from a site that has no X to announce.
func (g *Game) validateSacrificeCostLocked(playerID, sourceID uuid.UUID, cost AbilityCost, chosen []uuid.UUID, x int) ([]uuid.UUID, error) {
	var out []uuid.UUID
	if cost.SacrificeSelf {
		// #3275, CR 118.3: a source that can't be sacrificed can't pay
		// "Sacrifice this", nor a nonland one under Yasharn (#6167).
		if g.sacrificeCostBarredLocked(findBattlefieldCard(g, sourceID)) {
			return nil, ErrCantBeSacrificed
		}
		out = append(out, sourceID)
	}
	if cost.SacrificeOther == nil {
		if len(chosen) > 0 {
			return nil, ErrInvalidParam
		}
		return out, nil
	}
	// #1213: one predicate, shared with the view's picker bounds and
	// the enumerator's payment walk, so none of the three can offer
	// or accept a count the others refuse (#544).
	if !SacrificeCountLegal(cost.SacrificeOther, x, len(chosen)) {
		return nil, ErrInvalidParam
	}
	seen := make(map[uuid.UUID]bool, len(chosen))
	for _, id := range chosen {
		// One permanent pays one sacrifice. Naming it twice would let
		// a single Food pay "Sacrifice two Foods".
		if seen[id] {
			return nil, ErrInvalidParam
		}
		seen[id] = true
		c := findBattlefieldCard(g, id)
		if c == nil {
			return nil, ErrCardNotFound
		}
		// CR 701.21a — you can only sacrifice what you control.
		if c.Controller != playerID {
			return nil, ErrCardCallerMismatch
		}
		// #3275, CR 118.3: nor what can't be sacrificed, nor a nonland
		// permanent under Yasharn (#6167).
		if g.sacrificeCostBarredLocked(c) {
			return nil, ErrCantBeSacrificed
		}
		// specMatchLocked, not targetLegalLocked: sacrificing a
		// permanent to pay a cost does not target it (CR 601.2h), so
		// the CR 702 keyword gate must not apply — Carrion Feeder can
		// still eat your own hexproof creature.
		if !g.specMatchLocked(g.costSourceLocked(playerID, sourceID), cost.SacrificeOther, TargetRef{Kind: TargetCard, ID: id}, false) {
			return nil, ErrIllegalTarget
		}
		// Paying the same permanent twice (self-sacrifice plus the
		// same card as one of the "other" picks) isn't a legal cost
		// payment.
		if cost.SacrificeSelf && id == sourceID {
			return nil, ErrInvalidParam
		}
		// "Sacrifice a creature with mana value X" (Sidisi, Regent of the
		// Mire): X is the announced value, and the pick must have it
		// (sacrifice_mv_x.go).
		if !sacrificeManaValueXAdmits(g, cost.SacrificeOther, *c, x) {
			return nil, ErrIllegalTarget
		}
		// "Sacrifice ANOTHER creature": the source is not a legal pick
		// (compared by object, not by name).
		if cost.SacrificeOther.ExcludeSource && id == sourceID {
			return nil, ErrIllegalTarget
		}
		if !g.AttachedToSourceOKForEffect(cost.SacrificeOther, sourceID, id) {
			return nil, ErrIllegalTarget
		}
	}
	// #2526: "Sacrifice a Swamp and a Forest" — each pick passed the
	// clause's union predicate above; the SET must still fill every
	// entry, one permanent each. Two Swamps are not a Swamp and a
	// Forest.
	if !g.sacrificeSetSatisfiedLocked(sourceID, cost.SacrificeOther, chosen) {
		return nil, ErrIllegalTarget
	}
	// #3940: "Sacrifice three artifact tokens with different names" —
	// every pick needs a key and no two may share one (CR 201.2b).
	if !g.sacrificeDifferentSatisfiedLocked(cost.SacrificeOther, chosen) {
		return nil, sacrificeDifferentError(cost.SacrificeOther.Different)
	}
	return append(out, chosen...), nil
}

// payAbilityManaCostLocked charges an activated ability's mana
// component through the same pool / auto-tap machinery a cast uses.
// Permissive mode spends a pool that covers the cost; one that does
// not pays the share it can, and the rest is waived with a cost
// warning (#3844), matching how a cast treats an unaffordable cost.
// Caller must hold g.mu.
// `spendCtx` describes the ability's SOURCE permanent, which is what
// a restricted token is matched against when the restriction says
// "activate abilities of …" (#352).
// `sourceName` is the permanent the ability is printed on, read only
// for the error message a malformed Phyrexian claim returns.
//
// It returns the PaidCost's mana half (#761): the tokens that left
// the pool, or OnPaper when permissive mode waived the charge, plus
// LifePaid for the Phyrexian symbols paid with life (#917). An
// ability item records the same fact a spell does, so a "for each
// colour of mana spent" ability would read it the same way — and
// Jeweled Amulet's "spend this mana only to cast" rider will, when
// the rider half lands.
// `cost` arrives already parsed and already priced through the
// CR 601.2f pass (#1184: AbilityManaCostForEffect), because the
// number an activation pays and the number the legal-move enumerator
// checks affordability against have to be computed by one function,
// and that function needs the source card and the ability shape this
// one no longer has.
func (g *Game) payAbilityManaCostLocked(p *Player, sourceID uuid.UUID, sourceName string, cost ParsedCost, params ActivateAbilityParams, spendCtx ManaSpendContext, excluded map[uuid.UUID]bool) (PaidCost, error) {
	paid, _, err := g.payAbilityManaCostNoteLocked(p, sourceID, sourceName, cost, params, spendCtx, excluded)
	return paid, err
}

// payAbilityManaCostNoteLocked is payAbilityManaCostLocked, also
// returning what the activator declared about a waived payment (#3855),
// which the activation's log line says.
func (g *Game) payAbilityManaCostNoteLocked(p *Player, sourceID uuid.UUID, sourceName string, cost ParsedCost, params ActivateAbilityParams, spendCtx ManaSpendContext, excluded map[uuid.UUID]bool) (PaidCost, paperNote, error) {
	var paid PaidCost
	var note paperNote
	// #1600, CR 609.4b: the cost as this player may pay it. Here, at
	// the top of the one helper a CR 602 activation, a special action
	// and an attack tax all pay through — after the caller's waterbend
	// taps, before the Phyrexian strike — so those three read the grant
	// in one place. (A cast, a mana ability and a pay-unless read it at
	// their own payment: see spend_any_color.go.)
	//
	// #1600: and the ability's own "spend only <colour> mana" clause
	// (spend_only.go), folded first, for this announcement's X. The
	// cost has no XSlots after the fold when the clause is "on X", so
	// the `x` below multiplies nothing that was already counted.
	cost = g.costAsPaidByLocked(p.ID, spendCtx, cost, params.XValue)
	// #9877: the generic part spends mana that empties before mana the
	// player's statics keep. An order only (mana_keep_spend.go).
	spendCtx = g.withPoolKeepsLocked(spendCtx, p.ID)
	// CR 107.4f / CR 602.2b (#917): the Phyrexian symbols the
	// activator announced they are paying with life leave the mana
	// cost here, through the SAME helper the cast path runs, and the
	// life is paid below — after the mana half is known to be
	// payable, so a refused activation never costs a point. Validated
	// in every mode, because an over-claim is a malformed announce
	// rather than a mana-gate failure.
	//
	// It happens before the auto-tap branch for the reason
	// applyAutoTapLocked strikes before planning: tapping a land for
	// a pip the activator said they would pay with 2 life is
	// stranding it.
	cost, phyrexianLife, err := g.strikePhyrexianLifeLocked(p, sourceName, cost, spendCtx, params.PhyrexianLife, &paid)
	if err != nil {
		return paid, note, err
	}
	// The announced X multiplies into the generic demand exactly as
	// it does for a cast: cost.GenericWithX(x), which leaves out what a
	// reduction took off the X (#2701). Treasure
	// Vault's "{X}{X}" has two slots, so X=3 costs six.
	x := params.XValue
	if !params.Strict && !params.AutoTap {
		if !p.ManaPool.CanPayFor(cost, x, spendCtx) {
			// #3855: an ability that reads the mana spent to activate
			// it asks what paid the rest, exactly as a cast does —
			// refused here, before anything is paid, when nothing was
			// declared.
			short := p.ManaPool.shortfallFor(cost, x, spendCtx, SpendPreserveColors)
			var read, kinds bool
			if src := g.findCardByIDLocked(sourceID); src != nil {
				read, kinds = g.activationPaymentReadLocked(p.ID, *src)
			}
			declared, n, err := settlePaperPayment(short, params.PaperPayment, read, kinds)
			if err != nil {
				return paid, note, err
			}
			note = n
			// The LIFE half is still paid, and first — a life total
			// is engine state in every mode, and permissive mode's
			// bargain is only about the mana the player tracks on
			// paper; a refusal must not have spent the pool.
			if err := g.payPhyrexianLifeLocked(sourceID, p.ID, phyrexianLife); err != nil {
				return paid, note, err
			}
			// #3844: the pool pays the share it can, as the cast path's
			// waived charge does, and only the shortfall is waived.
			spent, _ := p.ManaPool.SpendWhatPaysForWith(cost, x, spendCtx, SpendPreserveColors)
			paid.Mana = spent
			if len(spent) > 0 {
				g.EmitEvent(manaSpentEvent(p.ID, sourceID, spent))
			}
			g.EmitEvent(Event{
				Kind:   EventCostWarning,
				Actor:  p.ID,
				Source: sourceID,
			})
			// #761 / #3855: the rest of the charge was waived. A
			// declaration completes the record; otherwise it says so
			// rather than reading as "this is all that was spent".
			recordPaperPayment(&paid, short, declared, note)
			return paid, note, nil
		}
		if err := g.payPhyrexianLifeLocked(sourceID, p.ID, phyrexianLife); err != nil {
			return paid, note, err
		}
		spent, _ := p.ManaPool.SpendManaFor(cost, x, spendCtx)
		paid.Mana = spent
		g.EmitEvent(manaSpentEvent(p.ID, sourceID, spent))
		return paid, note, nil
	}
	// own-pool (#9932): and a pool that pays may still leave kept mana
	// for the untapped sources to spare (autotap_kept_pool.go).
	if params.AutoTap && (!p.ManaPool.CanPayFor(cost, x, spendCtx) || g.poolHoldsKeptLocked(p)) {
		// ADR 0118 §1: plan only what the floating pool is missing.
		// #2461: a plan that would not fund the cost is refused before
		// anything taps.
		// #7937: and so does the Phyrexian life announced above.
		plan, short, ok := g.autoTapFundedLocked(p, cost, x, spendCtx.withTargets(params.Targets).WithLifeOwed(phyrexianLife), excluded, 0)
		if !ok {
			return paid, note, &InsufficientManaError{Missing: p.ManaPool.MissingFor(cost, x, spendCtx)}
		}
		g.materializePlanInLocked(p, plan, short, spendCtx)
	}
	if !p.ManaPool.CanPayFor(cost, x, spendCtx) {
		return paid, note, &InsufficientManaError{Missing: p.ManaPool.MissingFor(cost, x, spendCtx)}
	}
	// CR 602.2b pays every component of an activation together, so
	// the order is an engine-safety choice, not a rules one: the
	// FALLIBLE half goes first. PayLifeForEffect can still refuse
	// after the life total was checked (a replacement that stops the
	// player losing life at all, CR 119.8), and refusing after the
	// pool was emptied would charge for an activation that did not
	// happen.
	if err := g.payPhyrexianLifeLocked(sourceID, p.ID, phyrexianLife); err != nil {
		return paid, note, err
	}
	spent, _ := p.ManaPool.SpendManaFor(cost, x, spendCtx)
	paid.Mana = spent
	g.EmitEvent(manaSpentEvent(p.ID, sourceID, spent))
	return paid, note, nil
}

// activatedFromZone is Event.ActivatedFrom's value: empty for the
// battlefield, which is nearly every activation, so those events keep the
// shape they had; the zone itself for a hand or graveyard ability.
func activatedFromZone(z ZoneKind) ZoneKind {
	if z == ZoneBattlefield {
		return ""
	}
	return z
}
