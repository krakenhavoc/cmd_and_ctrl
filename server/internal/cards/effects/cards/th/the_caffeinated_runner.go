package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Caffeinated Runner — Legendary Creature — Elemental Gamer {1}{R}{W},
// 3/2 (Unknown Event playtest, S82 GAP9 h027, seam S9-15, #6479):
//
//	"Whenever the The Caffeinated Runner enters or attacks, create a Food
//	 token.
//	 Sacrifice a Food: Target creature gains haste until end of turn.
//	 Whenever it next becomes tapped this turn, untap it.
//	 Ready to run (You can have two commanders if both have ready to run.)"
//
// The trigger is Sun Titan's "enters or attacks" making the catalog Food
// (ADR 0083). The activation's cost is Bosco's "Sacrifice a Food" (any Food
// you control, token or not). It grants haste until end of turn, then
// creates a delayed triggered ability (CR 603.7) that watches that creature,
// as the object it was when the ability resolved, becoming tapped this turn
// and fires once ("next"): an effect, a cost or a mana ability taps it with
// EventTapCard, and an attack declaration taps it with only EventAttack (so a
// vigilance attacker, which never becomes tapped, does not use it up). The
// trigger goes on the stack and untaps the creature if it is still that
// object (CR 603.7c). The trigger ends with the turn whether or not it
// fired. A target gone when the ability resolves gets nothing (CR 608.2b).
// "Ready to run" is a deck-building pairing the deck checker reads off the
// oracle text (deck/commander_variants.go).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "c1d8b17f-7a21-479f-9907-2276a035e289",
		Name:         "The Caffeinated Runner",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEntersOrAttacks("The Caffeinated Runner — create a Food token",
				effects.Do(effects.CreateToken{Template: effects.FoodToken(), N: 1})),
		},
		Activated: []effects.ActivatedAbility{{
			Label: "Sacrifice a Food: Target creature gains haste until end of turn. Whenever it next becomes tapped this turn, untap it.",
			Purpose: game.Purpose{
				Answers: game.AnswerCombatGrant,
				Targets: game.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "haste")),
			},
			Cost:    game.AbilityCost{SacrificeOther: effects.SacrificeSpec("a Food", effects.HasSubtype("Food"))},
			Targets: effects.TargetCreature("target creature"),
			Effect:  caffeinatedRunnerActivate,
		}},
	})
}

const caffeinatedRunnerUntapLabel = "The Caffeinated Runner — untap that creature"

func caffeinatedRunnerActivate(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"haste"},
		Label: "The Caffeinated Runner — haste until end of turn"}).Apply(ctx); err != nil {
		return err
	}
	c, ok := g.LookupCardForEffect(id)
	if !ok {
		return nil
	}
	d := g.UntilEndOfTurnDuration()
	g.ScheduleDelayedTriggerForEffect(game.DelayedTrigger{
		Controller:   item.Controller,
		SourceCardID: item.SourceCardID,
		Label:        caffeinatedRunnerUntapLabel,
		On:           []game.EventKind{game.EventTapCard, game.EventAttack},
		Condition:    caffeinatedRunnerThatOneTapped,
		Body:         caffeinatedRunnerUntapBody,
		Params:       game.EffectParams{Object: game.ObjectRef{ID: id, Epoch: c.ObjectEpoch}},
		Duration:     &d,
	})
	return nil
}

// caffeinatedRunnerThatOneTapped is "it becomes tapped": an EventTapCard of
// that object, or its attack declaration when the attack tapped it. An
// on-disk key: never renamed, never reused.
var caffeinatedRunnerThatOneTapped = game.DelayedCondition("tap/caffeinated-runner-that-creature-becomes-tapped",
	func(ev game.Event, dt *game.DelayedTrigger, g *game.Game, _ game.EffectParams) bool {
		p := dt.Params
		if ev.CardID != p.Object.ID || (ev.Kind != game.EventTapCard && ev.Kind != game.EventAttack) {
			return false
		}
		c, ok := g.LookupCardForEffect(ev.CardID)
		if !ok || c.ObjectEpoch != p.Object.Epoch {
			return false
		}
		return ev.Kind != game.EventAttack || c.Tapped
	})

// caffeinatedRunnerUntapBody untaps the creature if it is still the object
// the trigger watched. An on-disk key: never renamed, never reused.
var caffeinatedRunnerUntapBody = game.DelayedBody("caffeinated-runner/untap-that-creature", func(g *game.Game, _ *game.StackItem, p game.EffectParams) error {
	c, ok := g.LookupCardForEffect(p.Object.ID)
	if !ok || c.ObjectEpoch != p.Object.Epoch || !g.Battlefield.Contains(c.InstanceID) {
		return nil
	}
	return g.UntapTargetForEffect(c.InstanceID)
})
