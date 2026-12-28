package game

import (
	"fmt"

	"github.com/google/uuid"
)

// additional_cost.go — S21: "As an additional cost to cast this
// spell, discard a card" (sub-PR 5) or "sacrifice a creature"
// (sub-PR 6) — CR 601.2f–h. The third kind of cost
// the engine knows about, after a spell's mana cost (S15) and an
// activated ability's cost (S21 sub-PR 2).
//
// The distinction worth modelling: an additional cost is paid to
// CAST the spell, not during its resolution. So it is paid even if
// the spell is countered, and — the part that changes gameplay —
// the discard happens while the spell is still on the stack, which
// means Mary Read and Anne Bonny, Marauding Mako and Glint-Horn
// Buccaneer all see it and trigger BEFORE the spell resolves.
// Folding the discard into OnResolve would get the card draw right
// and the triggers wrong.
//
// Modelled as a struct of components rather than a parsed cost
// string, for the same reason AbilityCost is: the shapes are few,
// and a second mini-language would have to be maintained against a
// handful of cards.

// AdditionalCost is what a spell demands on top of its mana cost.
// The zero value demands nothing.
type AdditionalCost struct {
	// Granted marks an optional cost a permanent gave this spell
	// (granted_optional_cost.go) rather than one the card prints. Set by
	// OptionalCostsForCastLocked, never by a card file: a paid granted
	// cost is recorded by Key on PaidCost.GrantedOptional.
	Granted bool

	// DiscardCards is "discard a card" (Thrill of Possibility) or
	// "discard two cards". The caster names them in
	// CastSpellParams.DiscardIDs. The spell being cast is never a
	// legal choice: CR 601.2a moves it to the stack before costs
	// are paid, so it is no longer in hand.
	DiscardCards int

	// DiscardLand narrows DiscardCards to land cards: "As an additional
	// cost to cast this spell, discard a land card" (Magmatic Insight,
	// #5457). Data, not a predicate, so it adds no route from Game to a
	// func; every reader goes through DiscardAccepts, which keeps the
	// cards offered (the view, the legal enumerator) and the cards
	// accepted (validateAdditionalCostsLocked) the same set. The card is
	// read as it sits in the hand, the read retrace's land discard makes
	// (RetraceDiscardSpec). effects.Register allows it only on a
	// mandatory cost or an either/or branch that discards.
	DiscardLand bool

	// DiscardX is "As an additional cost to cast this spell, discard X
	// cards" (Channeled Force, Firestorm, #6145): the count is the X the
	// caster announces on CastSpellParams.XValue (CR 107.3a, 601.2b), the
	// spell's own X, and none of these cards prints {X} in its mana cost.
	// The same slot "pay X life" (PayLifeX) and "exile X cards"
	// (ExileCost.CountFromX) ride. DiscardCards is 0 beside it.
	// DiscardLand or DiscardCreature narrows it ("discard X land cards",
	// Scorched Earth; "discard X creature cards", Aether Tide). The
	// discards are recorded on PaidCost.Discarded like any other cost
	// discard, so "the discarded cards" reads them at resolution (CR
	// 608.2h). Mandatory slot only; see discard_x_additional_cost.go.
	DiscardX bool

	// DiscardCreature narrows a discard to creature cards, DiscardLand's
	// sibling: "discard X creature cards" (Aether Tide, #6145). Read
	// through DiscardAccepts, as DiscardLand is.
	DiscardCreature bool

	// DiscardAtRandom makes DiscardCards a random discard: "As an
	// additional cost to cast this spell, discard a card at random"
	// (Sonic Burst, #5626) or a buyback that does (Flowstone Flood's
	// "Buyback—Pay 3 life, Discard a card at random"). CR 701.9b: the
	// caster chooses nothing. The engine draws the DiscardCards cards from
	// the hand, the spell itself and every card another component of the
	// cast spends excluded, after the rest of the announcement has been
	// validated, so it is the draw CR 601.2h makes ("First, they pay all
	// costs that don't involve random elements ... Then they pay all
	// remaining costs"). The draw rides the announcement (CastSpellParams.
	// engineDiscards), so a CR 903.9 re-run discards the same cards; it is
	// recorded on PaidCost.Discarded after the named discards. A hand short
	// of cards can't pay it (CR 118.3). The caster sends no discard_ids for
	// it. See engine_cast_discards.go. S82 seam discard-cost-forms.
	DiscardAtRandom bool

	// DiscardHand is "As an additional cost to cast this spell, ...
	// discard your hand" (Kaervek's Spite, #5631): every card in the
	// caster's hand other than the spell and the cards another component
	// spends, named by the engine at the same point as a random discard,
	// recorded and re-run the same way. An empty hand pays it (CR 118.3).
	// DiscardCards is 0 beside it. Mandatory slot only (effects.Register).
	DiscardHand bool

	// DiscardColors narrows a discard to cards of one of these colours
	// ("discard a red or green card", Surge of Strength; letters W U B R
	// G). Data, read through DiscardAccepts like DiscardLand; the card is
	// read as it sits in the hand. Mandatory slot only.
	DiscardColors []string

	// Sacrifice is "sacrifice a creature" (Village Rites, Altar's
	// Reap) or "sacrifice an artifact or creature" (Deadly Dispute),
	// as a spec matched against the caster's permanents. The caster
	// names them in CastSpellParams.SacrificeIDs — exactly the
	// clause's count, which is 1 unless the spec says otherwise
	// ("sacrifice two creatures", effects.SacrificeNCost, #747).
	//
	// Same reasoning as DiscardCards, one zone over: the creature
	// dies while the spell is on the stack, so a Blood Artist or
	// Zulaport Cutthroat trigger goes ABOVE the spell and drains
	// before it resolves. Sacrificing in OnResolve inverts that, and
	// also hands the creature back when the spell is countered.
	//
	// Unlike a discard, the spell being cast is never a candidate for
	// a different reason: it is on the stack, not the battlefield.
	Sacrifice *TargetSpec

	// SacrificeAll is "As an additional cost to cast this spell,
	// sacrifice ALL creatures you control" (Soulblast, #2097): the
	// Sacrifice clause takes every permanent the caster controls that
	// matches it, and the caster chooses none of them. The clause carries
	// the "any number" bounds (Min 0, Max 0, SacrificeAnyNumber), so an
	// empty board is a legal payment of nothing (CR 118.3: there is
	// nothing the cost needs that the caster lacks), and this flag is
	// what says WHICH number: all of them.
	//
	// The set is fixed by the engine at announce (CR 601.2b, 601.2h —
	// sacrificeAllPaymentLocked) from the battlefield as it is then, so
	// a phased-out permanent, which CR 702.26b treats as though it does
	// not exist, is not among them, and an indestructible one is (CR
	// 701.21a: sacrificing is not destroying). From there it is an
	// ordinary payment: validated, paid as one simultaneous exit and
	// recorded on PaidCost.Sacrificed and SacrificedObjects (ADR 0113
	// §1), which is what "the sacrificed creatures" reads.
	//
	// cast_spell's sacrifice_ids may be empty (the engine fills it) or
	// name exactly that set in any order; anything else is refused.
	// effects.Register allows it only on the mandatory slot, never on
	// an optional cost or an either/or branch.
	SacrificeAll bool

	// SacrificeHalfRoundedUp is "As an additional cost to cast this
	// spell, sacrifice half the lands you control, rounded up" (Tectonic
	// Split): the caster chooses which, and the number is half of the
	// permanents they control that the Sacrifice clause matches, rounded
	// up, counted as the total cost is determined (CR 601.2f,
	// sacrifice_half_cost.go). The
	// clause carries the "any number" bounds, as SacrificeAll's does, and
	// this flag says which number. effects.Register allows it only on the
	// mandatory slot.
	SacrificeHalfRoundedUp bool

	// CasualtyX marks "Casualty X. The copy isn't legendary and has
	// starting loyalty X." (Ob Nixilis, the Adversary, #5668; CR
	// 702.153a with a variable N, CR 107.3a). The Sacrifice clause is one
	// creature with power 0 or greater, and X is the sacrificed
	// creature's power as it last existed (CR 608.2h): the greatest X
	// that creature can pay for. The casualty trigger (casualty.go) reads
	// the sacrificed object off PaidCost.SacrificedObjects and makes the
	// copy with those two exceptions. effects.Register allows it only on
	// the card's own optional cost keyed CasualtyKey with a one-creature
	// sacrifice, on a card with no other sacrifice in its plan, so the
	// first sacrificed object is this cost's.
	CasualtyX bool

	// PayLifeX is "As an additional cost to cast this spell, pay X
	// life" (Toxic Deluge), where X is the value announced on
	// CastSpellParams.XValue. Added in S23.
	//
	// The X here is NOT a mana-cost X — Toxic Deluge prints {2}{B}
	// with no {X} anywhere in it. It is a free variable the caster
	// names at announce whose only consumer is this clause and the
	// spell's own text ("all creatures get -X/-X"), which is why it
	// rides the existing XValue slot rather than growing a second
	// one: the two are the same number by definition, and a card
	// that announced them separately could set them differently.
	//
	// CR 119.4 — paying life is legal only when the life total is at
	// least the amount, so the cast is rejected at announce when it
	// isn't. Paying 0 is always legal and always a no-op.
	PayLifeX bool

	// ChoosesNumber is "As an additional cost to cast this spell, choose
	// a number between 0 and N" (Liquid Fire, S82): the number is the X
	// announced on CastSpellParams.XValue (CR 601.2b, where the caster
	// announces such choices), and the card's printed XCeiling is N, so
	// the announce gate refuses a larger number, the legal-move
	// enumerator offers none and the client's X picker stops at it.
	// Choosing pays nothing. Like PayLifeX it rides the one XValue slot,
	// and the spell reads it back with ctx.X(); a copy keeps it (CR
	// 707.10). effects.Register requires the XCeiling beside it and no
	// other component paid with X.
	ChoosesNumber bool

	// Choice marks a branch of an either/or cost that is a named choice
	// and pays nothing (S9-12): Main Event Horizon's "As an additional
	// cost to cast this spell, choose A through M or N through Z" is two
	// Choice branches labelled "A through M" and "N through Z". The
	// caster names one on CastSpellParams.CostBranch (CR 601.2b), the
	// spell reads it back with ctx.PaidCostBranch, and a copy keeps it
	// (CR 707.10). Only on a branch, and every branch of that cost is a
	// Choice (effects.Register refuses the rest). Data, no func.
	Choice bool `json:",omitempty"`

	// Label is the cost clause as printed ("Discard a card"), shown
	// in the client's cost picker so the prompt reads like the card
	// rather than like a schema.
	Label string

	// Optional marks a cost the caster CHOOSES whether to pay while
	// announcing the spell (CR 601.2b) — kicker (CR 702.33), buyback
	// (CR 702.27). ADR 0073 §1.
	//
	// A flag on this struct rather than a type of its own, for the
	// reason ADR 0021 gave the sacrifice component: Constant Mists'
	// "Buyback—Sacrifice a land" IS the Sacrifice clause above with
	// this bool set, and a separate type would have had to grow its
	// own copy of every component and its own validator. What changes
	// is WHEN the cost is settled, not what it is made of.
	//
	// An optional cost is declared in Spec.OptionalCosts and is
	// INDEXED there, because the announcement names which ones were
	// paid; the mandatory one stays in Spec.AdditionalCost. Register
	// cross-checks the flag against the slot, so the two cannot
	// disagree.
	Optional bool

	// Key is the stable identity of an optional cost — "kicker",
	// "multikicker", "buyback". It never crosses the wire (the
	// announcement names indices, not keys) and it is not what makes
	// the cost payable; it is what a card's own OnResolve asks for
	// through ctx.WasKicked / ctx.OptionalCostTimes, so a resolution
	// never has to know its own declaration order.
	//
	// Required and unique per card on an optional cost, meaningless
	// on a mandatory one. Register enforces both, with one exception:
	// KickerKey may appear twice, because "Kicker {R} and/or {W}" IS
	// two kicker abilities (CR 702.33b) and every "was it kicked" read
	// counts them together. CardKickedWith tells the two apart (#2153).
	Key string

	// ManaCost is the mana half of the clause — kicker {4}, buyback
	// {3} — in the same Scryfall brace notation Card.ManaCost uses.
	// Empty for a purely non-mana cost (Constant Mists' buyback,
	// Gatekeeper of Malakir's kicker).
	//
	// The one component ADR 0073 genuinely adds rather than reuses:
	// every additional cost the engine had before was non-mana,
	// because ADR 0021 shipped discard and sacrifice. It joins the
	// total at CR 601.2f, where an additional cost has always gone —
	// after the alternative-cost swap and the commander tax, before
	// the cost modifiers.
	ManaCost string

	// ManaCostIsSpellCost makes the mana half "a cost equal to its mana
	// cost" (CR 202.1): a GRANTED optional cost whose price is the mana
	// cost of the spell it was granted to (Hatchery Sliver's "Each Sliver
	// spell you cast has replicate. The replicate cost is equal to its
	// mana cost."). optionalCostsWithGrantorsLocked writes the card's mana
	// cost into ManaCost as it files the grant, so every reader (the
	// pricing, the auto-tapper, the view, the bot enumerator) sees a plain
	// cost. Only a granted cost may carry it, with ManaCost empty.
	ManaCostIsSpellCost bool

	// Repeat is CR 702.33d's multikicker: the maximum number of times
	// this cost may be paid for one cast. 0 and 1 both mean "once".
	//
	// Only a MANA-ONLY cost may repeat. Register panics on a Repeat
	// above 1 that also carries a card- or permanent-shaped
	// component, because every printed multikicker is mana and N
	// independent card payments per cast is a wire shape nothing asks
	// for (ADR 0073 §4). Two exceptions, each one list the cast path
	// sums per payment: a replicate that taps a permanent (#4092,
	// planTapOthers) and a squad cost that discards cards or exiles a
	// fixed number of graveyard cards (#6084, planExileCards).
	Repeat int

	// MinX is the floor on the announced X when this optional cost is
	// paid (#3232): Thieving Skydiver's "Kicker {X}. X can't be 0."
	// is a kicker whose mana half is {X} (so the caster's one announced
	// X is what it charges, CR 107.3a) with MinX 1. The floor binds the
	// announcement only WHILE the cost is chosen: an unkicked cast of
	// the same card announces no X at all (OptionalCostsXFloor,
	// validateOptionalCostX).
	//
	// A property of the clause and not of the card, for the reason
	// AbilityCost.MinX is on the cost and not on the ability: the
	// printed sentence is attached to the kicker. Zero is "X may be 0"
	// (Verdeloth, Kangee). Register allows it only on an optional cost
	// whose ManaCost has an {X} and which is paid at most once.
	MinX int

	// ChoosesOpponent is gift's cost (CR 702.174a): "As an additional
	// cost to cast this spell, you may choose an opponent." Paying it
	// is NAMING a player rather than handing anything over — the
	// caster sends the opponent on CastSpellParams.GiftOpponent, the
	// engine checks it is an opponent still in the game, and the
	// choice lands on PaidCost.GiftOpponent. ADR 0089 §1.
	//
	// A component of this struct for the reason Optional is a flag
	// rather than a type: CR 702.174a says paying it "follows the
	// rules for paying additional costs in rules 601.2b and
	// 601.2f–h", so it is announced, recorded, copied and carried
	// onto a permanent exactly as a kicker is — only what it is made
	// of differs. Register allows it only on an optional cost keyed
	// GiftKey, and only on its own.
	ChoosesOpponent bool

	// Targets, when non-nil, REPLACES the spell's target clause when
	// this optional cost is paid — Long River's Pull's "counter target
	// creature spell. If the gift was promised, instead counter target
	// spell", Wear Down's "instead destroy two target artifacts and/or
	// enchantments". The same shape AlternativeCost.Targets gives
	// cleave, for the same reason: the cost is announced at CR 601.2b
	// and the targets at 601.2c, so the clause the targets are judged
	// against is the one the announcement produced (CR 702.174m, ADR
	// 0089 §3).
	//
	// A clause the unpaid spell does not have at all (Mind Spiral's
	// "if the gift was promised, tap target creature an opponent
	// controls") is the printed clause list with the extra clause
	// appended — CR 702.174m's "chooses those targets only if the gift
	// was promised" is exactly a clause list that differs by the
	// cost.
	Targets *TargetSpec

	// TargetsByPaidSet, when non-nil, makes the target clause depend on
	// WHICH of several optional costs were paid together (S10-15, Cleaver
	// Blow's multicleave: each payment removes one bracketed restriction,
	// so three brackets make eight clauses). See optional_cost_target_sets.go.
	// Data, not a predicate: the clauses are catalog TargetSpecs like
	// Targets. Nil for every other cost.
	TargetsByPaidSet *PaidSetTargets `json:",omitempty"`

	// Teamwork is CR 702.194a's "tap any number of creatures you
	// control with total power N or more" — N, the floor the tapped
	// creatures' effective power must reach. The caster names them in
	// CastSpellParams.TeamworkIDs. Crew's sentence on a spell, read by
	// the same rules (teamwork_blight_cost.go, #1703). Zero means no
	// such component. effects.Register allows it only on an optional
	// cost keyed TeamworkKey.
	Teamwork int

	// AsThoughFlash is "You may cast this spell as though it had flash if
	// it's cast using <this cost>" (Quantum Reduction, CR 601.3c):
	// announcing this optional cost opens the instant-speed window for
	// THIS cast and no other. Only an optional cost has the clause; the
	// caster announces it before timing is judged (CR 601.2b precedes the
	// timing gate here), and CastSpell, the legal-move enumerator and the
	// view's castable_here all read it through OptionalCostsOpenCastWindow.
	// Like an offer's AsThoughFlash (CR 601.3c) it joins the card's own
	// timing before the per-player restrictions, so a Teferi, Time Raveler
	// still closes it (CR 101.2). False is every cost written before this.
	AsThoughFlash bool

	// ReducedBySacrificedManaCost is offering's price (CR 702.48a, c):
	// "If you chose to pay the additional cost, this spell's total cost
	// is reduced by the sacrificed permanent's mana cost." The permanent
	// is the one this cost's Sacrifice clause names in
	// CastSpellParams.SacrificeIDs, read while it is still on the
	// battlefield (CR 601.2b chooses it, 601.2f totals the cost, 601.2h
	// sacrifices it), and its mana cost comes off symbol by symbol:
	// generic off generic, a coloured or colourless symbol off mana of
	// the same type, and what finds none off generic (offering.go).
	//
	// effects.Register holds it to an optional cost that sacrifices
	// exactly one permanent, which is what "a [quality] permanent"
	// prints. Data, not a predicate, so it adds no route from Game to a
	// func. False is every cost written before this.
	ReducedBySacrificedManaCost bool

	// Blight is "blight N" paid as a cost (CR 701.68a): put N -1/-1
	// counters on a creature you control. The caster names the one
	// creature in CastSpellParams.BlightIDs. The counters go through
	// the CR 614 window marked CounterFromCost (blightLocked). Zero
	// means no such component. effects.Register allows it only on an
	// optional cost keyed BlightKey — or on a branch of an Either cost
	// ("blight 2 or pay {1}", Wild Unraveling, ADR 0100 §2).
	Blight int

	// BlightX is "As an additional cost to cast this spell, blight X.
	// X can't be greater than the greatest toughness among creatures
	// you control" (CR 701.68a, Soul Immolation, #2174): X -1/-1
	// counters on ONE creature the caster controls, where X is the
	// number announced on CastSpellParams.XValue — the same slot Toxic
	// Deluge's PayLifeX rides, and for the same reason: the cost's X and
	// the spell text's X are one number (CR 107.3a / 107.3i). The
	// creature rides CastSpellParams.BlightIDs.
	//
	// The ceiling is part of the component, not the card: every
	// printed "blight X" carries it, and a component that omitted it
	// would ship a card stronger than printed (BlightXCeilingForEffect).
	// X = 0 is legal and puts nothing anywhere. Mandatory slot only;
	// effects.Register refuses it anywhere else, and beside PayLifeX
	// (one announced X cannot pay both).
	BlightX bool

	// PayLife is a FIXED "pay N life" (CR 119.4) — Bitter Triumph's
	// "discard a card or pay 3 life". Paid on the cost path through
	// PayLifeForEffect, as PayLifeX is, and refused at announce when
	// the caster's life total is below it. Zero means no such
	// component. Added by ADR 0100 §2 for the either/or branches; its
	// 2026-11-20 amendment (#5782) lets an optional cost carry it too
	// (Slaughter's "Buyback—Pay 4 life", effects.BuybackPayLife), summed
	// into the same plan total (planLife) and refused at announce by the
	// same CR 119.4 check.
	PayLife int

	// Energy is "pay N {E}" as part of this cost, once per payment (CR
	// 107.14, ADR 0129 §5): Reiterating Bolt's "Replicate—Pay {E}{E}{E}"
	// is an optional cost keyed ReplicateKey with Energy 3, paid any
	// number of times (CR 702.56a). Not card-shaped, so it may repeat
	// like a multikicker's mana. Summed across the whole plan, and with a
	// claimed alternative cost's energy, by CastEnergyOwed; checked at
	// announce (CR 118.3) and paid through payEnergyLocked with the
	// spell on the stack. Never waived (ADR 0129 §4).
	Energy int

	// TapCreatures is "Tap an untapped creature you control" paid as a
	// cost (Collective Effort's escalate, CR 702.120a): N distinct
	// untapped creatures the caster controls, any power. Named on the
	// same CastSpellParams.TeamworkIDs list teamwork uses — both are "tap
	// creatures you control as a cost" and neither is the {T} symbol, so
	// summoning sickness is not asked (CR 302.6). Unlike teamwork the
	// number is a COUNT, not a power floor. effects.Register allows it
	// only on a ModeSpec.Escalate cost.
	TapCreatures int

	// TapOthers is "As an additional cost to cast this spell, tap an
	// untapped Vampire you control" (New Blood, #3868; CR 601.2h): the
	// activated ability's and the alternative cost's TapOthersCost on a
	// cast's mandatory slot, so the candidate walk, validator and payer
	// are theirs. The caster names the permanents on
	// CastSpellParams.TeamworkIDs, the list escalate's taps already ride
	// (both are "tap permanents you control as a cost"). Tapping is not
	// the {T} symbol, so a creature that came under the caster's control
	// this turn may pay (CR 302.6). They are tapped with the spell on the
	// stack and recorded on PaidCost.TappedOthers, which Swallow Whole's
	// "the creature tapped to pay this spell's additional cost" reads.
	// The mandatory slot or one of its either/or branches (Disruption
	// Protocol's "tap an untapped artifact you control or pay {1}"), a
	// fixed count: effects.Register refuses it on an optional cost, the
	// "tap X" form, and beside teamwork or escalate's taps (one list
	// cannot pay two). See tap_additional_cost.go.
	//
	// Or, on the mandatory slot only, "tap any number of untapped
	// creatures you control" (#3961, TapOthersCost.AnyNumber): Burn at
	// the Stake reads the count at resolution, Explosive Singularity as
	// a discount (CostQuery.TappingToPay). None is a legal payment.
	TapOthers *TapOthersCost

	// Either is an either/or additional cost (ADR 0100 §2): "As an
	// additional cost to cast this spell, sacrifice an artifact or
	// discard a card" (Demand Answers). Each entry is one BRANCH, an
	// ordinary AdditionalCost with a Key and a Label; the caster names
	// which one on CastSpellParams.CostBranch (CR 601.2b) and the plan
	// pays that branch as the mandatory entry (castCostPayments).
	//
	// A cost with branches has no components of its own — the branch
	// is the cost. effects.Register refuses the shapes that would
	// compile and then pay something the card does not print: fewer
	// than two branches, a branch that is empty, optional, repeated or
	// itself branched, a missing or duplicate branch Key, and a
	// variable sacrifice clause in a branch.
	//
	// It lives in the MANDATORY slot, Spec.AdditionalCost, because the
	// cost is mandatory: CR 601.2b asks only which branch.
	Either []AdditionalCost

	// Forage marks a branch of Either as one way to forage (CR 701.61a,
	// #5184): Feed the Cycle's "forage or pay {B}" is three branches —
	// exile three cards from your graveyard, sacrifice a Food, pay {B} —
	// and the first two are marked (effects.ForageOrPay). It is not a
	// component: the branch's exile or sacrifice is what is paid, and a
	// cast that pays a marked branch records PaidCost.Foraged and emits
	// EventForage (forage.go). Only on a branch; effects.Register refuses
	// it elsewhere and on a branch that neither exiles three cards from
	// the graveyard nor sacrifices a Food.
	Forage bool

	// ExclusiveGroup names a set of optional costs of which one
	// announcement may pay at most one (S9-12): Traverse Valley's
	// "Kicker—Forage" is ONE kicker paid one of forage's two ways
	// (CR 701.61a), declared as two kicker costs, "exile three cards from
	// your graveyard" and "sacrifice a Food", both Forage and both in the
	// group "forage" (effects.KickerForage). Either one makes the spell
	// kicked; both at once is refused at announce
	// (validateOptionalCostChoice) and never enumerated. Empty is no
	// group, every optional cost before it. Data, no func.
	ExclusiveGroup string `json:",omitempty"`

	// Reveal is "reveal a <type> card from your hand" or "behold a
	// <type>" (CR 701.20, ADR 0100 amendment 2026-10-07): the caster
	// names one card on CastSpellParams.RevealIDs and paying shows it to
	// the table. As a branch of an either/or cost, beside a mana branch
	// (every printed mandatory one pairs it with mana), or — behold only —
	// on an optional cost keyed BeholdKey ("you may behold a Hero",
	// effects.OptionalBehold, #4642), which names its card on the same
	// reveal_ids when the caster takes it. Or, with RevealCost.Exile, on
	// the mandatory slot alone: "behold a Kithkin and exile it" (#4687,
	// effects.BeholdAndExileCost; see behold_exile_cost.go).
	Reveal *RevealCost

	// ExilePermanents is "As an additional cost to cast this spell, exile
	// a creature you control" (Soul Exchange, #3402): the activated
	// ability's component (ExilePermanentsCost) on a cast. The caster
	// names the permanents on CastSpellParams.ExilePermanentIDs, they
	// are exiled with the spell on the stack, and they are recorded on
	// PaidCost.Exiled / ExiledObjects as last-known information (CR
	// 608.2h). Mandatory slot only: effects.Register refuses it on an
	// optional cost or an either/or branch, and refuses the craft forms
	// (a graveyard, an open count, a set rule), which no spell prints.
	ExilePermanents *ExilePermanentsCost

	// ReturnToHand is "As an additional cost to cast this spell, return a
	// permanent you control to its owner's hand" (Fear of Isolation,
	// #5247): the activated ability's component (ReturnToHandCost) on a
	// cast. The caster names the permanents on CastSpellParams.ReturnIDs
	// (`return_ids`, the name an activation already uses), they are
	// validated at announce (CR 601.2b) and returned with the spell on
	// the stack (CR 601.2h), each to its OWNER's hand (CR 400.3). Nothing
	// to return makes the spell uncastable (CR 118.3). Mandatory slot
	// only: effects.Register refuses it on an optional cost or an
	// either/or branch. See return_additional_cost.go.
	ReturnToHand *ReturnToHandCost

	// ExileFromHand is "As an additional cost to cast this spell, you may
	// exile any number of blue cards from your hand" (March of Swirling
	// Mist, #3175): any number of matching hand cards, zero included, named
	// on CastSpellParams.ExileFromHandIDs and exiled with the spell on the
	// stack. Their number is CostQuery.ExilingFromHand, which the card's
	// per-card discount reads at CR 601.2f. Mandatory slot only:
	// effects.Register refuses it on an optional cost or an either/or
	// branch. See hand_exile_additional_cost.go.
	ExileFromHand *HandExileCost
	// ExileCards is "As an additional cost to cast this spell, exile six
	// cards from your graveyard" (Abhorrent Oculus, #3536): the activated
	// ability's component (ExileCost) on a cast. The caster names the
	// cards on CastSpellParams.ExileIDs, they are exiled with the spell on
	// the stack, and they are recorded on PaidCost.Exiled so the spell
	// reads them at resolution (CR 608.2h). Graveyard only, never on an
	// optional cost: effects.Register refuses the hand form and a
	// non-positive N. #1948 (ADR 0189's 2026-10-16 amendment) adds the X
	// form (ExileCost.CountFromX, "exile X cards", the mandatory slot
	// only) and a fixed count on a branch of an either/or cost (Soaring
	// Stoneglider's "exile two cards from your graveyard or pay {1}{W}").
	ExileCards *ExileCost

	// RemoveCounters is "As an additional cost to cast this spell, you may
	// remove any number of <kind> counters from among <permanents> you
	// control" (#6121, Hierophant Bio-Titan's Frenzied Metabolism). The
	// activated ability's counter component (CounterRemovalCost, #625,
	// #789), carried by a cast's mandatory slot the way an alternative
	// cost carries it (#5390): the same option walk, validator and payer,
	// with the spell being cast as the "source" the walk is asked about.
	// Register holds it to the among form with a "from" clause, a printed
	// kind and a variable count with a floor of zero ("you may … any
	// number" is one reading: removing none is not paying, CR 601.2b).
	//
	// The payment rides cast_spell's counter_source_ids / counter_counts
	// (CastSpellParams.CounterSourceIDs, CounterCounts), the names an
	// alternative cost's counters ride, so a cast that claims an offer
	// with its own counter component can't pay this one too: the
	// announcement is refused. The total is CostQuery.RemovingCounters,
	// which the spell's own cost modifier reads at CR 601.2f
	// (effects.CostsLessPerCounterRemoved, "{2} less for each counter
	// removed this way"), and it is recorded on PaidCost.CountersRemoved.
	// Nil is every cost before it, additive.
	RemoveCounters *CounterRemovalCost

	// Waterbend is an optional "you may waterbend {N}" additional cost
	// (CR 701.67, #3999, Secret of Bloodbending): ManaCost is the {N},
	// and this is the tap clause that may help pay it (effects.Waterbend),
	// so a chosen one is the cast's tap cost, marked InCost: the {N} is
	// already in the total the cast pays (CR 601.2f), and the taps pay
	// only its generic, never the printed cost beside it (CR 701.67b).
	// See optional_waterbend.go. effects.Register allows it only on an
	// optional cost keyed WaterbendKey whose ManaCost is the clause's
	// Extra, on a card with no tap cost of its own.
	Waterbend *TapPermanentsCost

	// Assist is "assist kicker" (All-Star Kicker, S82 #5465): "You and up
	// to one other player can spend mana to pay this kicker cost." It
	// narrows the spell's assist (CR 702.132a, assist.go) to this optional
	// cost: an assist helper may pay only the generic mana this cost adds
	// to the total, and nothing when it is not paid. Only on an optional
	// cost of a card that has assist.
	Assist bool

	// BecomesForRestOfGame is the oracle ID of the catalog card the spell
	// becomes a copy of, for the rest of the game in all zones, when this
	// branch of an either/or cost is paid (Banned Eldraine Card, S82 GAP11
	// seam S11-02, ADR 0238): "pay {B}, {3}{R}{G}, ... It becomes a copy
	// respectively of Cauldron Familiar, Escape to the Wilds, ...". Written
	// as the spell becomes cast (becomeForRestOfGameLocked). Additive.
	BecomesForRestOfGame string `json:",omitempty"`
}

