package game

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/google/uuid"
)

// cost_modifier.go — S28: "spells cost {1} more / {2} less to cast"
// (CR 601.2f). The fifth kind of cost the engine models, and the
// only one that belongs to a card OTHER than the one being cast.
//
// The four that came before it are all properties of the spell: its
// mana cost (S15), an activated ability's cost (S21 sub-PR 2), an
// additional cost (S21 sub-PR 5) and an alternative cost (S22). A
// cost modifier is a property of a PERMANENT SOMEONE ELSE CONTROLS,
// consulted every time anybody announces anything. That inversion is
// why it gets its own file and its own gathering pass rather than a
// slot on Spec next to AdditionalCost: the cast path has a card in
// hand and has to go LOOKING for the modifiers, exactly as the layer
// engine goes looking for static abilities.
//
// # Ordering (CR 601.2f)
//
// The rule fixes the order and the order is observable:
//
//	1. the cost to pay — printed mana cost, or the alternative cost
//	   claimed at announce (CR 601.2b, already settled by the time
//	   this file runs);
//	2. additional costs (paid, not priced — see additional_cost.go);
//	3. cost INCREASES, in any order among themselves;
//	4. cost REDUCTIONS, in any order among themselves;
//	5. cost-SETTING effects last (Trinisphere).
//
// # A spell's own cost modifier (ADR 0048 addendum, #746)
//
// Some spells change what they THEMSELVES cost: "this spell costs {1}
// less to cast for each creature on the battlefield" (Blasphemous
// Act), affinity (CR 702.41a), Fireball's "{1} more for each target
// beyond the first". Those live in their own catalog slot,
// CardDef.SelfCostModifiers, read only for the card being priced and
// never from the battlefield (SelfCostModifiersFor). They join the
// same three passes below, so every increase — from the board and
// from the spell — still lands before any reduction, and a self
// reduction floors at generic exactly like a board one.
//
// Increases before reductions is the half that changes outcomes.
// Sphere of Resistance + Goblin Electromancer on a Lightning Bolt is
// {R} → {1}{R} → {R}: the reduction has a generic symbol to eat
// because the increase already put one there. Reversed, the
// reduction would find nothing to reduce and the Bolt would cost
// {1}{R}. The engine applies them in two passes for exactly this
// reason.
//
// # The floor (CR 601.2f)
//
// A cost reduction reduces GENERIC mana and nothing else. It can
// take the generic component to zero and no further — there is no
// negative mana and no "credit" that carries to the next reduction —
// and it may never touch a coloured requirement. Heartless Summoning
// on a {B} Carrion Feeder leaves {B}, not free and not {0}. This is
// the most commonly mis-implemented rule in the family, and
// reduceGeneric is deliberately the only place in the engine that
// knows how to spend a reduction.
//
// The mana announced for {X} is generic mana in that total (CR 107.3a:
// on the stack X "equals the announced value"), so a reduction the
// printed generic cannot absorb comes off it (#2701). The pricer may
// run before X is announced, so that part is kept on
// ParsedCost.XReduced and taken off XSlots*x when the cost is solved
// (ParsedCost.GenericWithX). X itself is never lowered.
//
// (The sprint brief cited "a floor of {1} per CR 117.13". There is
// no such rule: CR 117 is timing and priority, and the real floor is
// zero generic mana with coloured requirements untouched, which is
// what this file implements. A {1} floor would make Heartless
// Summoning + a {1}{B} creature cost {1}{B}, which is wrong on the
// card.)
//
// # Failure
//
// A modifier that returns a nonsensical amount REFUSES THE CAST. It
// does not clamp, and it does not fall through to the printed cost.
// applyCastCostLocked learned this the hard way in #289, where an
// unreadable cost silently made ~1,047 cards free; a reducer that
// returns a negative number, or an increaser that returns one, is
// the same failure wearing a different hat. Refusing is the only
// answer that can't ship a card cheaper than printed.

// CostModifierKind places a modifier in the CR 601.2f order. The
// zero value is CostIncrease, which is the safe default: a modifier
// that forgot to declare its kind makes spells more expensive rather
// than less.
type CostModifierKind int

const (
	// CostIncrease is "spells cost {N} more to cast" — Sphere of
	// Resistance, Thalia, Thorn of Amethyst, Aura of Silence,
	// Damping Sphere. Amount is the generic mana added.
	CostIncrease CostModifierKind = iota

	// CostReduction is "spells you cast cost {N} less to cast" —
	// Goblin Electromancer, Heartless Summoning, Animar. Amount is
	// the generic mana removed, floored at the cost's generic
	// component; coloured requirements are never touched unless the
	// modifier carries a Unit (#4707), which names the mana it removes.
	CostReduction

	// CostFloor is a cost-SETTING effect: "each spell that would
	// cost less than three mana to cast costs three mana to cast"
	// (Trinisphere). Amount is the MINIMUM total mana value, and
	// the shortfall is made up in generic mana.
	//
	// A separate kind rather than a conditional increase because
	// the ordering is separate: Trinisphere's own ruling is that
	// it applies after every other increase and reduction, which
	// is the only way "would cost less than three" can mean the
	// cost the spell actually ends up at.
	CostFloor

	// CostZeroAlternative is "you may pay {0} rather than pay <the
	// cost>" on an ACTIVATION — Advancing the Spirit's "You may pay {0}
	// rather than pay the power-up cost of the first power-up ability
	// you activate during each of your turns" (#4527). A CR 118.9
	// alternative cost, so it is step 1 of CR 601.2f: while AppliesTo
	// holds, the cost the pass starts from is {0}, and every increase
	// and reduction still applies to it (CR 118.9d through 602.2b).
	// Amount and Unit mean nothing on it.
	//
	// The engine takes it on the activator's behalf rather than asking,
	// because declining can never help: {0} is no more than any cost in
	// every component, the pass is monotone, and "the first … each
	// turn" is spent by the first activation whichever cost it paid. The
	// one exception is a cost with {X}, where taking the alternative
	// would hold X to 0 (CR 107.3b through 602.2b), so a zero
	// alternative is never applied to a cost with {X}.
	//
	// Activations only: effects.Register refuses it in any other slot
	// or without CostModifier.Activations. Appended last so no existing
	// kind's value moves.
	CostZeroAlternative
)

