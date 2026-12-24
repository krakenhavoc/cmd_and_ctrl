package game

import (
	"fmt"
	"slices"

	"github.com/google/uuid"
)

// replacement_order_suggest.go — #7556: the order a CR 616.1 prompt
// suggests, as the trigger pre-sort does for a trigger_order (#6689).
//
// The player asked is the one the event affects, and wants the best result
// for themselves: the least damage, the most of a counter that helps them,
// the fewest of one that hurts, the most life (#7930). Every order of the prompt's effects is
// played on a copy of the event, by the modification each declares
// (replacement_modification.go), and the best is suggested with one line
// that says what it gets: "least damage: 4 instead of 5".
//
// It is worked out as the prompt opens, on the event's own amount, and is
// display only: an answer is validated as any other order. A prompt gets no
// suggestion when any of its effects is not declared, or when which result
// is better is not certain. Prices are never guessed: a player who sees no
// suggestion orders the effects by hand, as before.

// maxSuggestedReplacements bounds the orders tried (6! = 720).
const maxSuggestedReplacements = 6

// everyOrderSame is the reason when no order changes the result.
const everyOrderSame = "every order gives the same result"

// replacementOutcome is what one order leaves of the event: how much, and
// for damage, dealt to whom (uuid.Nil when there is none).
type replacementOutcome struct {
	amount int
	target uuid.UUID
}

// suggestReplacementOrderLocked is the order `chooser` is offered for the
// effects of an order prompt, with the reason, or nothing.
//
// Caller must hold g.mu (write): AppliesTo may fill layer caches.
func (g *Game) suggestReplacementOrderLocked(ev *ReplacementEvent, applicable []activeReplacement, chooser uuid.UUID) ([]ReplacementEffectID, string) {
	if ev != nil && ev.Kind == RepEventCreateTokens {
		return g.suggestTokenOrderLocked(ev, applicable, chooser) // #7946
	}
	if ev == nil || len(applicable) < 2 || len(applicable) > maxSuggestedReplacements {
		return nil, ""
	}
	if ev.Kind != RepEventDamage && ev.Kind != RepEventCounter && ev.Kind != RepEventLife {
		return nil, ""
	}
	effects := make([]activeReplacement, 0, len(applicable))
	for _, a := range applicable {
		live, ok := g.liveReplacementSourceLocked(a)
		if !ok || !live.plainlyDeclared() {
			return nil, ""
		}
		effects = append(effects, live)
	}

	var best, worst replacementOutcome
	var bestOrder []int
	better := g.betterReplacementAmountLocked(ev, chooser)
	uniform, target := true, uuid.Nil
	first := replacementOutcome{amount: -1}
	order := make([]int, 0, len(effects))
	var walk func() bool
	walk = func() bool {
		if len(order) == len(effects) {
			got := g.playReplacementOrderLocked(ev, effects, order)
			if got.target != uuid.Nil {
				if target != uuid.Nil && target != got.target {
					return false // the orders deal it to different recipients
				}
				target = got.target
			}
			if first.amount < 0 {
				first, best, worst = got, got, got
				bestOrder = slices.Clone(order)
				return true
			}
			uniform = uniform && got == first
			if better != nil && better(got.amount, best.amount) {
				best, bestOrder = got, slices.Clone(order)
			}
			if better != nil && better(worst.amount, got.amount) {
				worst = got
			}
			return true
		}
		for i := range effects {
			if slices.Contains(order, i) {
				continue
			}
			order = append(order, i)
			if !walk() {
				return false
			}
			order = order[:len(order)-1]
		}
		return true
	}
	if !walk() {
		return nil, ""
	}
	ids := make([]ReplacementEffectID, 0, len(bestOrder))
	for _, i := range bestOrder {
		ids = append(ids, effects[i].id)
	}
	switch {
	case uniform:
		return ids, everyOrderSame
	case better == nil:
		return nil, ""
	case ev.Kind == RepEventDamage && target != ev.DamageTarget && !g.lessDamageIsBetterLocked(ev, target, chooser):
		return nil, "" // redirected to something its controller may want hit
	case ev.Kind == RepEventDamage:
		return ids, fmt.Sprintf("least damage: %d instead of %d", best.amount, worst.amount)
	case ev.Kind == RepEventLife && ev.LifeDelta > 0:
		return ids, fmt.Sprintf("most life: %d instead of %d", best.amount, worst.amount)
	case ev.Kind == RepEventLife:
		return ids, fmt.Sprintf("least life lost: %d instead of %d", -best.amount, -worst.amount)
	case better(1, 0):
		return ids, fmt.Sprintf("most counters: %d instead of %d", best.amount, worst.amount)
	}
	return ids, fmt.Sprintf("fewest counters: %d instead of %d", best.amount, worst.amount)
}

