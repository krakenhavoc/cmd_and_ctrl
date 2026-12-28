package game

import (
	"slices"

	"github.com/google/uuid"
)

// exile_cost.go — #1221: exiling the SOURCE CARD as part of an
// activated ability's cost, the component `AbilityCost` was missing
// once abilities started functioning from a graveyard.
//
// #1228 gave it a second owner one ability kind over —
// ManaAbilityShape.ExileSelf, the Spirit Guides' "Exile this card
// from your hand: Add {R}" — so the validator and the payer below
// take the zone and the bit rather than an AbilityCost. One clause,
// two owners, the way SacrificeOther, RemoveCounters, TapOthers and
// DiscardCards each are: a component declared twice is a component
// that can be paid two ways, and the CR 903.9 answer, the CR 601.2h
// indivisible step and the "the payment IS the source, so nothing
// goes on the wire" property are each written once.
//
// Three keywords print it, all of them from the graveyard and all of
// them in the same words:
//
//	scavenge     "Exile this card from your graveyard: Put a number
//	             of +1/+1 counters equal to this card's power on
//	             target creature."            CR 702.97a
//	embalm       "Exile this card from your graveyard: Create a
//	             token that's a copy of it, except …"  CR 702.128a
//	eternalize   the same, 4/4 black Zombie.  CR 702.129a
//
// It is DiscardSelf one zone over (discard_cost.go), and it is a
// second bit rather than a zone parameter on one "the source pays
// itself" component because the two are different rules. Discarding
// is a CR 701.9 keyword action with its own event, its own cause and
// its own CR 614 window over the hand→graveyard move; exiling as a
// cost is a plain CR 406 zone change with none of that. The shared
// part — "the payment is the source, so nothing is announced and
// nothing goes on the wire" — is the part both get for free by being
// a bool.
//
// The payment goes through routeCardToZoneLocked like every other
// exit, and MustSettleNow is set for the reason the discard cost sets
// it: CR 602.2b activates an ability in one indivisible step, so a
// cost may not stop to ask a question. A commander scavenged out of
// its owner's graveyard still gets its CR 903.9 answer: the owner is
// asked BEFORE the payment (#1397, cost_commander_choice.go) and the
// move carries what they said.
//
// #1404 gave the CR 602 owner a second zone: "Exile this artifact:"
// (Perpetual Timepiece, Feldon's Cane), "Exile this creature:"
// (Hanged Executioner, Nyx Weaver) — the component paid by a PERMANENT
// leaving the battlefield. The bit is the same and so is the rule it
// states (the source is the payment, nothing is picked, nothing goes on
// the wire); what the ability's declared zone decides is where the card
// is exiled FROM. On the battlefield leg the one exit primitive takes
// its battlefield arm (battlefieldExitLocked: the CR 603.10 last-known
// information and the CR 400.7 forget) and emits the ordinary
// leaves-the-battlefield event. It is not a sacrifice (no
// EventSacrifice) and it does not die (exile is not a graveyard), so
// "whenever a creature dies" never sees it and "whenever a permanent
// leaves the battlefield" always does. A commander paid this way is
// asked exactly as a scavenged one is — before the payment, by the
// #1397 gate, which already lists the source among the cards the
// payment moves — so both legs settle now and neither pauses.

// ExileSelfZoneSupported reports whether a CR 602 activated ability's
// ExileSelf component can be paid from `z` (#1404): the graveyard
// (scavenge, embalm and eternalize's "Exile this card from your
// graveyard", #1221), the battlefield (Perpetual Timepiece's "Exile
// this artifact", #1404) or, since #3520, the hand (Emrakul, the
// Exigent Doom's "{3}, Exile this card from your hand"). effects.Register
// refuses the component on an ability that functions from anywhere else,
// at boot, and the validator below refuses an activation from anywhere
// else at runtime — one predicate, so the two cannot disagree.
//
// The hand was left out until Emrakul because the only printed "Exile
// this card from your hand" then was a MANA ability (the Spirit Guides,
// #1228), which has its own owner and its own validator below. An
// activated ability from the hand is the same move: the card is the
// activator's own (CR 108.4), the exile is a plain CR 406 move and not a
// discard, and the effect reads the card back out of exile by instance
// ID, where the cost put it.
func ExileSelfZoneSupported(z ZoneKind) bool {
	return z == ZoneBattlefield || z == ZoneGraveyard || z == ZoneHand
}

// validateExileSelfCostLocked checks a CR 602 activated ability's
// ExileSelf component without moving anything — the validate-all-then-
// pay discipline, so a refused activation never leaves a half-paid
// cost behind.
//
// The component FOLLOWS THE ABILITY'S ZONE (#1404): the source is
// exiled from wherever the ability was activated, which the activation
// path has already checked is a zone the ability functions from (CR
// 113.6), and whose non-battlefield arm has already checked the card is
// the activator's own (CR 108.4). So the one rule left here is that the
// zone is one the component can be paid from.
//
// Caller must hold g.mu.
func (g *Game) validateExileSelfCostLocked(srcZone ZoneKind, cost AbilityCost) error {
	if !cost.ExileSelf {
		return nil
	}
	if !ExileSelfZoneSupported(srcZone) {
		return ErrActivationZoneNotAllowed
	}
	return nil
}

// validateManaExileSelfCostLocked is the same check for a CR 605 mana
// ability (#1228): the Spirit Guides print "Exile this card from your
// HAND". The zone is read off the ability's own declaration rather
// than hard-coded, because the component names "this card" and CR
// 113.6 is what says which pile it is in — an ability that declared
// two zones would be exiled from whichever one holds it, and one that
// declared none never reaches here (effects.Register refuses
// ExileSelf on a battlefield-only mana ability at boot).
//
// Caller must hold g.mu.
func (g *Game) validateManaExileSelfCostLocked(srcZone ZoneKind, ab ManaAbilityShape) error {
	if !ab.ExileSelf {
		return nil
	}
	// The battlefield is a zone too: "{T}, Exile this artifact: Add {U}"
	// (Ether) pays with the permanent itself, which leaves through the
	// battlefield arm of the exit primitive like a sacrifice does.
	if !ManaAbilityFunctionsFromZone(ab, srcZone) {
		return ErrActivationZoneNotAllowed
	}
	return nil
}

