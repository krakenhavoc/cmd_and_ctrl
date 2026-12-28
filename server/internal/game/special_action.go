package game

import (
	"github.com/google/uuid"
)

// special_action.go — CR 116.2 special actions, ADR 0062 Decision 4.
//
// A special action is a game action a player takes WITHOUT using the
// stack and without passing priority. CR 116.2 lists them; seven are
// built here:
//
//	foretell      CR 116.2h, 702.143a  pay {2}, exile the card face down
//	suspend       CR 116.2f, 702.62a   pay the suspend cost, exile it with
//	                                   N time counters
//	plot          CR 702.170a          pay the plot cost, exile the card
//	                                   face up; it becomes plotted
//	turn_face_up  CR 116.2b, 708.6     pay a face-down permanent's morph
//	                                   cost and turn it face up
//	unlock        CR 116.2m, 709.5e    pay a locked door's cost and
//	                                   unlock it
//	companion     CR 116.2g, 702.139a  pay {3} and put your companion
//	                                   into your hand from outside the
//	                                   game (companion.go, ADR 0172)
//	ignore_effect CR 116.2d            sacrifice a permanent to ignore a
//	                                   static ability's effect until end
//	                                   of turn (ignore_effect.go, #1986)
//
// ONE VERB, not one per keyword. The rules group these precisely
// because their contract is identical — no stack, no announce, no
// response window, no targets — and four handlers would be four
// copies of `requirePriorityHolder`, four param blocks and four
// enumerator cases for a difference that is three fields wide (where
// the card is, when the window is open, and what it costs). That
// difference is three per-kind tables — specialActionZone, the TIMING
// TABLE below, and the `perform` switch at the bottom — and nothing
// else in the engine forks. ADR 0082 decision 6 added the zone table
// when turn_face_up arrived, which is the first kind whose card is
// not in a hand at all; the claim held.
//
// # The timing table
//
//	kind          rule                 window
//	foretell      CR 702.143a, 116.2h  any time you have priority during
//	                                   YOUR turn; LEGAL under split second
//	                                   (CR 702.61b)
//	suspend       CR 702.62a, 116.2f   any time you could begin to CAST the
//	                                   card — sorcery timing for a sorcery,
//	                                   instant timing for an instant — and
//	                                   therefore NOT legal under split
//	                                   second
//	turn_face_up  CR 702.37c, 116.2b   any time you have priority, on any
//	                                   turn, with anything on the stack;
//	                                   LEGAL under split second, for the
//	                                   same reason foretell is
//	plot          CR 702.170a          any time you have priority during
//	                                   YOUR main phase while the stack is
//	                                   empty — sorcery timing, whatever
//	                                   the card's own type or flash says
//	companion     CR 116.2g            the same window as plot: your main
//	                                   phase, priority, an empty stack;
//	                                   once per game
//	ignore_effect CR 116.2d            any time you have priority, on any
//	                                   turn, with anything on the stack;
//	                                   LEGAL under split second
//
// The split-second asymmetry is the one thing in this file that is
// easy to get wrong and invisible when you do. CR 702.61b stops
// players casting spells and activating abilities that are not mana
// abilities; it says nothing about special actions, so foretelling
// under a Trickbind is legal. Suspend is barred anyway — not by
// CR 702.61b but by its own wording, which imports every restriction
// on beginning to cast the card (CR 702.62c). ADR 0062 spells this
// out and tells the enumerator NOT to copy the `SplitSecondActive`
// early return that opens `legal/cast.go` and `legal/abilities.go`.

// SpecialActionKind is which CR 116.2 special action is being taken.
// The zero value is not a kind.
type SpecialActionKind string

const (
	// SpecialActionForetell is CR 116.2h / CR 702.143a — pay {2} and
	// exile a card from your hand face down.
	SpecialActionForetell SpecialActionKind = "foretell"

	// SpecialActionSuspend is CR 116.2f / CR 702.62a — pay the
	// suspend cost and exile a card from your hand with N time
	// counters on it.
	SpecialActionSuspend SpecialActionKind = "suspend"

	// SpecialActionTurnFaceUp is CR 116.2b / CR 708.6 — pay a
	// face-down permanent's morph cost and turn it face up.
	//
	// The first kind that is not a hand keyword: its card is on the
	// BATTLEFIELD, and the actor is its CONTROLLER rather than its
	// owner (CR 708.5). That is one more per-kind table
	// (specialActionZone) and nothing else — see ADR 0082 decision 6.
	SpecialActionTurnFaceUp SpecialActionKind = "turn_face_up"

	// SpecialActionPlot is CR 702.170a (a CR 116.2 special action) — pay the plot
	// cost and exile a card from your hand face up; it becomes
	// plotted, castable for free on a later turn (CR 702.170d). The
	// cast half is PlotExiledCardForEffect, shared with "it becomes
	// plotted" on Aven Interrupter (#1318); #1342 added the keyword.
	SpecialActionPlot SpecialActionKind = "plot"

	// SpecialActionUnlock is CR 116.2m / CR 709.5e (ADR 0103) — pay the
	// mana cost of a locked door of a Room you control to give it that
	// door's unlocked designation. Like turn_face_up its card is on the
	// BATTLEFIELD and the actor is its controller, and like
	// turn_face_up its offer is DERIVED from the card (UnlockOffers),
	// never declared, so an uncatalogued Room can be unlocked. One
	// offer per locked door; SpecialActionParams.Door picks which.
	SpecialActionUnlock SpecialActionKind = "unlock"
)