// plainlyDeclared reports whether a gathered effect does only what its
// Modification says when the chosen order reaches it. Prevention and a
// redirection are fine here, unlike in interchangeable: this only plays
// the order out.
func (a activeReplacement) plainlyDeclared() bool {
	e := a.effect
	return e.Modification.Declared() && !asksItsOwnQuestion(e) && e.EntryController == nil &&
		!e.SelfReplacement && !e.ActsOnItsSource && !e.Preemptive && !e.ThenInstead && e.Then.Key() == "" &&
		(a.id < selfReplacementIDBase || a.id >= scopedReplacementIDBase)
}

// playReplacementOrderLocked plays the effects on a copy of the event in
// one order, skipping one that no longer applies when it is reached, as the
// answer's resume does (CR 616.1f).
func (g *Game) playReplacementOrderLocked(ev *ReplacementEvent, effects []activeReplacement, order []int) replacementOutcome {
	probe := ev.modificationProbe()
	for _, i := range order {
		e, source := effects[i].effect, effects[i].source
		if e.AppliesTo != nil && !e.AppliesTo(probe, g, source) {
			continue
		}
		if e.Modification.Redirects() {
			// The recipient is the effect's to find, and rewriting the
			// probe's is all a declared redirection does.
			_ = e.Replace(probe, g, source)
			continue
		}
		e.Modification.Apply(probe)
	}
	if ev.Kind == RepEventCounter {
		return replacementOutcome{amount: probe.CounterDelta}
	}
	if ev.Kind == RepEventLife {
		return replacementOutcome{amount: probe.LifeDelta}
	}
	if probe.DamageAmount <= 0 {
		return replacementOutcome{}
	}
	return replacementOutcome{amount: probe.DamageAmount, target: probe.DamageTarget}
}

// betterReplacementAmountLocked is which of two amounts the chooser would
// rather have from the event, or nil when that is not certain.
func (g *Game) betterReplacementAmountLocked(ev *ReplacementEvent, chooser uuid.UUID) func(a, b int) bool {
	more := func(a, b int) bool { return a > b }
	less := func(a, b int) bool { return a < b }
	if ev.Kind == RepEventDamage {
		if g.lessDamageIsBetterLocked(ev, ev.DamageTarget, chooser) {
			return less
		}
		return nil
	}
	if ev.Kind == RepEventLife {
		// #7930: the player whose life changes chooses (CR 616.1), and for
		// them more life gained, or less lost, is better.
		if ev.LifePlayer != chooser || ev.LifeDelta == 0 {
			return nil
		}
		return more
	}
	if ev.CounterDelta <= 0 {
		return nil
	}
	if ev.CounterPlayer != uuid.Nil {
		if ev.CounterPlayer != chooser {
			return nil
		}
		switch ev.CounterName {
		case CounterEnergy, CounterExperience, CounterTicket:
			return more
		}
	} else {
		switch ev.CounterName {
		case CounterPlusOne, CounterLoyalty:
			return more
		}
	}
	// A counter that hurts, when somebody else puts it there. A player who
	// gives it to themselves or their own creature may want it.
	if ev.CounterPlacer == uuid.Nil || ev.CounterPlacer == chooser {
		return nil
	}
	if ev.CounterPlayer != uuid.Nil {
		if ev.CounterName == CounterPoison || ev.CounterName == CounterRad {
			return less
		}
		return nil
	}
	if ev.CounterName == CounterMinusOne || ev.CounterName == CounterStun {
		return less
	}
	return nil
}

// lessDamageIsBetterLocked reports whether the chooser is certainly better
// off the less damage `target` is dealt. Damage to the chooser is. Damage
// to their permanent is when another player's source deals it, unless the
// permanent is a battle (defeating it can be the point) or it, or something
// attached to it, has a trigger that watches damage (Boros Reckoner).
func (g *Game) lessDamageIsBetterLocked(ev *ReplacementEvent, target, chooser uuid.UUID) bool {
	if target == chooser {
		return true
	}
	i := findCardOnBattlefield(g, target)
	if i < 0 || g.Battlefield.Cards[i].Controller != chooser || g.Battlefield.Cards[i].IsBattle() {
		return false
	}
	if ev.SourceLKI == nil || ev.SourceLKI.Controller == uuid.Nil || ev.SourceLKI.Controller == chooser {
		return false
	}
	for j := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[j]
		if j != i && !c.IsAttachedTo(target) {
			continue
		}
		if CatalogTriggers == nil {
			break
		}
		for _, t := range CatalogTriggers(catalogAbilityKeyOf(c)) {
			if slices.Contains(t.Watches, EventDealDamage) {
				return false
			}
		}
	}
	return true
}

// ReplacementOrderSuggestion is the order a replacement_order prompt
// suggests and the one line that says why, or nothing. Display only.
func (c *PendingChoice) ReplacementOrderSuggestion() ([]ReplacementEffectID, string) {
	if c == nil || c.Kind != PendingChoiceReplacementOrder || c.replacementResume == nil {
		return nil, ""
	}
	return c.replacementResume.suggested, c.replacementResume.suggestedWhy
}
