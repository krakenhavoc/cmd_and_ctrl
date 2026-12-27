package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f154_helpers.go — the augment conditions and predicates batch f154
// (Unstable hosts and augments, #6479) shares.

// F154YoureDealtDamage is "whenever you're dealt damage," as an augment
// condition: damage dealt to the combined creature's controller.
func F154YoureDealtDamage() AugmentTrigger {
	when := AugmentWhen([]game.EventKind{game.EventDealDamage},
		func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
			_, ok := B43YouWereDealtDamage(ev, source, g)
			return ok
		})
	// #9065: once each time, however many sources hit you together.
	return func(h game.TriggeredAbility, label string) game.TriggeredAbility {
		return WithAtBatchEnd(when(h, label), ThatMuchDamage())
	}
}

// F154NontokenCreatureYouControlDied is "whenever a nontoken creature you
// control dies": the dead creature was nontoken and was under your control as
// it died, the combined creature included.
func F154NontokenCreatureYouControlDied(ev game.Event, source *game.Card, ch game.Characteristic, g *game.Game) bool {
	if !ACreatureYouControlDied(ev, source, ch, g) {
		return false
	}
	dead, ok := DiedCreature(ev, g)
	return ok && !IsToken(dead)
}

// F154AnOpponentWasDealtDamageThisTurn is "an opponent was dealt damage this
// turn": damage, not life loss, dealt to a player other than `you`.
func F154AnOpponentWasDealtDamageThisTurn(g *game.Game, you uuid.UUID) bool {
	for _, ev := range g.EventsThisTurn() {
		if ev.Kind == game.EventDealDamage && ev.Amount > 0 && g.IsOpponent(you, ev.Target) && g.PlayerByIDForEffect(ev.Target) != nil {
			return true
		}
	}
	return false
}

// CondF154OpponentWasDealtDamage is "if an opponent was dealt damage this
// turn" as an intervening "if" (CR 603.4).
type CondF154OpponentWasDealtDamage struct{}

func (CondF154OpponentWasDealtDamage) Holds(ctx *Context) bool {
	return F154AnOpponentWasDealtDamageThisTurn(ctx.Game, ctx.Controller())
}

// Condition declares no footprint: it reads the turn's damage events.
func (CondF154OpponentWasDealtDamage) Condition() (game.FootprintStep, bool) {
	return game.FootprintStep{}, false
}

// CondF154YouRolledADieThisTurn is "if you rolled a die this turn" as an
// intervening "if" (CR 603.4).
type CondF154YouRolledADieThisTurn struct{}

func (CondF154YouRolledADieThisTurn) Holds(ctx *Context) bool {
	return DiceRolledThisTurnAtLeast(ctx.Game, ctx.Controller(), 1)
}

// Condition declares no footprint: it reads the turn's dice events.
func (CondF154YouRolledADieThisTurn) Condition() (game.FootprintStep, bool) {
	return game.FootprintStep{}, false
}

// F154AtEachEndStepIf is "At the beginning of each end step, if <cond>,": the
// intervening "if" is checked as the ability triggers and as it resolves.
func F154AtEachEndStepIf(cond Condition) AugmentTrigger {
	return func(h game.TriggeredAbility, _ string) game.TriggeredAbility {
		h.Watches = []game.EventKind{game.EventBeginEndStep}
		h.AppliesTo = func(ev game.Event, _ *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return B15EndStepBegan(ev)
		}
		return InterveningIf(cond, h)
	}
}

// F154AtYourUpkeep is "At the beginning of your upkeep," as an augment
// condition.
func F154AtYourUpkeep() AugmentTrigger {
	return AugmentWhen([]game.EventKind{game.EventBeginUpkeep},
		func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return ev.Kind == game.EventBeginUpkeep && ev.Actor == source.Controller
		})
}

// F154ThisDealtCombatDamageToAPlayer is "whenever this creature deals combat
// damage to a player," as an augment condition.
func F154ThisDealtCombatDamageToAPlayer() AugmentTrigger {
	return AugmentWhen([]game.EventKind{game.EventDealDamage}, ThisDealtCombatDamageToAPlayer)
}

// HostCardOrCardWithAugment matches "host card or card with augment": a card
// with the Host supertype, or one whose catalog row has an augment ability.
func HostCardOrCardWithAugment() CardPredicate {
	return func(_ *game.Game, _ uuid.UUID, c game.Card) bool {
		if c.HasSupertype(game.HostSupertype) {
			return true
		}
		spec, ok := Lookup(c.OracleID)
		return ok && (spec.AugmentTrigger != nil || spec.AugmentActivated != nil)
	}
}

// AugmentAtInstantSpeed is Augment with the sorcery restriction lifted: "You
// may activate this card's augment ability any time you could cast an
// instant" (Ninja).
func AugmentAtInstantSpeed(cost string) ActivatedAbility {
	a := Augment(cost)
	a.SorcerySpeed = false
	return a
}