// SpecialAction is one CR 116.2 special action a card offers, as the
// catalog declares it. Pure data — no closures — so it rides
// CardDef, the wire and the enumerator without any of them learning
// what the kinds mean.
//
// Build one with effects.Foretell / effects.Suspend rather than by
// hand: the fixed halves of each keyword (foretell's {2}, the label
// shape the client renders) belong to the keyword and not to the
// card file.
type SpecialAction struct {
	// Kind is which special action this is.
	Kind SpecialActionKind

	// Cost is the mana cost of TAKING the action, in Scryfall brace
	// notation — always "{2}" for foretell (CR 702.143a), the printed
	// suspend cost for suspend. Empty is a free action, which
	// Lotus Bloom's "Suspend 3—{0}" really is.
	Cost string

	// CastCost is what the card costs to cast LATER, when the special
	// action opens a cast. Foretell's foretell cost (CR 702.143a);
	// empty for suspend, whose cast is free (CR 702.62b) and is
	// priced by the grant rather than by an offer the caster claims.
	CastCost string

	// Counters is how many time counters suspend exiles the card with
	// — the N of "Suspend N—cost" (CR 702.62a). Zero for foretell, and
	// zero for a suspend whose N is X (CountersFromX).
	Counters int

	// CountersFromX is "Suspend X—{X}{3}{U}. X can't be 0." (Aeon
	// Chronicler, #5537): the number of time counters is the X chosen as
	// the action is taken (CR 107.3d), paid in the cost's {X} and at least
	// one. Set only on a suspend offer, by effects.SuspendX; Counters is
	// zero then.
	CountersFromX bool

	// FaceUpCounter is megamorph's "turn it face up, then put a +1/+1
	// counter on it" (CR 702.37b) — the one thing turning a
	// permanent face up does beyond turning it face up. False for
	// plain morph, for disguise, and for every other kind.
	//
	// It rides the OFFER rather than being re-derived by the
	// performer, because TurnFaceUpOffer is the one place the
	// per-kind rule is written down and the performer must not open a
	// second door onto the card under a face-down object (ADR 0082
	// decision 4).
	FaceUpCounter bool

	// FaceUpMinusCounter is negamorph's "and put a -1/-1 counter on it"
	// (FaceDownCast.FaceUpMinusCounter), riding the offer as
	// FaceUpCounter does.
	FaceUpMinusCounter bool

	// Door is the door an `unlock` offer unlocks (ADR 0103). DoorNone
	// for every other kind.
	Door DoorSide

	// Route is which rule a turn_face_up offer is taken under (ADR 0189
	// decision 4). Empty for every other kind. A manifested or cloaked
	// card whose card also prints morph or disguise offers two, and
	// they can cost the same.
	Route TurnFaceUpRoute

	// Label is the menu row and the log line: "Foretell {2}",
	// "Suspend 1—{R}", "Turn face up {1}{U}".
	Label string

	// X is the value chosen for an {X} in Cost as the action is TAKEN
	// (CR 107.3d: "the value of X is chosen by the player taking the
	// special action immediately before they pay that cost"), #5249.
	// Zero on every offer: an offer is what a card makes available, and
	// nothing has been chosen yet. PerformSpecialAction stamps it on the
	// copy it hands the performer, so turnFaceUpLocked can put it on
	// EventTurnedFaceUp for the permanent's other abilities
	// (CR 702.168e).
	X int

	// Zone is where this OFFER is taken from when that is not the
	// kind's own zone (specialActionZone). Empty on every declared or
	// derived offer. Set only on an offer that a permanent's
	// SpecialActionGrant opened somewhere else, such as Fblthp, Lost on
	// the Range's plot from the top of your library (#1391, ADR 0062
	// amendment 2026-09-24). The cost query reads it, so a cost
	// modifier sees where the action is taken from.
	Zone ZoneKind

	// RevealColor is a turn_face_up offer whose cost is "reveal a
	// <colour> card in your hand" (#6249, FaceDownCast.FaceUpReveal):
	// the colour letter the revealed card must have. Empty on every
	// other offer. The card is named on SpecialActionParams.RevealID.
	RevealColor string

	// SacrificeAnotherCreature is a turn_face_up offer whose cost is
	// "sacrifice another creature" (S82, Gift of Doom,
	// FaceDownCast.FaceUpSacrificeAnotherCreature). The creature is named
	// on SpecialActionParams.SacrificeID.
	SacrificeAnotherCreature bool

	// DiscardCost is a turn_face_up offer whose cost is "discard a card"
	// (S82, Gathan Raiders, FaceDownCast.FaceUpDiscard). The card is named
	// on SpecialActionParams.DiscardID.
	DiscardCost bool

	// DiscardSubtype narrows DiscardCost to a card with that subtype:
	// "discard a Zombie card" (S82, Putrid Raptor,
	// FaceDownCast.FaceUpDiscardSubtype). Empty is any card.
	DiscardSubtype string

	// ReturnSubtype and ReturnCount are a turn_face_up offer whose cost is
	// "return <ReturnCount> <ReturnSubtype>s you control to their owner's
	// hand" (S82, Fathom Seer, FaceDownCast.FaceUpReturn). ReturnCount 0
	// on every other offer. The permanents are named on
	// SpecialActionParams.ReturnIDs.
	ReturnSubtype string
	ReturnCount   int
	// ReturnSacrifices makes the ReturnCount permanents a sacrifice rather
	// than a return to hand: "Morph—Sacrifice two Mountains" (Skirk
	// Volcanist, FaceUpReturnCost.Sacrifice).
	ReturnSacrifices bool

	// CopyOf is the creature named, as the action was taken, for Vesuvan
	// Shapeshifter's "As this creature ... is turned face up, you may
	// choose another creature" (SpecialActionParams.CopyID). Set on the
	// TAKEN action only, never on an offer.
	CopyOf uuid.UUID

	// PayLife is a turn_face_up offer whose cost is "pay N life" (S82, Zombie
	// Cutthroat, FaceDownCast.FaceUpPayLife): N, or zero. Nothing is named on
	// the payload.
	PayLife int

	// GrantedSuspend is a suspend offer a plane's SpecialActionGrant makes
	// on a nonland card in its controller's hand (S9-02, Talon Gates:
	// "Any time you could cast a sorcery, you may exile a nonland card
	// from your hand with X time counters on it, where X is its mana
	// value. If the exiled card doesn't have suspend, it gains suspend."):
	// taken any time its actor could cast a sorcery, whatever the card's
	// own casting window (SpecialActionOfferTimingOKLocked), for no cost,
	// with Counters time counters (zero for a card of mana value 0), and
	// the card gains suspend in exile if it has none.
	GrantedSuspend bool

	// CommanderTax is a suspend offer whose "command tax applies to the
	// suspend" (S8-15, Commander Suspend, commander_followups.go). It is
	// declared with Zone set to the command zone: taken there on a
	// commander, it costs {2} more for each previous time its actor has
	// cast the card from the command zone (CR 903.8), and it counts as
	// one of those times for the next.
	CommanderTax bool

	// AttachTo is the creature named, as the action was taken, for "As
	// this Aura is turned face up, you may attach it to a creature"
	// (SpecialActionParams.AttachID). Set on the TAKEN action only, never
	// on an offer.
	AttachTo uuid.UUID
}