// payExileSelfCostLocked pays an ExileSelf component: the source card
// leaves the zone it was activated from for exile.
//
// Paid beside the discards, at the very end of the cost block, for
// the same reason they are: it moves the source and so invalidates
// every pointer the payment block was holding. A CR 602 ability's
// Effect reads the card back by instance ID afterwards — scavenge
// wants its power, embalm wants the whole card to copy — and finds it
// in exile, which is where this put it. A mana ability has no effect
// to run, but its mint site has the same problem and solves it the
// same way: it snapshots the card before this runs (#1212's
// ManaSourceKinds) rather than reading a pointer this invalidated.
//
// Caller must hold g.mu.
func (g *Game) payExileSelfCostLocked(playerID, sourceID uuid.UUID, exileSelf bool, answers map[uuid.UUID]bool) error {
	if !exileSelf {
		return nil
	}
	_, err := g.routeCardToZoneLocked(zoneRoute{
		CardID: sourceID,
		Dst:    ZoneExile,
		Actor:  playerID,
		Source: sourceID,
		Cause:  MoveCause{Kind: MoveCauseCost, Controller: playerID},
		// CR 601.2h / 602.2b: paying a cost is part of one
		// indivisible step, so the window over this move settles
		// itself rather than pausing on a player prompt — the bit
		// DiscardCauseCost sets for the discard half.
		MustSettleNow: true,
		// #1397: the owner's CR 903.9 answer, asked before the
		// payment began (cost_commander_choice.go).
		commanderAnswer: commanderAnswerFor(answers, sourceID),
	})
	return err
}

// payAbilityExileSelfLocked is payExileSelfCostLocked for a CR 602
// activated ability, exiling the source from the zone the ability was
// activated from — its graveyard (#1221) or the battlefield (#1404).
// routeCardToZoneLocked finds the zone itself, so the two legs are one
// call. Caller must hold g.mu.
func (g *Game) payAbilityExileSelfLocked(playerID, sourceID uuid.UUID, ab ActivatedAbilityShape, answers map[uuid.UUID]bool) error {
	return g.payExileSelfCostLocked(playerID, sourceID, ab.Cost.ExileSelf, answers)
}