// CostQuery is everything a cost modifier may look at. Passed by
// value: a modifier is consulted inside the cast path under the
// write lock, and handing it pointers into the battlefield slice
// would invite a card file to mutate the board while pricing a
// spell.
//
// Game is a pointer because the interesting predicates are
// board-wide reads — "for each other spell that player has cast this
// turn" (Damping Sphere), "for each +1/+1 counter on Animar". Treat
// it as READ-ONLY: a *ForEffect accessor is fine, a mutator is a
// bug and a public locking mutator is a deadlock.
type CostQuery struct {
	// Game is the game the cast is happening in. Read-only.
	Game *Game

	// Card is the spell being cast, as it stands at announce. For a
	// multi-face card this is the face that was chosen (ADR 0034),
	// because the cast path stamps the face before pricing.
	Card Card

	// Controller is the player casting the spell — the "you" in
	// "spells YOU cast cost {1} less", and the player "an opponent"
	// is measured against in "spells your opponents cast".
	Controller uuid.UUID

	// Source is the permanent contributing the modifier — or, for a
	// self modifier, the spell being cast, with Controller set to the
	// caster (CR 601.2a). Its
	// Controller is the "you" of the ABILITY, as against Controller
	// above which is the "you" of the CAST — Aura of Silence needs
	// both to tell an opponent's artifact spell from its own
	// controller's.
	//
	// Its Tapped bit is live, which is what lets Trinisphere's "as
	// long as this artifact is untapped" be an ordinary predicate
	// rather than special machinery.
	Source Card

	// FromZone is where the spell is being cast from — hand, the
	// command zone, the graveyard (flashback, escape), exile.
	FromZone ZoneKind

	// XValue is the value announced for {X} (CR 601.2b), needed by
	// any modifier that reasons about the spell's total mana value.
	//
	// Shown only to a modifier that sets ReadsX, as Targets is to one
	// that sets ReadsTargets (#9406). A CostFloor's own arithmetic always
	// reads it.
	XValue int

	// Targets are the targets announced for the spell (CR 601.2c),
	// which come before the total cost is determined (CR 601.2f).
	// Filled from CastSpellParams.Targets by the cast, and per target
	// set by the legal-move enumerator.
	//
	// SHOWN ONLY TO A MODIFIER THAT SETS ReadsTargets (ADR 0048
	// addendum §13). Every other modifier sees nil here, in the
	// engine and in the enumerator alike, so a card that reads
	// targets without declaring it gets the same wrong answer in both
	// places — which its own test catches — rather than an engine
	// that charges one price and an enumerator that advertises
	// another (#544).
	Targets []TargetRef

	// Sacrificing is how many permanents the announcement's additional
	// cost names to sacrifice (ADR 0100 §3) — Torgaar, Famine
	// Incarnate's "This spell costs {2} less to cast for each creature
	// sacrificed this way". CR 601.2b announces the count before 601.2f
	// totals the cost, so a modifier may read it, the way it reads
	// XValue.
	//
	// Filled from len(CastSpellParams.SacrificeIDs) by the one pricer
	// (costAfterModifiersLocked), so CastSpell, the auto-tap preview and
	// the enumerator (which passes the count of the payment it is
	// pricing) agree on the discount. A card whose modifier reads it
	// carries a variable sacrifice clause, and effects.Register holds
	// such a plan to that clause alone, so the whole list is that
	// clause's payment. Zero for an activation or special action.
	Sacrificing int

	// ExilingFromHand is how many hand cards the announcement's
	// additional cost names to exile (#3175) — March of Swirling Mist's
	// "This spell costs {2} less to cast for each card exiled this way".
	// Announced at CR 601.2b, read at 601.2f, filled from
	// len(CastSpellParams.ExileFromHandIDs) by the one pricer and per
	// payment by the enumerator, as Sacrificing is. Zero for an
	// activation or special action.
	ExilingFromHand int

	// TappingToPay is how many permanents the announcement names to a
	// "tap any number of untapped creatures you control" additional cost
	// (#3961) — Explosive Singularity's "This spell costs {1} less to
	// cast for each creature tapped this way". Announced at CR 601.2b,
	// read at 601.2f, filled from len(CastSpellParams.TeamworkIDs) by the
	// one pricer and per payment by the enumerator, as ExilingFromHand
	// is. The list is the tap cost's alone on a card that carries one
	// (effects.Register keeps teamwork and escalate's taps off it). Zero
	// for an activation or special action.
	TappingToPay int

	// RemovingCounters is how many counters the announcement removes to a
	// cast's "remove any number of counters" additional cost (#6121,
	// AdditionalCost.RemoveCounters) — Hierophant Bio-Titan's "This spell
	// costs {2} less to cast for each counter removed this way". Announced
	// at CR 601.2b, read at 601.2f, filled from the counts on
	// CastSpellParams.CounterCounts by the one pricer
	// (CastCountersAnnouncedForAdditionalCost). Zero for an activation or
	// special action, and for a cast whose counters pay an alternative
	// cost instead.
	RemovingCounters int

	// OptionalCosts is the announcement's optional-cost indices
	// (CastSpellParams.OptionalCosts), settled at CR 601.2b and read at
	// 601.2f by a modifier of the spell's own: Bite Down on Crime's "This
	// spell costs {2} less to cast if evidence was collected" (#5193,
	// effects.CostsLessIfEvidenceCollected). Read it through
	// OptionalCostTimes. Filled by the one pricer and, per announcement,
	// by the enumerator, so the two agree (#544). Nil for an activation
	// or special action.
	OptionalCosts []int

	// SacrificedManaCost is offering's reduction (CR 702.48a, c; #5657):
	// the mana cost of the permanent an announced optional cost that is
	// ReducedBySacrificedManaCost sacrifices, read while the permanent
	// is still on the battlefield (CR 601.2f). The zero cost for every
	// other cast.
	//
	// Like AltSacrificeManaValue it is a reduction of its own, not a
	// modifier's input: applyCostModifiersLocked takes it off through
	// reduceByManaCost (a coloured symbol off its own colour, the excess
	// off generic, CR 118.7) with the board's reductions, after every
	// increase and before a CostFloor. Filled by the one pricer
	// (costAfterModifiersLocked, from SacrificedManaCostForEffect) and,
	// per payment, by the enumerator, so the two agree (#544).
	SacrificedManaCost ParsedCost

	// AltSacrificeManaValue is emerge's reduction (CR 702.119a, ADR 0135
	// §4): the mana value of the permanent the claimed alternative cost
	// sacrifices, when that offer is ReducedBySacrificedManaValue, read
	// while the permanent is still on the battlefield (CR 601.2f, CR
	// 202.3: a token that isn't a copy is 0, and X is 0). Zero for every
	// other cast.
	//
	// Not a modifier's input but a reduction of its own:
	// applyCostModifiersLocked takes it off the generic part (CR 118.7a)
	// with the board's reductions, after every increase and before a
	// CostFloor, so Elder Deep-Fiend's {5}{U}{U} over a four-drop is
	// {1}{U}{U}, and an extra {1} from a Thalia is added before it comes
	// off. Filled by the one pricer (costAfterModifiersLocked) and, per
	// payment, by the enumerator, so the two agree (#544).
	AltSacrificeManaValue int

	// AltTappedPower is harmonize's reduction (CR 702.180a, #3931): the
	// power of the creature the claimed alternative cost taps, when that
	// offer is ReducedByTappedPower, read while the creature is on the
	// battlefield (CR 601.2f before 601.2h) and clamped at zero. Taken
	// off with AltSacrificeManaValue, by the same rule. Filled by the one
	// pricer and, per payment, by the enumerator. Zero for every other
	// cast and for a harmonize cast that taps nothing.
	AltTappedPower int

	// AltBlitz reports that the alternative cost this cast claims is a
	// blitz cost (AlternativeCost.Blitz, CR 702.152a): the card's own or
	// one a permanent gave it (GrantedAltCostBlitz). It is what a
	// modifier of blitz costs alone reads: Henzie "Toolbox" Torre's
	// "Blitz costs you pay cost {1} less for each time you've cast your
	// commander from the command zone this game" (#5667), which must not
	// touch the same spell cast for its mana cost. CR 601.2b settles the
	// claim before 601.2f totals the cost. Filled by the one pricer
	// (costAfterModifiersLocked) and by the enumerator from the offer it
	// is announcing, so the two agree (#544). False for every other
	// cast, and for an activation or special action.
	AltBlitz bool

	// AltFlashback reports that the alternative cost this cast claims is
	// the card's flashback cost (CR 702.34a): Visions of Glory's "This
	// spell costs {X} less to cast this way" is a reduction of the
	// flashback cast alone, which a graveyard cast through some other
	// permission (Patrician Geist's graveyard, an escape cost) must not
	// get. Filled by the one pricer and by the enumerator from the offer
	// it is announcing, as AltBlitz is. False for every other cast.
	AltFlashback bool

	// AltDash reports that the alternative cost this cast claims is a dash
	// cost (AlternativeCost.Dash, CR 702.109a): Warbringer's "Dash costs you
	// pay cost {2} less" must not touch the same creature cast for its mana
	// cost. Filled by the one pricer and by the enumerator from the offer it
	// is announcing, as AltBlitz is. False for every other cast.
	AltDash bool

	// GrantReduction is the generic mana a cast permission takes off the
	// spell cast through it (CastPermission.CostLess, #3787): Urianger
	// Augurelt's "spells you cast this way cost {2} less to cast". Read
	// from the permission the cast claims, so it is zero for a hand cast
	// and for any permission that prints no reduction. Taken off with the
	// board's reductions (CR 601.2f), after every increase and before a
	// CostFloor, clamped at {0}. Filled by the one pricer
	// (costAfterModifiersLocked) and by the enumerator from the
	// permission it is announcing under, so the two agree (#544).
	GrantReduction int

	// GrantIncrease is the generic mana a cast permission adds to the
	// spell cast through it (CastPermission.CostMore): Zero, Incorporeal
	// Sensate's "a spell cast this way costs {2} more to cast". Added with
	// the board's increases (CR 601.2f), before every reduction. Filled by
	// the one pricer and by the enumerator, as GrantReduction is.
	GrantIncrease int

	// GrantIncreaseMana is the mana, coloured or not, a cast permission
	// adds to the spell cast through it as an additional cost
	// (CastPermission.CostMoreMana, #6091): Ogre Battlecaster's "by paying
	// {R}{R} in addition to its other costs". Added with GrantIncrease.
	// Nil adds nothing.
	GrantIncreaseMana *ParsedCost

	// ReductionColor is the colour the caster chose for a reduction
	// marked UnitChosenColor (S9-12, Lona): "W", "U", "B", "R" or "G",
	// or "" for the default (chosenReductionUnit).
	ReductionColor string

	// Cost is the cost as it stands at the moment this modifier is
	// consulted: after the alternative-cost swap and the commander
	// tax, after every increase for a reduction, after everything
	// for a CostFloor. A modifier that needs the spell's PRINTED
	// mana value should read Card.ManaCost instead — this field
	// moves as the pass proceeds, by design.
	Cost ParsedCost

	// Ability names the ACTIVATED ABILITY being priced when this
	// query is about an activation (CR 602.2b) rather than a cast,
	// and is nil for every cast (#1184).
	//
	// It is the whole of what a cost modifier could not previously
	// see. CostQuery already carried the SOURCE of an ability
	// (Card / Controller are the permanent and its controller), so
	// "abilities of other permanents you control" was expressible;
	// what no predicate could reach was the ability itself — which
	// one of the permanent's abilities this is, and whether it
	// prints the exhaust keyword. Boom Scholar's "Exhaust abilities
	// of other permanents you control cost {2} less to activate" is
	// exactly that pair.
	//
	// Nil-ness is also the SELECTOR: a modifier declares which kind
	// of announcement it prices with CostModifier.Activations, and
	// activeCostModifiersLocked shows a cast's modifiers only casts
	// and an activation's modifiers only activations. Without that,
	// Sphere of Resistance — whose AppliesTo is nil, meaning "every
	// spell" — would have started taxing every activated ability in
	// the game the day this field appeared.
	Ability *AbilityCostSubject

	// PricingOptionalCost names the OPTIONAL ADDITIONAL COST this query
	// prices ON ITS OWN rather than the announcement's whole total
	// (#6206): "buyback" while the buyback component of a cast is being
	// priced for Memory Crystal's "Buyback costs cost {2} less"
	// (CR 702.27a, 118.8, 601.2f). Empty for every query that prices a
	// whole cast, an activation or a special action, which is every
	// query but the component pass's.
	//
	// It is the SELECTOR for CostModifier.PricesOptionalCost, exactly as
	// Ability's and SpecialAction's nil-ness is for Activations and
	// SpecialActions: pricesAnnouncement shows a component query only the
	// modifiers aimed at that component, and the whole-cost pass only the
	// modifiers aimed at no component. Without that partition a Sphere of
	// Resistance would tax every buyback cost on the table and Memory
	// Crystal would discount the spell itself.
	//
	// See component_cost_modifier.go, which is the only thing that sets
	// it.
	PricingOptionalCost string

	// SpecialAction names the CR 116.2 special action being priced
	// when this query is about a foretell, suspend or turn-face-up
	// rather than a cast or an activation (#1319), and is nil for
	// every cast and every activation.
	//
	// A special action is neither of the other two (CR 116.2 — it
	// uses no stack and passes no priority), so it gets the same
	// third door Ability opened for activations rather than being
	// squeezed into either: Ranar the Ever-Watchful's "The first card
	// you foretell each turn costs {0} to foretell" prices a SPECIAL
	// ACTION, and a card written as "spells cost {1} more" or
	// "abilities cost {2} less to activate" must never reach it, in
	// either direction.
	//
	// Nil-ness is the same SELECTOR discipline Ability's comment
	// describes: CostModifier.SpecialActions is the partition, and
	// activeCostModifiersLocked shows a special action's modifiers
	// only special actions.
	SpecialAction *SpecialActionCostSubject

	// ArtifactActivationsBefore is how many abilities of artifacts the
	// activator is taken to activate in this payment before the one
	// priced, on top of the turn's record (#9681). Zero for every query
	// but the auto-tapper's costed picker's, which prices an artifact's
	// mana ability as if another artifact's had gone first: a plan
	// activates several, and Tezzeret, Betrayer of Flesh's "the first
	// activated ability of an artifact you activate each turn" is one of
	// them at most. Read through ArtifactActivationsThisTurn.
	ArtifactActivationsBefore int
}

// ArtifactActivationsThisTurn is how many abilities of artifacts the
// activator has activated this turn before the one being priced: the
// record (Game.ArtifactActivationsThisTurn) plus the ones the query
// assumes (ArtifactActivationsBefore). Zero means the one being priced
// is the turn's first. Zero when the query has no game.
func (q CostQuery) ArtifactActivationsThisTurn() int {
	if q.Game == nil {
		return 0
	}
	return q.Game.ArtifactActivationsThisTurn(q.Controller) + q.ArtifactActivationsBefore
}

// AbilityCostSubject is the ability an activation-pricing CostQuery
// is about. A value on the query rather than the ActivatedAbilityShape
// itself, so a predicate cannot reach the ability's Effect closure or
// its target spec and start asking questions pricing has no business
// asking.
type AbilityCostSubject struct {
	// Label is the ability's printed label — the same string the
	// activation record is keyed by (activation_tally.go).
	Label string

	// Exhaust is the exhaust keyword bit (#1181): "Activate each
	// exhaust ability only once".
	Exhaust bool

	// Boast is the boast keyword bit (CR 702.142a, #2697): "Boast
	// abilities you activate cost {1} less to activate" (Dragonkin
	// Berserker).
	Boast bool

	// Equip is the CR 702.6 equip bit (ActivatedAbilityShape.Equip,
	// #3778): "Equip abilities you activate that target this creature
	// cost {2} less to activate" (Helitrooper). Read off the shape's
	// keyword field rather than the label, which is prose.
	Equip bool

	// PowerUp is the power-up keyword bit (CR 702.193a, #4527): "Power-up
	// abilities of other creatures you control cost {3} less to
	// activate" (Hulk, Gamma Goliath) and Advancing the Spirit's {0}
	// alternative read it. It also switches on the keyword's own
	// reduction by the source's mana cost (power_up.go).
	PowerUp bool

	// Ninjutsu is the ninjutsu keyword bit (CR 702.49a, and commander
	// ninjutsu, its variant, CR 702.49d; #5672): "Ninjutsu abilities you
	// activate cost {1} less to activate" (Silver-Fur Master). The
	// query's FromZone is the hand or the command zone, where the card
	// with the ability is (CR 113.6).
	Ninjutsu bool

	// Cycling is the CR 702.29 cycling bit (ActivatedAbilityShape.Cycling,
	// typecycling included, CR 702.29e): "Cycling abilities you activate
	// cost {2} less to activate" (Fluctuator). The query's FromZone is the
	// hand, where the card being cycled is (CR 113.6).
	Cycling bool

	// Loyalty is the CR 606 loyalty-ability bit (ActivatedAbilityShape.Cost.Loyalty
	// is set, #5514): "Loyalty abilities of planeswalkers your opponents control
	// cost {1} more to activate" (Eidolon of Obstruction). Read off the cost
	// component, never the label, which is prose.
	Loyalty bool

	// Mana says this is a CR 605 mana ability rather than a CR 602
	// activation — set by manaAbilityCostQueryLocked (#1191), so a
	// predicate says which kind it means. CR 605.1a makes both
	// activated abilities, so a printed "activated abilities of …"
	// (Skyseer's Chariot, #5382) leaves it unread and reaches both. See
	// ADR 0020's exhaust addendum, note of 2026-09-22.
	Mana bool

	// own is the ability's own cost clauses
	// (ActivatedAbilityShape.CostModifiers, #1296). Unexported so a
	// predicate cannot reach another modifier's hooks; read only by
	// activeCostModifiersLocked, which binds them to the ability's
	// source.
	own []CostModifier
}

// SpecialActionCostSubject is the CR 116.2 special action a
// special-action-pricing CostQuery is about (#1319) — AbilityCostSubject
// one door over. A value rather than the SpecialAction struct itself,
// for the same reason: a predicate has no business reaching the
// offer's Label prose or its CastCost, only the printed KIND it is.
type SpecialActionCostSubject struct {
	// Kind is which special action this is — foretell, suspend,
	// turn_face_up. Ranar's clause names foretell specifically
	// ("the first card you foretell"), so a predicate reads this
	// rather than assuming the only special action with a cost.
	Kind SpecialActionKind

	// Route is which rule a turn_face_up is taken under (ADR 0189
	// decision 4, SpecialAction.Route), and empty for every other kind.
	// Exiled Doomsayer's "All morph costs cost {2} more" (#5844) taxes
	// the morph route (CR 702.37e, megamorph included by CR 702.37b) and
	// not a disguise cost or a manifested or cloaked card's mana cost,
	// which are the same KIND of special action at a different price.
	Route TurnFaceUpRoute
}