// CatalogSpecialActions is the catalog hook the effects package wires
// at init, mirroring CatalogAlternativeCosts and friends. Nil, or a
// nil return, means the card offers no special action — which is
// every card but the foretell and suspend families.
var CatalogSpecialActions func(oracleID string) []SpecialAction

// SpecialActionsFor returns the special actions a card offers.
func SpecialActionsFor(oracleID string) []SpecialAction {
	if CatalogSpecialActions == nil || oracleID == "" {
		return nil
	}
	return CatalogSpecialActions(oracleID)
}

// SpecialActionsOfferedByCard is every CR 116.2 special action this
// card offers right now — the list form of SpecialActionOffered, and
// what the wire projection and the legal-move enumerator walk.
//
// It is the ONE place the two sources are joined: the DECLARED
// keywords out of the catalog (foretell, suspend), and the DERIVED
// turn-face-up offer, which is nowhere in the catalog and cannot be
// (ADR 0082 decision 5). A caller that walked SpecialActionsFor alone
// would silently never offer a morph its way back up.
//
// Order is derived-first, which is also cheapest-to-decide-first: the
// derived offer exists only for a face-down permanent, and a
// face-down permanent's catalog entry is empty.
func SpecialActionsOfferedByCard(c Card) []SpecialAction {
	var out []SpecialAction
	out = append(out, TurnFaceUpOffers(c)...)
	// ADR 0172: a revealed companion's {3} is derived from the card
	// being one. Asked only outside the game (specialActionZone).
	if co := CompanionOffer(c); co != nil {
		out = append(out, *co)
	}
	// ADR 0227: a face-down conspiracy's reveal (CR 702.106c). Asked
	// only in the command zone (specialActionZone).
	if ra := RevealAgendaOffer(c); ra != nil {
		out = append(out, *ra)
	}
	// ADR 0103: the unlock offers are derived from the card too — a
	// face-up Room with a locked door (CR 709.5e).
	out = append(out, UnlockOffers(c)...)
	// #5781: a licid's "you may pay to end this effect" (CR 116.2c),
	// derived from its Aura form (licid.go).
	if eo := EndEffectOffer(c); eo != nil {
		out = append(out, *eo)
	}
	return append(out, SpecialActionsFor(CatalogKey(c))...)
}

// SpecialActionOffered returns this card's offer of `kind`, or nil
// when the card does not offer it. THE accessor: the engine, the
// legal-move enumerator and the wire projection all ask through it,
// so no two of them can disagree about what a card offers.
//
// Two sources, and which one answers is the kind's business:
//
//   - DECLARED — foretell and suspend are printed keywords, read out
//     of the catalog through CatalogKey, so a face-down object offers
//     neither (CR 708.2a) for free.
//   - DERIVED — turn_face_up is nowhere in the catalog and cannot be
//     (a manifested Mountain has no declaration and must not be
//     turnable; a manifested Grizzly Bears has none and must be). It
//     is a function of the face-down kind and the card underneath —
//     TurnFaceUpOffer, ADR 0082 decision 5.
func SpecialActionOffered(c Card, kind SpecialActionKind) *SpecialAction {
	if kind == SpecialActionTurnFaceUp {
		return TurnFaceUpOffer(c)
	}
	if kind == SpecialActionCompanion {
		return CompanionOffer(c)
	}
	if kind == SpecialActionEndEffect {
		return EndEffectOffer(c)
	}
	if kind == SpecialActionUnlock {
		if offers := UnlockOffers(c); len(offers) > 0 {
			return &offers[0]
		}
		return nil
	}
	for _, sa := range SpecialActionsFor(CatalogKey(c)) {
		if sa.Kind == kind {
			out := sa
			return &out
		}
	}
	return nil
}

// specialActionZone is WHERE the card a kind acts on lives:
//
//	foretell, suspend  the actor's HAND  CR 702.143a, CR 702.62a
//	turn_face_up       the BATTLEFIELD   CR 708.6
//	companion          OUTSIDE the game  CR 116.2g (Player.Companion)
//
// The third per-kind table, beside the timing table and the performer
// switch, and the only thing a kind that is not a hand keyword
// forks — ADR 0062 Decision 4's "one verb" survives intact.
//
// It is the kind's OWN zone. A permanent can grant one more zone for a
// kind (SpecialActionGrant, #1391), and that zone is not in this table
// because it belongs to the grant rather than to the kind.
//
// The empty zone is a kind the engine does not carry out.
func specialActionZone(kind SpecialActionKind) ZoneKind {
	switch kind {
	case SpecialActionForetell, SpecialActionSuspend, SpecialActionPlot, SpecialActionDiscard, SpecialActionSuperHaste:
		return ZoneHand
	case SpecialActionTurnFaceUp, SpecialActionUnlock, SpecialActionEndEffect:
		return ZoneBattlefield
	case SpecialActionCompanion:
		return ZoneOutside
	case SpecialActionRevealAgenda:
		return ZoneCommand
	}
	return ""
}