// ExileCost is "Exile N cards from your hand" or "Exile N cards from
// your graveyard" as a cost component (#1283, #1297) — the clause the
// activator picks the cards for:
//
//	Cadaverous Bloom   "Exile a card from your hand: Add {B}{B} or {G}{G}."
//	Grim Lavamancer    "{R}, {T}, Exile two cards from your graveyard: …"
//	Moorland Haunt     "{W}{U}, {T}, Exile a creature card from your graveyard: …"
//	Holistic Wisdom    "{2}, Exile a card from your hand: …"
//
// It is DiscardCost's sibling one keyword action over (discard_cost.go)
// and deliberately NOT DiscardCost with a destination bolted on. The
// two share a shape — a count, a printed label, a predicate — and
// differ in the one way that matters: discarding is a CR 701.9 keyword
// action with its own event, its own cause and a CR 614 window that
// madness (CR 702.35a) watches; exiling a card as a cost is a plain
// CR 406 zone change with none of that. A card exiled to Cadaverous
// Bloom is not discarded, fires no EventDiscardCard and is invisible
// to madness — what a reused DiscardCost routed to exile would have
// got wrong the first time a Marauding Mako sat beside it.
//
// It is ExileSelf's sibling too, and not the same thing either:
// ExileSelf names the SOURCE (a Spirit Guide exiles itself), asks no
// question and sends nothing on the wire; this names OTHER cards, and
// the activator chooses them.
//
// Two owners: ManaAbilityShape.ExileCards (#1283, the mana ability —
// Cadaverous Bloom) and AbilityCost.ExileCards (#1297, the CR 602
// ability — Grim Lavamancer). The candidate walk, the validator and the
// payer below take the component, not the owner, so the second owner is
// a second caller and not a second implementation — the posture
// SacrificeOther, RemoveCounters, TapOthers and DiscardCards each keep.
//
// The ZONE is a field, not a second type, because the two printed
// forms are one rule read against two piles of the activator's own
// cards: both are CR 406 moves with no keyword action, both name "your"
// cards (CR 108.4 — no other player's pile is ever readable here), and
// neither targets (CR 601.2h pays a cost, it does not choose one). What
// differs is only where the walk looks.
type ExileCost struct {
	// N is how many cards the clause exiles. At least one;
	// effects.Register refuses a zero or negative count, for the
	// reason DiscardCost.N gives.
	N int

	// Label is the clause as printed, without the verb — "a card",
	// "a creature card", "two cards". Shown in the client's picker.
	Label string

	// From is the pile the cards are exiled FROM: ZoneHand or
	// ZoneGraveyard, always the activator's own. The zero value reads
	// as the hand, which is what every #1283 declaration meant before
	// the field existed; read it through Zone(). effects.Register
	// refuses any other zone at boot.
	//
	// ZoneExile is the one other pile, and a different move (#5457):
	// "Put a card an opponent owns from exile into that player's
	// graveyard" (Void Attendant and the other Processors). The walk
	// reads the shared exile zone for cards an OPPONENT owns, and the
	// payer puts each into its owner's graveyard instead of exiling it
	// (Processes). The count, the label, the predicate, the picks on
	// `exile_ids` and the validator are this component's own. A CR 602
	// ability with a printed count only; effects.Register refuses the
	// form anywhere else.
	//
	// ZoneStack is "Exile a spell you control" (Synthesis Pod, #5655):
	// the walk reads the stack for SPELLS the activator controls (never
	// an ability, never another player's spell), and the payer exiles
	// each pick off the stack through the one exit primitive, which
	// files the spell's CR 608.2h last-known record (stack_lki.go) and
	// retires its stack item. The spell does not resolve and is not
	// countered (CR 701.6 never applies). An effect reads "the exiled
	// spell's mana value" with Game.LastKnownSpellManaValueForEffect on
	// PaidCost.Exiled, the announced X counted (CR 202.3e). A CR 602
	// ability with a printed count only (ExilesSpell); build it with
	// effects.ExileASpellYouControl.
	From ZoneKind

	// Match is the clause's predicate. Nil matches any card in the
	// pile. READ-ONLY and runs under g.mu; it sees the card as it sits
	// in that pile — printed characteristics, because a card in a hand
	// or a graveyard has no layers applied.
	Match func(Card) bool

	// CountFromX is "exile X cards from your graveyard" as a spell's
	// additional cost (Skeletal Scrying, Harvest Pyre, Chill Haunting,
	// Haunting Misery; #1948, ADR 0189's 2026-10-16 amendment): the
	// count is the X announced with the cast (CR 601.2b, CR 107.3a), so
	// N is zero and Count(x) is the number the payment must name. One X
	// per spell (CR 107.3i): Skeletal Scrying's {X} in its mana cost is
	// the same number. The largest X a caster may announce is the number
	// of cards the walk offers (ExileCardsXCeilingForEffect, CR 118.3).
	// effects.Register allows it only on a cast's mandatory slot, never
	// on an ability, an optional cost or an either/or branch.
	CountFromX bool

	// CountOpponents is "exile cards from your graveyard equal to the number
	// of opponents you have" (Araumi of the Dead Tide's activated cost): the
	// count is the number of players still in the game other than the payer,
	// read as the activation is announced (CR 601.2b, CR 602.2b), so N is
	// zero and ExileCostCountForEffect is the number the payment must name.
	// A CR 602 ability only: effects.Register refuses it elsewhere. False is
	// every clause before it, additive.
	CountOpponents bool

	// AnyNumber is "exile any number of <kind> cards from your graveyard
	// with <a total>" (Baron Helmut Zemo's boast): the activator names as
	// many matching cards as they like, and SymbolTotal says how many are
	// enough. N is zero. A CR 602 ability only: effects.Register refuses it
	// on a cast and on a mana ability, whose views and pickers have no
	// room for a count that is not printed.
	AnyNumber bool

	// SymbolTotal is the threshold an AnyNumber clause reads: the chosen
	// cards must hold at least this many mana symbols of one colour among
	// their printed mana costs. Plain data (no func) so the clause adds no
	// closure route to Game. Nil with AnyNumber is "any number, no floor".
	SymbolTotal *ManaSymbolTotal

	// LinkToSource is "cards exiled with this" (CR 607.2a) for a cost that
	// exiles: each card is stamped Card.ExiledWith the object paying the
	// cost, as it lands in exile (Kylox's Voltstrider, #4452: "Collect
	// evidence 6: ... cast an instant or sorcery spell from among cards
	// exiled with it"). Read it with ExiledWithThis / Game.ExiledWithForEffect.
	// Meaningful on an ability's cost, and on a permanent spell's
	// graveyard exile (#5895, Gorex, the Tombshell: CR 607.2q), where the
	// cards are linked to the spell object and relinked to the permanent
	// it becomes (relinkCostExilesLocked); false (no link) for every other
	// clause, additive.
	LinkToSource bool
	// ExiledWithSource narrows a processing clause (From: ZoneExile) to
	// the cards exiled WITH the object paying the cost (CR 607.2a), and
	// reads them whoever owns them: Shelob, Dread Weaver's "Put a creature
	// card exiled with Shelob into its owner's graveyard" (#6092). The
	// link is Card.ExiledWith against the source object as it is now
	// (sourceObjectRefLocked), so a Shelob that left and came back is a
	// new object with no claim on what its earlier self exiled (CR 400.7).
	// The card still goes to its owner's graveyard, so an owner who has
	// left the game leaves it unpayable. False is every processing clause
	// before it ("a card an opponent owns"), additive.
	ExiledWithSource bool

	// ToLibraryBottom is "Put N cards from your graveyard on the bottom of
	// your library" as a CR 602 ability's cost (#6121, Battlefield
	// Scrounger's threshold ability): the same pick out of the activator's
	// own graveyard, but the payer puts each card on the bottom of its
	// owner's library instead of exiling it. Not an exile, so nothing is
	// recorded on PaidCost.Exiled and no exile watcher sees it. The cards
	// go in the order named, which is the owner's arrangement (CR 401.4:
	// the owner may arrange cards put in one position at the same time;
	// the payer of this cost is their owner). A CR 602 ability with a
	// printed count from the graveyard only; effects.Register refuses it
	// anywhere else. False is every clause before it, additive.
	ToLibraryBottom bool `json:",omitempty"`

	// MinCards is the floor of an AnyNumber clause on the NUMBER of cards:
	// "Exile one or more creature cards from your graveyard" (Corpseweft) is
	// AnyNumber with MinCards 1, so an empty pick does not pay the cost. It
	// is read by FloorMet beside the other floors. Zero is no count floor,
	// every clause before it, additive.
	MinCards int `json:",omitempty"`

	// ManaValueAtLeast is the other floor an AnyNumber clause may read:
	// the chosen cards' total mana value must be this or more. It is
	// collect evidence N (CR 701.59a, #5193: "exile any number of cards
	// from your graveyard with total mana value N or greater"), so a
	// clause that is payable only when the pile's whole total reaches N
	// (CR 701.59b). Each card's mana value is the one it has in the
	// graveyard: its printed cost (CR 202.3), a modal double-faced card's
	// front face (CR 712.8a, the face it has there) and an Adventurer
	// card's main characteristics (CR 715.4). Plain data, so the floor adds
	// no closure route to Game. Zero is no mana-value floor.
	ManaValueAtLeast int

	// CardTypesAtLeast is the third floor an AnyNumber clause may read:
	// "with four or more card types among them" (Nethergoyf's escape,
	// #6084). The chosen cards must hold at least this many distinct card
	// types (CR 205.2a) among them, a card of two types counting each
	// (DistinctCardTypeCount). Each card's types are the ones it has in
	// the graveyard: its printed type line, a modal double-faced card's
	// front face (CR 712.8a). Plain data, so the floor adds no closure
	// route to Game. An alternative cost's graveyard exile only
	// (AlternativeCost.ExileAnyFromGraveyard); effects.Register refuses it
	// on every other clause. Zero is no card-type floor, every clause
	// before it, additive.
	CardTypesAtLeast int `json:",omitempty"`

	// ManaValueFromTargets is collect evidence X as a spell's additional
	// cost, "where X is the total mana value of the permanents this spell
	// targets" (Urgent Necropsy, #5240): an AnyNumber graveyard clause
	// whose floor is not printed but read off the announced targets. The
	// targets are chosen at CR 601.2c and the total cost is determined at
	// 601.2f, so CastSpell fixes the floor there
	// (CollectEvidenceTargetsFloorForEffect) and checks the cards on
	// exile_ids against it. ManaValueAtLeast stays zero. A cast's
	// mandatory slot only: effects.Register refuses it on an ability, an
	// optional cost and an either/or branch. Plain data, so it adds no
	// closure route to Game.
	ManaValueFromTargets bool

	// CountIsX is "Exile X <kind> cards from your graveyard" as an
	// ACTIVATED ability's cost, where X appears nowhere else in the cost
	// (Winter, Cursed Rider's exhaust: "{2}{U}{B}, {T}, Exile X artifact
	// cards from your graveyard: Each other nonartifact creature gets
	// -X/-X", #4464). The activator announces X (CR 107.3a, CR 602.2b) by
	// naming that many matching cards, so it is an AnyNumber clause with no
	// floor: any number of the pile's matching cards, none included, and X
	// is the number named. The effect reads it back as the number of cards
	// the cost exiled (Context.Exiled). N is zero and neither floor is set;
	// effects.Register refuses the flag without AnyNumber, with a floor, and
	// anywhere but a CR 602 ability. The picker is the any-number picker the
	// client already has (exile_cost_any_number), so the wire is unchanged.
	// Build it with effects.ExileXFromGraveyardAsCost.
	CountIsX bool

	// TopOnly is "Exile the top <kind> card of your graveyard" (#6194:
	// Zombie Scavengers, Necratog, Alms, Nature's Kiss): the clause names
	// no card of the payer's choosing, but the topmost N cards of the pile
	// that match it (CR 404.2: a graveyard is kept in order, and the
	// last card of Zone.Cards is its top). The walk offers exactly those,
	// so the picker, the payable check and the validator agree. A
	// graveyard clause with a printed count only; effects.Register
	// refuses it elsewhere. False is every clause before it, additive.
	TopOnly bool

	// SingleGraveyard is "Exile two creature cards from a single graveyard"
	// (Night Soil, S82 #5458): the clause reads EVERY player's graveyard,
	// not only the activator's, and the N cards named must all come from
	// one of them (CR 601.2h, 602.2b: the cost is paid as named or not at
	// all; CR 118.3: a graveyard holding fewer than N matching cards can't
	// pay it). The walk offers only the cards of graveyards that hold N or
	// more matches, so the payable check is the count test it always was.
	// A CR 602 ability with a printed count from the graveyard only;
	// effects.Register refuses it anywhere else. False is every clause
	// before it, additive.
	SingleGraveyard bool `json:",omitempty"`

	// ManaValueX is "Exile an artifact card with mana value X from your
	// graveyard" as a CR 602 ability's cost beside an {X} (#5458, S82:
	// Osgir, the Reconstructor's "{X}, {T}, Exile an artifact card with
	// mana value X from your graveyard: Create two tokens that are copies
	// of the exiled card"). X is announced with the activation (CR 107.3a,
	// CR 602.2b) and the one card named must have that mana value (CR
	// 202.3, the card as it is in the graveyard), so the card IS the
	// announcement: ActivateCatalogAbility reads X off it, as it does for
	// the CountIsX form, and the {X} is paid at that value. N is 1.
	// effects.Register refuses it anywhere but a CR 602 ability's
	// one-card graveyard clause. Plain data, false for every clause
	// before it, additive.
	ManaValueX bool `json:",omitempty"`

	// SameArtist and DistinctNames are a set rule over the N cards named:
	// "with the same artist and different names" (Greatest Show in the
	// Multiverse, S82 GAP12, #6479). SameArtist needs one illustrator
	// credited on every named card's printing (CardsShareAnArtist);
	// DistinctNames needs no two to share a name (CardNamesDiffer). Read
	// through SetRuleMet by the validator, the payable check and the bot's
	// pick (ExileCostSetPickForEffect), so they cannot disagree (#544).
	// Plain data: no closure route to Game. A cast's mandatory outside
	// clause only (effects.Register). False is every clause before them,
	// additive.
	SameArtist    bool `json:",omitempty"`
	DistinctNames bool `json:",omitempty"`
}

