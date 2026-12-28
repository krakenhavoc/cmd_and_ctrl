package effects

import (
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// graveyard_replacements.go — the CR 614 replacement on "if a card
// would be put into a graveyard from anywhere". Its own file rather
// than helpers.go, per the convention enters_tapped.go set and
// discard_replacements.go followed.
//
// The whole family is one sentence with one clause moved around:
//
//	Rest in Peace        every graveyard, cards and tokens alike
//	Leyline of the Void  an OPPONENT's graveyard only
//	Dauthi Voidwalker    an opponent's, and the exiled card gets a
//	                     void counter and may be cast — its own work
//	a disturb back face  itself only (SelfOnly, ADR 0107 §4)
//
// "From anywhere" is the load-bearing half, and it is why this could
// not be written before #931: a replacement only ever runs for a mover
// that pushes a move event through the CR 614 window, and until #931
// two graveyard arrivals did not — a library search that puts the card
// into a graveyard (Entomb, Buried Alive) and surveil's graveyard leg.
// Mill went through in #529, the battlefield exit has since S17, and a
// discard since #650. Every one of them now does, so "anywhere" is
// anywhere.
//
// The battlefield is included, which is the half worth saying out
// loud: a creature that would DIE is exiled instead, so it never died
// and its own dies-triggers never fire (CR 700.4) — the same shape
// Stone of Erech and Liesa, Forgotten Archangel already have, widened
// from "a creature an opponent controls" to every card in every zone.

// GraveyardBecomesExile describes "if a card would be put into a
// graveyard from anywhere, exile it instead" (CR 614.1a), with the one
// clause that differs between its members as a field.
type GraveyardBecomesExile struct {
	// OpponentsOnly restricts the effect to graveyards that are not
	// the source's controller's — Leyline of the Void's "into an
	// OPPONENT's graveyard". False is Rest in Peace: every graveyard,
	// the controller's own included.
	//
	// The graveyard a card is put into is always its owner's, so this
	// reads the destination the event names rather than deriving an
	// owner of its own.
	OpponentsOnly bool

	// YoursOnly restricts the effect to the source's controller's own
	// graveyard — Forbidden Crypt's "if a card would be put into YOUR
	// graveyard from anywhere, exile that card instead". The graveyard
	// is the card's owner's, as OpponentsOnly reads it.
	YoursOnly bool

	// NotControlledByYou restricts the effect to cards the source's
	// controller does NOT control — Valgavoth, Terror Eater's "if a
	// card YOU DIDN'T CONTROL would be put into an opponent's
	// graveyard". False leaves the family exactly as it was.
	//
	// It is a separate question from OpponentsOnly, and Valgavoth
	// asks both. The graveyard is always the card's OWNER's, so
	// OpponentsOnly alone would eat a creature you stole from an
	// opponent and then lost — which its owner's graveyard would
	// receive, but which you controlled. That is stronger than
	// printed, and stronger is the direction a simplification may
	// never go.
	//
	// Read off the card as it still sits in the zone it is leaving,
	// which is what makes the battlefield case work: control is only
	// ever different from ownership on the battlefield (Card.Controller
	// equals Owner everywhere else), and the CR 614 window runs before
	// the move.
	NotControlledByYou bool

	// SelfOnly restricts the effect to its own source — "If [this]
	// would be put into a graveyard from anywhere, exile it instead",
	// the line every disturb back face prints (ADR 0107 §4). Blightsteel
	// Colossus's shape with exile as the destination, and the family's
	// one replacement whose source is the object it moves.
	//
	// It works from every zone the source can be in with that face up,
	// and from none other, which is CR 712.8a doing the work rather
	// than this field: the entry it sits on is a back face's
	// ("<oracle_id>#1"), and a double-faced card has its back face's
	// characteristics only on the stack and the battlefield. So a
	// disturbed Aura that falls off, a disturbed creature that dies and
	// a disturbed spell that is countered are all exiled, and the same
	// card discarded from a hand goes to the graveyard as usual.
	SelfOnly bool

	// CardsOnly leaves tokens alone: "if a CARD would be put into an
	// opponent's graveyard" (Leyline of the Void, Dauthi Voidwalker,
	// Forbidden Crypt, Valgavoth). A token is not a card (CR 108.2), so
	// it goes to the graveyard, dies there as far as every "dies"
	// trigger is concerned (CR 700.4), and then ceases to exist
	// (CR 704.5d). False is Rest in Peace's and Necrodominance's "a
	// card OR TOKEN". Found by an agent-played game: an opponent's
	// Dauthi Voidwalker swallowed Teysa's sacrificed Soldier token and
	// every Blood Artist trigger with it.
	CardsOnly bool

	// OnlyTypes narrows the effect to cards with at least one of these
	// card types: Dryad Militant's "if an INSTANT OR SORCERY card would be
	// put into a graveyard from anywhere" is OnlyTypes {"instant",
	// "sorcery"} with CardsOnly. Read off the card as it sits in the zone
	// it is leaving (a resolving spell is still the spell card, so an
	// instant that finishes resolving is exiled, CR 608.2n). Empty is
	// every type, as before.
	OnlyTypes []string

	// LinkExiled makes the exiled card "exiled with" the source
	// (CR 607.2a): Valgavoth, Terror Eater's "you may play cards exiled
	// with Valgavoth". The link is Card.ExiledWith, naming the source
	// as the object it is now, stamped once the card has landed in
	// exile. Leave it unset for every other member of the family,
	// whose cards are simply gone (Rest in Peace, Leyline of the Void).
	LinkExiled bool

	// ExileCounter puts one counter of this kind on each card it
	// exiles: Dauthi Voidwalker's "instead exile it with a void counter
	// on it". The counter is stamped when the card lands in exile and
	// stays on it there. Leave it empty for every other member.
	ExileCounter string

	// FromBattlefield narrows the effect to a permanent: Samurai of the
	// Pale Curtain's "if a PERMANENT would be put into a graveyard"
	// leaves a discarded or milled card alone and exiles only what
	// leaves the battlefield (CR 614.1a, CR 110.1). Tokens are
	// permanents, so leave CardsOnly unset.
	FromBattlefield bool

	// Label is the CR 616 prompt header, shown when this and another
	// replacement both apply to the same move.
	Label string
}

// Build turns the description into the ReplacementEffect a Spec
// declares.
func (r GraveyardBecomesExile) Build() game.ReplacementEffect {
	// A plain exile is interchangeable with another card's (#7549); a
	// counter or a link on the exiled card is not, and neither is a
	// card's replacement of its own move.
	var plain game.ReplacementModification
	if !r.LinkExiled && r.ExileCounter == "" && !r.SelfOnly {
		plain = game.ModifyExileInstead()
	}
	return game.ReplacementEffect{
		// Two kinds, for the reason the CR 903.9 built-in declares two:
		// #650 split the discard off into its own event, so "from
		// anywhere" has to include a discarded card and a discard no
		// longer arrives as a plain move. The discard still HAPPENED
		// (CR 701.9a defines it by the move out of the hand), so
		// Megrim and the rest of the family still see it; only the
		// destination changes.
		Watches: []game.EventKind{game.EventZoneMove, game.EventDiscardCard},
		AppliesTo: func(ev *game.ReplacementEvent, g *game.Game, src *game.Card) bool {
			if ev.Kind != game.RepEventMove && ev.Kind != game.RepEventDiscard {
				return false
			}
			if ev.NewZone != game.ZoneGraveyard {
				return false
			}
			if r.SelfOnly && (src == nil || ev.CardID != src.InstanceID) {
				return false
			}
			if r.FromBattlefield && (ev.Kind != game.RepEventMove || ev.OldZone != game.ZoneBattlefield) {
				return false
			}
			if r.CardsOnly {
				if moving, ok := g.LookupCardForEffect(ev.CardID); ok && moving.IsToken() {
					return false
				}
			}
			if len(r.OnlyTypes) > 0 {
				moving, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !slices.ContainsFunc(r.OnlyTypes, moving.HasCardType) {
					return false
				}
			}
			if r.YoursOnly && (ev.NewZoneOwner == uuid.Nil || ev.NewZoneOwner != src.Controller) {
				return false
			}
			if r.OpponentsOnly && (ev.NewZoneOwner == uuid.Nil || !g.IsOpponent(src.Controller, ev.NewZoneOwner)) {
				return false
			}
			if r.NotControlledByYou {
				moving, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || moving.Controller == src.Controller {
					return false
				}
			}
			return true
		},
		Replace: func(ev *game.ReplacementEvent, _ *game.Game, src *game.Card) error {
			ev.NewZone = game.ZoneExile
			ev.NewZoneOwner = uuid.Nil
			ev.ExileCounter = r.ExileCounter
			if r.LinkExiled && src != nil {
				ev.ExiledWith = game.PermissionCardRef{ID: src.InstanceID, Epoch: src.ObjectEpoch}
			}
			return nil
		},
		Controller: func(_ *game.ReplacementEvent, _ *game.Game, src *game.Card) uuid.UUID {
			return src.Controller
		},
		Modification:    plain,
		SelfReplacement: r.SelfOnly,
		ActsOnItsSource: r.LinkExiled,
		StopsDeaths:     r.stopsDeaths(),
		Label:           r.Label,
	}
}

// stopsDeaths is whose creatures the clause keeps from dying: none for a
// clause about its own source, or one that names only instants and
// sorceries (Dryad Militant).
func (r GraveyardBecomesExile) stopsDeaths() game.DeathStop {
	if r.SelfOnly {
		return game.DeathStop{}
	}
	if len(r.OnlyTypes) > 0 && !slices.ContainsFunc(r.OnlyTypes, func(t string) bool { return t != "instant" && t != "sorcery" }) {
		return game.DeathStop{}
	}
	stop := game.DeathStop{Whose: game.DeathStopAll, NontokenOnly: r.CardsOnly}
	switch {
	case r.OpponentsOnly:
		stop.Whose = game.DeathStopOpponents
	case r.YoursOnly:
		stop.Whose = game.DeathStopYours
	}
	return stop
}

// DisturbedExile is a disturb back face's "If [name] would be put into
// a graveyard from anywhere, exile it instead" (ADR 0107 §4), declared
// on the back face's entry:
//
//	Replacements: []game.ReplacementEffect{DisturbedExile("Hook-Haunt Drifter")},
func DisturbedExile(name string) game.ReplacementEffect {
	return GraveyardBecomesExile{SelfOnly: true, Label: name + ": exiled instead of put into a graveyard"}.Build()
}