// SpecialActionParams is the announce-time payload. A special action
// has no targets, no modes and no choices — the only thing the caller
// can say is how the mana is found, which is the same pair every
// other payment on the wire carries. When a card offers the same kind
// twice, it can also say which offer it means.
type SpecialActionParams struct {
	// Cost picks between two offers of the SAME kind on one card, by
	// the offer's printed cost (SpecialAction.Cost). Empty takes the
	// first. #1391: under Fblthp, Lost on the Range, a Djinn of Fool's
	// Fall on top of your library may be plotted for its own plot cost
	// ({3}{U}) or for its mana cost ({4}{U}). Every other card offers
	// each kind at most once, so nothing else needs to send it.
	Cost string

	// Strict refuses the action when the pool cannot cover the cost,
	// rather than waving it through with an EventCostWarning.
	Strict bool

	// AutoTap asks the server to plan and execute a tap-and-fill
	// before the cost check. Implies Strict.
	AutoTap bool

	// Door is which door an `unlock` action unlocks (ADR 0103). Required
	// for that kind — two doors can print the same cost, so the cost
	// cannot pick one — and refused on every other kind.
	Door DoorSide

	// Route picks between two turn_face_up offers on one permanent
	// (ADR 0189 decision 4). Empty takes the first. Refused on every
	// other kind.
	Route TurnFaceUpRoute

	// SacrificeID is the permanent an `ignore_effect` action sacrifices
	// as its cost (CR 116.2d; ignore_effect.go): the player's choice, so
	// it is named, never picked for them. Required for that kind and
	// refused on every other.
	SacrificeID uuid.UUID

	// ExileIDs are the graveyard cards an `ignore_effect` action whose
	// price is "exile N cards from your graveyard" exiles (S82, Lost in
	// Thought): the player's choice, named. Refused on every other kind
	// and on every other price.
	ExileIDs []uuid.UUID

	// XValue is the value of X for an {X} in the action's cost — Aurelia's
	// Vindicator's "Disguise {X}{3}{W}" (#5249). CR 107.3d: it is chosen
	// by the player taking the special action immediately before they pay
	// the cost, so it is part of this payload and nothing later can change
	// it. Validated as CastSpellParams.XValue and ActivateAbilityParams.
	// XValue are: within MaxAnnouncedX, and zero unless the offer's cost
	// has an {X}. Only turn_face_up takes one; it is refused on every
	// other kind, none of which prints an {X} the engine pays.
	XValue int

	// RevealID is the card in the actor's hand a turn_face_up whose
	// cost is "reveal a <colour> card in your hand" reveals (#6249,
	// CR 702.37e). Required for that offer, refused on every other.
	RevealID uuid.UUID

	// AttachID is the creature a turn_face_up attaches the Aura to as it
	// is turned face up (S82, Gift of Doom, CR 708.11): uuid.Nil is "don't
	// attach it" (the clause is a "may"). Refused for a card that prints
	// no such clause and for every other kind.
	AttachID uuid.UUID

	// DiscardID is the card in the actor's hand a turn_face_up whose cost
	// is "discard a card" discards (S82, Gathan Raiders, CR 702.37e).
	// Required for that offer, refused on every other.
	DiscardID uuid.UUID

	// ReturnIDs are the permanents a turn_face_up whose cost is "return
	// two Islands you control to their owner's hand" returns (S82, Fathom
	// Seer, CR 702.37e). Required for that offer, exactly its count, and
	// refused on every other.
	ReturnIDs []uuid.UUID

	// CopyID is the creature a turn_face_up makes the permanent a copy of
	// as it is turned face up (S82, Vesuvan Shapeshifter, CR 708.11):
	// uuid.Nil is "choose none" (the clause is a "may"). Refused for a
	// card that prints no such clause and for every other kind.
	CopyID uuid.UUID
}

// SpecialActionTimingOKLocked is the per-kind timing table, and the
// ONE place either window is written down. Read by the engine when
// the action is taken and by the legal-move enumerator when it
// decides whether to offer it, so the two cannot disagree.
//
// `card` is the card the action would be taken on, in the player's
// hand. It matters only for suspend, whose window is the card's own
// casting window.
//
// Caller must hold g.mu.
// SpecialActionOfferTimingOKLocked is SpecialActionTimingOKLocked for one
// offer: the kind's window, except that a GrantedSuspend offer (Talon
// Gates) is taken "any time you could cast a sorcery" (S9-02). The engine,
// the legal-move enumerator and the view all ask through it.
//
// Caller must hold g.mu.
func (g *Game) SpecialActionOfferTimingOKLocked(playerID uuid.UUID, card Card, sa SpecialAction) bool {
	if sa.GrantedSuspend {
		return g.SorcerySpeedOpenLocked(playerID)
	}
	if sa.Kind == SpecialActionSuspend && sa.Zone == ZoneCommand {
		return g.suspendTimingOKLocked(playerID, card, ZoneCommand)
	}
	return g.SpecialActionTimingOKLocked(playerID, card, sa.Kind)
}

// suspendTimingOKLocked is suspend's window, CR 702.62a: "if you could begin
// to cast this card by putting it onto the stack from your hand". That is the
// whole of a cast's own window (the card's timing, "as though it had flash",
// split second, an opponent's Teferi, Time Raveler) and everything that says
// the card can't be cast (Rule of Law, Silence, Meddling Mage). What comes
// later in a cast is not asked: a card with no mana cost, or with no legal
// target, may be suspended (CR 702.62c). `zone` is where the card is: the hand,
// or the command zone for Commander Suspend.
//
// Caller must hold g.mu.
func (g *Game) suspendTimingOKLocked(playerID uuid.UUID, card Card, zone ZoneKind) bool {
	return g.CastTimingOpenLocked(playerID, card, zone, nil) &&
		g.CastGateLocked(playerID, card, zone, CastSpellParams{}) == nil
}

