package cardspr

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Priority Boarding — Enchantment {2}{R} (Unfinity, S82 GAP9 h010, seam
// S9-03, #6479):
//
//	"Whenever you roll a die, you may reveal the top card of your library.
//	 Do this only once each turn. Whenever you reveal a card with mana
//	 value less than the result this way, you may exile it. If you do, you
//	 may play it this turn."
//
// Two printed triggers, two registered triggers. The first fires once per
// die its controller rolls (one EventRollDie per kept die, CR 706.6), and
// "do this only once each turn" is read off the turn's log: a reveal this
// object already made this turn (the event names the object with its epoch,
// CR 400.7) leaves it nothing to do, and it does not trigger once that has
// happened. The reveal carries the die's result (its natural result plus
// every modifier, CR 706.2; a planar die has none, CR 706.7) on the reveal
// event (game.RevealSpec.Amount, S9-03), which is how the second trigger,
// linked to it ("this way", CR 607.2), reads "the result". It fires when
// the revealed card's mana value is less than that result, and its "yes"
// exiles that card, if it is still in the library, with a permission to
// play it this turn (a land may be played).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "68a9565e-0000-49c9-8036-bc242d6d465e",
		Name:         "Priority Boarding",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Optional(effects.On(game.EventRollDie, priorityBoardingRolled,
				"Priority Boarding — you may reveal the top card of your library (once each turn)",
				priorityBoardingReveal), "Reveal the top card of your library?"),
			effects.Optional(effects.On(game.EventRevealCards, priorityBoardingRevealedLess,
				"Priority Boarding — you may exile the revealed card; you may play it this turn",
				priorityBoardingExile), "Exile the revealed card? You may play it this turn."),
		},
	})
}

// priorityBoardingRef is the source as an object.
func priorityBoardingRef(source *game.Card) game.ObjectRef {
	return game.ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
}

// priorityBoardingRevealedThisTurn reports whether `by` revealed with this
// object's ability this turn (CR 603.2h: "its source's controller").
func priorityBoardingRevealedThisTurn(g *game.Game, ref game.ObjectRef, by uuid.UUID) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventRevealCards && ev.Actor == by && ev.CauseSource != nil && *ev.CauseSource == ref {
			return true
		}
	}
	return false
}

// priorityBoardingRolled is "whenever you roll a die", while the reveal has
// not been made this turn.
func priorityBoardingRolled(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	return ev.Kind == game.EventRollDie && ev.Actor == source.Controller &&
		!priorityBoardingRevealedThisTurn(g, priorityBoardingRef(source), source.Controller)
}

// priorityBoardingReveal reveals the top card, carrying the die's result.
func priorityBoardingReveal(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	ref, ok := g.SourceObjectForEffect(item)
	if !ok {
		ref = game.ObjectRef{ID: item.SourceCardID}
	}
	if priorityBoardingRevealedThisTurn(g, ref, item.Controller) {
		return nil
	}
	p := g.PlayerByIDForEffect(item.Controller)
	if p == nil || p.Library == nil || p.Library.Size() == 0 {
		return nil
	}
	top := p.Library.Cards[p.Library.Size()-1].InstanceID
	g.RevealForEffect(game.RevealSpec{
		Player: item.Controller, Source: item.SourceCardID, Reason: "Priority Boarding",
		Cards: []uuid.UUID{top}, Amount: item.Trigger.Event.RollResult(), CauseSource: &ref,
	})
	return nil
}

// priorityBoardingRevealedLess is "whenever you reveal a card with mana
// value less than the result this way".
func priorityBoardingRevealedLess(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventRevealCards || ev.CauseSource == nil || *ev.CauseSource != priorityBoardingRef(source) {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.ManaValue() < ev.Amount
}

// priorityBoardingExile exiles the revealed card with the permission.
func priorityBoardingExile(g *game.Game, item *game.StackItem) error {
	if item.Trigger == nil {
		return nil
	}
	card := item.Trigger.Event.CardID
	if z := g.FindCardZoneForEffect(card); z == nil || z.Kind != game.ZoneLibrary {
		return nil
	}
	return effects.ExileWithPermission{Target: card, GrantTo: item.Controller}.Apply(effects.NewContext(g, item))
}