// ExileManaValueX reports the "exile a card with mana value X" form
// (ExileCost.ManaValueX). Nil-safe.
func ExileManaValueX(e *ExileCost) bool {
	return e != nil && e.ManaValueX
}

// exileManaValueXLocked is the mana value (CR 202.3) of the one card a
// ManaValueX clause names, as it sits in the activator's graveyard: the
// X that payment announces. ok is false for any other clause, for a
// payment that does not name exactly one card, and for a card that is not
// in that pile or whose cost cannot be read.
//
// Caller must hold g.mu.
func (g *Game) exileManaValueXLocked(playerID uuid.UUID, cost *ExileCost, ids []uuid.UUID) (int, bool) {
	if !ExileManaValueX(cost) || len(ids) != 1 {
		return 0, false
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return 0, false
	}
	c := findZoneCard(g.exileCostPileLocked(p, cost), ids[0])
	if c == nil {
		return 0, false
	}
	return c.ParsedManaValue()
}

// ExileManaValueXForEffect is exileManaValueXLocked for the legal-move
// enumerator and the view. Pure read; caller holds g.mu.
func (g *Game) ExileManaValueXForEffect(playerID uuid.UUID, cost *ExileCost, ids []uuid.UUID) (int, bool) {
	return g.exileManaValueXLocked(playerID, cost, ids)
}

// TotalManaValue is the sum of `cards`' mana values as they sit in a
// hand or a graveyard (Card.ManaValue: the printed cost, which for a
// card in one of those zones is the front face's). The total collect
// evidence reads (CR 701.59a).
func TotalManaValue(cards []Card) int {
	n := 0
	for _, c := range cards {
		n += c.ManaValue()
	}
	return n
}

// FloorMet reports whether `cards` reach an AnyNumber clause's floors:
// its mana-symbol total (ManaSymbolTotal), its total mana value
// (ManaValueAtLeast, collect evidence) and its card types among them
// (CardTypesAtLeast, #6084). The ONE test the validator, the payable
// check, the bot's pick and an effect's collect evidence prompt
// (effects.CollectEvidence) read, so they cannot disagree (#544). A nil
// clause, or one with no floor, is met by anything.
func (e *ExileCost) FloorMet(cards []Card) bool {
	if e == nil {
		return true
	}
	if e.CardTypesAtLeast > 0 && DistinctCardTypeCount(cards) < e.CardTypesAtLeast {
		return false
	}
	return len(cards) >= e.MinCards && e.SymbolTotal.Met(cards) && TotalManaValue(cards) >= e.ManaValueAtLeast
}

// CardTypesOf is the card types (CR 205.2a) `c` has as it sits in a hand
// or a graveyard: its printed characteristics, the front face of a modal
// double-faced card (CR 712.8a). The types "card types among them" reads,
// and what the view ships beside a card-type floor so the client counts
// what the engine counts.
func CardTypesOf(c Card) []string {
	return append([]string(nil), printedShared(&c).Types...)
}

// DistinctCardTypeCount is the number of distinct card types among
// `cards` (CardTypesOf): "four or more card types among them" (#6084). A
// card of two types counts both; two cards of one type count it once.
func DistinctCardTypeCount(cards []Card) int {
	seen := map[string]bool{}
	for _, c := range cards {
		for _, t := range CardTypesOf(c) {
			seen[t] = true
		}
	}
	return len(seen)
}

// onlyCardTypeFloor reports whether the clause's one floor is its card
// types: no symbol total, mana value or card count beside it. The bot's
// pick may then skip a card that adds no new type. Nil-safe.
func (e *ExileCost) onlyCardTypeFloor() bool {
	return e != nil && e.CardTypesAtLeast > 0 && e.SymbolTotal == nil && e.ManaValueAtLeast == 0 && e.MinCards == 0
}

