package legal

import (
	"reflect"
	"slices"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_counter_activation.go is the activated half of #7787 and
// #7805 (ADR 0009's amendment of 2026-12-27 on activated counters): Glen
// Elendra Archmage's "{U}, Sacrifice this creature: Counter target
// noncreature spell" held at a spell that can't be countered, or that the
// seat's own counter already targets, stops nobody.
//
// It is counterVerdict's rule with one more question. A cast pays mostly
// mana; an activation's other costs can be worth paying whatever the
// counter does, so any of these keeps the verdict:
//
//   - the creature it sacrifices is its own source, threatened as owner
//     answer 4 of ADR 0142 reads it (selfSacrificeMatches);
//   - it discards a card, and a card it could discard or a permanent of
//     the seat's triggers on a discard (madness, "whenever you discard a
//     card");
//   - it taps a creature before blocks, where being tapped changes what
//     that creature can or must do, or taps a permanent when it or
//     another of the seat's nonland permanents triggers on a tap;
//   - it removes a counter that does something by itself (a -1/-1 counter,
//     a stun counter);
//   - it has any cost not named here (plainCounterCost). A new cost kind
//     keeps the stop until someone reads it.
//
// Channel (Mirrorshell Crab, Ghost-Lit Warder) needs nothing of its own:
// the card discards itself from the hand, which answers only through a
// discard trigger. handSizeActivationVerdict still offers it at the seat's
// own end step with too many cards in hand.

// counterActivationVerdict is v, or false for an activation with no verdict
// that only counters, at targets counterVerdict says it does nothing to,
// and whose payment is no answer of its own. taps is the other
// permanents it taps, cc the counters it removes, and gaveUp the permanents
// it sacrifices, returns or exiles, its source aside.
func (e *enumerator) counterActivationVerdict(source *game.Card, zone game.ZoneKind, ab game.ActivatedAbilityShape, targets []game.TargetRef, taps []uuid.UUID, cc counterChoice, v *bool, gaveUp ...[]uuid.UUID) *bool {
	if v != nil {
		return v
	}
	w := e.answerWindow()
	gaveUp = append(slices.Clone(gaveUp), selfPayment(source, ab.Cost.SacrificeSelf && zone == game.ZoneBattlefield))
	no := w.counterVerdict(e.g, e.seat, targets, ab.Purpose.Targets, ab.Purpose.Answers, ab.Modes != nil, nil, gaveUp...)
	if no == nil || w.selfSacrificeMatches(selfSacrificed(source, zone, ab.Cost.SacrificeSelf)) || !plainCounterCost(ab.Cost) ||
		e.discardAnswers(source, ab.Cost) || e.tapAnswers(source, ab.Cost, taps) || removesActiveCounter(cc) {
		return v
	}
	return no
}

// plainCounterCost reports whether every part of the cost is one
// counterActivationVerdict reads, or one that does nothing for its payer:
// mana, life, a reveal, and a card already exiled with the source (Jester's
// Scepter).
func plainCounterCost(c game.AbilityCost) bool {
	if c.TapOthers != nil && c.TapOthers.Untap {
		return false
	}
	if c.ExileCards != nil && !c.ExileCards.ExiledWithSource {
		return false
	}
	c.Mana, c.Life, c.RevealCards, c.ExileCards = "", 0, nil, nil
	c.SacrificeSelf, c.SacrificeOther, c.ReturnToHand, c.ExilePermanents = false, nil, nil, nil
	c.DiscardSelf, c.DiscardCards = false, nil
	c.Tap, c.TapOthers = false, nil
	c.RemoveCounters = nil
	return reflect.DeepEqual(c, game.AbilityCost{})
}

// discardAnswers reports whether a discard this cost makes could be worth
// making by itself: a permanent the seat controls, the source when it
// discards itself, or, when the cost discards other cards, any card in the
// seat's hand has a trigger that watches a discard. It doesn't read what the
// trigger does or which cards it is for. The whole hand is read because the
// enumerator offers one discard for the payment, not one per card.
func (e *enumerator) discardAnswers(source *game.Card, cost game.AbilityCost) bool {
	if !cost.DiscardSelf && cost.DiscardCards == nil {
		return false
	}
	if e.controlsTriggerOn(game.EventDiscardCard, true) || (cost.DiscardSelf && triggersOn(source, game.EventDiscardCard)) {
		return true
	}
	if cost.DiscardCards == nil || e.p.Hand == nil {
		return false
	}
	for i := range e.p.Hand.Cards {
		if triggersOn(&e.p.Hand.Cards[i], game.EventDiscardCard) {
			return true
		}
	}
	return false
}

// tapAnswers reports whether a tap this cost makes could be worth making by
// itself. Before blocks, a tapped creature can't be declared as an attacker
// or a blocker, so it escapes a goad or a lure. Otherwise only a trigger on
// the tap can matter. A land with such a trigger (City of Brass) watches
// its own mana taps, so another permanent's tap doesn't ask about it.
func (e *enumerator) tapAnswers(source *game.Card, cost game.AbilityCost, taps []uuid.UUID) bool {
	if cost.Tap {
		taps = append(slices.Clone(taps), source.InstanceID)
	}
	if len(taps) == 0 {
		return false
	}
	beforeBlocks := e.g.Turn.Step == game.StepBeginCombat || e.g.Turn.Step == game.StepDeclareAttackers
	for _, id := range taps {
		if c := battlefieldCardByID(e.g, id); c != nil && ((beforeBlocks && c.IsCreature()) || triggersOn(c, game.EventTapCard)) {
			return true
		}
	}
	return e.controlsTriggerOn(game.EventTapCard, false)
}

// removesActiveCounter reports whether the payment removes a counter that
// does something by itself (game.InertCounterKind).
func removesActiveCounter(cc counterChoice) bool {
	return slices.ContainsFunc(cc.parts, func(p counterPart) bool { return !game.InertCounterKind(p.kind) })
}

// controlsTriggerOn reports whether a permanent the seat controls has a
// triggered ability that watches kind.
func (e *enumerator) controlsTriggerOn(kind game.EventKind, lands bool) bool {
	if e.g.Battlefield == nil {
		return false
	}
	for i := range e.g.Battlefield.Cards {
		c := &e.g.Battlefield.Cards[i]
		if c.Controller == e.seat && (lands || !c.IsLand()) && triggersOn(c, kind) {
			return true
		}
	}
	return false
}

// triggersOn reports whether c has a triggered ability that watches kind.
func triggersOn(c *game.Card, kind game.EventKind) bool {
	return slices.ContainsFunc(game.TriggersForCard(*c), func(t game.TriggeredAbility) bool { return slices.Contains(t.Watches, kind) })
}