// CostModifier is one "spells cost {N} more / less to cast" static
// ability contributed by a permanent on the battlefield — or, in a
// card's SelfCostModifiers slot, one "this spell costs {N} more /
// less to cast" ability of the spell being cast.
//
// Declared as a struct of hooks rather than an interface for the
// same reason StaticAbility, ReplacementEffect and TriggeredAbility
// are: a card file writes a literal, not a type.
type CostModifier struct {
	// Kind places the modifier in the CR 601.2f order.
	Kind CostModifierKind

	// Keyword marks the row as part of a keyword ability written as rows
	// (S82 GAP12, keyword_abilities.go): "max speed" on Racers'
	// Scoreboard's "Max speed — spells you cast cost {1} less". Catalog
	// data; not persisted.
	Keyword string

	// Label is the clause as printed ("Noncreature spells cost {1}
	// more to cast"), for the event log and for debugging a cast
	// that came out at an unexpected price.
	Label string

	// AppliesTo decides whether this modifier touches this cast. Nil
	// means "every spell", which is Sphere of Resistance exactly.
	//
	// Evaluated once per cast per modifier, under the write lock.
	// Read-only.
	AppliesTo func(q CostQuery) bool

	// Amount is the size of the modification: generic mana added
	// (CostIncrease), generic mana removed (CostReduction), or the
	// minimum total mana value (CostFloor).
	//
	// A function rather than an int because three of the six cards
	// in the sprint scale with the board: Animar counts its +1/+1
	// counters, Damping Sphere counts the spells already cast this
	// turn. A fixed modifier writes `Fixed(1)`.
	//
	// Returning a negative number refuses the cast — see the file
	// header. Nil is the same as returning zero, which is a no-op
	// rather than an error: a modifier that declares no amount
	// simply does not apply.
	Amount func(q CostQuery) int

	// ReadsTargets declares that AppliesTo or Amount looks at
	// q.Targets — Fireball's "{1} more for each target beyond the
	// first", Price of Fame's "{2} less if it targets a legendary
	// creature". Without it the modifier is handed nil targets.
	//
	// It is also how the enumerator knows it must price a cast per
	// target set instead of once up front (ADR 0048 addendum §14).
	// Set by the target-reading constructors; a card file never
	// writes it by hand.
	ReadsTargets bool

	// ReadsX declares that AppliesTo or Amount looks at q.XValue: "mana
	// value 4 or greater" on an {X} spell (Reidane), "for each card exiled
	// this way" (Gorex). Without it the modifier sees X as 0. It is also
	// how the enumerator knows to price each X it tries (#9406,
	// CastPriceReadsXForEffect). Set by effects.ReadsSpellX.
	ReadsX bool

	// Unit is what one point of Amount adds, for a CostIncrease whose
	// increase is not plain generic mana: strive's "{1}{W} more for
	// each target beyond the first" (Call the Coppercoats) has a Unit
	// of {1}{W}, so an Amount of 2 adds {2}{W}{W}. Nil — every other
	// modifier — means one generic mana per point.
	//
	// Increases (ADR 0048 addendum, open question 3) and, from #4707,
	// reductions: on a CostReduction a Unit is what one point of Amount
	// takes OFF, so Flying Drone's "This ability costs {1}{U} less to
	// activate" is Amount 1 with a Unit of {1}{U}. It is spent by
	// reduceByManaCost (CR 118.7): a coloured symbol takes one mana of
	// its colour off the cost, or one generic when the cost has none left,
	// and nothing goes below {0} (CR 601.2f). A reduction with no Unit
	// still spends generic mana and nothing else (§3). A Unit on any other
	// kind, or a Unit carrying {X}, a hybrid or a Phyrexian symbol,
	// refuses the cast rather than guessing what it meant (§16).
	// effects.Register refuses the same shapes at boot; both read
	// UnitProblem.
	Unit *ParsedCost

	// UnitColorsOnly is "This effect reduces only the amount of blue
	// mana you pay" (Defiler of Dreams, #5659): a CostReduction whose
	// Unit is coloured symbols alone, each taking one mana of its colour
	// off the cost and NOTHING when the cost has none left. It switches
	// off CR 118.7b and 118.7c, which would otherwise turn the missing
	// colour into a generic reduction. A hybrid or Phyrexian symbol of
	// the colour in the cost counts as mana of that colour, as it does
	// for every coloured reduction (reduceByManaCost).
	//
	// CR 601.2f lets the player apply reductions in any order, so the
	// pass applies these before the other reductions: that order never
	// leaves more to pay, because this one cannot fall back on generic
	// mana and the others can. UnitProblem refuses it on anything but a
	// reduction with a Unit of coloured symbols.
	UnitColorsOnly bool

	// UnitChosenColor is a CostReduction whose Unit is ONE coloured mana
	// symbol of the caster's choice: Lona, Tracker of the Known's "cost
	// {W}, {U}, {B}, {R}, or {G} less to cast" (S9-12). The caster chooses
	// as the total cost is determined (CR 601.2f), announced on
	// CastSpellParams.ReductionColor; each point of Amount takes one mana
	// of that colour off the cost, or one generic mana when the cost
	// requires none of it (CR 118.7b). With no colour announced the first
	// of W, U, B, R, G the cost requires is taken (with none required,
	// generic), the choice that leaves the least to pay when the cost has
	// one colour; a cost with two or more coloured kinds is one the
	// client asks about (ChosenReductionColorsForEffect). Unit stays nil.
	UnitChosenColor bool

	// Discounts is printed metadata: which of its controller's spells
	// this reduction makes cheaper, and by how much (#7614). Zero when
	// the card declares none. The CR 601.2f pass never reads it.
	Discounts SpellDiscount

	// AffinityFor is printed metadata on a spell's own affinity (CR
	// 702.41a): the type word of the permanents it counts ("Artifact",
	// "Equipment"). Empty on every other modifier. Set by
	// effects.AffinityFor, projected as Purpose.AffinityFor (#7614).
	AffinityFor string

	// ActiveWhen is the CR 716 / 719 / 721 / 709.5 designation gate:
	// this modifier applies only while its source permanent has the
	// designation named. Fortune Teller's Talent's "Spells you cast
	// from anywhere other than your hand cost {2} less" is
	// ClassLevel(3). The zero value is "no gate".
	//
	// Evaluated in CostModifiersForCard and nowhere else, so a
	// gated-off modifier never reaches the CR 601.2f pass — which
	// means the engine and the legal-move enumerator price the cast
	// identically, because both read the same accessor.
	//
	// Meaningless in SelfCostModifiers: that slot is read while the
	// card is a spell being cast, where it has no designations. See
	// designations.go and ADR 0071.
	ActiveWhen Designation

	// Activations declares that this modifier prices ACTIVATED
	// ABILITY costs — "Exhaust abilities of other permanents you
	// control cost {2} less to activate" (Boom Scholar, #1184) —
	// rather than casts.
	//
	// It is a partition, not a widening: a modifier prices
	// activations or casts and never both, because every printed
	// clause in either family says which it means. "Spells cost {1}
	// more to cast" and "abilities cost {2} less to activate" are
	// different sentences, and a card that printed both would print
	// two clauses and declare two modifiers.
	//
	// Read in activeCostModifiersLocked, against CostQuery.Ability's
	// nil-ness, which is what keeps Sphere of Resistance's "every
	// spell" from meaning "every announcement". Nothing else in the
	// CR 601.2f pass changes: the order, the generic floor and the
	// negative-amount refusal are the same rules, applied to the
	// ability's mana component.
	Activations bool

	// PricesOptionalCost names the optional additional cost this
	// modifier prices INSTEAD of the announcement's whole total (#6206):
	// Memory Crystal's "Buyback costs cost {2} less" is BuybackKey. The
	// empty string — every modifier written before this — prices the
	// whole cost.
	//
	// A cost change aimed at PART of a cost (CR 118.7, 118.8d: an
	// additional cost never changes the spell's mana cost, only what its
	// controller has to pay) cannot be expressed by the whole-cost pass:
	// a {2} reduction of the whole total would discount a buyback-free
	// cast, and would spend itself on the spell's own generic mana
	// before it ever reached the buyback cost. So the component is
	// priced on its own, by its own CR 601.2f pass over the modifiers
	// aimed at it, and what that pass leaves is what joins the total
	// (component_cost_modifier.go). The generic floor is the same one:
	// a {2} reduction of a buyback {1} leaves {0} and takes nothing off
	// anything else.
	//
	// The same partition Activations and SpecialActions are, a third
	// door over: the KEY, matched against CostQuery.PricingOptionalCost
	// in pricesAnnouncement. A modifier prices one component or a whole
	// announcement and never both, because every printed clause says
	// which ("Buyback costs cost {2} less" and "spells cost {2} less"
	// are different sentences). Only the board's modifiers reach a
	// component: a self modifier (affinity, "this spell costs {1} less")
	// is written against the spell's own cost, so the component pass
	// never shows it one, and effects.Register refuses the field in the
	// self slot rather than let it be dead text.
	//
	// Data, a string, so the ADR 0041 closure ratchet gains no route.
	PricesOptionalCost string

	// SpecialActions declares that this modifier prices a CR 116.2
	// SPECIAL ACTION's cost — Ranar the Ever-Watchful's "The first
	// card you foretell each turn costs {0} to foretell" (#1319) —
	// rather than a cast or an activation.
	//
	// The same partition Activations is, one door over: a modifier
	// prices special actions, activations or casts and never two of
	// the three, because a printed clause always says which. Read in
	// activeCostModifiersLocked against CostQuery.SpecialAction's
	// nil-ness, so a card written as "spells cost {1} more" can never
	// start taxing a foretell, and Ranar's clause can never start
	// discounting an ordinary cast.
	SpecialActions bool

	// Eminence declares that this modifier works while its card is in
	// its owner's command zone as well as on the battlefield — "Eminence —
	// As long as The Ur-Sphinx is in the command zone or on the
	// battlefield, other Sphinx spells you cast cost {1} less to cast."
	// ADR 0140.
	//
	// A modifier without the flag is a battlefield static and does
	// nothing from the command zone (CR 113.6: an ability functions only
	// on the battlefield unless it says otherwise). With it, the
	// modifier is gathered from every seat's command zone, bound with
	// that seat as its controller, and never from a hand, library,
	// graveyard or exile. Use the effects.Eminence constructor rather
	// than setting it by hand.
	Eminence bool

	// OnStack declares that this modifier functions while its card is a
	// spell on the stack, and only then (CR 113.6b, #6222): Kaervek's
	// Torch's "As long as Kaervek's Torch is on the stack, spells that
	// target it cost {2} more to cast." It is gathered from every spell
	// on the stack except the one being priced, bound to that spell with
	// its controller as "you" (CR 108.4), and never from the battlefield,
	// a command zone, an emblem or a plane. Use the effects.WhileOnTheStack
	// constructor rather than setting it by hand.
	OnStack bool

	// KeepsOneMana is a per-reduction floor (S79, #302): "This effect
	// can't reduce the mana in that cost to less than one mana"
	// (Training Grounds, Power Artifact). A CostReduction of generic
	// mana only (no Unit): it takes off what it can while the total cost
	// keeps at least one mana, and a cost that already had less than two
	// is untouched by it. A Trinisphere CostFloor is a different thing,
	// a minimum for the whole cost after every reduction.
	//
	// The total it measures is the cost so far, increases included (the
	// Training Grounds ruling on Suppression Field), with {X} at the
	// announced value (CostQuery.XValue; the ruling on Drana's {X}{B}{B}).
	// CR 601.2f lets the player apply reductions in any order, so the
	// pass applies these before every other reduction: that is the order
	// that leaves the least to pay, because a floored reduction can only
	// take more off a larger total and the rest take theirs either way.
	//
	// effects.Register refuses it on anything but a generic
	// CostReduction, and on an ability's own cost clause. Build it with
	// effects.KeepsOneMana.
	KeepsOneMana bool
}

// KeepsOneManaProblem says why a modifier's KeepsOneMana cannot be
// applied, or "" when it can (or is unset). One function, so the boot
// guard and the pass cannot drift apart.
func (m CostModifier) KeepsOneManaProblem() string {
	if !m.KeepsOneMana {
		return ""
	}
	if m.Kind != CostReduction {
		return "a one-mana floor on something other than a reduction"
	}
	if m.Unit != nil {
		return "a one-mana floor on a reduction with a mana unit"
	}
	return ""
}

// reduceKeepingOneMana spends up to `n` generic mana out of a cost, as
// reduceGeneric does, but never takes the total (at X = x) below one
// mana: "can't reduce the mana in that cost to less than one mana". A
// cost whose total is already one mana or less is returned unchanged
// (the ruling: it never ADDS a {1}).
func reduceKeepingOneMana(cost ParsedCost, n, x int) ParsedCost {
	if n <= 0 {
		return cost
	}
	room := cost.totalManaWithX(x) - 1
	if room <= 0 {
		return cost
	}
	if n > room {
		n = room
	}
	return reduceGeneric(cost, n)
}