// Branched reports whether this is an either/or cost (ADR 0100 §2).
// Nil-safe.
func (c *AdditionalCost) Branched() bool {
	return c != nil && len(c.Either) > 0
}

// Keyed returns a copy of the cost with Key set — the branch identity
// an either/or cost's resolution reads back through
// ctx.PaidCostBranch (ADR 0100 §2):
//
//	EitherCost(SacrificeCost("an artifact", Artifact()).Keyed("sacrifice"), DiscardCost(1).Keyed("discard"))
func (c *AdditionalCost) Keyed(key string) *AdditionalCost {
	if c == nil {
		return nil
	}
	out := *c
	out.Key = key
	return &out
}

// ErrCostBranch is returned when an announcement names no branch of an
// either/or additional cost, a branch the cost does not have, a branch
// on a card whose cost has none, or a branch the caster cannot pay
// (ADR 0100 §2, CR 601.2b / 118.3).
var ErrCostBranch = fmt.Errorf("%w: bad either/or additional cost branch", ErrInvalidParam)

// ChosenAdditionalCost is the mandatory cost ONE announcement pays: the
// card's cost itself, or — for an either/or cost — the branch
// CastSpellParams.CostBranch names (ADR 0100 §2).
//
// The branch is REQUIRED on a branched cost and refused on any other,
// the posture Face and PhyrexianLife take: silently casting at a
// different price from the one the player chose is the worst failure
// available, and for Lightning Axe branch 0 is "discard a card".
//
// Pure, so the pricer, the validator and the enumerator ask it the same
// question. The returned pointer aliases the catalog's entry; callers
// read it and never write through it.
func ChosenAdditionalCost(mandatory *AdditionalCost, branch *int) (*AdditionalCost, error) {
	if !mandatory.Branched() {
		if branch != nil {
			return nil, ErrCostBranch
		}
		return mandatory, nil
	}
	if branch == nil || *branch < 0 || *branch >= len(mandatory.Either) {
		return nil, ErrCostBranch
	}
	return &mandatory.Either[*branch], nil
}