// ManaSymbolTotal is "<N> or more <colour> mana symbols among their mana
// costs": a hybrid or Phyrexian symbol that offers the colour counts once,
// as it does for devotion (CR 700.5, CR 107.4). A card with no mana cost
// has none (CR 202.1b).
type ManaSymbolTotal struct {
	// Color is the colour letter, "B" for black.
	Color string
	// AtLeast is the floor the chosen cards' symbols must reach.
	AtLeast int
}

// Total is the number of the colour's mana symbols among the printed mana
// costs of `cards`. Nil-safe.
func (t *ManaSymbolTotal) Total(cards []Card) int {
	if t == nil {
		return 0
	}
	n := 0
	for _, c := range cards {
		n += c.ColorSymbols(t.Color)
	}
	return n
}

// Met reports whether `cards` reach the floor. Nil is no floor.
func (t *ManaSymbolTotal) Met(cards []Card) bool {
	return t == nil || t.Total(cards) >= t.AtLeast
}

// Count is how many cards the clause exiles at the announced X: N for
// a printed count, X itself for CountFromX. Nil-safe.
func (e *ExileCost) Count(x int) int {
	if e == nil {
		return 0
	}
	if e.CountFromX {
		return x
	}
	return e.N
}

// ExileCostCountForEffect is how many cards `cost` makes `playerID` exile
// right now: N for a printed count, the number of opponents still in the
// game for CountOpponents. An X form is read through Count. Caller must
// hold g.mu (read or write).
func (g *Game) ExileCostCountForEffect(playerID uuid.UUID, cost *ExileCost) int {
	if cost == nil {
		return 0
	}
	if !cost.CountOpponents {
		return cost.N
	}
	n := 0
	for _, p := range g.Seats {
		if p != nil && !p.Eliminated && p.ID != playerID {
			n++
		}
	}
	return n
}

// Zone is the pile the clause exiles from: ZoneHand when From is unset,
// otherwise From. Nil-safe.
func (e *ExileCost) Zone() ZoneKind {
	if e == nil || e.From == "" {
		return ZoneHand
	}
	return e.From
}

// ExileCostZoneSupported reports whether an ExileCost may name `z`.
// The hand and the graveyard are the two piles printed cards exile
// from; effects.Register refuses the rest at boot rather than shipping
// a clause the candidate walk would never find a card for.
func ExileCostZoneSupported(z ZoneKind) bool {
	return z == ZoneHand || z == ZoneGraveyard || z == ZoneExile || z == ZoneStack || z == ZoneOutside
}

// ExilesSpell reports whether the clause is "exile a spell you control"
// (From: ZoneStack, #5655) rather than an exile out of a pile of cards.
// Nil-safe.
func (e *ExileCost) ExilesSpell() bool {
	return e != nil && e.From == ZoneStack
}

// Processes reports whether the clause is "put a card an opponent owns
// from exile into that player's graveyard" (From: ZoneExile, #5457)
// rather than an exile out of the activator's own hand or graveyard.
// Nil-safe.
func (e *ExileCost) Processes() bool {
	return e != nil && e.From == ZoneExile
}

// Matches reports whether `c` could pay this clause. Nil-safe on both
// the clause and the predicate.
func (e *ExileCost) Matches(c Card) bool {
	if e == nil {
		return false
	}
	if e.Match == nil {
		return true
	}
	return e.Match(c)
}

// exileCostPileLocked is the zone the clause reads for `p` — their hand
// or graveyard, or the shared exile zone for a processing clause — or
// nil for a zone the component does not support. Caller must hold g.mu.
func (g *Game) exileCostPileLocked(p *Player, cost *ExileCost) *Zone {
	if p == nil {
		return nil
	}
	switch cost.Zone() {
	case ZoneHand:
		return p.Hand
	case ZoneGraveyard:
		return p.Graveyard
	case ZoneExile:
		return g.Exile
	case ZoneStack:
		return g.Stack
	case ZoneOutside:
		// S82 GAP12: "cards you own from outside the game" — the payer's
		// own container (ADR 0191/0198), which only they can see.
		return p.Sideboard
	}
	return nil
}

// exileCostOwnerOKLocked is the ownership half of the walk. A hand or a
// graveyard holds only its owner's cards, so there is nothing to ask;
// the exile zone is shared, and a processing clause reads "a card an
// OPPONENT owns": never the activator's own card, and never a card
// whose owner has left the game (it has no graveyard to go to).
// A face-down card is a card an opponent owns too: ownership is not a
// characteristic, so a clause with no predicate offers it (see
// processedCardLocked). The stack is shared too, and "a spell you
// control" (ExilesSpell) reads the spell's controller.
// Caller must hold g.mu.
func (g *Game) exileCostOwnerOKLocked(playerID, sourceID uuid.UUID, cost *ExileCost, c *Card) bool {
	if cost.ExilesSpell() {
		// "A spell you control": a spell's controller is its stack
		// item's (CR 112.2), whoever owns the card. A face-down spell
		// is a spell all the same.
		item := g.StackMeta[c.InstanceID]
		return item != nil && item.Kind == StackItemSpell && item.Controller == playerID
	}
	if cost.FromOutside() {
		// S82 GAP12: a copy of a card waiting outside the game to be cast
		// is not a card (CR 707.12), so it can't be one "you own".
		return !c.CardCopy
	}
	if !cost.Processes() {
		return true
	}
	if c.FaceDown && cost.Match != nil {
		// No characteristics to read a predicate against (CR 406.3).
		return false
	}
	if cost.ExiledWithSource {
		// #6092: "exiled with <this>", any owner's card (CR 607.2a).
		src := PermissionCardRef(g.sourceObjectRefLocked(sourceID))
		return src.ID != uuid.Nil && c.ExiledWith == src && c.Owner != uuid.Nil && g.playerByIDLocked(c.Owner) != nil
	}
	return c.Owner != uuid.Nil && g.IsOpponent(playerID, c.Owner) && g.playerByIDLocked(c.Owner) != nil
}