// UnitProblem says why a modifier's Unit cannot be applied, or ""
// when it can: no Unit, or a Unit on an increase or a reduction made
// only of generic mana and single-colour symbols. ADR 0048 addendum §16: no printed
// increase adds {X}, a hybrid or a Phyrexian symbol, and §3 keeps
// every other kind generic-only, so each of those shapes is a card
// file mistake. One function, so the boot guard and the cast-time
// refusal cannot drift apart.
func (m CostModifier) UnitProblem() string {
	u := m.Unit
	if m.UnitColorsOnly && (m.Kind != CostReduction || u == nil || u.Generic > 0 || len(u.Required) == 0) {
		return "a colours-only reduction that is not a reduction by coloured symbols alone"
	}
	// S9-12: a chosen-colour reduction picks its own one-symbol Unit.
	if m.UnitChosenColor && (m.Kind != CostReduction || u != nil || m.UnitColorsOnly || m.KeepsOneMana) {
		return "a chosen-colour reduction that is not a plain reduction with no Unit of its own"
	}
	if u == nil {
		return ""
	}
	if m.Kind != CostIncrease && m.Kind != CostReduction {
		return "a mana unit on something other than an increase or a reduction"
	}
	if u.XSlots > 0 {
		return "a mana unit carrying {X}"
	}
	if u.HasPhyrexian {
		return "a mana unit carrying a Phyrexian symbol"
	}
	for _, r := range u.Required {
		if r.Phyrexian {
			return "a mana unit carrying a Phyrexian symbol"
		}
		if len(r.Options) != 1 || r.HasNumericAlt {
			return "a mana unit carrying a hybrid symbol"
		}
		if m.UnitColorsOnly && (r.SourceOnly() || r.Options[0] == "C") {
			return "a colours-only reduction by a symbol that is not a colour"
		}
	}
	return ""
}

// CatalogCostModifiers is the catalog hook the effects package wires
// at init, mirroring CatalogStaticAbilities. Nil, or a nil return,
// means the card modifies nobody's costs — which is nearly every
// card.
var CatalogCostModifiers func(oracleID string) []CostModifier

// CostModifiersFor returns the cost modifiers a card contributes, or
// nil.
func CostModifiersFor(oracleID string) []CostModifier {
	if CatalogCostModifiers == nil || oracleID == "" {
		return nil
	}
	return CatalogCostModifiers(oracleID)
}

// SelfCostModifiersFor returns the cost modifiers a card applies to
// ITSELF while it is being cast — "this spell costs {1} less to cast
// for each creature on the battlefield", affinity (CR 702.41a) — or
// nil. Read off the card's CardDef under CatalogKey, so an MDFC or
// split card answers for the face the cast stamped and no other
// (ADR 0048 addendum §12).
//
// Never read from the battlefield: a modifier in this slot changes
// what its own card costs and nobody else's, which is why it is a
// separate slot from CostModifiersFor rather than a flag on it.
func SelfCostModifiersFor(card Card) []CostModifier {
	var out []CostModifier
	if d := catalogDef(CatalogKey(card)); d != nil {
		out = d.SelfCostModifiers
	}
	return append(out[:len(out):len(out)], perpetualSelfCostModifiers(card)...)
}

// perpetualSelfCostModifiers are the "This spell costs {N} less / more to
// cast" abilities the card perpetually gained (S7-04, "That card
// perpetually gains 'This spell costs {1} less to cast.'"): each perpetual
// grant's bundle may carry SelfCostModifiers, read wherever the card is
// being cast from. A perpetual "loses all abilities" takes every grant
// made before it (CR 613.6), so the walk starts over at one.
func perpetualSelfCostModifiers(card Card) []CostModifier {
	if len(card.Perpetual) == 0 {
		return nil
	}
	var out []CostModifier
	for _, p := range card.Perpetual {
		switch p.Mod.Kind {
		case ModLoseAllAbilities:
			out = nil
		case ModGrantAbilities:
			for _, key := range p.Mod.Grants {
				if d := catalogDef(key); d != nil {
					out = append(out, d.SelfCostModifiers...)
				}
			}
		}
	}
	return out
}

// TargetPricedCostClauses returns the printed clauses of the card's
// own cost modifiers that price by target — Fireball's "This spell
// costs {1} more to cast for each target beyond the first" — for the
// catalog key `key`, or nil. The client's X picker opens before
// targeting (ADR 0021 §3) and prices at one target, so it shows these
// under its readout rather than a number it cannot know yet (ADR 0048
// addendum, open question 2, option a).
func TargetPricedCostClauses(key string) []string {
	d := catalogDef(key)
	if d == nil {
		return nil
	}
	var out []string
	for _, m := range d.SelfCostModifiers {
		if m.ReadsTargets && m.Label != "" {
			out = append(out, m.Label)
		}
	}
	return out
}

// boundCostModifier is a declared modifier paired with the card that
// contributes it: a battlefield permanent, or the spell being cast
// for its own self modifiers. The source is copied rather than
// referenced: the modifier pass runs inside the cast path, and a
// pointer into g.Battlefield.Cards would go stale the moment a
// modifier's own predicate caused a board change (it shouldn't, but
// "shouldn't" is not a memory-safety argument).
type boundCostModifier struct {
	modifier CostModifier
	source   Card
}

// pricesAnnouncement reports whether this modifier prices the kind of
// announcement q describes. #1184, widened by #1319: a cast, an
// activation and a special action are three different announcements,
// and a modifier prices exactly one of them — never the other two. See
// CostModifier.Activations and CostModifier.SpecialActions.
//
// #6206 adds the PART of the announcement as a fourth partition: a
// modifier aimed at one optional additional cost ("Buyback costs cost
// {2} less") prices that component and never the whole total, and a
// modifier aimed at no component never reaches one. The two are told
// apart by the key alone, so neither can leak into the other's pass.
func (m CostModifier) pricesAnnouncement(q CostQuery) bool {
	if m.PricesOptionalCost != q.PricingOptionalCost {
		return false
	}
	switch {
	case q.Ability != nil:
		return m.Activations
	case q.SpecialAction != nil:
		return m.SpecialActions
	default:
		return !m.Activations && !m.SpecialActions
	}
}

// appendEminenceCostModifiersLocked adds the Eminence modifiers of every
// card in a seat's command zone (ADR 0140). The source is bound with the
// zone's owner as its controller: a card in the command zone carries no
// controller of its own, and "you" in the printed clause is the player
// whose command zone it is.
//
// Caller must hold g.mu.
func (g *Game) appendEminenceCostModifiersLocked(out []boundCostModifier, q CostQuery) []boundCostModifier {
	if CatalogCostModifiers == nil {
		return out
	}
	for _, p := range g.Seats {
		if p == nil || p.Command == nil {
			continue
		}
		for i := range p.Command.Cards {
			mods := costModifiersOf(&p.Command.Cards[i])
			if len(mods) == 0 {
				continue
			}
			src := p.Command.Cards[i]
			src.Controller = p.ID
			for _, m := range mods {
				if !m.Eminence || m.OnStack || !m.pricesAnnouncement(q) {
					continue
				}
				out = append(out, boundCostModifier{modifier: m, source: src})
			}
		}
	}
	return out
}

// activeCostModifiersLocked collects every cost modifier that bears
// on this cast — one entry per (battlefield permanent, declared
// modifier) pair, then the spell's own self modifiers.
//
// The battlefield half is CR 113.6: a permanent's static works from
// the battlefield, and a Sphere of Resistance in a hand taxes
// nobody. That is why the scan was never simply widened to every
// zone (ADR 0048 addendum, alternatives considered).
//
// The self half is CR 113.6d: an ability that modifies what its own
// object costs to cast functions on the stack, so it applies whatever
// zone the spell is cast from — hand, command zone, graveyard, exile.
// It is bound with the card being cast as its source and the caster
// as that source's controller (CR 601.2a), so a YourSpell() predicate
// on a self modifier reads true rather than comparing against a hand
// card's zero controller. Self modifiers come after the battlefield
// ones within each pass, for determinism; §2's passes are additive,
// so the order changes no result.
//
// Caller must hold g.mu.
func (g *Game) activeCostModifiersLocked(q CostQuery) []boundCostModifier {
	if g == nil {
		return nil
	}
	var out []boundCostModifier
	if g.Battlefield != nil && CatalogCostModifiers != nil {
		for i := range g.Battlefield.Cards {
			// CostModifiersForCard: a cost modifier is a static
			// ability, so a permanent under a CR 613.1f
			// ability-removing effect stops taxing and stops
			// discounting (CatalogAbilityKey), and one whose
			// designation gate is unsatisfied — Fortune Teller's
			// Talent below level 3 — is not there at all (ADR 0071).
			// Asked through the pointer, and the permanent copied
			// only when it has a modifier to bind (#1498).
			mods := costModifiersOf(&g.Battlefield.Cards[i])
			if len(mods) == 0 {
				continue
			}
			src := g.Battlefield.Cards[i]
			for _, m := range mods {
				if m.OnStack || !m.pricesAnnouncement(q) {
					continue
				}
				out = append(out, boundCostModifier{modifier: m, source: src})
			}
		}
	}
	// #6222, CR 113.6b: a spell's "as long as this is on the stack"
	// modifier, from every other spell on the stack.
	out = g.appendStackCostModifiersLocked(out, q)
	// ADR 0140: eminence. A cost modifier that declares Eminence also
	// works while its card is in its owner's command zone (The Ur-Sphinx:
	// "As long as this is in the command zone or on the battlefield,
	// other Sphinx spells you cast cost {1} less"). Nothing else a
	// command-zone card says works there, so a modifier without the flag
	// is skipped, and a card in any other zone is never asked.
	out = g.appendEminenceCostModifiersLocked(out, q)
	// ADR 0216 §6: a face-up plane's cost modifiers, all of them.
	out = g.appendPlanarCostModifiersLocked(out, q)
	// An emblem's cost modifiers (CR 114.3): Saheeli, Filigree Master's.
	out = g.appendEmblemCostModifiersLocked(out, q)
	// #5948: a timed "spells your opponents cast cost {N} more" held as a
	// scoped record (Tax Collector, scoped_cost_tax.go).
	out = g.appendScopedCostTaxLocked(out, q)
	// #6093: a timed "spells <a player> casts cost {N} less" held as a
	// scoped record (Commander Liara Portyr, Will Kenrith;
	// scoped_cost_reduction.go).
	out = g.appendScopedCostReductionLocked(out, q)
	// #1184: an ability's cost is not its source's cost, and #1319
	// widens the same fact to a special action's. The self slot is
	// "THIS SPELL costs {N} less to cast" (CR 113.6d) and is about the
	// card as a spell on the stack; a permanent's activated ability or
	// a hand card's special action is a different announcement by a
	// different object, so an affinity-carrying artifact does not
	// discount its own tap ability, and nothing discounts its own
	// foretell.
	if q.Ability != nil {
		// #1296: the ability's OWN clause — "This ability costs {1}
		// less to activate …" — the activation twin of the self slot
		// below. Bound to the ability's source with the activator as
		// its controller (CR 602.2), and read from the query rather
		// than the battlefield, so a channel land in hand prices its
		// own discount (CR 113.6). After the board's, for determinism;
		// the passes are additive, so the order changes no result.
		if len(q.Ability.own) > 0 {
			src := q.Card
			src.Controller = q.Controller
			for _, m := range q.Ability.own {
				out = append(out, boundCostModifier{modifier: m, source: src})
			}
		}
		return out
	}
	if q.SpecialAction != nil {
		return out
	}
	// #6206: a component query (PricingOptionalCost) prices ONE optional
	// additional cost of the cast, so what reaches it is the board's
	// component modifiers and nothing else. The two lists below are
	// written against the SPELL's own cost — affinity and "this spell
	// costs {1} less" in the self slot, "the next creature spell you cast
	// this turn costs {1} less" on the caster — and CR 118.8d says an
	// additional cost is not the spell's mana cost, so neither may come
	// off a buyback cost. Neither carries a key, so this is a skip rather
	// than a filter: nothing in either list can price a component, and
	// effects.Register refuses the field in the self slot.
	if q.PricingOptionalCost != "" {
		return out
	}
	// #1852: "the next <kind> spell you cast this turn costs {N} less",
	// held on the caster and spent by the cast (next_spell_promise.go).
	// Read here, in the one place every cast is priced, so the payment
	// path, the auto-tap preview and the legal-move enumerator agree.
	out = append(out, g.nextSpellCostModifiersLocked(q.Controller, q.Card)...)
	// S82 GAP7 f118: "perpetually gains 'This spell costs {1} less'".
	out = append(out, perpetualCostModifiers(q.Card, q.Controller)...)
	if self := SelfCostModifiersFor(q.Card); len(self) > 0 {
		src := q.Card
		src.Controller = q.Controller
		for _, m := range self {
			out = append(out, boundCostModifier{modifier: m, source: src})
		}
	}
	return out
}