// CostBranchKey is the Key of branch `index` of a card's either/or
// additional cost, or "" when the card has no such branch.
func CostBranchKey(oracleID string, index int) string {
	ac := AdditionalCostFor(oracleID)
	if !ac.Branched() || index < 0 || index >= len(ac.Either) {
		return ""
	}
	return ac.Either[index].Key
}

// MaxPayments is how many times this cost may be paid for one cast:
// 1 for a mandatory or ordinary optional cost, Repeat for a
// multikicker. Nil-safe.
func (c *AdditionalCost) MaxPayments() int {
	if c == nil || c.Repeat < 1 {
		return 1
	}
	return c.Repeat
}

// Empty reports whether the cost demands nothing. Nil-safe.
func (c *AdditionalCost) Empty() bool {
	return c == nil || (c.DiscardCards == 0 && !c.DiscardX && !c.DiscardHand && c.Sacrifice == nil && !c.PayLifeX && c.ManaCost == "" && !c.ChoosesOpponent &&
		c.Teamwork == 0 && c.Blight == 0 && !c.BlightX && c.PayLife == 0 && c.Energy == 0 && c.TapCreatures == 0 && len(c.Either) == 0 &&
		c.Reveal == nil && c.ExilePermanents.Empty() && c.ExileFromHand == nil && c.ExileCards == nil && c.TapOthers.Empty() &&
		c.ReturnToHand.Empty() && c.RemoveCounters == nil && !c.ChoosesNumber && !c.Choice)
}

