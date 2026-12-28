package game

import (
	"github.com/google/uuid"
)

// cast_gate.go — S42, ADR 0073 §7: the one announce-time answer to
// "may this player cast this spell at all?" (CR 101.2).
//
// Before this file nothing could say no. `restrictions.go` carries
// per-PERMANENT bits — CantAttack, CantBlock, CantActivate — and a
// "can't cast" restriction is not about a permanent: it is about a
// CAST, and it has to see the caster, the card, the face and the zone
// together. `CastPermissionForLocked` (ADR 0066) answers the opposite
// question and says so in its own doc comment: "a permission that
// carries a 'cast only if' condition is checked by the one
// announce-time cast gate that issue designs, not here."
//
// TWO SOURCES, and the split is the CR's own:
//
//  1. A STATIC ON A PERMANENT. Rule of Law, Grafdigger's Cage,
//     Rakdos, Lord of Riots. Collected from the battlefield through
//     CatalogAbilityKey, exactly as CostModifiersForCard collects a
//     cost modifier — so a permanent that has lost its abilities
//     (CR 613.1f) stops restricting, and one whose designation gate
//     is unsatisfied is not there at all. Nothing is stored, which
//     IS the duration: the source leaving stops the restriction on
//     the next query.
//
//  2. THE SPELL'S OWN CONDITION. CR 205.4e's legendary sorcery ("you
//     may cast this spell only if you control a legendary creature
//     or planeswalker"), and the "cast only if" family generally. It
//     is declared on the card because it is printed on the card, and
//     it is read off the CardDef under CatalogKey so a multi-face
//     card answers for the face being cast.
//
// What is deliberately NOT here:
//
//   - SPLIT SECOND. It restricts taking an ACTION, blocks activations
//     too, and correctly does not block a land play (CR 702.61b, a
//     special action). Folding it into a per-card cast gate would
//     either change the land rule or make this function carry an
//     exception with nothing to do with casting. CastSpell and the
//     enumerator keep their own check, beside the gate call.
//   - A BAN ON A CHOSEN CARD NAME. Meddling Mage and Nevermore need a
//     choose-a-card-name prompt, and the engine has NamedTribe and
//     ChosenColor but no name.
//
// #1316 filled the "bans with a duration" gap this list used to name:
// Silence's "this turn" and Reflector Mage's "until your next turn"
// are Avatar's Wrath's and Mandate of Peace's own shape, and the third
// source is castBanForbidsLocked (cast_ban.go) — a PlayerStatic rather
// than anything on the battlefield, because a resolved spell that
// grants the ban is gone (often exiled by its own text) a moment after
// it resolves and has no battlefield presence left to be the duration.
//
// ADR 0109 §5 (#1899) added an EMBLEM as a second home for source 1: an
// emblem's CastRestrictions are read exactly as a permanent's, with the
// emblem as the source (CR 114.4).
//
// #2559 added a fourth, beside the third: Memory Vessel's "can't play
// cards from their hand", a stored ScopedEffect (hand_play_ban.go) that
// refuses a cast out of the hand and that the land-play gate reads too.

// CastQuery is everything a cast restriction may look at. Passed by
// value for the reason CostQuery is: a restriction is consulted
// inside the cast path under the write lock, and handing it pointers
// into the battlefield slice would invite a card file to mutate the
// board while deciding whether a spell may be cast.
//
// Game is a pointer because the interesting predicates are board-wide
// or tally reads — "more than one spell each turn", "unless an
// opponent lost life this turn". Treat it as READ-ONLY: a *ForEffect
// accessor is fine, a mutator is a bug and a public locking mutator
// is a deadlock.
type CastQuery struct {
	// Game is the game the cast is being announced in. Read-only.
	Game *Game

	// Card is the spell being cast, as it stands at announce, with
	// the chosen face already materialised (ADR 0034). The face rides
	// the card rather than a separate parameter so the two can never
	// disagree about what is being cast.
	Card Card

	// Controller is the player casting the spell — the "you" in
	// "YOU can't cast creature spells", the "each player" of Rule of
	// Law measured one seat at a time.
	Controller uuid.UUID

	// Source is the permanent contributing the restriction. Its
	// Controller is the "you" of the ABILITY, as against Controller
	// above which is the "you" of the CAST: Rakdos restricts its own
	// controller, Archon of Emeria restricts everyone else. Zero for
	// the spell's own condition, which has no source permanent.
	Source Card

	// FromZone is where the spell is being cast from — hand, the
	// command zone, a graveyard, exile, the top of a library.
	// Grafdigger's Cage is a predicate on nothing else.
	FromZone ZoneKind

	// OptionalCosts are the optional additional costs the caster
	// announced (CR 601.2b, ADR 0073). Present because CR 601.3a lets
	// a player begin casting when a choice made while proposing the
	// spell could lift a ban, and the optional-cost choice is made
	// before this gate runs. Nothing in the catalog reads it yet.
	OptionalCosts []int

	// XValue is the X the caster announced for the spell (CR 107.3a,
	// 601.2b), #6085. A spell's mana value on the stack counts {X} at
	// this number (CR 202.3e), so a ban on mana value reads it through
	// SpellManaValue (cast_gate_x.go). Zero from the enumerator's and
	// the view's "is ANY cast open" query, which is X's least value.
	XValue int

	// vars is what the spell's variables after X announce (S11-08,
	// cost_variables.go): the target counts they are, read off
	// the announcement. SpellManaValue adds it (CR 107.3p, 202.3e).
	vars int

	// AlternativeCost and Face are the alternative-cost claim and the face
	// the announcement names (CastSpellParams.AlternativeCost and .Face;
	// S8-27). Read through PaysInsteadOfManaCost. Empty and 0 from the
	// view's "is ANY cast open" query, which then asks only about the
	// permission the card's zone holds.
	AlternativeCost string
	Face            int
}