// ExileCostOptionsForEffect lists the cards in `playerID`'s hand or
// graveyard (whichever the clause names) that could pay `cost` right
// now, in pile order, excluding `sourceID` — a card cannot pay its own
// ability's cost twice, and a graveyard ability's "Exile another
// creature card from your graveyard" (Scrapheap Scrounger) says so in
// print. The view stamps it and the legal enumerator pays out of it, so
// the set a bot pays from and the set the engine accepts are computed
// once — the posture DiscardCostOptionsForEffect keeps next door.
//
// CALLER MUST ALREADY HOLD g.mu (read or write).
func (g *Game) ExileCostOptionsForEffect(playerID, sourceID uuid.UUID, cost *ExileCost) []uuid.UUID {
	if cost == nil || (cost.N <= 0 && !cost.CountFromX && !cost.AnyNumber && !cost.CountOpponents) {
		return nil
	}
	if cost.SingleGraveyard {
		return g.singleGraveyardExileOptionsLocked(playerID, sourceID, cost)
	}
	pile := g.exileCostPileLocked(g.playerByIDLocked(playerID), cost)
	if pile == nil {
		return nil
	}
	out := g.exileCostMatchesInPileLocked(playerID, sourceID, cost, pile)
	if cost.TopOnly {
		// #6194: only the topmost N matches, never one below them.
		out = topOfPileOrder(out, g.ExileCostCountForEffect(playerID, cost))
	}
	return out
}

// exileCostMatchesInPileLocked is the walk over one pile: every card in
// it, in pile order, that could pay `cost`, the source excluded. Caller
// must hold g.mu.
func (g *Game) exileCostMatchesInPileLocked(playerID, sourceID uuid.UUID, cost *ExileCost, pile *Zone) []uuid.UUID {
	// The clause's words read as its source's text says them
	// (costTextLocked, #3984).
	text := g.costTextLocked(sourceID)
	var out []uuid.UUID
	for i := range pile.Cards {
		c := pile.Cards[i]
		if c.InstanceID == sourceID || !g.exileCostOwnerOKLocked(playerID, sourceID, cost, &c) || !cost.Matches(lendCostText(text, c)) {
			continue
		}
		out = append(out, c.InstanceID)
	}
	return out
}

// exileCostGraveyardsLocked is every graveyard a SingleGraveyard clause
// reads, in seat order: each seated player still in the game (a player who
// has left takes their cards with them, CR 800.4a). Caller must hold g.mu.
func (g *Game) exileCostGraveyardsLocked() []*Zone {
	var out []*Zone
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.Graveyard == nil {
			continue
		}
		out = append(out, p.Graveyard)
	}
	return out
}

// singleGraveyardExileOptionsLocked is the walk for "from a single
// graveyard" (ExileCost.SingleGraveyard): the matching cards of every
// graveyard that holds at least the count on its own, graveyard by
// graveyard in seat order. A graveyard with fewer can't supply the whole
// payment, and the cards may not be split between graveyards, so none of
// its cards is offered. Caller must hold g.mu.
func (g *Game) singleGraveyardExileOptionsLocked(playerID, sourceID uuid.UUID, cost *ExileCost) []uuid.UUID {
	need := g.ExileCostCountForEffect(playerID, cost)
	var out []uuid.UUID
	for _, pile := range g.exileCostGraveyardsLocked() {
		if ids := g.exileCostMatchesInPileLocked(playerID, sourceID, cost, pile); len(ids) >= need {
			out = append(out, ids...)
		}
	}
	return out
}

// ExileCostGraveyardGroupsForEffect is a SingleGraveyard clause's options
// grouped by the graveyard they are in, each group with the graveyard's
// owner, in seat order: the payments the enumerator may choose between.
// Nil for any other clause. CALLER MUST ALREADY HOLD g.mu (read or write).
func (g *Game) ExileCostGraveyardGroupsForEffect(playerID, sourceID uuid.UUID, cost *ExileCost) []SeatCards {
	if cost == nil || !cost.SingleGraveyard {
		return nil
	}
	need := g.ExileCostCountForEffect(playerID, cost)
	var out []SeatCards
	for _, p := range g.Seats {
		if p == nil || p.Eliminated || p.Graveyard == nil {
			continue
		}
		if ids := g.exileCostMatchesInPileLocked(playerID, sourceID, cost, p.Graveyard); len(ids) >= need {
			out = append(out, SeatCards{Seat: p.ID, Cards: ids})
		}
	}
	return out
}

// ExileCostPayableForEffect reports whether the cards ExileCostOptionsForEffect
// offers can pay the clause at all: at least N of them, or, for an AnyNumber
// clause, enough to reach its floor (a symbol total, or collect evidence's
// total mana value, CR 701.59b). The view reads it for the
// "can't activate" reason and the bot enumerator for whether to offer the
// ability. CALLER MUST ALREADY HOLD g.mu (read or write).
func (g *Game) ExileCostPayableForEffect(playerID, sourceID uuid.UUID, cost *ExileCost) bool {
	if cost == nil {
		return true
	}
	ids := g.ExileCostOptionsForEffect(playerID, sourceID, cost)
	if cost.HasSetRule() {
		return g.ExileCostSetPickForEffect(playerID, sourceID, cost) != nil
	}
	if !cost.AnyNumber {
		return cost.CountFromX || len(ids) >= g.ExileCostCountForEffect(playerID, cost)
	}
	return cost.FloorMet(g.exileCostCardsLocked(playerID, cost, ids))
}

// exileCostCardsLocked resolves ids out of the pile the clause reads.
// Caller must hold g.mu.
func (g *Game) exileCostCardsLocked(playerID uuid.UUID, cost *ExileCost, ids []uuid.UUID) []Card {
	pile := g.exileCostPileLocked(g.playerByIDLocked(playerID), cost)
	var out []Card
	for _, id := range ids {
		c := findZoneCard(pile, id)
		if c == nil && cost.SingleGraveyard {
			c, _ = g.findInGraveyardsLocked(id)
		}
		if c != nil {
			out = append(out, *c)
		}
	}
	return out
}

// findInGraveyardsLocked finds `id` in the graveyards a SingleGraveyard
// clause reads, and the graveyard it is in. Caller must hold g.mu.
func (g *Game) findInGraveyardsLocked(id uuid.UUID) (*Card, *Zone) {
	for _, pile := range g.exileCostGraveyardsLocked() {
		if c := findZoneCard(pile, id); c != nil {
			return c, pile
		}
	}
	return nil, nil
}

// ExileCostCheapestSufficientForEffect picks cards, out of the options in
// the order given, until an AnyNumber clause's floor is reached, and reports
// whether it was. The bot's payment for a clause that has no printed count.
// CALLER MUST ALREADY HOLD g.mu (read or write).
//
// #6084: a clause whose one floor is its card types ("with four or more
// card types among them") takes only a card that adds a type the pick
// does not have yet, then drops any card the rest can do without, the
// costliest (latest in `ordered`) first, so the payment is a minimal one:
// no card in it could be kept back and the cost still be paid.
func (g *Game) ExileCostCheapestSufficientForEffect(playerID uuid.UUID, cost *ExileCost, ordered []uuid.UUID) ([]uuid.UUID, bool) {
	var out []uuid.UUID
	var cards []Card
	typesOnly := cost.onlyCardTypeFloor()
	for _, id := range ordered {
		if cost.FloorMet(cards) {
			break
		}
		for _, c := range g.exileCostCardsLocked(playerID, cost, []uuid.UUID{id}) {
			if typesOnly && DistinctCardTypeCount(append(cards[:len(cards):len(cards)], c)) == DistinctCardTypeCount(cards) {
				continue
			}
			out = append(out, id)
			cards = append(cards, c)
		}
	}
	if !cost.FloorMet(cards) {
		return out, false
	}
	if typesOnly {
		for i := len(cards) - 1; i >= 0; i-- {
			rest := append(append([]Card(nil), cards[:i]...), cards[i+1:]...)
			if cost.FloorMet(rest) {
				cards = rest
				out = append(append([]uuid.UUID(nil), out[:i]...), out[i+1:]...)
			}
		}
	}
	return out, true
}