// CardsDemanded reports whether paying this cost needs the caster to
// NAME something — cards to discard, permanents to sacrifice or tap,
// a creature to blight. A mana-only cost needs no payment list, which
// is what lets a multikicker be paid N times off one announcement
// (ADR 0073 §4). A fixed life payment names nothing either, but it is
// a non-mana component all the same, so it is counted here and a
// repeated one is refused with the rest. Nil-safe.
func (c *AdditionalCost) CardsDemanded() bool {
	return c != nil && (c.DiscardCards > 0 || c.DiscardX || c.Sacrifice != nil || c.PayLifeX || c.Teamwork > 0 || c.Blight > 0 || c.BlightX ||
		c.TapCreatures > 0 || c.PayLife > 0 || len(c.Either) > 0 || c.Reveal != nil || !c.ExilePermanents.Empty() || c.ExileFromHand != nil || c.ExileCards != nil ||
		!c.TapOthers.Empty() || !c.ReturnToHand.Empty() || c.RemoveCounters != nil)
}

// CatalogAdditionalCost is the catalog hook the effects package
// wires at init, mirroring CatalogTargetSpec and CatalogModeSpec.
// Nil, or a nil return, means the card has no additional cost.
var CatalogAdditionalCost func(oracleID string) *AdditionalCost