// PaysInsteadOfManaCost reports whether this cast pays something other
// than the card's mana cost (CR 118.9): an alternative cost it claims
// (flashback, evoke, a face-down cast, "without paying its mana cost"),
// or a cast permission that names a price or an alternative-cost key of
// its own (cascade's {0}, an impulse grant "without paying its mana
// cost", granted flashback). Retrace is the one key that is not: it is
// an additional cost paid with the mana cost (CR 702.81a). Htbr, Racetrack
// Referee's "Players can't cast spells by paying alternative costs or
// without paying their mana costs" (S8-27). Caller holds g.mu.
func (q CastQuery) PaysInsteadOfManaCost() bool {
	if k := AltCostKeyword(q.AlternativeCost); k != "" && k != AltCostKeyRetrace {
		return true
	}
	if q.Game == nil {
		return false
	}
	grant := q.Game.CastPermissionForFaceLocked(q.Controller, q.Card, q.FromZone, q.AlternativeCost, q.Face)
	if grant == nil {
		return false
	}
	if grant.Cost != "" {
		return true
	}
	k := AltCostKeyword(grant.AltCostKey)
	return k != "" && k != AltCostKeyRetrace
}

// CastRestriction is one "can't cast" static ability contributed by a
// permanent on the battlefield.
//
// Declared as a struct of hooks rather than an interface for the
// reason StaticAbility, ReplacementEffect and CostModifier are: a
// card file writes a literal, not a type.
type CastRestriction struct {
	// Label is the clause as printed ("Each player can't cast more
	// than one spell each turn"). It is not decoration: a refused
	// cast returns it to the client, so the toast names the card that
	// said no rather than saying "invalid parameter".
	Label string

	// Forbids decides whether this restriction refuses THIS cast.
	// Nil forbids nothing, which makes an under-declared card file a
	// no-op rather than a lockout.
	//
	// Evaluated once per cast per restriction, under the write lock.
	// Read-only.
	Forbids func(q CastQuery) bool

	// ActiveWhen is the CR 716 / 719 / 721 designation gate, the same
	// field CostModifier carries and evaluated in the same accessor,
	// so a gated-off restriction never reaches the gate and the
	// engine, the enumerator and the view cannot disagree about
	// whether it exists (ADR 0071).
	ActiveWhen Designation

	// ManaValueCeiling is a ban on mana value read as data (#6085):
	// Lavinia, Azorius Renegade's "can't cast noncreature spells with
	// mana value greater than the number of lands that player
	// controls". When it reports (n, true) for a cast, the gate refuses
	// that cast if the spell's mana value with its announced X
	// (CastQuery.SpellManaValue, CR 202.3e) is greater than n; (_,
	// false) means this restriction does not bear on the cast. Declared
	// as a ceiling rather than inside Forbids so the engine can also
	// say how large an X stays under it (CastGateXCeilingLocked): the
	// enumerator and the client's X picker stop there instead of
	// offering a cast the gate refuses. It must not read q.XValue.
	//
	// Either this or Forbids may be set, or both; a cast either one
	// refuses is refused.
	ManaValueCeiling func(q CastQuery) (ceiling int, ok bool)

	// Ignorable marks this restriction as the static ability the card's
	// IgnorableEffect lets a player ignore (CR 116.2d, #1986): while the
	// player named by the query has a live ModIgnoreEffect record for the
	// source, the gate skips it. False, the zero value, for every
	// restriction nobody may switch off.
	Ignorable bool

	// LocksOpponentsOnYourTurn says as data what an opaque Forbids can't:
	// this restriction is "your opponents can't cast spells during your
	// turn", every spell, with no other condition (#6696, Dragonlord
	// Dromoka). The gate never reads it; it marks the card's ability row
	// for the bots (AbilityRow.LocksOpponentsOnYourTurn). Set by
	// effects.OpponentsCantCastDuringYourTurn, and left false on a lock
	// narrowed to some spells or to a condition (Conqueror's Flail).
	LocksOpponentsOnYourTurn bool
}