// CastPriceReadsTargetsForEffect reports whether pricing a cast of
// `card` right now could depend on the targets chosen for it: the
// card's own self modifiers, or any modifier on the battlefield or on a
// spell on the stack, declares ReadsTargets. The legal-move enumerator asks it to decide
// whether one up-front price is enough or each target set has to be
// priced on its own (ADR 0048 addendum §14).
//
// Deliberately ignores AppliesTo, so it errs toward true: a false
// answer is a promise that targets cannot move the price.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPriceReadsTargetsForEffect(card Card) bool {
	for _, m := range SelfCostModifiersFor(card) {
		if m.ReadsTargets {
			return true
		}
	}
	if g == nil || g.Battlefield == nil || CatalogCostModifiers == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, m := range CatalogCostModifiers(CatalogAbilityKey(g.Battlefield.Cards[i])) {
			if m.ReadsTargets {
				return true
			}
		}
	}
	// ADR 0140: an eminence modifier in a command zone prices casts too.
	for _, p := range g.Seats {
		if p == nil || p.Command == nil {
			continue
		}
		for i := range p.Command.Cards {
			for _, m := range CatalogCostModifiers(CatalogAbilityKey(p.Command.Cards[i])) {
				if m.Eminence && m.ReadsTargets {
					return true
				}
			}
		}
	}
	// #9406: and so does a spell's "while this is on the stack" modifier
	// (Kaervek's Torch, appendStackCostModifiersLocked).
	if g.Stack != nil {
		for i := range g.Stack.Cards {
			for _, m := range costModifiersOf(&g.Stack.Cards[i]) {
				if m.OnStack && m.ReadsTargets {
					return true
				}
			}
		}
	}
	return false
}

// CastPriceReadsXForEffect reports whether the price of the cast `q`
// describes could depend on the X announced for it (#9406): some modifier
// that prices it declares ReadsX, or a CostFloor measures an {X} cost.
// `base` is the cost before modifiers. Like
// CastPriceReadsTargetsForEffect it ignores AppliesTo, so it errs toward
// true. It gathers every modifier in play, so ask it only of a cast that
// announces an X.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastPriceReadsXForEffect(base ParsedCost, q CostQuery) bool {
	q.Game = g
	for _, bm := range g.activeCostModifiersLocked(q) {
		if bm.modifier.ReadsX || (bm.modifier.Kind == CostFloor && base.XSlots > 0) {
			return true
		}
	}
	return false
}

// RealTargetCount is the number of announced targets that name
// something, ignoring the TargetSelf and TargetNone placeholders,
// counted exactly as the cast's own target validator counts them.
// "For each target beyond the first" is this number minus one.
func RealTargetCount(targets []TargetRef) int {
	return countRealTargets(targets)
}

// applyCostModifiersLocked prices `base` through every applicable
// modifier in CR 601.2f order and returns the total cost. `q` is the
// query the modifiers are judged against; its Cost field is
// overwritten as the pass proceeds, so callers may leave it zero.
//
// Errors — and so refuses the cast — when a modifier returns a
// negative amount, or when a CostFloor's minimum is negative. See
// the file header for why that is a refusal rather than a clamp.
//
// Caller must hold g.mu.
func (g *Game) applyCostModifiersLocked(base ParsedCost, q CostQuery) (ParsedCost, error) {
	mods := g.activeCostModifiersLocked(q)
	// CR 702.193a (#4527): a power-up ability's own reduction by its
	// source's mana cost, the turn the source entered. Coloured, so it
	// is not one of the generic reductions below (power_up.go).
	powerUp, err := g.powerUpReductionLocked(q)
	if err != nil {
		return ParsedCost{}, err
	}
	if len(mods) == 0 {
		// ADR 0135 §4: emerge's reduction is the one reduction that
		// needs no modifier on the board.
		// #3931: and harmonize's, the same kind of reduction.
		// The cast permission's "costs {N} more" (CastPermission.CostMore)
		// is an increase, so it is in before any reduction comes off.
		base = increaseBy(base, q.GrantIncrease, nil)
		base = increaseByGrantMana(base, q.GrantIncreaseMana)
		// #5657, CR 702.48a: and offering's, by a mana cost.
		base = reduceByManaCost(reduceByManaCost(base, powerUp), q.SacrificedManaCost)
		return reduceGeneric(reduceGeneric(reduceGeneric(base, q.AltSacrificeManaValue), q.AltTappedPower), q.GrantReduction), nil
	}
	cost := base
	// CR 601.2f step 1, CR 118.9: a "{0} rather than" alternative
	// replaces the cost the pass starts from (CostZeroAlternative).
	for _, bm := range mods {
		if bm.modifier.Kind != CostZeroAlternative {
			continue
		}
		if zeroAlternativeApplies(bm, q, cost) {
			cost = ParsedCost{SpendOnly: cost.SpendOnly}
			break
		}
	}
	// CR 601.2f step 3: every increase, in any order. Additive, so
	// "any order" really is any order.
	for _, bm := range mods {
		if bm.modifier.Kind != CostIncrease {
			continue
		}
		n, ok, err := amountFor(bm, q, cost)
		if err != nil {
			return ParsedCost{}, err
		}
		if ok {
			cost = increaseBy(cost, n, bm.modifier.Unit)
		}
	}
	// And the cast permission's own "costs {N} more" (Zero, Incorporeal
	// Sensate), one more increase among them.
	cost = increaseBy(cost, q.GrantIncrease, nil)
	cost = increaseByGrantMana(cost, q.GrantIncreaseMana)
	// CR 601.2f step 4, first the reductions with a one-mana floor
	// (KeepsOneMana, Training Grounds): the player may apply reductions
	// in any order, and floored ones first leaves the least to pay.
	for _, bm := range mods {
		if bm.modifier.Kind != CostReduction || !bm.modifier.KeepsOneMana {
			continue
		}
		if why := bm.modifier.KeepsOneManaProblem(); why != "" {
			return ParsedCost{}, fmt.Errorf("%w: %q on %s declares %s",
				ErrCostModifier, bm.modifier.Label, bm.source.Name, why)
		}
		n, ok, err := amountFor(bm, q, cost)
		if err != nil {
			return ParsedCost{}, err
		}
		if ok {
			cost = reduceKeepingOneMana(cost, n, q.XValue)
		}
	}
	// Then the reductions that take only their own colour (#5659,
	// UnitColorsOnly), before the ones that can fall back on generic
	// mana: the order that never leaves more to pay.
	for _, bm := range mods {
		if bm.modifier.Kind != CostReduction || bm.modifier.KeepsOneMana || !bm.modifier.UnitColorsOnly {
			continue
		}
		n, ok, err := amountFor(bm, q, cost)
		if err != nil {
			return ParsedCost{}, err
		}
		if ok {
			cost = reduceColorsOnly(cost, n, *bm.modifier.Unit)
		}
	}
	// Then every other reduction. Also additive, but each one
	// is clamped against the generic remaining as it is spent, which
	// is what keeps two {2}-reducers from making a {1}{B} spell owe
	// negative generic.
	for _, bm := range mods {
		if bm.modifier.Kind != CostReduction || bm.modifier.KeepsOneMana || bm.modifier.UnitColorsOnly {
			continue
		}
		n, ok, err := amountFor(bm, q, cost)
		if err != nil {
			return ParsedCost{}, err
		}
		if ok {
			unit := bm.modifier.Unit
			if bm.modifier.UnitChosenColor {
				// S9-12: the colour the caster chose (Lona).
				unit = chosenReductionUnit(cost, q.ReductionColor)
			}
			cost = reduceBy(cost, n, unit)
		}
	}
	// CR 702.193a/b: the power-up reduction, with the others and in
	// any order among them (CR 601.2f). Order cannot change the result:
	// each component is floored at zero and a coloured symbol's excess
	// only ever reduces generic mana.
	cost = reduceByManaCost(cost, powerUp)
	// #5657, CR 702.48a, c: offering's reduction by the sacrificed
	// permanent's mana cost, with the others and order-free for the
	// same reason.
	cost = reduceByManaCost(cost, q.SacrificedManaCost)
	// ADR 0135 §4, CR 702.119a: emerge's reduction by the sacrificed
	// permanent's mana value, with the other reductions (CR 601.2f) and
	// clamped the same way, so it is taken after every increase.
	cost = reduceGeneric(cost, q.AltSacrificeManaValue)
	// #3931, CR 702.180a: harmonize's reduction by the tapped
	// creature's power, the same kind of reduction.
	cost = reduceGeneric(cost, q.AltTappedPower)
	// #3787: and the cast permission's own "cost {N} less", the same
	// kind of reduction.
	cost = reduceGeneric(cost, q.GrantReduction)
	// Trinisphere last. A second floor on top of the first is a
	// no-op by construction — the cost already clears the higher
	// minimum — so two Trinispheres behave like one, as printed.
	for _, bm := range mods {
		if bm.modifier.Kind != CostFloor {
			continue
		}
		n, ok, err := amountFor(bm, q, cost)
		if err != nil {
			return ParsedCost{}, err
		}
		if ok {
			cost = raiseToMinimum(cost, n, q.XValue)
		}
	}
	return cost, nil
}

// abilityCostQueryLocked builds the CostQuery for one activation of
// `ab` by `activator` from `source`. One builder, so the payment path
// and the legal-move enumerator cannot ask the board a differently
// shaped question about the same click (#544, #1184).
//
// Caller must hold g.mu.
//
// `targets` are the announced targets (CR 601.2c, before the cost is
// determined in 601.2f), or nil when the caller is pricing before any
// are chosen — the menu row, the up-front enumerator gate. amountFor
// still hides them from every modifier that does not set ReadsTargets.
func (g *Game) abilityCostQueryLocked(activator uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape, targets []TargetRef) CostQuery {
	return CostQuery{
		Game: g,
		// The permanent (or, since #660, the hand card) whose ability
		// this is, and the player activating it — the "you" of the
		// activation, as against the modifier source's controller,
		// which is the "you" of the modifier's own clause.
		Card:       source,
		Controller: activator,
		// Where the SOURCE is — the battlefield for nearly every
		// ability, the hand for a cycling one (#660, CR 113.6). Passed
		// in rather than looked up: both callers already know it,
		// because both had to check it to get here.
		FromZone: zone,
		Ability: &AbilityCostSubject{
			Label:    ab.Label,
			Exhaust:  ab.Exhaust,
			Boast:    ab.Boast,
			Equip:    ab.Equip,
			PowerUp:  ab.PowerUp,
			Ninjutsu: ab.Ninjutsu,
			Cycling:  ab.Cycling,
			Loyalty:  ab.Cost.Loyalty != nil,
			own:      ab.CostModifiers,
		},
		Targets: targets,
	}
}

// AbilityManaCostForEffect is what one activation of `ab` will
// actually charge in mana: the printed component, priced through
// every activation-scoped cost modifier on the battlefield in
// CR 601.2f order (#1184).
//
// ONE function and three readers, which is the same discipline
// Game.AbilityExhausted holds the exhaust gate to:
//
//  1. ActivateCatalogAbility, which pays this and no other number;
//  2. internal/legal, which decides whether the seat can afford the
//     move it is about to offer — a bot offered an activation the
//     engine then refuses for want of mana is #544 exactly;
//  3. the ability view (#1190), rendered through ParsedCost.String()
//     into ActivatedAbilityView.ChargedManaCost, so the row the
//     player clicks and the number the engine takes are the same
//     string.
//
// Errors exactly where the cast path errors: an unparseable printed
// cost, or a modifier that returns a nonsensical amount. It does not
// clamp and does not fall back to the printed cost — #289's lesson,
// one path over.
//
// Caller must hold g.mu (read or write).
func (g *Game) AbilityManaCostForEffect(activator uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape) (ParsedCost, error) {
	return g.AbilityManaCostForTargetsForEffect(activator, source, zone, ab, nil)
}