// AdditionalCostFor returns a card's additional cost, or nil.
func AdditionalCostFor(oracleID string) *AdditionalCost {
	if CatalogAdditionalCost == nil || oracleID == "" {
		return nil
	}
	return CatalogAdditionalCost(oracleID)
}

// CatalogOptionalCosts is the catalog hook for the costs a card lets
// the caster CHOOSE to pay (ADR 0073) — kicker, multikicker, buyback.
// The slice order is the card's declaration order, and it is the
// INDEX SPACE the announcement names: CastSpellParams.OptionalCosts
// and PaidCost.OptionalCosts both hold positions in this slice.
//
// A separate hook from CatalogAdditionalCost, not a widening of it,
// because the mandatory cost has no index and ~20 card files already
// read it as "the one cost this spell demands".
var CatalogOptionalCosts func(oracleID string) []AdditionalCost

// OptionalCostsFor returns the optional additional costs a card
// offers, in declaration order, or nil.
func OptionalCostsFor(oracleID string) []AdditionalCost {
	if CatalogOptionalCosts == nil || oracleID == "" {
		return nil
	}
	return CatalogOptionalCosts(oracleID)
}

// The three optional-cost keys the engine itself knows about. A card
// may use any key it likes — the engine only ever compares strings —
// but these three are the ones the ENGINE reads rather than the card:
// kicker and multikicker because CR 702.33 counts them together, and
// buyback because CR 702.27a changes where the spell goes.
const (
	// KickerKey is CR 702.33's kicker, paid at most once. A card with
	// two kicker costs (CR 702.33b) declares it on both, each paid at
	// most once and either, both or neither (#2153).
	KickerKey = "kicker"
	// MultikickerKey is CR 702.33d's multikicker, paid any number of
	// times. Counted with KickerKey by KickedTimesPaid, because "the
	// number of times it was kicked" does not distinguish them.
	MultikickerKey = "multikicker"
	// ReplicateKey is CR 702.56a's replicate: an optional cost paid any
	// number of times, and a cast trigger that copies the spell once per
	// payment (effects.Replicate, ADR 0129 §5).
	ReplicateKey = "replicate"
	// BuybackKey is CR 702.27's buyback. Read by the stack-exit route
	// and by nothing else.
	BuybackKey = "buyback"
	// GiftKey is CR 702.174's gift. The engine reads it in one place:
	// the announce check that a gift cost names an opponent
	// (validateGiftChoiceLocked). Everything the gift DOES is the
	// card's, grown by effects.Gift (ADR 0089).
	GiftKey = "gift"
	// EntwineKey is CR 702.42's entwine: an optional additional cost
	// paid at most once, whose announcement raises the spell's mode
	// count to every bullet (ADR 0065's 2026-10-16 amendment, #3866).
	// The engine reads it only through the mode count's condition
	// (effects.WasEntwined), so the cost, its validation and its
	// payment are kicker's.
	EntwineKey = "entwine"
	// WaterbendKey is an optional "you may waterbend {N}" additional
	// cost (#3999). The engine reads it only through the cost's
	// Waterbend clause (optional_waterbend.go); "if this spell's
	// additional cost was paid" is ctx.OptionalCostTimes(WaterbendKey).
	WaterbendKey = "waterbend"
	// BeholdKey is an optional "you may behold a <type>" additional cost
	// (#4642, Hulk's Thunderclap, Hyperion's Atomic Vision). The cost is
	// the Reveal component on an optional entry; "if this spell's
	// additional cost was paid" / "if a Hero was beheld" is
	// ctx.OptionalCostTimes(BeholdKey) > 0.
	BeholdKey = "behold"

	// CollectEvidenceKey is "As an additional cost to cast this spell,
	// you may collect evidence N" (CR 701.59a, #5193; Murders at Karlov
	// Manor). The cost is a collect evidence ExileCards clause
	// (CollectEvidenceCost) on an optional entry, its cards on
	// cast_spell's exile_ids; "if evidence was collected" (CR 701.59c,
	// 607.2i) is OptionalCostTimes(CollectEvidenceKey) > 0. See
	// collect_evidence.go.
	CollectEvidenceKey = "collect-evidence"
)

// OptionalCostTimesPaid counts how many times the optional cost whose
// Key is `key` was paid, given the card it belongs to and a list of
// paid indices — PaidCost.OptionalCosts for a spell on the stack,
// Card.Provenance.OptionalCosts for a permanent that has entered.
//
// Keyed rather than indexed so a card's own resolution never has to
// know its declaration order, and so the two readers above share one
// lookup.
func OptionalCostTimesPaid(card Card, paid []int, key string) int {
	return optionalCostTimesFor(CatalogKey(card), paid, key)
}

// optionalCostTimesFor is OptionalCostTimesPaid by catalog key, for a
// reader that holds the announcement but not the card — a conditional
// mode count's ModeCountQuery (#1655).
func optionalCostTimesFor(oracleID string, paid []int, key string) int {
	if len(paid) == 0 || key == "" {
		return 0
	}
	costs := OptionalCostsFor(oracleID)
	if len(costs) == 0 {
		return 0
	}
	n := 0
	for _, i := range paid {
		if i >= 0 && i < len(costs) && costs[i].Key == key {
			n++
		}
	}
	return n
}

// KickedTimesPaid is CR 702.33's "the number of times it was kicked":
// kicker and multikicker together, because no rules text tells them
// apart and no card prints both. Both of a card's two kicker costs
// share KickerKey, so "Kicker {B} and/or {R}" paid twice counts 2 —
// CR 702.33d's "if a spell has two kicker costs … it may be kicked
// multiple times", and Archangel of Wrath's "kicked twice".
func KickedTimesPaid(card Card, paid []int) int {
	return OptionalCostTimesPaid(card, paid, KickerKey) +
		OptionalCostTimesPaid(card, paid, MultikickerKey)
}

// CardKickedTimes is KickedTimesPaid for a permanent that has already
// entered, reading the record the resolution path carried onto it
// (CR 400.7d, ADR 0073 §5). Zero for a permanent that did not arrive
// by resolving a kicked spell — including one reanimated out of a
// graveyard, whose record was cleared on the way out.
func CardKickedTimes(c Card) int {
	return KickedTimesPaid(c, c.PaidOptionalCosts())
}

// PaidOptionalCosts is Provenance.OptionalCosts as the permanent's present
// text may read it: the optional costs its spell was cast with, or none while
// it has another object's text. "If it was kicked" is linked to the kicker
// printed beside it (CR 607.2i), and one acquired with a copy or an exchanged
// text box can't be linked to a cost of the card this was (CR 607.5). The record
// names a cost by its position on that card, so against another card's list it
// would name a different one. The record itself stays, and is read again when
// the copy ends.
func (c *Card) PaidOptionalCosts() []int {
	if c.DurationCopyBase != nil || c.FullTextBase != nil || c.TextBox != nil {
		return nil
	}
	return c.Provenance.OptionalCosts
}

// KickerIndices are the positions of a card's kicker costs in its
// optional-cost list, in printed order: none, one, or — for "Kicker
// {R} and/or {W}" (CR 702.33b) — two. Multikicker is not among them;
// it is one cost paid many times, not a second kicker.
func KickerIndices(costs []AdditionalCost) []int {
	var out []int
	for i := range costs {
		if costs[i].Key == KickerKey {
			out = append(out, i)
		}
	}
	return out
}

