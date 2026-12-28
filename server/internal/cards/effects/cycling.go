package effects

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cycling.go — #660: cycling and typecycling (CR 702.29).
//
// "Cycling {2}" is not an alternative way to cast the card, and the
// #94 body and five card files in this package said it was. It is an
// ACTIVATED ABILITY that functions only while the card is in its
// owner's hand:
//
//	"{2}, Discard this card: Draw a card."   CR 702.29a
//
// Typecycling (CR 702.29e) is the same ability with a different
// effect: "Basic landcycling {2}" is "{2}, Discard this card: Search
// your library for a basic land card, reveal it, put it into your
// hand, then shuffle."
//
// Both come out of one constructor pair, and both are ordinary CR 602
// activations — same stack item, same Effect closure, same cost
// validation — reaching the hand through ActivatedAbilityShape.Zones
// (ADR 0062 Decision 1) and paying through AbilityCost.DiscardSelf
// (Decision 2). Nothing in the engine knows the word "cycling" except
// the one declarative bit that makes EventCycle fire.

// Cycling is "Cycling <cost>" — CR 702.29a. `cost` is the printed
// mana cost of the ability, "{2}" or "{1}{R}"; the discard and the
// hand-only restriction come with the keyword and are not the card
// file's to spell out.
//
// Give the ability to the card the way its oracle text reads:
//
//	Activated: []ActivatedAbility{Cycling("{3}")},
//
// A card with cycling and nothing else is otherwise a plain Spec —
// the whole point of the constructor is that a Triome's cycling costs
// it one line.
func Cycling(cost string) ActivatedAbility {
	return ActivatedAbility{
		Label:   "Cycling " + cost + " (" + cost + ", Discard this card: Draw a card.)",
		Cost:    Plus(ManaCost(cost), DiscardThis()),
		Zones:   []game.ZoneKind{game.ZoneHand},
		Cycling: true,
		// ADR 0142: a draw (or, for typecycling, a tutor) answers nothing.
		// #2457: the draw is declared too, so the bot can see the card
		// turns itself into a card from the hand (ADR 0126's amendment
		// of 2026-10-12, self-replacing discards).
		Purpose: game.Purpose{Answers: game.AnswerValue, Draws: 1},
		Effect: func(g *game.Game, item *game.StackItem) error {
			return DrawCards{Player: item.Controller, N: 1}.Apply(NewContext(g, item))
		},
	}
}

// CycledPayoff is cycling row c declaring, beside its own draw, what the
// card's "when you cycle this card" trigger does (CR 702.29c, #8705):
// payoff is that trigger's purpose, which every activation of the row sets
// off. The trigger's own row is left as it is.
func CycledPayoff(c ActivatedAbility, payoff game.Purpose) ActivatedAbility {
	payoff.Answers = c.Purpose.Answers
	payoff.Draws += c.Purpose.Draws
	payoff.CycledPayoff = true
	c.Purpose = payoff
	return c
}

// Typecycling is "<Type>cycling <cost>" — CR 702.29e. `keyword` is
// the printed word ("Basic landcycling", "Plainscycling",
// "Slivercycling"), `what` is the clause as the card prints it ("a
// basic land card"), and `pred` decides which library cards match.
//
// The ability is a cycling ability (CR 702.29e says so explicitly), so
// it emits EventCycle and a "whenever you cycle a card" watcher sees
// it — which is why this shares Cycling's body rather than being a
// second kind of thing that happens to discard.
//
// The search is "search … reveal … put into your hand, then shuffle",
// which is CR 702.29e word for word: an unsuccessful search still
// shuffles, and the reveal is what stops a typecycling from being a
// hidden tutor.
func Typecycling(keyword, cost, what string, pred func(game.Card) bool) ActivatedAbility {
	ab := Cycling(cost)
	ab.Label = keyword + " " + cost + " (" + cost + ", Discard this card: Search your library for " +
		what + ", reveal it, put it into your hand, then shuffle.)"
	// It searches out a card rather than drawing one (#2457).
	ab.Purpose = game.Purpose{Answers: game.AnswerValue, Tutors: 1}
	if findsOnlyLands(keyword) {
		ab.Purpose.TutorsLandToHand = 1
	}
	reason := keyword + " — " + what + ", to your hand"
	ab.Effect = func(g *game.Game, item *game.StackItem) error {
		return SearchLibrary{
			Player:    item.Controller,
			Predicate: pred,
			Dest:      game.ZoneHand,
			Limit:     1,
			Reveal:    true,
			Shuffle:   true,
			Reason:    reason,
		}.Apply(NewContext(g, item))
	}
	return ab
}

// findsOnlyLands reports whether typecycling keyword searches for nothing
// but land cards (#7632): "Landcycling" and its qualified forms ("Basic
// landcycling", "Artifact landcycling"), and a basic land type's
// ("Plainscycling"), since only a land has a land type (CR 205.3d).
func findsOnlyLands(keyword string) bool {
	k := strings.ToLower(keyword)
	switch k {
	case "plainscycling", "islandcycling", "swampcycling", "mountaincycling", "forestcycling":
		return true
	}
	return strings.HasSuffix(k, "landcycling")
}

// BasicLandcycling is Typecycling's commonest printing — Sylvan
// Reclamation, the Zendikar cycling lands, the Ikoria cycle.
func BasicLandcycling(cost string) ActivatedAbility {
	return Typecycling("Basic landcycling", cost, "a basic land card", IsBasicLand)
}

// WheneverYouCycle is "Whenever you cycle a card, …" — Astral Slide,
// Drake Haven, Fluctuator's cousins. The source watches EventCycle
// and fires when the CONTROLLER of the watching permanent is the
// player who cycled (CR 702.29b: the cycling player is the one who
// activated the ability).
//
// It works from the battlefield today with no change to the
// harvester, because the battlefield scan is the harvester's first
// pass. "When you cycle THIS card" (Magmakin Artillerist) is a
// different trigger — the card is in the graveyard by the time the
// event fires (CR 702.29c) — and it now works too, watching via
// `InGraveyard(On(game.EventCycle, Self, …))`: #925 built the
// harvester's graveyard scan that ADR 0062 Decision 7 deferred.
func WheneverYouCycle(label string, effect Effect) game.TriggeredAbility {
	return On(game.EventCycle, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
		return source != nil && ev.Actor == source.Controller
	}, label, effect)
}
