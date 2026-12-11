package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Polis the Planeshifter — Legendary Creature — Azra Wizard {2}{R}, 3/3
// (Unknown Event, S82 GAP12, #6479):
//
//	"When Polis the Planeshifter enters the battlefield, choose a plane at
//	 random from among all planechase planes. Polis the Planeshifter has
//	 all abilities of the last chosen plane. (Rolls of the planar die don't
//	 affect Polis.)
//	 {W}{U}{B}{R}{G}: Flip a coin. If you win the flip, do Polis the
//	 Planeshifter's chaos ensues effect. If you lose the flip, choose a new
//	 plane for Polis the Planeshifter."
//
// The plane is chosen at random from the catalog's planes (owner answers
// Q2 (a) and Q39) and stored as Polis's chosen card name, which players
// see on the card (game/chaos_in_place.go). A layer-6 static gives Polis
// that plane's whole text box (HasAllAbilitiesOfTheChosenPlane): its
// statics, its triggered abilities, its activated and mana abilities
// (functioning on the battlefield, game.TextBoxPartDef) and its rule
// statics, with Polis as their source and its controller as "you". A
// static of the plane in layers 1-5 is not applied from a layer-6 grant
// (ADR 0093 Decision 10), as for every granted ability. "When you
// planeswalk to <this>" never triggers for a creature. The reminder is a
// trigger suppressor (PlanarDieRollsDontAffectThis): a roll of the
// planar die triggers none of Polis's abilities, while an effect's
// "chaos ensues" (CR 311.7) still triggers its chaos ability. The
// activated ability flips a coin (a called flip, keyed); a win does
// Polis's chaos ensues effect as part of the resolution, its targets
// chosen then and no ability put on the stack
// (game.DoChaosEnsuesEffectForEffect); a loss chooses a new plane at
// random, the current one left out.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "0392f4ee-0614-4330-96ba-36d310c818e4",
		Name:         "Polis the Planeshifter",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Polis the Planeshifter — choose a plane at random from among all planechase planes",
				effects.ChooseAPlaneAtRandom(false)),
		},
		Static: []game.StaticAbility{
			effects.HasAllAbilitiesOfTheChosenPlane("Polis the Planeshifter has all abilities of the last chosen plane."),
		},
		TriggerSuppressors: []game.TriggerSuppressor{effects.PlanarDieRollsDontAffectThis()},
		Activated: []effects.ActivatedAbility{{
			Label: "{W}{U}{B}{R}{G}: Flip a coin. If you win the flip, do Polis the Planeshifter's chaos ensues effect. If you lose the flip, choose a new plane for Polis the Planeshifter.",
			// A chaos effect is a value play whatever the board, never a
			// response to a spell (ADR 0142).
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Cost:    effects.ManaCost("{W}{U}{B}{R}{G}"),
			Effect:  effects.FlipThenDoChaosEnsuesEffectOrChooseANewPlane("Polis the Planeshifter — call the coin flip"),
		}},
	})
}