// KickedWithPaid is CR 702.33f's "if it was kicked with its [cost]
// kicker", on a card with two kicker costs: whether the kicker whose
// mana is `cost` — "{R}", "{1}{G}", spelled exactly as the card file
// declares it — is among the paid indices (#2153).
//
// Keyed by the printed cost because that is how the card names it:
// CR 702.33f's A and B are "the first and second kicker costs listed
// on the card", and the oracle text writes them out. Register refuses
// two kicker costs with the same mana, so the cost always names one
// of them. False for a cost the card does not declare, which is the
// weaker-than-printed answer.
func KickedWithPaid(card Card, paid []int, cost string) bool {
	return kickedWithFor(CatalogKey(card), paid, cost)
}

// kickedWithFor is KickedWithPaid by catalog key.
func kickedWithFor(oracleID string, paid []int, cost string) bool {
	if len(paid) == 0 || cost == "" {
		return false
	}
	costs := OptionalCostsFor(oracleID)
	for _, i := range KickerIndices(costs) {
		if costs[i].ManaCost != cost {
			continue
		}
		for _, p := range paid {
			if p == i {
				return true
			}
		}
		return false
	}
	return false
}

// kickersPaidFor lists the mana cost of each kicker among the paid
// indices, in printed order. Nil when none was paid.
func kickersPaidFor(oracleID string, paid []int) []string {
	if len(paid) == 0 {
		return nil
	}
	costs := OptionalCostsFor(oracleID)
	var out []string
	for _, i := range KickerIndices(costs) {
		if costs[i].ManaCost != "" && kickedWithFor(oracleID, paid, costs[i].ManaCost) {
			out = append(out, costs[i].ManaCost)
		}
	}
	return out
}

// CardKickedWith is KickedWithPaid for a permanent that has already
// entered, reading the record carried onto it (CR 400.7d) — Thornscape
// Battlemage's "When this creature enters, if it was kicked with its
// {R} kicker". A token copy of the spell (CR 707.10b) carries the same
// record, so it answers the same.
func CardKickedWith(c Card, cost string) bool {
	return KickedWithPaid(c, c.PaidOptionalCosts(), cost)
}

// costPayment is one component of a cast's CR 601.2f cost: the card's
// mandatory additional cost, or ONE payment of one optional cost. A
// multikicker paid three times contributes three entries.
//
// The plan exists so there is still exactly one validator and one
// payer (ADR 0073 §4): the caster's discard_ids and sacrifice_ids are
// flat wire lists, and the plan is the ORDER they are walked in —
// mandatory first, then each chosen optional cost in index order.
type costPayment struct {
	cost AdditionalCost
	// index is -1 for the mandatory cost, else the cost's position in
	// the card's OptionalCosts slice.
	index int
}

// castCostPayments builds the CR 601.2f payment plan for one cast:
// the mandatory cost (if any), then one entry per announced payment
// of an optional cost, in index order so the flat payment lists are
// walked deterministically whatever order the client sent the
// indices in.
//
// `chosen` is CastSpellParams.OptionalCosts, already validated by
// validateOptionalCostChoice. A nil mandatory cost and an empty
// choice produce a nil plan, which is every cast in the catalog that
// predates ADR 0073.
func castCostPayments(mandatory *AdditionalCost, optional []AdditionalCost, chosen []int) []costPayment {
	var plan []costPayment
	if !mandatory.Empty() {
		plan = append(plan, costPayment{cost: *mandatory, index: -1})
	}
	if len(chosen) == 0 || len(optional) == 0 {
		return plan
	}
	counts := make([]int, len(optional))
	for _, i := range chosen {
		if i >= 0 && i < len(counts) {
			counts[i]++
		}
	}
	for i, n := range counts {
		for range n {
			plan = append(plan, costPayment{cost: optional[i], index: i})
		}
	}
	return plan
}

// paidWithOptionalCosts folds the plan's optional-cost payments into
// the payment record that lands on the stack item. The indices come
// out of the plan rather than straight off the wire, so they arrive
// in ascending order however the client sent them — two clients
// announcing the same multikicker produce the same record, which is
// what makes the snapshot round-trip and the undo comparison stable.
func paidWithOptionalCosts(paid PaidCost, plan []costPayment) PaidCost {
	for _, pay := range plan {
		switch {
		case pay.index < 0:
		case pay.cost.Granted:
			paid.GrantedOptional = append(paid.GrantedOptional, pay.cost.Key)
		default:
			paid.OptionalCosts = append(paid.OptionalCosts, pay.index)
		}
	}
	return paid
}

// paidWithBeholdType folds the creature type a behold chose into the
// record (#5406, CR 601.2b). Already validated: non-empty exactly when a
// behold that chooses its type was announced.
func paidWithBeholdType(paid PaidCost, t string) PaidCost {
	paid.BeholdType = t
	return paid
}

// paidWithGift folds the gift recipient into the record (ADR 0089
// §2). Already validated: non-nil exactly when a gift cost was
// announced.
func paidWithGift(paid PaidCost, to uuid.UUID) PaidCost {
	paid.GiftOpponent = to
	return paid
}

// paidWithSacrifices folds the number of permanents the additional
// cost sacrificed into the record that lands on the stack item
// (#1213) — the same shape and the same reason as the fold above:
// by resolution the permanents are in graveyards, so the number has to
// be a fact about the announcement rather than a count of the board.
//
// ADR 0113 §1 (#2072): and which permanents they were, as the objects
// they were on the battlefield — `refs` is sacrificeRefsLocked of the
// named IDs, taken before the payment moves them. The count is the
// list's length, so the two can never disagree.
func paidWithSacrifices(paid PaidCost, refs []ObjectRef) PaidCost {
	paid.Sacrificed = len(refs)
	paid.SacrificedObjects = refs
	return paid
}

// paidWithBranchAndDiscards folds the either/or branch the caster
// announced and the cards the additional cost discarded into the
// record (ADR 0100 §2, owner decision 6) — for the reason every fold
// above gives: by resolution the discarded cards are in a graveyard and
// the catalog cannot say which branch was taken.
//
// The branch is stored as its index plus one, so 0 keeps meaning "no
// either/or cost", which is every cast but a handful. The discards are
// the whole flat list, in the order named: the plan-wide discard of a
// branch, a plain DiscardCost and a discarding optional cost alike.
func paidWithBranchAndDiscards(paid PaidCost, branch *int, discards []uuid.UUID) PaidCost {
	if branch != nil {
		paid.CostBranch = *branch + 1
	}
	if len(discards) > 0 {
		paid.Discarded = append([]uuid.UUID(nil), discards...)
	}
	return paid
}

// paidWithAltCostObjects folds the objects the alternative cost's card
// component named into the record (ADR 0135 §4) — refs read before the
// payment moves them, for the reason paidWithSacrifices' refs are.
func paidWithAltCostObjects(paid PaidCost, refs []ObjectRef) PaidCost {
	paid.AltCostObjects = refs
	return paid
}

// validateOptionalCostChoice checks the ANNOUNCEMENT itself (CR
// 601.2b) before anything is priced or paid: every index names a cost
// the card offers, and no cost is named more times than it may be
// paid (CR 702.33d's multikicker cap, 1 for everything else).
//
// Pure, so the bot enumerator and the view can ask the same question
// the cast path asks.
func validateOptionalCostChoice(optional []AdditionalCost, chosen []int) error {
	if len(chosen) == 0 {
		return nil
	}
	if len(optional) == 0 {
		return ErrInvalidParam
	}
	counts := make([]int, len(optional))
	for _, i := range chosen {
		if i < 0 || i >= len(optional) {
			return ErrInvalidParam
		}
		counts[i]++
		if counts[i] > optional[i].MaxPayments() {
			return ErrInvalidParam
		}
	}
	// S9-12: at most one cost of an exclusive group (Kicker—Forage).
	groups := map[string]bool{}
	for i, n := range counts {
		if g := optional[i].ExclusiveGroup; g != "" && n > 0 {
			if groups[g] {
				return ErrInvalidParam
			}
			groups[g] = true
		}
	}
	return nil
}

// SameExclusiveGroup reports whether optional costs i and j share an
// exclusive group (S9-12), so no announcement pays both.
func SameExclusiveGroup(optional []AdditionalCost, i, j int) bool {
	return i >= 0 && j >= 0 && i < len(optional) && j < len(optional) &&
		optional[i].ExclusiveGroup != "" && optional[i].ExclusiveGroup == optional[j].ExclusiveGroup
}

// planForagedOptional reports whether the plan pays an optional cost
// marked Forage (S9-12, Kicker—Forage).
func planForagedOptional(plan []costPayment) bool {
	for _, pay := range plan {
		if pay.index >= 0 && pay.cost.Forage {
			return true
		}
	}
	return false
}