// AbilityManaCostForTargetsForEffect is AbilityManaCostForEffect with
// the announced targets in hand (#1296): "This ability costs {1} less
// to activate for each color of the creature it targets" (Dragonfire
// Blade) has no price until there is a target, and CR 602.2b runs
// CR 601.2c (targets) before 601.2f (the total cost), so the activation
// path prices here, with the targets it has just validated.
//
// Nil targets is exactly AbilityManaCostForEffect — the price a
// target-reading modifier gives before anything is chosen, which for a
// reduction is the printed cost. That is why the enumerator cannot use
// a nil-targets price as its affordability gate for such an ability
// (AbilityPriceReadsTargetsForEffect), and why the view prices each
// legal target on its own (ActivatedAbilityView.TargetChargedManaCosts).
//
// Caller must hold g.mu (read or write).
func (g *Game) AbilityManaCostForTargetsForEffect(activator uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape, targets []TargetRef) (ParsedCost, error) {
	return g.AbilityManaCostAtXForEffect(activator, source, zone, ab, targets, 0)
}

// AbilityManaCostAtXForEffect is AbilityManaCostForTargetsForEffect with
// the X announced for the activation (CR 602.2b through 601.2b, before
// the total cost in 601.2f), for the one modifier that reads it: a
// reduction with a one-mana floor (CostModifier.KeepsOneMana, Training
// Grounds) measures the total with {X} at its value. The activation pays
// this; the menu row, the enumerator and the auto-tap preview price
// before X is chosen, at 0, where the floor keeps more of the cost — an
// upper bound on what the activation charges, never below it.
//
// Caller must hold g.mu (read or write).
func (g *Game) AbilityManaCostAtXForEffect(activator uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape, targets []TargetRef, x int) (ParsedCost, error) {
	// #6240, CR 107.3c: an X the text defines is a number by now.
	if ab.Cost.ManaValueOfExiledWith && ab.Cost.Mana == "" {
		ab.Cost.Mana = "{" + strconv.Itoa(g.exiledWithManaValueLocked(source)) + "}"
	}
	// #5458 (S82): "Pay enchanted creature's mana cost" (Merseine) is the
	// host's mana cost as it is announced, {X} as 0 (CR 107.3h). An
	// unpayable one (CR 118.6) is refused by the activation before it is
	// priced; here it prices as the empty cost.
	if ab.Cost.ManaFromAttachedHost && ab.Cost.Mana == "" {
		if cost, ok := g.hostManaCostLocked(source); ok {
			ab.Cost.Mana = cost
		}
	}
	// Skeleton Scavengers: "pay {1} for each +1/+1 counter on this creature"
	// is a number by now, read off the source as it is announced.
	if ab.Cost.ManaPerCounter != "" && ab.Cost.Mana == "" {
		// Voodoo Doll's "{X}{X}" over the pin count is two per counter.
		times := max(ab.Cost.ManaPerCounterTimes, 1)
		ab.Cost.Mana = "{" + strconv.Itoa(times*source.Counters[ab.Cost.ManaPerCounter]) + "}"
	}
	// #5458 (S82): "X is twice the mana value of that spell" (Reflecting
	// Mirror) is read off the targeted spell (CR 602.2b, 601.2c before
	// 601.2f); {0} before a target is chosen.
	if ab.Cost.ManaFromTargetSpellManaValue > 0 && ab.Cost.Mana == "" {
		ab.Cost.Mana = "{" + strconv.Itoa(ab.Cost.ManaFromTargetSpellManaValue*g.targetSpellManaValueLocked(targets)) + "}"
	}
	base, err := ParseCost(ab.Cost.Mana)
	if err != nil {
		return ParsedCost{}, err
	}
	// S8-15: "the commander tax applies" (CR 903.8), added before the
	// modifiers as a cast's tax is (commander_followups.go).
	base.Generic += g.abilityCommanderTaxLocked(activator, source, zone, ab)
	q := g.abilityCostQueryLocked(activator, source, zone, ab, targets)
	if x > 0 {
		q.XValue = x
	}
	if ab.Cost.Mana == "" && !g.costIncreaseApplicableLocked(q) {
		// Nothing to discount: a cost with no mana component has no
		// generic mana for a reduction to take off (CR 118.7a). Only an
		// INCREASE can give it one (#5382, CR 602.2b through 601.2f:
		// Skyseer's Chariot's "{2} more to activate" reaches a {T}-only
		// ability), and with none on the board the printed (empty) cost
		// is the price.
		return base, nil
	}
	priced, err := g.applyCostModifiersLocked(base, q)
	if err != nil {
		return ParsedCost{}, err
	}
	if ab.Cost.Mana == "" && priced.Empty() {
		// An increase that declined this activation: the printed
		// empty cost, byte for byte, as before #5382.
		return base, nil
	}
	// #1600: "Spend only mana of the chosen color to activate this
	// ability" — resolved against THIS source and stamped AFTER the
	// modifiers, so a tax a modifier added is restricted with the rest
	// ("to activate this ability" is the whole cost) and the price the
	// row shows is still the one printed (spend_only.go).
	priced.SpendOnly = ab.Cost.SpendOnly.ResolveFor(source)
	return priced, nil
}

// ActivationPrice is PriceActivation's answer: the source and the
// ability it priced (the handler needs both for the spend context and
// the printed string), and what the activation will charge in mana.
type ActivationPrice struct {
	Source  Card
	Ability ActivatedAbilityShape
	Total   ParsedCost
	// Zone is where the source was found (#8166: the preview marks a
	// hand ability that moves its card, as the activation does).
	Zone ZoneKind
}

// PriceActivation prices one activation of the ability at `index` on
// `cardID`, for `activator`, with the announced `targets` (nil before
// any are chosen) — the number ActivateCatalogAbility will charge
// before the Phyrexian strike and the waterbend taps, which are claims
// about how the cost is paid rather than part of it (#1405). The
// PriceCast of activations, and the only supported way to ask that
// question from outside the package: the auto-tap preview used to
// parse the printed cost itself and missed every board modifier
// (#1184) and the ability's own clause (#1296).
//
// The source is found and priced exactly as the activation finds and
// prices it — findCardAndZoneLocked for the zone, the same ability
// list, AbilityManaCostForTargetsForEffect for the number. It does not
// ask whether the activation is LEGAL (timing, controller, zone
// gates); a preview answers "what would this cost".
//
// Takes the read lock, through ReadSnapshot so the layers the
// modifiers read are fresh — the activation recomputes them first too.
func (g *Game) PriceActivation(activator, cardID uuid.UUID, index int, targets []TargetRef) (ActivationPrice, error) {
	var (
		out ActivationPrice
		err error
	)
	g.ReadSnapshot(func() {
		source, zone := g.findCardAndZoneLocked(cardID)
		if source == nil {
			err = ErrCardNotFound
			return
		}
		abilities := activatedAbilitiesOf(source)
		if index < 0 || index >= len(abilities) {
			err = ErrInvalidParam
			return
		}
		out.Source = *source
		out.Ability = abilities[index]
		out.Zone = zone
		out.Total, err = g.AbilityManaCostForTargetsForEffect(activator, *source, zone, out.Ability, targets)
	})
	return out, err
}

// AbilityPriceReadsTargetsForEffect reports whether pricing an
// activation of `ab` could depend on the targets announced for it: the
// ability's own cost clause, or any activation-scoped modifier on the
// battlefield, declares ReadsTargets (#1296). The activation twin of
// CastPriceReadsTargetsForEffect, asked by the legal-move enumerator
// (price each target set on its own) and the view (stamp a price per
// legal target) for the same reason: a false answer is a promise that
// one up-front price is THE price.
//
// Deliberately ignores AppliesTo, so it errs toward true.
//
// Caller must hold g.mu (read or write).
func (g *Game) AbilityPriceReadsTargetsForEffect(ab ActivatedAbilityShape) bool {
	// #5382: a cost with no mana component is priced only by an
	// increase (costIncreaseApplicableLocked), so for one only an
	// increase that reads targets can make the price read them.
	if ab.Cost.ManaFromTargetSpellManaValue > 0 {
		return true
	}
	noMana := ab.Cost.Mana == ""
	reads := func(m CostModifier) bool {
		return m.ReadsTargets && (!noMana || m.Kind == CostIncrease)
	}
	for _, m := range ab.CostModifiers {
		if reads(m) {
			return true
		}
	}
	if g == nil || g.Battlefield == nil || CatalogCostModifiers == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		for _, m := range costModifiersOf(&g.Battlefield.Cards[i]) {
			if m.Activations && reads(m) {
				return true
			}
		}
	}
	return false
}

// specialActionCostQueryLocked builds the CostQuery for one CR 116.2
// special action of `kind` on `card`, taken by `actor` — the special
// action twin of abilityCostQueryLocked (#1319), for the same reason:
// the manual PerformSpecialAction path and the legal-move enumerator
// must ask the board the same shaped question about the same click.
//
// `card` is the hand (or, for turn_face_up, battlefield) card the
// action is taken on. specialActionZone tells the caller which, exactly
// as it tells PerformSpecialAction where to look for it. #1391: an
// offer a grant opened in another zone carries that zone
// (SpecialAction.Zone), and the query reports it, so a plot from the
// top of a library is not priced as a plot from the hand.
//
// The offer's Route rides along (#5844), so a clause that names one
// turn-face-up cost ("all morph costs") can tell it from another.
//
// Caller must hold g.mu.
func (g *Game) specialActionCostQueryLocked(actor uuid.UUID, card Card, kind SpecialActionKind, sa SpecialAction) CostQuery {
	zone := sa.Zone
	if zone == "" {
		zone = specialActionZone(kind)
	}
	return CostQuery{
		Game:       g,
		Card:       card,
		Controller: actor,
		FromZone:   zone,
		SpecialAction: &SpecialActionCostSubject{
			Kind:  kind,
			Route: sa.Route,
		},
	}
}

// SpecialActionManaCostForEffect is what taking `sa` (a CR 116.2
// special action of `kind` on `card`) will actually charge in mana:
// the printed component, priced through every special-action-scoped
// cost modifier on the battlefield in CR 601.2f order (#1319).
//
// ONE function and three readers, mirroring AbilityManaCostForEffect's:
//
//  1. PerformSpecialAction, which pays this and no other number;
//  2. internal/legal's specialActionMovesForCard, so a bot is never
//     offered a foretell the engine then refuses for want of mana;
//  3. the special-action view, rendered through ParsedCost.String()
//     into SpecialActionView.ChargedCost, so the row a player reads
//     and the number the engine takes can never disagree.
//
// Errors exactly where the cast and activation paths error: an
// unparseable printed cost, or a modifier that returns a nonsensical
// amount. It does not clamp and does not fall back to the printed
// cost — #289's lesson, two paths over.
//
// Caller must hold g.mu (read or write).
func (g *Game) SpecialActionManaCostForEffect(actor uuid.UUID, card Card, kind SpecialActionKind, sa SpecialAction) (ParsedCost, error) {
	base, err := ParseCost(sa.Cost)
	if err != nil {
		return ParsedCost{}, err
	}
	// S8-15: "command tax applies to the suspend" (CR 903.8), added
	// before the modifiers as a cast's tax is.
	base.Generic += g.specialActionCommanderTaxLocked(actor, card, sa)
	q := g.specialActionCostQueryLocked(actor, card, kind, sa)
	if sa.Cost == "" {
		// Nothing to discount: a cost with no mana component has no
		// generic mana for a reduction to take off (CR 118.7a). Only an
		// INCREASE can give it some (#5844, the activation pricers'
		// #5382 gate: Exiled Doomsayer's "All morph costs cost {2} more"
		// reaches a morph cost that prints no mana), and with none on
		// the board the printed (empty) cost is the price.
		if !g.costIncreaseApplicableLocked(q) {
			return base, nil
		}
		priced, err := g.applyCostModifiersLocked(base, q)
		if err != nil {
			return ParsedCost{}, err
		}
		if priced.Empty() {
			return base, nil
		}
		return priced, nil
	}
	if kind == SpecialActionTurnFaceUp && sa.Route != TurnFaceUpByManaCost {
		base = g.faceUpCostLessLocked(base, actor, card)
	}
	return g.applyCostModifiersLocked(base, q)
}

// SpecialActionChargesManaForEffect reports whether taking `sa` owes any
// mana at all (#5844): its printed cost has a mana component, or a
// special-action cost increase gives one to a cost that printed none.
// AbilityChargesManaForEffect's twin (#5382), and the one question the
// payment gate, the legal-move enumerator and the view ask instead of
// testing sa.Cost != "", so a tax the engine charges is never a payment
// a reader skipped. A pricing error answers true, so the caller goes on
// to the pricer and refuses where the pricer does.
//
// Caller must hold g.mu (read or write).
func (g *Game) SpecialActionChargesManaForEffect(actor uuid.UUID, card Card, kind SpecialActionKind, sa SpecialAction) bool {
	if sa.Cost != "" {
		return true
	}
	priced, err := g.SpecialActionManaCostForEffect(actor, card, kind, sa)
	return err != nil || !priced.Empty()
}