// CatalogCastRestrictions is the catalog hook the effects package
// wires at init, mirroring CatalogCostModifiers. Nil, or a nil
// return, means the card restricts nobody's casts — which is nearly
// every card.
var CatalogCastRestrictions func(oracleID string) []CastRestriction

// CastRestrictionsForCard returns the restrictions a permanent
// contributes right now: none for a permanent under an
// ability-removing effect (CatalogAbilityKey), and none for one whose
// designation gate is unsatisfied.
func CastRestrictionsForCard(c Card) []CastRestriction { return castRestrictionsOf(&c) }

// castRestrictionsOf is CastRestrictionsForCard without the copy: Card
// is over a kilobyte and this is asked per permanent per walk (#1498).
func castRestrictionsOf(c *Card) []CastRestriction {
	if CatalogCastRestrictions == nil {
		return nil
	}
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return nil
	}
	return activeOnly(c, CatalogCastRestrictions(key), func(r CastRestriction) Designation {
		return r.ActiveWhen
	})
}

// CastConditionFor returns the card's own "you may cast this only
// if …" condition (CR 205.4e and the "cast only if" family), or nil.
// Read off the CardDef under CatalogKey, so a multi-face card answers
// for the face being cast and no other.
func CastConditionFor(card Card) func(g *Game, controller uuid.UUID, card Card) bool {
	if d := catalogDef(CatalogKey(card)); d != nil {
		return d.CastCondition
	}
	return nil
}

// CastConditionLabelFor is the printed clause behind CastConditionFor
// ("Cast this spell only if you control a legendary creature or
// planeswalker"), for the refusal message and the client's tooltip.
func CastConditionLabelFor(card Card) string {
	if d := catalogDef(CatalogKey(card)); d != nil {
		return d.CastConditionLabel
	}
	return ""
}

// CantCastError is what the gate returns: the sentinel plus the
// printed clause that refused the cast, so the client can say which
// card said no. Wraps ErrCantCast, so callers doing
// errors.Is(err, ErrCantCast) still match — the same shape
// InsufficientManaError has.
type CantCastError struct {
	// Reason is the printed clause ("Each player can't cast more than
	// one spell each turn"), never an engine phrase.
	Reason string

	// Source is the permanent whose static refused the cast, or
	// uuid.Nil when the spell's own condition did.
	Source uuid.UUID
}

func (e *CantCastError) Error() string {
	if e.Reason == "" {
		return "game: an effect prevents casting this spell"
	}
	return "game: " + e.Reason
}

// Unwrap lets errors.Is(err, ErrCantCast) match a *CantCastError.
func (e *CantCastError) Unwrap() error { return ErrCantCast }