// validateExileCardsCostLocked checks an ExileCards component without
// moving anything — the validate-all-then-pay discipline both
// activation paths keep.
//
// What it enforces, one rule per line of validateDiscardCostLocked:
//
//   - exactly cost.N ids, each distinct, each in the activator's own
//     hand or graveyard (the pile the clause names), each matching the
//     clause, none of them the source;
//   - none of them ALSO named to another component of the same payment
//     (`alsoSpent`, the discards) — one card pays one component
//     (CR 118.3). No printed card has both clauses on one ability, so a
//     client that sends the same card twice is confused rather than
//     clever;
//   - ids arriving for a cost with no exile component are rejected
//     rather than ignored, exactly as an unexpected discard_ids is.
//
// Caller must hold g.mu.
func (g *Game) validateExileCardsCostLocked(playerID, sourceID uuid.UUID, cost *ExileCost, chosen, alsoSpent []uuid.UUID) ([]uuid.UUID, error) {
	if cost == nil {
		if len(chosen) > 0 {
			return nil, ErrInvalidParam
		}
		return nil, nil
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return nil, ErrPlayerNotFound
	}
	if !cost.AnyNumber && len(chosen) != g.ExileCostCountForEffect(playerID, cost) {
		return nil, ErrInvalidParam
	}
	pile := g.exileCostPileLocked(p, cost)
	if pile == nil {
		return nil, ErrInvalidParam
	}
	if cost.SingleGraveyard && len(chosen) > 0 {
		// "From a single graveyard": the first card named says which one,
		// and every other card must be in it too (CR 601.2h).
		if _, gy := g.findInGraveyardsLocked(chosen[0]); gy != nil {
			pile = gy
		}
	}
	spent := make(map[uuid.UUID]bool, len(alsoSpent))
	for _, id := range alsoSpent {
		spent[id] = true
	}
	seen := make(map[uuid.UUID]bool, len(chosen))
	var named []Card
	for _, id := range chosen {
		if seen[id] || spent[id] || id == sourceID {
			return nil, ErrInvalidParam
		}
		seen[id] = true
		c := findZoneCard(pile, id)
		if c == nil {
			return nil, ErrCardNotFound
		}
		if !g.exileCostOwnerOKLocked(playerID, sourceID, cost, c) || !cost.Matches(lendCostText(g.costTextLocked(sourceID), *c)) {
			return nil, ErrInvalidParam
		}
		if cost.TopOnly && !slices.Contains(g.ExileCostOptionsForEffect(playerID, sourceID, cost), id) {
			// #6194: a matching card below the topmost N is not "the top".
			return nil, ErrInvalidParam
		}
		named = append(named, *c)
	}
	// "Any number of … with N or more <colour> mana symbols among their
	// mana costs", and collect evidence's "with total mana value N or
	// greater" (CR 701.59a): the cards named must reach the floor, or the
	// cost is not paid (CR 601.2h, 602.2b).
	if cost.AnyNumber && !cost.FloorMet(named) {
		return nil, ErrInvalidParam
	}
	// S82 GAP12: "with the same artist and different names".
	if !cost.SetRuleMet(named) {
		return nil, ErrInvalidParam
	}
	return append([]uuid.UUID(nil), chosen...), nil
}

// findZoneCard returns the card with `id` in `z`, or nil. A pointer
// into the live slice; the caller reads it and lets it go.
func findZoneCard(z *Zone, id uuid.UUID) *Card {
	if z == nil {
		return nil
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID == id {
			return &z.Cards[i]
		}
	}
	return nil
}

// payExileCardsCostLocked pays an ExileCards component: each named card
// leaves its owner's hand or graveyard for exile through the one exit
// primitive with MustSettleNow, so the CR 601.2h / CR 602.2b
// indivisible step cannot pause on a prompt. A commander exiled to
// Cadaverous Bloom or to Grim Lavamancer still gets its CR 903.9
// answer — asked before the payment (#1397) and carried in `answers`.
// NOT through discardCardsLocked: this is not a discard (see
// ExileCost).
//
// Caller must hold g.mu and have validated the list.
func (g *Game) payExileCardsCostLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID, answers map[uuid.UUID]bool) error {
	return g.payExileCardsCostLinkedLocked(playerID, sourceID, ids, answers, false)
}

// payExileCardsCostLinkedLocked is payExileCardsCostLocked with the cards'
// CR 607.2a link: when `link` is set (ExileCost.LinkToSource) every card
// exiled lands in exile "exiled with" the source OBJECT paying the cost
// (#4452, Kylox's Voltstrider's "cards exiled with it"), stamped as the card
// really arrives, so a commander that took the command zone is linked to
// nothing. The link names the object, not an ability row: a cost is not a
// resolving item.
//
// Caller must hold g.mu and have validated the list.
func (g *Game) payExileCardsCostLinkedLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID, answers map[uuid.UUID]bool, link bool) error {
	var ref PermissionCardRef
	if link {
		if epoch := g.cardObjectEpochLocked(sourceID); epoch >= 0 {
			ref = PermissionCardRef{ID: sourceID, Epoch: epoch}
		}
	}
	return g.payExileCardsCostToLocked(playerID, sourceID, ids, answers, ref)
}

// payExileCardsCostToLocked is the payer with the link named outright: each
// card lands in exile "exiled with" `ref`, or with nothing when `ref` is
// zero. A cast's graveyard exile that is LinkToSource passes the SPELL
// object (permanentSpellCostLinkLocked), which relinkCostExilesLocked moves
// to the permanent the spell becomes (CR 607.2q, Gorex, the Tombshell,
// #5895).
//
// Caller must hold g.mu and have validated the list.
func (g *Game) payExileCardsCostToLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID, answers map[uuid.UUID]bool, ref PermissionCardRef) error {
	for _, id := range ids {
		if _, err := g.routeCardToZoneLocked(zoneRoute{
			CardID:        id,
			Dst:           ZoneExile,
			Actor:         playerID,
			Source:        sourceID,
			Cause:         MoveCause{Kind: MoveCauseCost, Controller: playerID},
			MustSettleNow: true,
			ExiledWith:    ref,
			// #1397: see payExileSelfCostLocked.
			commanderAnswer: commanderAnswerFor(answers, id),
		}); err != nil {
			return err
		}
	}
	return nil
}