// manaAbilityCostQueryLocked builds the CostQuery for one activation of
// the CR 605 mana ability `ab` on `source` by `activator` — the mana
// twin of abilityCostQueryLocked (#1191), for the same reason: the
// manual activation path, the legal-move enumerator and the
// auto-tapper's planner must ask the board the same shaped question
// about the same click.
//
// Mana: true is the one difference from a CR 602 query — #1193's
// AbilityCostSubject.Mana, always false until this file set it,
// existing for exactly this so a predicate written before today (or
// tomorrow) says which kind of activation it means rather than being
// silently widened.
//
// A mana ability is always a battlefield permanent's — ManaAbilitiesForCard
// never reads a hand card — so FromZone is always the battlefield,
// unlike abilityCostQueryLocked's, which a caller passes in for #660's
// sake.
//
// Caller must hold g.mu.
func (g *Game) manaAbilityCostQueryLocked(activator uuid.UUID, source Card, ab ManaAbilityShape) CostQuery {
	return CostQuery{
		Game:       g,
		Card:       source,
		Controller: activator,
		FromZone:   ZoneBattlefield,
		Ability: &AbilityCostSubject{
			Label:   ab.Label,
			Exhaust: ab.Exhaust,
			Mana:    true,
		},
	}
}

// ManaAbilityManaCostForEffect is AbilityManaCostForEffect's twin for a
// CR 605 mana ability (#1191): the printed mana component of `ab`'s
// own activation cost — the Signet cycle's "{1}, {T}", Loot, the
// Pathfinder's exhaust "{G}, {T}" — priced through every
// activation-scoped cost modifier on the battlefield in CR 601.2f
// order.
//
// CR 605.1a makes a mana ability an activated ability, so Boom
// Scholar's "Exhaust abilities of other permanents you control cost
// {2} less to activate" reaches Loot's mana ability exactly as it
// reaches a CR 602 one — through the SAME activeCostModifiersLocked
// partition (CostModifier.Activations against CostQuery.Ability's
// nil-ness), unchanged by this function. Nothing about the order, the
// generic floor or the negative-amount refusal is mana-specific;
// what was missing was a query to hand the pass, which this builds.
//
// Three readers, mirroring AbilityManaCostForEffect's:
// ActivateManaAbility, which pays this and no other number; the
// legal-move enumerator's manaMoves, so a bot is never offered a mana
// activation the engine then refuses for want of mana (#544); and the
// auto-tapper (autoTapAbilityFor / materializePlanLocked), which must
// know a discounted mana component from a printed one before it can
// decide whether a source is plannable.
//
// Caller must hold g.mu (read or write).
func (g *Game) ManaAbilityManaCostForEffect(activator uuid.UUID, source Card, ab ManaAbilityShape) (ParsedCost, error) {
	return g.manaAbilityManaCostAfterLocked(activator, source, ab, 0)
}

// manaAbilityManaCostAfterLocked is ManaAbilityManaCostForEffect with
// `before` artifact activations assumed ahead of this one in the same
// payment (CostQuery.ArtifactActivationsBefore, #9681).
//
// Caller must hold g.mu (read or write).
func (g *Game) manaAbilityManaCostAfterLocked(activator uuid.UUID, source Card, ab ManaAbilityShape, before int) (ParsedCost, error) {
	base, err := ParseCost(ab.ManaCost)
	if err != nil {
		return ParsedCost{}, err
	}
	q := g.manaAbilityCostQueryLocked(activator, source, ab)
	q.ArtifactActivationsBefore = before
	if ab.ManaCost == "" && !g.costIncreaseApplicableLocked(q) {
		// Nothing to discount, exactly as the CR 602 twin: a tap-only
		// mana ability has no generic mana for a reduction to take off,
		// and only an activation cost INCREASE could give it some
		// (#5382; CR 605.3 makes a mana ability's activation follow
		// CR 602.2, so Skyseer's Chariot naming Sol Ring taxes its {T}).
		return base, nil
	}
	priced, err := g.applyCostModifiersLocked(base, q)
	if err != nil {
		return ParsedCost{}, err
	}
	if ab.ManaCost == "" && priced.Empty() {
		return base, nil
	}
	return priced, nil
}

// costIncreaseApplicableLocked reports whether any activation cost
// INCREASE bears on the activation q describes (#5382): a board,
// command-zone or planar modifier with CostModifier.Activations, or the
// ability's own clause, whose AppliesTo admits it. It is the gate the
// two activation pricers put in front of the CR 601.2f pass for a cost
// with no mana component — the {T}-only, sacrifice-only, crew and
// loyalty costs that are most of the catalog — so a board with no
// "costs {N} more to activate" on it prices them as it always did,
// without running the reductions over a cost they cannot touch.
//
// The special-action pricer asks it too (#5844), for a special action
// with no printed mana cost: q's own announcement kind partitions the
// modifiers (pricesAnnouncement), so there the question is about
// special-action increases only — Exiled Doomsayer's on a morph cost.
//
// An increase whose AppliesTo panics is not this function's problem:
// amountFor runs the same predicate again inside the pass. One whose
// amount would be negative still reads as applicable here, so the pass
// runs and refuses it, exactly as for a printed mana cost.
//
// Caller must hold g.mu.
func (g *Game) costIncreaseApplicableLocked(q CostQuery) bool {
	for _, bm := range g.activeCostModifiersLocked(q) {
		if bm.modifier.Kind != CostIncrease {
			continue
		}
		mq := q
		mq.Source = bm.source
		if !bm.modifier.ReadsTargets {
			mq.Targets = nil
		}
		if bm.modifier.AppliesTo == nil || bm.modifier.AppliesTo(mq) {
			return true
		}
	}
	return false
}

// AbilityChargesManaForEffect reports whether one activation of `ab`
// owes any mana at all (#5382): its printed cost has a mana component,
// or an activation cost increase gives one to a cost that printed none
// (Skyseer's Chariot's "{2} more to activate" on a {T}-only ability, a
// crew ability or a loyalty ability). A pricing error answers true, so
// the caller goes on to the pricer and refuses where the pricer does.
//
// The one question every reader that used to test ab.Cost.Mana != ""
// asks instead — the activation's payment gate, the legal-move
// enumerator's affordability gate and the view's charged cost — so a
// tax the engine charges is never a payment a reader skipped.
//
// Caller must hold g.mu (read or write).
func (g *Game) AbilityChargesManaForEffect(activator uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape, targets []TargetRef) bool {
	if ab.Cost.Mana != "" {
		return true
	}
	priced, err := g.AbilityManaCostForTargetsForEffect(activator, source, zone, ab, targets)
	return err != nil || !priced.Empty()
}

// ManaAbilityChargesManaForEffect is AbilityChargesManaForEffect for a
// CR 605 mana ability: its printed ManaCost, or a tax on a tap-only one
// (#5382). Read by ActivateManaAbility, the enumerator's mana moves, the
// view's mana rows and the auto-tapper's planners.
//
// Caller must hold g.mu (read or write).
func (g *Game) ManaAbilityChargesManaForEffect(activator uuid.UUID, source Card, ab ManaAbilityShape) bool {
	if ab.ManaCost != "" {
		return true
	}
	priced, err := g.ManaAbilityManaCostForEffect(activator, source, ab)
	return err != nil || !priced.Empty()
}

// manaAbilityChargesManaGatedLocked is ManaAbilityChargesManaForEffect
// with the gather's gate (#7005): a tap-only mana ability owes no mana
// when no activation cost increase exists at all, which the gate asks
// once per gather instead of once per ability. The same answer:
// ManaAbilityManaCostForEffect returns the empty printed cost when no
// increase applies.
//
// Caller must hold g.mu (read or write).
func (g *Game) manaAbilityChargesManaGatedLocked(activator uuid.UUID, source Card, ab ManaAbilityShape, gate *ImposedSacrificeGate) bool {
	if ab.ManaCost == "" && !gate.manaTaxesExistLocked(g) {
		return false
	}
	return g.ManaAbilityChargesManaForEffect(activator, source, ab)
}

// ManaAbilityChargesManaWith is manaAbilityChargesManaGatedLocked for
// the view (#7065, perf4): one gate for a whole projection, so a tap-only
// mana ability on a board with no activation cost increase is answered
// without pricing it. A nil gate asks every time. Only for a pass that
// does not change the game.
//
// Caller must hold g.mu (read or write).
func (g *Game) ManaAbilityChargesManaWith(gate *ImposedSacrificeGate, activator uuid.UUID, source Card, ab ManaAbilityShape) bool {
	return g.manaAbilityChargesManaGatedLocked(activator, source, ab, gate)
}

// ApplyCostModifiers is the read-locked public surface: price `base`
// through the board's cost modifiers without casting anything. Used
// by the auto-tap preview endpoint so the plan the client is shown
// is a plan for the price the cast will actually charge.
//
// Callers must NOT hold g.mu.
func (g *Game) ApplyCostModifiers(base ParsedCost, q CostQuery) (ParsedCost, error) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	q.Game = g
	return g.applyCostModifiersLocked(base, q)
}

// ApplyCostModifiersForEffect is the *ForEffect twin for callers
// already under g.mu — the S31 legal-move enumerator, which runs
// inside ReadSnapshot and has to price the casts it offers at the
// board's real prices or it will advertise moves the engine then
// rejects for insufficient mana.
//
// Read-only, same contract as AutoTapForCostForEffect.
func (g *Game) ApplyCostModifiersForEffect(base ParsedCost, q CostQuery) (ParsedCost, error) {
	q.Game = g
	return g.applyCostModifiersLocked(base, q)
}

// amountFor evaluates one bound modifier against the cast. Returns
// (amount, applies, error). `applies` is false when the predicate
// declined or the amount came out zero — a zero-amount modifier is
// not an error, it just does nothing (Animar with no counters,
// Damping Sphere on the turn's first spell).
func amountFor(bm boundCostModifier, q CostQuery, cost ParsedCost) (int, bool, error) {
	q.Source = bm.source
	q.Cost = cost
	// §13: targets are shown only to a modifier that says it reads
	// them, so the engine and the enumerator can never disagree about
	// a modifier that forgot to say so.
	if !bm.modifier.ReadsTargets {
		q.Targets = nil
	}
	// #9406: and the same for the announced X.
	if !bm.modifier.ReadsX {
		q.XValue = 0
	}
	// A Unit is an increase's or a reduction's shape (open question 3,
	// #4707). On any other kind, or carrying an {X} no announcement could size, or a hybrid
	// or Phyrexian symbol whose payment no printed increase defines
	// (§16), there is no honest price: refuse, as for a negative
	// amount.
	if why := bm.modifier.UnitProblem(); why != "" {
		return 0, false, fmt.Errorf("%w: %q on %s declares %s",
			ErrCostModifier, bm.modifier.Label, bm.source.Name, why)
	}
	if bm.modifier.AppliesTo != nil && !bm.modifier.AppliesTo(q) {
		return 0, false, nil
	}
	if bm.modifier.Amount == nil {
		return 0, false, nil
	}
	n := bm.modifier.Amount(q)
	if n < 0 {
		return 0, false, fmt.Errorf("%w: %q on %s returned %d",
			ErrCostModifier, bm.modifier.Label, bm.source.Name, n)
	}
	return n, n > 0, nil
}

// increaseBy adds `n` units of an increase to a cost: `n` generic
// mana when unit is nil, and otherwise `n` copies of the unit's
// generic and coloured requirements — strive's {1}{W} twice is
// {2}{W}{W}. The coloured symbols join Required as ordinary
// requirements, which the payment solver already pays.
func increaseBy(cost ParsedCost, n int, unit *ParsedCost) ParsedCost {
	if n <= 0 {
		return cost
	}
	if unit == nil {
		cost.Generic += n
		return cost
	}
	out := cost
	out.Generic += n * unit.Generic
	if len(unit.Required) > 0 {
		req := make([]ColorRequirement, 0, len(cost.Required))
		req = append(req, cost.Required...)
		for i := 0; i < n; i++ {
			req = append(req, unit.Required...)
		}
		out.Required = req
	}
	// A Phyrexian or hybrid unit never gets here: amountFor refuses it
	// through UnitProblem before the increase pass runs.
	out.HasSnow = cost.HasSnow || unit.HasSnow
	return out
}

// reduceBy takes `n` units of a reduction off a cost: `n` generic mana when
// unit is nil, and otherwise `n` times the unit's mana, spent by
// reduceByManaCost (CR 118.7) so a coloured symbol takes its own colour
// first. The coloured twin of increaseBy (#4707, Flying Drone).
func reduceBy(cost ParsedCost, n int, unit *ParsedCost) ParsedCost {
	if unit == nil {
		return reduceGeneric(cost, n)
	}
	for i := 0; i < n; i++ {
		cost = reduceByManaCost(cost, *unit)
	}
	return cost
}