// CastGateLocked is CR 101.2's "can't beats may", asked once, at
// announce. It reports nil when `caster` may cast `card` out of
// `zone` right now, and a *CantCastError naming the clause that
// refused it otherwise.
//
// THREE CALLERS, ONE FUNCTION, and that is the entire point:
//
//   - CastSpell, after the face, the source zone, the permission and
//     the announce-time choices are settled and BEFORE any cost is
//     paid. Every free cast ends up in CastSpell — cascade, a granted
//     permission, an impulse grant — so "can't beats may" falls out
//     of the placement and needs no rule of its own.
//   - legal.castMovesForCard, so a bot is never offered a banned cast.
//   - protocol.stampLegalTargets, so the client greys the card from
//     server data rather than from a rule it reimplemented.
//
// `card` carries the chosen face (ADR 0034 materialises it before any
// announce gate runs). `params` is the announcement so far; the
// enumerator and the view pass a zero value, which is honest — they
// are asking whether ANY cast of this card is open. #6085: the one
// part of the announcement a restriction reads is X, through a
// ManaValueCeiling, and X=0 is its least mana value, so the zero
// value is still the right "any cast" question; the X a cast may then
// announce is bounded by CastGateXCeilingLocked (cast_gate_x.go).
//
// A land PLAY is not a cast (CR 305.1, CR 116.2a) and is not gated
// here: CastSpell's land branch skips this call, because every
// restriction written about casting is written about casting. "Players
// can't play lands" has its own gate, LandPlayGateLocked
// (land_play_gate.go, ADR 0109 §4), asked at the land branch instead.
//
// Caller must hold g.mu (read or write).
func (g *Game) CastGateLocked(caster uuid.UUID, card Card, zone ZoneKind, params CastSpellParams) error {
	q := CastQuery{
		Game:          g,
		Card:          card,
		Controller:    caster,
		FromZone:      zone,
		OptionalCosts: params.OptionalCosts,
		XValue:        params.XValue,
		vars:          variableTargetCount(card, params.Targets),
		// S8-27: the claim and the face, for PaysInsteadOfManaCost.
		AlternativeCost: params.AlternativeCost,
		Face:            params.Face,
	}
	// The statics first: a restriction from the board beats the
	// card's own permission to exist, and it is the cheaper check on
	// the overwhelmingly common board where nothing restricts
	// anything.
	// A pointer, so the walk copies a permanent only when it actually
	// carries a restriction — nearly never (#1498).
	refusedBy := func(src *Card) *CantCastError {
		for _, r := range castRestrictionsOf(src) {
			if r.Forbids == nil && r.ManaValueCeiling == nil {
				continue
			}
			// CR 116.2d (#1986): an effect the caster is ignoring refuses
			// nothing.
			if r.Ignorable && g.effectIgnoredLocked(caster, src) {
				continue
			}
			q.Source = *src
			if (r.Forbids != nil && r.Forbids(q)) || r.refusesManaValue(q) {
				return &CantCastError{Reason: r.Label, Source: src.InstanceID}
			}
		}
		return nil
	}
	if CatalogCastRestrictions != nil {
		if g.Battlefield != nil {
			for i := range g.Battlefield.Cards {
				if err := refusedBy(&g.Battlefield.Cards[i]); err != nil {
					return err
				}
			}
		}
		// ADR 0109 §5 (#1899): an emblem's "can't cast" — Narset
		// Transcendent's "Your opponents can't cast noncreature spells".
		// CR 114.4 runs an emblem's abilities in the command zone, so the
		// emblem is a second home for the same static, read the same way
		// with the emblem as the source. It is NOT a CastBanRule written
		// onto each opponent: that would be a frozen per-player record the
		// board never shows, and CR 800.4a would not end it when the
		// emblem's owner leaves, because nothing sweeps the statics a
		// departing player wrote onto others. The emblem leaves with its
		// owner, so its presence is the duration.
		var refused *CantCastError
		g.forEachCommandSourceLocked(func(src *Card) bool {
			refused = refusedBy(src)
			return refused == nil
		})
		if refused != nil {
			return refused
		}
	}
	// Then the per-player GRANTED bans (#1316): a resolved spell's
	// "until your next turn, opponents can't cast spells from anywhere
	// other than their hands" or "opponents can't cast spells this
	// turn" outlives its source, so it is stored on the player rather
	// than derived from anything still on the battlefield. Checked
	// after the board's own statics and before the spell's own
	// condition, for the same reason those two are already in that
	// order: an external "can't" is a more useful refusal to report
	// than "this card refuses itself" when both apply.
	if label, banSource, ok := g.castBanForbidsLocked(caster, card, zone); ok {
		return &CantCastError{Reason: label, Source: banSource}
	}
	// #2559: "can't play cards from your hand" (Memory Vessel), the
	// stored ban both this gate and the land-play gate read.
	if zone == ZoneHand {
		if reason, banSource, ok := g.handPlayBanLocked(caster); ok && FromOwnHand(caster, card.Owner, zone) {
			return &CantCastError{Reason: reason, Source: banSource}
		}
		// S82: "that player plays with that card revealed in their
		// hand and can't play it" (Firestorm Phoenix).
		if reason, banSource, ok := g.handCardLockLocked(caster, card); ok {
			return &CantCastError{Reason: reason, Source: banSource}
		}
	}
	// #1987: "can't cast spells from their graveyards" (Shaman's
	// Trance), the stored ban both this gate and the land-play gate
	// read. Only the caster's own graveyard.
	if reason, banSource, ok := g.graveyardPlayBanLocked(caster, card, zone); ok {
		return &CantCastError{Reason: reason, Source: banSource}
	}
	// Then the spell's own condition (CR 205.4e). Last because a card
	// that is legal to cast on its own terms is still stopped by the
	// board, and reporting the board's reason is the more useful
	// message when both apply.
	if cond := CastConditionFor(card); cond != nil && !cond(g, caster, card) {
		return &CantCastError{Reason: CastConditionLabelFor(card)}
	}
	// ADR 0249: an Oathbreaker signature spell, only while its caster
	// controls their Oathbreaker (oathbreaker.go).
	if err := g.signatureSpellRefusalLocked(caster, card); err != nil {
		return err
	}
	return nil
}