func (g *Game) SpecialActionTimingOKLocked(playerID uuid.UUID, card Card, kind SpecialActionKind) bool {
	if isCastAsKind(kind) {
		return g.castAsTimingOKLocked(playerID, card, kind)
	}
	// S82 GAP12: a token treatment is switched any time its controller
	// holds priority (token_treatment.go).
	if kind == SpecialActionTreatTokens {
		return true
	}
	switch kind {
	case SpecialActionForetell:
		// CR 702.143a: "during your turn". Priority is the caller's
		// business (the dispatcher's requirePriorityHolder), and the
		// stack need not be empty — foretelling in response to a
		// spell, on your own turn, is legal and is the whole reason
		// the keyword is a special action rather than a sorcery.
		//
		// Deliberately NOT gated on SplitSecondActive: CR 702.61b
		// stops casts and activations, and a special action is
		// neither.
		//
		// Cosmos Charger: "can be done on any player's turn" opens the other
		// players' turns to its controller.
		return g.IsActiveTeamPlayerLocked(playerID) || g.foretellOnAnyTurnLocked(playerID)

	case SpecialActionSuspend:
		return g.suspendTimingOKLocked(playerID, card, ZoneHand)

	case SpecialActionTurnFaceUp:
		// CR 702.37c / CR 708.6: "any time you have priority". No
		// turn restriction, no sorcery-speed gate, no empty-stack
		// requirement — turning a Willbender face up in response to
		// the spell it will redirect is the whole point of the card.
		//
		// LEGAL UNDER SPLIT SECOND, and this is the second row of
		// this table whose entire content is that asymmetry:
		// CR 702.61b stops players CASTING spells and ACTIVATING
		// abilities that are not mana abilities, and a special action
		// is neither.
		//
		// Priority is the dispatcher's requirePriorityHolder, and
		// whether the permanent is face down and the actor's to turn
		// is SpecialActionOffered's answer and PerformSpecialAction's
		// re-check.
		//
		// #5241: the one thing the window does say is a "can't"
		// (CR 101.2) — Karlov Watchdog's "permanents your opponents
		// control can't be turned face up during your turn", which is a
		// matter of whose turn it is. Asked here so the engine refuses
		// it, the enumerator never offers it and the view greys the row
		// (turn_face_up_gate.go).
		return !g.turnFaceUpForbiddenLocked(&card)

	case SpecialActionPlot:
		// CR 702.170a: "any time you have priority during your main
		// phase while the stack is empty" — sorcery timing, and the
		// SAME predicate an ordinary sorcery cast asks, so the two
		// cannot drift. It is the KEYWORD's window, not the card's:
		// a plotted instant or a card with flash is plotted at
		// sorcery speed all the same (the reminder text's "Plot only
		// as a sorcery"), which is why this row does not read `card`
		// the way suspend's does.
		//
		// Split second needs no clause of its own: it only ever
		// matters while a split-second spell is ON the stack, and
		// this window requires the stack to be empty.
		return g.SorcerySpeedOpenLocked(playerID)

	case SpecialActionUnlock:
		// CR 709.5e / 116.2m: "any time they have priority and the
		// stack is empty during a main phase of their turn" — sorcery
		// timing, the same predicate plot and an ordinary sorcery cast
		// ask. Split second never matters: it needs a spell on the
		// stack, and this window needs the stack empty. Effects that
		// stop casting or activating do not stop it (a special action
		// is neither), and nothing here asks them.
		return g.SorcerySpeedOpenLocked(playerID)

	case SpecialActionPayToPrevent:
		// S82 (#5458), CR 116.2e's shape: "any time you could cast an
		// instant" (Guardian Angel) — with priority, on any turn, with
		// anything on the stack, but not under split second, where no
		// instant can be cast (CR 702.61a). See pay_to_prevent.go.
		return !g.SplitSecondActive && g.holdsPriorityLocked(playerID)

	case SpecialActionPayToCancel:
		// #6220: "before that step" — any time they have priority while
		// the trigger waits, on any turn, with anything on the stack.
		return true

	case SpecialActionRansom:
		// S9-12: "Its owner may pay {3} at any time" — any time they have
		// priority, on any turn, with anything on the stack, and under
		// split second (a special action is neither a cast nor an
		// activation, CR 702.61b). See ransom.go.
		return true

	case SpecialActionIgnoreEffect:
		// CR 116.2d: "any time they have priority". No turn restriction,
		// no empty-stack requirement, and LEGAL UNDER SPLIT SECOND for
		// foretell's reason: a special action is neither a cast nor an
		// activation (CR 702.61b). Whether the effect bears on the actor
		// is IgnoreEffectOffersLocked's answer (ignore_effect.go).
		return true

	case SpecialActionPlanarDie:
		// CR 901.9: "any time the active player has priority and the
		// stack is empty, but only during a main phase of their turn"
		// — the plot row exactly, on a Planechase table only. The
		// card is ignored: the action is taken on none.
		return g.Planechase != nil && g.SorcerySpeedOpenLocked(playerID)

	case SpecialActionRevealAgenda:
		// CR 116.2j / 702.106c: "any time you have priority". Asked here
		// as well as by the dispatcher, whose check lets an action
		// through while nobody holds priority (the pregame, the untap
		// step): a hidden agenda is not revealed then. Like
		// turn_face_up it is legal under split second.
		return g.holdsPriorityLocked(playerID)

	case SpecialActionCompanion:
		// CR 116.2g: "any time they have priority and the stack is
		// empty during a main phase of their turn" — the plot and
		// unlock row exactly. "Only if they haven't done so yet this
		// game" is not a window: the card has left Player.Companion,
		// so there is nothing left to offer (companion.go).
		return g.SorcerySpeedOpenLocked(playerID)

	case SpecialActionDiscard:
		// CR 116.2e: "any time you could cast an instant" (Circling
		// Vultures) — with priority, on any turn, with anything on the
		// stack, but not under split second, where no instant can be
		// cast (CR 702.61a). See discard_special_action.go.
		return !g.SplitSecondActive && g.holdsPriorityLocked(playerID)

	case SpecialActionEndEffect:
		// CR 116.2c: "any time they have priority" — on any turn, with
		// anything on the stack, and under split second too (CR
		// 702.61b stops casts and activations only). See licid.go.
		return g.holdsPriorityLocked(playerID)

	case SpecialActionSuperHaste:
		// S10-08: "during your declare attackers step", with priority,
		// on a creature card. See super_haste.go.
		return card.IsCreature() && g.superHasteWindowOpenLocked(playerID)
	}
	return false
}

