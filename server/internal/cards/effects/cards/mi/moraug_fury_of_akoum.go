package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Moraug, Fury of Akoum — Legendary Creature — Minotaur Warrior
// {4}{R}{R}, 6/6 (EDHREC top 1,000, #3654):
//
//	"Each creature you control gets +1/+0 for each time it has attacked
//	 this turn.
//	 Landfall — Whenever a land you control enters, if it's your main
//	 phase, there's an additional combat phase after this phase. At the
//	 beginning of that combat, untap all creatures you control."
//
// The pump is a layer 7c static reading the per-object attack tally
// (Aurelia's "first time each turn" memory), so a creature that attacks
// in the extra combat reads +2/+0 and one that has not attacked reads
// nothing; a creature put onto the battlefield attacking was never
// declared as an attacker, so it has not attacked (the 2020-09-25
// ruling). The landfall half is the extra-combat machinery Aurelia and
// Combat Celebrant already use, gated on a main phase of its
// controller's turn (the intervening-if of CR 603.4).
//
// The untap is a delayed trigger bound to the combat this landfall added
// (ADR 0188 Decision 5, DelayedTrigger.OnPhaseID), not to every combat:
// resolved in the precombat main phase, the added combat comes before the
// turn's regular one and only it untaps (the ruling), and two landfalls
// in the postcombat main phase make two consecutive combats that each
// untap at their own beginning, with no main phase between them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6288c0cb-cf32-4ae9-abf0-104ec71654fa",
		Name:         "Moraug, Fury of Akoum",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{{
			Label: "Each creature you control gets +1/+0 for each time it has attacked this turn.",
			// The count changes at each declaration, which is the event
			// that re-evaluates a static flagged this way.
			DependsOnAttackingStatus: true,
			Layer:                    game.Layer7PT,
			SubLayer:                 game.SubLayer7C_Modify,
			AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			},
			Apply: func(c *game.Characteristic, target *game.Card, g *game.Game, _ *game.Card) {
				c.Power += g.TimesAttackedThisTurn(target.InstanceID)
			},
		}},
		Triggered: []game.TriggeredAbility{moraugLandfall()},
	})
}

// moraugExtraCombat is "there's an additional combat phase after this
// phase. At the beginning of that combat, untap all creatures you
// control."
var moraugExtraCombat = func() effects.Effect {
	a := effects.ExtraCombatAfterThisPhase()
	a.AtThatCombat = &effects.ScheduleDelayedTrigger{
		Label: "Moraug, Fury of Akoum — untap all creatures you control",
		Body:  effects.UntapAllYouControlAtThatCombatBody,
	}
	return effects.Do(a)
}()

// moraugLandfall is "landfall — whenever a land you control enters, if
// it's your main phase, there's an additional combat phase after this
// phase". It declares the landfall filter as data (game.EntryWatch, as
// effects.Landfall does), so the trigger-order check reads that it
// doesn't react to a token or a creature entering (#8721); the main-phase
// "if" only narrows it further.
//
// #8300: it declares the combat it adds and who attacks in it, every
// creature its controller controls, untapped as that combat begins
// (ExtraCombatUntapped), so a bot prices a land played in a main phase
// with Moraug out. Read on the row's own: the declaration says nothing
// about whose main phase it is, which the bot reads off the turn.
func moraugLandfall() game.TriggeredAbility {
	t := effects.On(game.EventETB, effects.AllOf(effects.LandEnteredUnderYourControl, func(_ game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
		return source != nil && effects.B14InYourMainPhase(g, source.Controller)
	}),
		"Moraug, Fury of Akoum — additional combat phase, untap all creatures you control",
		moraugExtraCombat)
	t.EntryWatch = game.EntryWatch{Land: true, YourControl: true}
	t.Purpose = game.Purpose{ExtraCombat: 1, ExtraCombatAttackers: game.ExtraCombatUntapped}
	return t
}