// PaidExile is one creature card a cost exiled from a graveyard, with the
// power it had there (PaidCost.ExiledPowers, #9535).
type PaidExile struct {
	ID uuid.UUID `json:"id"`
	// Power is not clamped at zero; that belongs to the reader.
	Power int `json:"power"`
}

// graveyardPowersLocked is PaidCost.ExiledPowers for the cards an exile cost
// is about to take: the power of each creature card among them that is in a
// graveyard, all read before the first one moves.
//
// Caller must hold g.mu for writing.
func (g *Game) graveyardPowersLocked(ids []uuid.UUID) []PaidExile {
	if len(ids) == 0 {
		return nil
	}
	g.RecomputeLayersIfStaleLocked() // Yixlid Jailer's removal is current
	var out []PaidExile
	for _, id := range ids {
		for _, p := range g.Seats {
			for i := range p.Graveyard.Cards {
				if c := &p.Graveyard.Cards[i]; c.InstanceID == id && c.IsCreature() {
					out = append(out, PaidExile{ID: id, Power: g.PowerAnywhereForEffect(*c)})
				}
			}
		}
	}
	return out
}

// payGraveyardToBottomCostLocked pays a ToLibraryBottom clause (#6121):
// each named card leaves its owner's graveyard for the bottom of that
// library, in the order named (CR 401.4), through the one exit primitive
// with MustSettleNow like every other cost (CR 601.2h / 602.2b). It is
// not an exile, so a commander put there is a commander put into a
// library, and CR 903.9a's command-zone offer is asked with the answers
// gathered before the payment (#1397).
//
// Caller must hold g.mu for writing and have validated the list.
func (g *Game) payGraveyardToBottomCostLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID, answers map[uuid.UUID]bool) error {
	for _, id := range ids {
		if _, err := g.routeCardToZoneLocked(zoneRoute{
			CardID:          id,
			Dst:             ZoneLibrary,
			ToBottom:        true,
			Actor:           playerID,
			Source:          sourceID,
			Cause:           MoveCause{Kind: MoveCauseCost, Controller: playerID},
			MustSettleNow:   true,
			commanderAnswer: commanderAnswerFor(answers, id),
		}); err != nil {
			return err
		}
	}
	return nil
}

// payProcessCostLocked pays a processing clause (ExileCost.Processes,
// #5457): each named card an opponent owns leaves exile for its owner's
// graveyard, through the one exit primitive with MustSettleNow like every
// other cost (CR 601.2h / 602.2b). It is not an exile and not a discard,
// and the mover is the activator, so "put into a graveyard from anywhere"
// watchers see an ordinary move with a cost's cause. A commander
// processed this way lands in the graveyard and is offered the command
// zone by the CR 903.9a state-based action, like one sacrificed to a cost.
//
// A face-down pick moves a card other than the one named
// (processedCardLocked).
//
// Caller must hold g.mu for writing and have validated the list.
func (g *Game) payProcessCostLocked(playerID, sourceID uuid.UUID, ids []uuid.UUID) ([]uuid.UUID, error) {
	moved := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		id = g.processedCardLocked(playerID, sourceID, id, ids, moved)
		if _, err := g.routeCardToZoneLocked(zoneRoute{
			CardID:        id,
			Dst:           ZoneGraveyard,
			Actor:         playerID,
			Source:        sourceID,
			Cause:         MoveCause{Kind: MoveCauseCost, Controller: playerID},
			MustSettleNow: true,
		}); err != nil {
			return moved, err
		}
		moved = append(moved, id)
	}
	return moved, nil
}

// processedCardLocked is the card a processing cost really moves for the
// pick `id`. A face-up card is itself. A FACE-DOWN card has no
// characteristics and can't be told from the cards exiled face down with
// it, so the player has only chosen its group, and the card is taken at
// random from that group (the Battle for Zendikar ruling on processing
// face-down cards: groups are told apart by what exiled them and when).
// The engine's record of a group is the owner plus the CR 607.2a link
// (Card.ExiledWith and the turn it was stamped), so cards with the same
// owner and link are one group; unlinked face-down cards of one owner
// are one group. Cards another pick of the same payment names or has
// already moved are left out, so two picks move two cards.
//
// A face-down card the PAYER may look at is not anonymous to them: CR 406.3
// lets a player allowed to look at a card exiled face down keep looking at
// it while it stays in exile, so they choose that very card (Jester's
// Scepter's "Put a card exiled with this artifact into its owner's
// graveyard", whose controller looked at the cards it exiled, S82 #5458).
//
// Caller must hold g.mu for writing (it draws from the game's RNG).
func (g *Game) processedCardLocked(playerID, sourceID, id uuid.UUID, named, moved []uuid.UUID) uuid.UUID {
	pick := findZoneCard(g.Exile, id)
	if pick == nil || !pick.FaceDown || (playerID != uuid.Nil && pick.IsKnownTo(playerID)) {
		return id
	}
	group := []uuid.UUID{id}
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.InstanceID == id || !c.FaceDown || c.Owner != pick.Owner ||
			c.ExiledWith != pick.ExiledWith || c.ExiledWithTurn != pick.ExiledWithTurn ||
			slices.Contains(named, c.InstanceID) || slices.Contains(moved, c.InstanceID) {
			continue
		}
		group = append(group, c.InstanceID)
	}
	if len(group) == 1 {
		return id
	}
	return g.ChooseAtRandomForEffect(RandomDraw{Player: playerID, Source: sourceID}, group, 1)[0]
}

// ColorSymbols is the number of mana symbols in the card's printed mana
// cost that offer `color` (a letter, "B"): a plain {B}, a hybrid {B/G}, a
// Phyrexian {B/P}, a {2/B}. Each symbol counts once however many colours it
// offers, which is CR 700.5's reading of "mana symbols of that colour among
// mana costs". A card with no mana cost, or an unreadable one, has none
// (CR 202.1b).
func (c Card) ColorSymbols(color string) int {
	cost, err := ParseCost(c.ManaCost)
	if err != nil {
		return 0
	}
	n := 0
	for _, req := range cost.Required {
		// #5986: {S} is not a {C} symbol, whatever its Options hold.
		if !req.SourceOnly() && slices.Contains(req.Options, color) {
			n++
		}
	}
	return n
}