// PerformSpecialAction is THE entry point for every CR 116.2 special
// action: one function, one timing table, one payment, no stack.
//
// It refuses before paying anything when the card does not offer the
// action (ErrSpecialActionNotOffered) or when the window is shut
// (ErrSpecialActionTiming), and the payment is the last thing that
// can fail — so a refused action leaves the hand, the pool and the
// board exactly as they were.
//
// The action does not use the stack and grants no window: CR 116.2
// says a special action "doesn't use the stack and can't be
// responded to". The caller keeps priority, which is what the
// dispatcher's requirePriorityHolder already established.
func (g *Game) PerformSpecialAction(playerID, cardID uuid.UUID, kind SpecialActionKind, params SpecialActionParams) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.State != StateActive {
		return ErrGameNotActive
	}
	p := g.playerByIDLocked(playerID)
	if p == nil {
		return ErrPlayerNotFound
	}
	// #3942: a counter a special action puts (CR 116.2) is put by the
	// player taking it (counter_placer.go).
	defer g.pushCounterPlacerLocked(playerID)()
	// ADR 0189: a route only means something to turn_face_up, so it is
	// refused on any other kind before the card is even looked for.
	if params.Route != "" && kind != SpecialActionTurnFaceUp {
		return ErrInvalidParam
	}
	// #5249, CR 107.3d: an X is bounded before anything reads it
	// (x_bound.go), and only turn_face_up's and a suspend X's cost can
	// carry one (#5537).
	if !announcedXInRange(params.XValue) || (params.XValue != 0 && kind != SpecialActionTurnFaceUp && kind != SpecialActionSuspend) {
		return ErrInvalidParam
	}
	// CR 116.2d (#1986): ignoring a static ability's effect is taken on a
	// permanent the actor need not control, so it does not go through the
	// card-in-the-actor's-zone lookup below. Its sacrifice is named; no
	// other kind takes one.
	if kind == SpecialActionIgnoreEffect {
		return g.performIgnoreEffectLocked(p, cardID, params)
	}
	// #6220: "unless they pay {N} before that step" is paid on a waiting
	// delayed trigger, named by its ID, not on a card.
	if kind == SpecialActionPayToCancel {
		return g.performPayToCancelLocked(p, cardID, params)
	}
	// S9-12: a ransom is paid on the owner's exiled card.
	if kind == SpecialActionRansom {
		return g.performRansomLocked(p, cardID, params)
	}
	// S82 (#5458): Guardian Angel's payment is made on its recipient, a
	// permanent or a player, named by its ID.
	if kind == SpecialActionPayToPrevent {
		return g.performPayToPreventLocked(p, cardID, params)
	}
	// CR 901.9 (ADR 0216 §4): the planar die is taken on no card.
	if kind == SpecialActionPlanarDie {
		return g.performPlanarDieLocked(p, cardID, params)
	}
	// S8-25: a declaration to cast a card as another card costs nothing
	// and is no CR 116.2 special action (cast_as.go).
	if isCastAsKind(kind) {
		if params.Cost != "" || params.Door != DoorNone || params.Route != "" {
			return ErrInvalidParam
		}
		return g.performCastAsLocked(p, cardID, kind)
	}
	// S82: a sacrifice and an attach are named only for turn_face_up
	// (Gift of Doom); ignore_effect, which also names a sacrifice, has
	// returned above.
	// Exiled graveyard cards are named only for ignore_effect (Lost in
	// Thought).
	if (params.SacrificeID != uuid.Nil || params.AttachID != uuid.Nil) && kind != SpecialActionTurnFaceUp || len(params.ExileIDs) > 0 {
		return ErrInvalidParam
	}
	// #6249: a reveal is named only for turn_face_up.
	if params.RevealID != uuid.Nil && kind != SpecialActionTurnFaceUp {
		return ErrInvalidParam
	}
	// S82: so are a discard, returned permanents and a copy choice.
	if (params.DiscardID != uuid.Nil || len(params.ReturnIDs) > 0 || params.CopyID != uuid.Nil) && kind != SpecialActionTurnFaceUp {
		return ErrInvalidParam
	}
	// S82 GAP12: switching a token treatment on or off is a free
	// declaration on the permanent whose static it is (token_treatment.go).
	if kind == SpecialActionTreatTokens {
		return g.performTreatTokensLocked(p, cardID, params)
	}
	// WHERE the card is, is the kind's business (specialActionZone).
	// Foretell and suspend act on a card in its owner's HAND
	// (CR 702.143a, CR 702.62a), and a hand in this engine holds only
	// its owner's cards, so finding it there is the whole of the "is
	// this yours" check (CR 108.4). Turning face up acts on a
	// BATTLEFIELD permanent, which holds everybody's cards, so that
	// arm checks CONTROL instead — CR 708.6 names the controller, and
	// a stolen morph is turned up by the thief.
	//
	// #1391: a GRANT can open one more zone for a kind (Fblthp's plot
	// from the top of your library), so the lookup reports where it
	// found the card and the offer is asked about that zone.
	card, zone, err := g.specialActionCardLocked(p, cardID, kind)
	if err != nil {
		return err
	}
	// The layers decide whether a card is an instant for suspend's
	// window, and whether it has flash. Fast-path no-op when nothing
	// changed.
	g.RecomputeLayersIfStaleLocked()
	if (kind == SpecialActionUnlock) != (params.Door != DoorNone) {
		return ErrInvalidParam
	}
	sa := g.specialActionOfferLocked(playerID, card, zone, kind, params.Cost, params.Door, params.Route)
	if sa == nil {
		return ErrSpecialActionNotOffered
	}
	// #5249, CR 107.3d: an X is chosen for an {X} the cost prints, and
	// for nothing else. An X sent for a cost without one is refused
	// rather than ignored, as an activation's is (activated.go): the
	// client is confused about which action it is taking.
	if params.XValue != 0 && !SpecialActionDemandsX(*sa) {
		return ErrInvalidParam
	}
	// #5537: "X can't be 0" on a suspend X is a floor under the X chosen.
	if SpecialActionDemandsX(*sa) && params.XValue < SpecialActionXFloor(*sa) {
		return ErrInvalidParam
	}
	// #6249, CR 702.37e: a morph cost of "reveal a <colour> card in
	// your hand" is paid with the card the actor names, and only with a
	// matching card in their hand; a reveal named for an offer whose
	// cost is not one is refused, as an X is.
	if err := g.checkFaceUpRevealLocked(p, *sa, params.RevealID); err != nil {
		return err
	}
	// S82: Gift of Doom's "Morph—Sacrifice another creature", and its
	// "As this Aura is turned face up, you may attach it to a creature",
	// both checked before anything is paid.
	if err := g.checkFaceUpSacrificeLocked(p, cardID, *sa, params.SacrificeID); err != nil {
		return err
	}
	if kind == SpecialActionTurnFaceUp {
		if err := g.checkFaceUpAttachLocked(cardID, params.SacrificeID, params.AttachID); err != nil {
			return err
		}
	}
	// S82: Gathan Raiders' "Morph—Discard a card", Fathom Seer's
	// "Morph—Return two Islands you control to their owner's hand" and
	// Vesuvan Shapeshifter's "you may choose another creature", all
	// checked before anything is paid.
	if err := g.checkFaceUpDiscardLocked(p, *sa, params.DiscardID); err != nil {
		return err
	}
	if err := g.checkFaceUpReturnLocked(p, cardID, *sa, params.ReturnIDs); err != nil {
		return err
	}
	if kind == SpecialActionTurnFaceUp {
		if err := g.checkFaceUpCopyLocked(cardID, params.CopyID); err != nil {
			return err
		}
	}
	if !g.faceUpPayLifePayableLocked(p.ID, *sa) {
		return ErrInvalidParam
	}
	taken := *sa
	taken.X = params.XValue
	taken.AttachTo = params.AttachID
	taken.CopyOf = params.CopyID
	// The performer is looked up BEFORE the cost is paid, so a kind
	// the engine declares but cannot yet carry out refuses for free
	// rather than charging for nothing. That is not hypothetical
	// bookkeeping: the verb, foretell and suspend are three commits,
	// and this is the line that makes each of them true on its own.
	perform := specialActionPerformer(kind)
	if perform == nil {
		return ErrSpecialActionNotOffered
	}
	if !g.SpecialActionOfferTimingOKLocked(playerID, card, taken) {
		return ErrSpecialActionTiming
	}
	// #1341: a special action is its own CR 116.2 event, so it opens
	// its own event batch exactly as a resolution or a step entry
	// does (event_batch.go) — everything IT emits (the payment, the
	// performer's zone move, EventSpecialAction below) is one
	// occurrence, and the next special action, however soon after, is
	// a different one. Placed after the checks above so a refused
	// special action (wrong window, not offered) opens no batch and
	// costs the caller nothing to retry with correct timing.
	g.beginEventBatchLocked()
	// CR 116.2: taking a special action means paying its cost. The
	// mana goes through the same helper an activated ability's mana
	// component uses, so auto-tap, permissive mode and the
	// EventManaSpent breadcrumb behave identically.
	//
	// The spend context is the ZERO one on purpose: a special action
	// is neither a cast nor an activation, so mana restricted to
	// either ("spend this mana only to cast creature spells") cannot
	// pay for it. Conservative in the direction #259 requires.
	// #5844: asked, not read off sa.Cost, so a cost increase on a cost
	// that prints no mana (Exiled Doomsayer's on a morph {0}) is paid.
	if g.SpecialActionChargesManaForEffect(playerID, card, kind, *sa) {
		// #1319: a special action IS priced through the CR 601.2f pass
		// now — Ranar the Ever-Watchful's "The first card you foretell
		// each turn costs {0} to foretell" is a cost modifier on the
		// special action, not a performer-side special case, so it has
		// to be visible wherever a foretell cost is quoted: the charge
		// below and the legal-move enumerator's affordability check
		// alike. CostModifier.SpecialActions keeps this pass from also
		// reaching an ordinary cast or activation.
		saCost, perr := g.SpecialActionManaCostForEffect(playerID, card, kind, *sa)
		if perr != nil {
			return ErrInvalidParam
		}
		// #5249: the chosen X multiplies into the generic demand
		// exactly as an activation's does, through the same helper, so
		// a strict payment refuses an X the seat cannot pay before
		// anything is spent.
		if _, err := g.payAbilityManaCostLocked(p, cardID, card.Name, saCost, ActivateAbilityParams{
			Strict:  params.Strict,
			AutoTap: params.AutoTap,
			XValue:  taken.X,
		}, specialActionSpendContextFor(taken, card), nil); err != nil {
			return err
		}
	}
	// #6249: the reveal is the rest of the cost, paid with the mana
	// (CR 702.37e: pay that cost, then turn the permanent face up).
	g.payFaceUpRevealLocked(p, cardID, taken, params.RevealID)
	if err := g.payFaceUpSacrificeLocked(taken, params.SacrificeID); err != nil {
		return err
	}
	if err := g.payFaceUpDiscardLocked(p, cardID, taken, params.DiscardID); err != nil {
		return err
	}
	if err := g.payFaceUpReturnLocked(p, cardID, taken, params.ReturnIDs); err != nil {
		return err
	}
	if err := g.payFaceUpLifeLocked(p, cardID, taken); err != nil {
		return err
	}
	// S8-15: a commander-taxed suspend from the command zone is counted
	// with the casts, once it is paid and before the card moves.
	if taken.CommanderTax && taken.Zone == ZoneCommand {
		g.noteCommanderTaxPaidLocked(playerID, cardID)
	}
	if err := perform(g, p, cardID, taken); err != nil {
		return err
	}
	g.EmitEvent(Event{
		Kind:   EventSpecialAction,
		Actor:  playerID,
		CardID: cardID,
		Label:  specialActionLogLabel(taken),
	})
	// #2275 / CR 117.3c: the player keeps priority, and the passes
	// made before the action no longer count — a special action is an
	// action, though it uses no stack (CR 117.4).
	g.noteActionTakenLocked(playerID)
	g.runStateChecksLocked()
	return nil
}