// reduceColorsOnly takes `n` times the unit's coloured symbols off a
// cost, each one mana of its own colour, and nothing where the cost has
// none of that colour left (CostModifier.UnitColorsOnly): the generic
// part is never touched.
func reduceColorsOnly(cost ParsedCost, n int, unit ParsedCost) ParsedCost {
	req := slices.Clone(cost.Required)
	for i := 0; i < n; i++ {
		for _, r := range unit.Required {
			req, _ = takeRequirement(req, r.Options[0])
		}
	}
	cost.Required = req
	return cost
}

// reduceGeneric spends `n` generic mana out of a cost, stopping at
// zero. Coloured requirements — including hybrid and Phyrexian ones,
// which are coloured requirements with an escape hatch, not generic
// mana — are untouched.
//
// The one rule this function exists to keep: a reduction that
// overshoots is not carried forward and does not start eating {B}.
//
// The generic mana announced for {X} is generic mana in the total
// cost too (CR 107.3a, 601.2f, 118.7a; #2701), so what the printed
// generic cannot absorb is kept on XReduced for a cost with {X}, and
// comes off XSlots*x when the cost is solved at the announced X
// (ParsedCost.GenericWithX). It is still never carried past the X:
// GenericWithX stops at zero. A cost with no {X} drops the rest.
func reduceGeneric(cost ParsedCost, n int) ParsedCost {
	if n <= 0 {
		return cost
	}
	out := cost
	if n >= out.Generic {
		if out.XSlots > 0 {
			out.XReduced += n - out.Generic
		}
		out.Generic = 0
		return out
	}
	out.Generic -= n
	return out
}

// raiseToMinimum implements a cost-setting effect: if the cost's
// total mana value is below `min`, add generic mana until it is
// exactly `min`. Already-expensive spells are untouched.
//
// Trinisphere's reminder text spells out the shape — "a spell that
// would cost {1}{B} to cast costs {2}{B} to cast instead" — and the
// part worth pinning is that the coloured half survives: the
// shortfall is paid in generic, so the {B} is still a {B}.
//
// X counts toward the total at the announced value (CR 202.3e), so
// a {X}{U} spell announced with X=2 already costs three and
// Trinisphere adds nothing.
//
// The floor is measured against the TOTAL COST (CR 601.2f), not the
// mana value, and the two differ on a monocoloured hybrid symbol: the
// player announces which half of a {2/W} they will pay (CR 601.2b),
// and the engine's payment path always pays the coloured half, so a
// {2/W} costs one mana here while it is worth two to the mana value
// (CR 202.3f). See totalManaWithX.
func raiseToMinimum(cost ParsedCost, min, xValue int) ParsedCost {
	if min <= 0 {
		return cost
	}
	total := cost.totalManaWithX(xValue)
	if total >= min {
		return cost
	}
	out := cost
	out.Generic += min - total
	return out
}

// ManaValue is the cost's mana value (CR 202.3) with {X} counted as
// zero (CR 202.3e — X is zero everywhere except on the stack). It is
// the one place the engine turns a parsed cost into a mana value;
// every card-side read goes through it, via Card.ManaValue,
// Card.ParsedManaValue or Card.ManaValueWithX.
//
// Symbol by symbol:
//
//   - {N} contributes N; {X} contributes 0 (CR 202.3e).
//   - {W} {U} {B} {R} {G} {C} and snow {S} contribute 1 each.
//   - A two-colour hybrid {W/U}, and a colourless hybrid {C/W},
//     contribute 1: the largest component is one mana (CR 202.3f).
//   - A monocoloured hybrid {2/W} contributes 2, its larger component
//     (CR 202.3f — "{2/B}{2/B}{2/B} is 6").
//   - Phyrexian {W/P} contributes 1 (CR 202.3g).
//
// This is the mana VALUE, not what the cast charges — for that see
// totalManaWithX, which counts a {2/W} as the one coloured mana the
// payment path actually takes.
func (c ParsedCost) ManaValue() int {
	mv := c.Generic
	for _, r := range c.Required {
		mv += r.ManaValue()
	}
	if c.folded.n > 0 {
		mv += c.folded.n * c.folded.req.ManaValue()
	}
	return mv
}

// ManaValueWithX is ManaValue with {X} counted at the announced
// value, which is what it is worth while the spell is on the stack
// (CR 202.3e).
func (c ParsedCost) ManaValueWithX(x int) int {
	return c.ManaValue() + c.XSlots*x
}

// totalManaWithX is the amount of mana the engine charges for the
// cost with {X} at the announced value: generic, plus X, plus one per
// Required slot. It deliberately counts a monocoloured hybrid {2/W}
// as ONE — the payment path pays every hybrid with its coloured half
// (see ColorRequirement), which is the nonhybrid equivalent the
// engine announces on the caster's behalf (CR 601.2b). A cost-setting
// effect (Trinisphere) measures this, not the mana value.
//
// A reduction already taken off the X (XReduced, #2701) is not
// charged, so it is not counted: Trinisphere measures what the spell
// "would cost" after every reduction.
func (c ParsedCost) totalManaWithX(x int) int {
	return c.GenericWithX(x) + c.requiredCount()
}

// OptionalCostTimes is how many times the announcement paid the spell's
// optional cost keyed `key` (OptionalCostTimesPaid, read off the
// announced indices). Zero for an activation.
func (q CostQuery) OptionalCostTimes(key string) int {
	return optionalCostTimesFor(CatalogKey(q.Card), q.OptionalCosts, key)
}

// ManaValue is the card's printed mana value, or zero when the cost
// can't be read. Lands parse to the zero cost and so are zero, which
// is right (CR 202.3a). A face-down permanent has no mana cost, so it
// is zero too (CR 708.2a, manaCostForValue).
//
// Deliberately printed-cost-only: cost modifiers, alternative costs
// and the commander tax all change what a spell COSTS and none of
// them change its mana value (CR 202.3).
func (c Card) ManaValue() int {
	mv, _ := c.ParsedManaValue()
	return mv
}

// ParsedManaValue is ManaValue that also reports whether the printed
// cost could be read. A predicate that must not match a card whose
// cost the engine cannot price ("target creature with mana value 3 or
// less" against a joined split-card cost) reads ok rather than
// treating the unreadable cost as zero, which would make every such
// card pass a ceiling it might not meet.
func (c Card) ParsedManaValue() (mv int, ok bool) {
	cost, err := ParseCost(manaCostForValue(c))
	if err != nil {
		return 0, false
	}
	return cost.ManaValue(), true
}

// manaCostForValue is the cost a MANA VALUE is computed from, which is
// the card's own printed cost for everything but three cases. It is the
// one place a card's mana value is decided, so a rule about WHICH cost
// counts goes here and every reader (Card.ManaValue,
// Card.ParsedManaValue, Card.ManaValueWithX, Game.ManaValueForEffect,
// the protection source's mana value) inherits it.
//
// CR 708.2a, CR 708.4, CR 202.3a: a face-down permanent, and a face-down
// spell on the stack, has no mana cost, so its mana value is 0 whatever
// card it hides (#4682). The card's own cost is the face it hides: an
// effect that compares mana values must not read it, and a view that
// ships the values must not tell. A caller that really wants the hidden
// card's cost (turning it face up, CR 701.40b and CR 702.37e, which show
// and pay it) reads Card.ManaCost, never a mana value. Only a CR 708.2
// object is zero: a card face down in EXILE is not one and keeps its
// printed cost (FaceDownKind.IsPermanentState).
//
// CR 712.8e: "While a nonmodal double-faced permanent has its back
// face up, it has only the characteristics of its back face. However,
// its mana value is calculated using the mana cost of its FRONT face."
//
// A `transform` back face prints no cost at all, and ParseCost("")
// succeeds as the zero cost — so without this, every permanent that
// transformed would have mana value 0. Reflection of Kiki-Jiki is mana
// value 3 off Fable of the Mirror-Breaker's {2}{R}, and "destroy target
// permanent with mana value 3 or less" has to agree.
//
// `transform` ONLY. CR 712.8f gives a modal DFC each face its own
// characteristics, cost included, so Sea Gate, Reborn really is mana
// value 0 and reading its front face here would make a land cost seven.
// Added in S46 (ADR 0079 decision 8, #343).
func manaCostForValue(c Card) string {
	if c.faceDownPermanent() {
		return ""
	}
	// S82 S9-20: "Treat this card's mana value as N while it's in your
	// graveyard" (Irrefutable Evidence, CardDef.GraveyardManaValue). A card
	// in a graveyard is the one whose arrival stampGraveyardArrival
	// recorded; every other destination clears it.
	if c.PutInGraveyardFrom != "" {
		if d := catalogDef(catalogKeyOf(&c)); d != nil && d.GraveyardManaValue > 0 {
			return "{" + strconv.Itoa(d.GraveyardManaValue) + "}"
		}
	}
	// CR 712.8g, 202.3c (ADR 0145): a melded permanent's mana value is
	// the sum of its cards' front-face mana values. A copy of one has
	// no cards behind it, and its printed cost is the back face's
	// none, so its mana value is 0 — which is what CR 712.8g says.
	if c.IsMelded() {
		return meldedManaCost(c)
	}
	if c.Layout == LayoutTransform && c.ActiveFace != 0 && len(c.Faces) > 0 {
		return perpetualManaCostOf(&c, c.Faces[0].ManaCost)
	}
	// S8-01: a perpetual change to the card's mana cost is its mana cost
	// (perpetual_mana_cost.go).
	return perpetualManaCostOf(&c, c.ManaCost)
}

// ManaValueWithX is the card's mana value as a spell on the stack,
// with {X} counted at x, the value chosen for it (CR 202.3e). Zero
// when the cost can't be read, like ManaValue.
func (c Card) ManaValueWithX(x int) int {
	cost, err := ParseCost(manaCostForValue(c))
	if err != nil {
		return 0
	}
	return cost.ManaValueWithX(x)
}

// ManaValueForEffect is the card's mana value where it is right now.
// It is the read to use for any card that might be a spell on the
// stack: a counterspell's "target spell with mana value N", a "whenever
// you cast a spell with mana value N or greater" trigger, the limit a
// cascade records. CR 202.3e: on the stack, {X} counts as the value
// chosen for it (a copy has the X of the spell it copies, CR 707.10).
// Everywhere else, {X} is zero, so for a card in any other zone this
// gives the same answer as Card.ParsedManaValue.
//
// ok is false when the printed cost can't be read, like
// Card.ParsedManaValue. A predicate should reject such a card rather
// than treat it as mana value zero.
//
// A face-down permanent, or a face-down spell, has no mana cost, so it
// reads 0 with ok true (CR 708.2a, CR 708.4, CR 202.3a; manaCostForValue).
//
// "On the stack" means the card is in the stack zone AND has a spell
// entry in StackMeta. The entry holds the announced X. A card that
// has left the stack keeps its InstanceID, but its entry is dropped
// when it leaves, so X no longer counts. Safe on a nil game, which
// reads X as zero.
//
// Caller must hold g.mu, like every other *ForEffect read.
func (g *Game) ManaValueForEffect(c Card) (mv int, ok bool) {
	cost, err := ParseCost(manaCostForValue(c))
	if err != nil {
		return 0, false
	}
	// S11-08: and the variables after X a spell announced (CR 107.3p).
	return cost.ManaValueWithX(g.announcedXOnStackLocked(c.InstanceID)) + g.announcedVarsOnStackLocked(c.InstanceID), true
}

// castManaValueLocked is the mana value of the spell `sc` on the stack,
// as the cast tally and "other spells you've cast this turn" count it
// (#2743): the X it was cast with (CR 202.3e), and 0 for a spell cast
// face down, which has no mana cost (CR 708.4, CR 202.3a; the read is
// ManaValueForEffect's, which answers 0 for it). ok is false when the
// cost can't be read. Caller must hold g.mu.
func (g *Game) castManaValueLocked(sc *Card) (int, bool) {
	return g.ManaValueForEffect(*sc)
}

// CastManaValueForEffect is castManaValueLocked for a catalog effect:
// the mana value a spell on the stack added to its caster's tally when
// it became cast. Caller must hold g.mu.
func (g *Game) CastManaValueForEffect(sc *Card) (int, bool) {
	return g.castManaValueLocked(sc)
}

// announcedXOnStackLocked is the X chosen for the spell `id` while it
// is on the stack, and zero for anything that isn't a spell on the
// stack (CR 202.3e).
func (g *Game) announcedXOnStackLocked(id uuid.UUID) int {
	if g == nil || g.Stack == nil || g.StackMeta == nil {
		return 0
	}
	item := g.StackMeta[id]
	if item == nil || item.XValue <= 0 || !g.Stack.Contains(id) {
		return 0
	}
	return item.XValue
}