// validateAdditionalCostLocked checks that the caster named exactly
// the right cards to pay `plan`, without paying anything — the same
// validate-all-then-pay discipline ActivateCatalogAbility uses, so a
// rejected cast never leaves a half-paid cost behind. `castID` is
// the spell being cast, which is never a legal discard.
//
// The flat discard and sacrifice lists are walked in plan order and
// must be consumed EXACTLY: a card with no additional cost that
// arrives with discard IDs is a client bug, not a no-op, and so is a
// kicked Gatekeeper of Malakir that sends two creatures for a
// one-creature kicker.
//
// Caller must hold g.mu.
func (g *Game) validateAdditionalCostLocked(playerID, castID uuid.UUID, plan []costPayment, discardIDs, sacrificeIDs []uuid.UUID, xValue int) error {
	if len(plan) == 0 {
		if len(discardIDs) > 0 || len(sacrificeIDs) > 0 {
			return ErrInvalidParam
		}
		return nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	// One `seen` set across the whole plan: a card in hand pays one
	// discard and a permanent pays one sacrifice, however many
	// clauses are demanding them.
	discarded := make(map[uuid.UUID]bool, len(discardIDs))
	sacrificed := make(map[uuid.UUID]bool, len(sacrificeIDs))
	di, si := 0, 0
	// CR 119.4: a player may pay N life only with a life total of at
	// least N. Checked at announce with the rest of the choices, so an
	// unpayable X is a rejected cast rather than a player at -3 — and
	// summed across the plan, so "pay X life" and a branch's fixed
	// "pay 3 life" cannot each pass against the whole total.
	//
	// CanPayLifeLocked is the one reader of CR 119.4 and of "you can't
	// pay life" statements, the same predicate the alternative cost's
	// life asks (lifePayableBy).
	//
	// #5660: through the cast's form of it, which also refuses every
	// life payment while "players can't pay life to cast spells" is
	// live (life_cost_bar.go). "Pay X life" at X = 0 owes nothing.
	if owed := planLife(plan, xValue); owed > 0 && !g.CanPayLifeToCastOrActivateLocked(p, owed) {
		return ErrInvalidParam
	}
	for _, pay := range plan {
		cost := pay.cost
		nDiscard := cost.DiscardCount(xValue)
		if di+nDiscard > len(discardIDs) {
			return ErrInvalidParam
		}
		for _, id := range discardIDs[di : di+nDiscard] {
			if id == castID || discarded[id] {
				return ErrInvalidParam
			}
			discarded[id] = true
			if !p.Hand.Contains(id) {
				return ErrCardNotFound
			}
			if cost.DiscardFiltered() {
				for _, hc := range p.Hand.Cards {
					if hc.InstanceID == id && !cost.DiscardAccepts(hc) {
						return ErrInvalidParam
					}
				}
			}
		}
		di += nDiscard
		if cost.Sacrifice == nil {
			continue
		}
		// ADR 0100 §3: a VARIABLE clause — "sacrifice X creatures",
		// "sacrifice any number of creatures" — takes whatever is left of
		// the flat list. That is sound only because effects.Register
		// holds a cast's plan to at most one variable clause and, when
		// there is one, to no other sacrifice at all
		// (checkVariableSacrificePlan), so everything left IS this
		// clause's payment and there is no next clause to split it
		// from. A FIXED clause takes exactly its printed count, as
		// before.
		n := len(sacrificeIDs) - si
		if !SacrificeCostVariable(cost.Sacrifice) {
			n = SacrificeCostCount(cost.Sacrifice)
		}
		if si+n > len(sacrificeIDs) {
			return ErrInvalidParam
		}
		slice := sacrificeIDs[si : si+n]
		for _, id := range slice {
			if sacrificed[id] {
				return ErrInvalidParam
			}
			sacrificed[id] = true
		}
		// The sacrifice clause reuses the activated-ability validator,
		// so "you may only sacrifice what you control" (CR 701.21a),
		// the spec's own predicate and the count (SacrificeCountLegal)
		// are enforced in one place rather than two.
		//
		// The announced X rides along for "sacrifice X …" (CR 107.3a,
		// 601.2b): the count must equal it (CR 107.3i — every X on the
		// object is the same number). A fixed clause ignores it.
		if _, err := g.validateSacrificeCostLocked(playerID, castID, AbilityCost{
			SacrificeOther: cost.Sacrifice,
		}, slice, xValue); err != nil {
			return err
		}
		si += n
	}
	if di != len(discardIDs) || si != len(sacrificeIDs) {
		return ErrInvalidParam
	}
	return nil
}

// planLife is the life the plan pays: each entry's fixed PayLife, and
// the announced X for a "pay X life" entry (ADR 0021 §3). One sum, read
// by the validator's CR 119.4 check and by the payer, so the two cannot
// disagree about how much life a cast costs.
func planLife(plan []costPayment, xValue int) int {
	n := 0
	for _, pay := range plan {
		n += pay.cost.PayLife
		if pay.cost.PayLifeX {
			n += xValue
		}
	}
	return n
}

// planEnergy is the energy the plan pays: each entry's Energy, once
// per payment, so a replicate paid twice owes twice its {E}{E}{E}.
func planEnergy(plan []costPayment) int {
	n := 0
	for _, pay := range plan {
		n += pay.cost.Energy
	}
	return n
}

// CastEnergyOwed is the energy one announcement pays (ADR 0129 §5): the
// claimed alternative cost's, and the additional-cost plan's (the
// mandatory cost, or the chosen branch, then each announced payment of
// an optional cost). One sum, read by CastSpell's CR 118.3 check and by
// the bot enumerator, so a move the enumerator offers is a cast the
// engine accepts. Zero for every cast that pays no energy.
func CastEnergyOwed(alt *AlternativeCost, mandatory *AdditionalCost, optional []AdditionalCost, chosen []int) int {
	n := planEnergy(castCostPayments(mandatory, optional, chosen))
	if alt != nil {
		n += alt.Energy
	}
	return n
}

// AdditionalCostMana is the mana half of ONE announcement's whole
// additional-cost plan — the chosen either/or branch's "pay {5}"
// (ADR 0100 §2), then each announced payment of an optional cost
// (kicker, multikicker, buyback — ADR 0073 §3) — added into `cost` at
// CR 601.2f. `mandatory` is the cost the announcement pays, which for
// an either/or card is the chosen branch (ChosenAdditionalCost).
//
// ONE helper, so the cast path, the auto-tapper, the preview and the
// bot enumerator (all through PriceCast) price a kicked spell, and a
// Lightning Axe paying {5}, identically: a bot is never offered a move
// at a price the engine will not charge (#544), and Thalia taxes the
// branch's mana once because it has joined the total before the
// modifiers run.
//
// An unparseable cost string refuses the cast for the same reason an
// unparseable printed cost does (#289): there is no price for the
// player to have paid. Register refuses the same string at boot, so
// reaching this branch means a card was built around the catalog.
//
// `priced` is #6206's component prices: entry k, when it is there, is
// what payment k charges after the cost modifiers aimed at THAT
// component ("Buyback costs cost {2} less", Memory Crystal), so the
// component joins the total at the price its own CR 601.2f pass left it
// (component_cost_modifier.go). The zero value is every board without
// such a modifier, where every payment joins at its printed mana.
func AdditionalCostMana(cost ParsedCost, mandatory *AdditionalCost, optional []AdditionalCost, chosen []int, priced PricedComponents) (ParsedCost, error) {
	for i, pay := range castCostPayments(mandatory, optional, chosen) {
		if pay.cost.ManaCost == "" {
			continue
		}
		add, err := ParseCost(pay.cost.ManaCost)
		if err != nil {
			return cost, fmt.Errorf("%w for %s: %w", ErrUnparseableCost, pay.cost.Label, err)
		}
		// #6206: what a modifier aimed at this component left of it. The
		// printed string is still parsed first, so an unparseable cost is
		// refused whether or not anything reprices it.
		if repriced, ok := priced.at(i); ok {
			add = repriced
		}
		cost.Generic += add.Generic
		cost.Required = append(cost.Required, add.Required...)
		cost.XSlots += add.XSlots
		cost.HasPhyrexian = cost.HasPhyrexian || add.HasPhyrexian
		cost.HasSnow = cost.HasSnow || add.HasSnow
	}
	return cost, nil
}

// AdditionalCostBranchPayableLocked reports whether `playerID` could
// pay branch `branch` of `card`'s either/or additional cost right now
// (ADR 0100 §2) — AlternativeCostPayableLocked's sibling (#695), and
// read by the same three readers: the view's `payable` stamp, the bot
// enumerator and CastSpell.
//
//   - Discards: enough cards in hand other than the spell itself (CR
//     601.2a has moved it to the stack by the time the cost is paid).
//   - Sacrifice: enough permanents the caster controls that match the
//     clause (CR 701.21a), counted by the engine's own candidate walk.
//   - Life: CR 119.4, through CanPayLifeLocked.
//   - Blight: a creature to put the counters on (CR 701.68b).
//   - Reveal / behold: a matching card in hand (or, to behold, a matching
//     permanent) other than the spell itself.
//
// MANA IS DELIBERATELY NOT ASKED, for the reason the alternative cost
// gives: CR 601.2g lets the caster activate mana abilities after the
// cost is settled. False for a card with no such branch.
//
// Caller must hold g.mu (read or write).
func (g *Game) AdditionalCostBranchPayableLocked(playerID uuid.UUID, card Card, branch int) bool {
	ac := AdditionalCostFor(CatalogKey(card))
	if !ac.Branched() || branch < 0 || branch >= len(ac.Either) {
		return false
	}
	return g.additionalCostPayableLocked(playerID, card.InstanceID, &ac.Either[branch])
}

// AnyAdditionalCostBranchPayableLocked reports whether a card with an
// either/or additional cost has at least one branch its caster could
// pay — and true for every card without one. CR 601.2h: "Unpayable
// costs can't be paid", so a cast whose every branch is unpayable is
// no cast at all; CR 118.3 is why, when one branch is out, the other
// is the only choice. A mandatory exiling behold (#4687) with nothing
// to behold answers false for the same reason.
//
// Caller must hold g.mu (read or write).
func (g *Game) AnyAdditionalCostBranchPayableLocked(playerID uuid.UUID, card Card) bool {
	ac := AdditionalCostFor(CatalogKey(card))
	if !ac.Branched() {
		// #4687: a mandatory "behold a Kithkin and exile it" with nothing
		// to behold is as unpayable as an either/or cost with no payable
		// branch (CR 601.2h).
		if ac != nil && ac.Reveal != nil {
			return len(g.RevealCostOptionsForEffect(playerID, card.InstanceID, ac.Reveal)) > 0
		}
		// #5247: and a "return a permanent you control to its owner's
		// hand" with nothing to return (CR 118.3).
		if ac != nil && !ac.ReturnToHand.Empty() {
			return g.ReturnToHandPayable(playerID, card.InstanceID, ac.ReturnToHand)
		}
		// #5626: and "discard a card at random" with no other card in
		// hand (CR 118.3).
		if ac != nil && ac.DiscardAtRandom && len(g.RandomDiscardPoolForEffect(playerID, card.InstanceID, nil)) < ac.DiscardCards {
			return false
		}
		return true
	}
	for i := range ac.Either {
		if g.additionalCostPayableLocked(playerID, card.InstanceID, &ac.Either[i]) {
			return true
		}
	}
	return false
}

// DiscardAccepts reports whether `c`, a card in the caster's hand, may
// pay this cost's discard: any card, or a land card when the clause
// says so (DiscardLand), or a creature card (DiscardCreature, #6145).
// The one reader of the clause's filter.
func (c *AdditionalCost) DiscardAccepts(card Card) bool {
	if c == nil {
		return true
	}
	if c.DiscardLand && !card.IsLand() {
		return false
	}
	if c.DiscardCreature && !card.IsCreature() {
		return false
	}
	if len(c.DiscardColors) > 0 {
		for _, col := range c.DiscardColors {
			if card.HasColor(col) {
				return true
			}
		}
		return false
	}
	return true
}

// DiscardFiltered reports whether the discard takes only some cards
// (DiscardLand, DiscardCreature). Nil-safe.
func (c *AdditionalCost) DiscardFiltered() bool {
	return c != nil && (c.DiscardLand || c.DiscardCreature || len(c.DiscardColors) > 0)
}

// AdditionalDiscardOptionsForEffect lists the cards in `playerID`'s hand
// that may pay `cost`'s discard, in hand order, without the spell being
// cast (CR 601.2a has moved it to the stack by the time the cost is
// paid). The view ships it for a filtered clause, so the cards a picker
// offers are the ones the validator accepts.
//
// CALLER MUST ALREADY HOLD g.mu (read or write).
func (g *Game) AdditionalDiscardOptionsForEffect(playerID, castID uuid.UUID, cost *AdditionalCost) []uuid.UUID {
	p := g.playerByIDLocked(playerID)
	if p == nil || p.Hand == nil || cost == nil {
		return nil
	}
	var out []uuid.UUID
	for i := range p.Hand.Cards {
		if c := p.Hand.Cards[i]; c.InstanceID != castID && cost.DiscardAccepts(c) {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// additionalCostPayableLocked is the per-cost half of the two
// predicates above. Caller must hold g.mu.
func (g *Game) additionalCostPayableLocked(playerID, castID uuid.UUID, cost *AdditionalCost) bool {
	p := g.playerByIDLocked(playerID)
	if p == nil || cost == nil {
		return false
	}
	if cost.PayLife > 0 && !g.CanPayLifeToCastOrActivateLocked(p, cost.PayLife) {
		return false
	}
	if cost.DiscardCards > 0 && !cost.DiscardAtRandom {
		have := 0
		for _, c := range p.Hand.Cards {
			if c.InstanceID != castID && cost.DiscardAccepts(c) {
				have++
			}
		}
		if have < cost.DiscardCards {
			return false
		}
	}
	// #5626: a random discard draws from every other hand card (CR 118.3).
	if cost.DiscardCards > 0 && cost.DiscardAtRandom && len(g.RandomDiscardPoolForEffect(playerID, castID, nil)) < cost.DiscardCards {
		return false
	}
	if cost.Sacrifice != nil {
		// #3275: the permanents that can pay it, so one that can't be
		// sacrificed doesn't count.
		have := len(g.SacrificeCostCandidatesForEffect(playerID, uuid.Nil, cost.Sacrifice))
		if have < SacrificeCostCount(cost.Sacrifice) {
			return false
		}
	}
	if cost.Blight > 0 && len(g.BlightOptionsForEffect(playerID)) == 0 {
		return false
	}
	if cost.Reveal != nil && len(g.RevealCostOptionsForEffect(playerID, castID, cost.Reveal)) == 0 {
		return false
	}
	if !g.ExilePermanentsPayable(playerID, castID, cost.ExilePermanents) {
		return false
	}
	// #1948: enough matching graveyard cards for a printed count
	// (Soaring Stoneglider's "exile two cards from your graveyard"
	// branch, CR 118.3). An X form is always payable at X = 0.
	if ec := cost.ExileCards; ec != nil && !ec.CountFromX && len(g.ExileCostOptionsForEffect(playerID, castID, ec)) < ec.N {
		return false
	}
	// S82 GAP12: and a set of them that meets the clause's set rule.
	if ec := cost.ExileCards; ec.HasSetRule() && g.ExileCostSetPickForEffect(playerID, castID, ec) == nil {
		return false
	}
	// #3868: enough untapped matching permanents to tap (CR 118.3).
	if !g.TapOthersPayable(playerID, castID, cost.TapOthers) {
		return false
	}
	// #5247: enough permanents to return (CR 118.3).
	if !g.ReturnToHandPayable(playerID, castID, cost.ReturnToHand) {
		return false
	}
	return true
}

// payAdditionalCostLocked pays the cost's components: sacrifices the
// named permanents (emitting EventSacrifice and routing them to their
// owners' graveyards, so aristocrats payoffs trigger) and discards the
// named cards to their owner's graveyard, emitting EventDiscardCard
// for each so discard payoffs trigger. Call only after validateAdditionalCostLocked has passed
// and after the spell itself has moved to the stack (CR 601.2a
// before 601.2h), so a discard trigger sees the spell above it.
//
// Caller must hold g.mu.
func (g *Game) payAdditionalCostLocked(playerID uuid.UUID, discardIDs, sacrificeIDs []uuid.UUID, payLife int, answers map[uuid.UUID]bool) error {
	// Life first: it is the component with no choice attached, and
	// paying it before the sacrifices keeps the event order matching
	// the way the clauses are read aloud.
	//
	// #793: through the COST path. Paying life is losing life
	// (CR 119.4), so the CR 614 window still runs and a life-loss
	// replacement still sees it — but it settles without a prompt,
	// because CR 601.2h pays a spell's costs as one indivisible step
	// and a paused ordering prompt here would leave the spell on the
	// stack half paid for.
	if payLife > 0 {
		if err := g.PayLifeForEffect(uuid.Nil, playerID, payLife); err != nil {
			return err
		}
	}
	// The N permanents of a "sacrifice two creatures" clause leave as
	// one simultaneous exit (#747, ADR 0021 addendum), so the order
	// the IDs arrived in cannot change what the watchers see.
	if err := g.payCostSacrificesLocked(sacrificeIDs, answers); err != nil {
		return err
	}
	if len(discardIDs) == 0 {
		return nil
	}
	if g.playerByIDLocked(playerID) == nil {
		return ErrPlayerNotFound
	}
	// Through the COST path of the one discard helper (discard.go):
	// a discard is a discard, but CR 601.2h pays a spell's costs as
	// one indivisible step, so this one may not pause. A commander
	// among the discards carries the CR 903.9 answer its owner gave
	// before the cast was paid for (#1397).
	return g.discardCardsLocked(playerID, discardIDs, discardOptions{
		cause:            DiscardCauseCost,
		commanderAnswers: answers,
	})
}