// specialActionPerformer is what a kind DOES, once its cost is paid.
// One function per kind, each in the file that owns the keyword
// (foretell.go, suspend.go), so the verb knows nothing about either
// mechanic and neither mechanic has an entry point of its own.
//
// A kind with no performer is a kind the engine does not carry out
// yet: PerformSpecialAction refuses it before charging for it, and
// effects.Register refuses a card that declares it at boot.
func specialActionPerformer(kind SpecialActionKind) func(*Game, *Player, uuid.UUID, SpecialAction) error {
	switch kind {
	case SpecialActionForetell:
		return (*Game).foretellLocked
	case SpecialActionSuspend:
		return (*Game).suspendLocked
	case SpecialActionTurnFaceUp:
		return (*Game).turnFaceUpLocked
	case SpecialActionPlot:
		return (*Game).plotLocked
	case SpecialActionUnlock:
		return (*Game).unlockLocked
	case SpecialActionCompanion:
		return (*Game).companionLocked
	case SpecialActionRevealAgenda:
		return (*Game).revealAgendaLocked
	case SpecialActionDiscard:
		return (*Game).discardSpecialActionLocked
	case SpecialActionEndEffect:
		return (*Game).endEffectLocked
	case SpecialActionSuperHaste:
		return (*Game).superHasteLocked
	case SpecialActionTreatTokens:
		// S82 GAP12: routed before the generic path, like cast_as.
		return func(g *Game, p *Player, cardID uuid.UUID, _ SpecialAction) error {
			return g.performTreatTokensLocked(p, cardID, SpecialActionParams{})
		}
	case SpecialActionCastAs, SpecialActionCastAsChosen, SpecialActionPlayAsBasicLand:
		// S8-25: PerformSpecialAction routes these before the generic
		// path; this entry is what marks them built.
		return func(g *Game, p *Player, cardID uuid.UUID, sa SpecialAction) error {
			return g.performCastAsLocked(p, cardID, sa.Kind)
		}
	}
	return nil
}

// specialActionCardLocked finds the card a special action would be
// taken on, in the zone its kind names, and refuses it when the actor
// has no claim to it. It also reports the zone it found the card in.
//
// #1391: after the kind's own zone it tries every zone that a
// permanent the actor controls GRANTS the kind in
// (SpecialActionGrant.Zone), and only those. A card on top of the
// library of a player who controls no Fblthp is "not found", exactly
// as it was before grants existed.
//
// Caller must hold g.mu.
func (g *Game) specialActionCardLocked(p *Player, cardID uuid.UUID, kind SpecialActionKind) (Card, ZoneKind, error) {
	switch zone := specialActionZone(kind); zone {
	case ZoneHand:
		if p.Hand != nil {
			for _, c := range p.Hand.Cards {
				if c.InstanceID == cardID {
					return c, zone, nil
				}
			}
		}
	case ZoneBattlefield:
		if g.Battlefield == nil {
			return Card{}, "", ErrCardNotFound
		}
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID != cardID {
				continue
			}
			// CR 708.6: the CONTROLLER turns it face up, and CR
			// 709.5e: the controller unlocks a Room. Anyone else
			// is told the card is not there rather than that it is
			// not theirs — a face-down permanent's identity is not
			// theirs to probe.
			//
			// #5781: a licid's effect is ended by the player the effect
			// names ("you", CR 109.5), whoever controls the licid now.
			if kind == SpecialActionEndEffect {
				if c.AuraFormEndBy != p.ID {
					return Card{}, "", ErrCardNotFound
				}
				return c, zone, nil
			}
			if c.Controller != p.ID {
				return Card{}, "", ErrCardNotFound
			}
			return c, zone, nil
		}
		return Card{}, "", ErrCardNotFound
	case ZoneOutside:
		// ADR 0172: the container holds only its owner's companion,
		// so finding the card there is the ownership check.
		if p.Companion != nil {
			for _, c := range p.Companion.Cards {
				if c.InstanceID == cardID {
					return c, zone, nil
				}
			}
		}
		return Card{}, "", ErrCardNotFound
	case ZoneCommand:
		// ADR 0227: a conspiracy the actor controls, which is one they
		// own (CR 315.6), so their own container is the check.
		for _, c := range g.ConspiraciesOf(p.ID) {
			if c.InstanceID == cardID {
				return c, zone, nil
			}
		}
		return Card{}, "", ErrCardNotFound
	}
	// S8-15: a card's own offer declared in its owner's command zone
	// (Commander Suspend).
	if c, ok := commandZoneOwnOfferCard(p, cardID, kind); ok {
		return c, ZoneCommand, nil
	}
	for _, zone := range g.specialActionGrantZonesLocked(p.ID, kind) {
		if c, ok := grantedZoneCard(p, zone); ok && c.InstanceID == cardID {
			return c, zone, nil
		}
	}
	return Card{}, "", ErrCardNotFound
}

// SpecialActionKindBuilt reports whether the engine can carry out
// this kind. Read by effects.Register, which panics at boot on a card
// declaring a special action nothing can perform — the same treatment
// an ability with a cost its zone cannot pay gets.
func SpecialActionKindBuilt(kind SpecialActionKind) bool {
	return specialActionPerformer(kind) != nil
}

// specialActionSpendContext is what the mana a special action spends
// is spent ON. An effect's cost (EffectCostSpend, #8371: no positive
// restriction pays it, and a clause that forbids only casting does) for
// every kind but unlock, whose cost is "an unlock cost" (CR 709.5e):
// mana restricted to "unlock doors" pays it (Smoky Lounge, Creeping
// Peeper), and mana restricted to casting does not (ADR 0103); turn
// face up, which mana restricted to "turn a permanent face up" pays
// (Creeping Peeper, #3172); and foretell, which mana restricted to "foretell
// a card from your hand" pays (Karfell Harbinger).
func specialActionSpendContext(kind SpecialActionKind) ManaSpendContext {
	switch kind {
	case SpecialActionUnlock:
		return ManaSpendContext{Purpose: SpendPurposeUnlock}
	case SpecialActionTurnFaceUp:
		return ManaSpendContext{Purpose: SpendPurposeTurnFaceUp}
	case SpecialActionForetell:
		return ManaSpendContext{Purpose: SpendPurposeForetell}
	}
	// #8371: every other kind's cost (the planar die, Ignore, a
	// pay-to-prevent) casts nothing.
	return EffectCostSpend(SpendPurposeUnknown)
}

// SpecialActionSpendContext is specialActionSpendContext for the
// legal-move enumerator, which prices an offer with the same context
// the engine pays it with.
func SpecialActionSpendContext(kind SpecialActionKind) ManaSpendContext {
	return specialActionSpendContext(kind)
}

// specialActionSpendContextFor is specialActionSpendContext for the offer
// actually being taken on `card`: a turn face up also names the route it is
// taken under and why the permanent is face down, which Qarsi Deceiver's
// mana reads (ManaRestrictTurnFaceUpMorphOrManifest). Every other kind is
// the plain context.
func specialActionSpendContextFor(sa SpecialAction, card Card) ManaSpendContext {
	ctx := specialActionSpendContext(sa.Kind)
	if sa.Kind == SpecialActionTurnFaceUp {
		ctx.TurnFaceUpRoute = sa.Route
		ctx.TurnFaceUpKind = card.FaceDownKind
	}
	return ctx
}

// SpecialActionSpendContextFor is specialActionSpendContextFor for the
// legal-move enumerator, which prices an offer with the same context the
// engine pays it with.
func SpecialActionSpendContextFor(sa SpecialAction, card Card) ManaSpendContext {
	return specialActionSpendContextFor(sa, card)
}

// unlockLocked is the unlock performer (CR 709.5e): the cost is paid,
// so the door is unlocked. The offer was priced against the door's
// half and names the door.
func (g *Game) unlockLocked(p *Player, cardID uuid.UUID, sa SpecialAction) error {
	return g.UnlockDoorForEffect(cardID, sa.Door, p.ID)
}
