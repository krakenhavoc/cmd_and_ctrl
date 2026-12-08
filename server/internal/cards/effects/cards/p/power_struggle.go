package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Power Struggle — Enchantment {2}{U}{U}{U} (Astral, S82 GAP10 seam S10-09,
// #6479, built under owner answer Q23):
//
//	"During each player's upkeep, that player exchanges control of random
//	 target artifact, creature or land he or she controls, for control of
//	 random target permanent of the same type that a random opponent
//	 controls."
//
// At the beginning of each player's upkeep. Both targets are drawn at
// random as the trigger goes on the stack (CR 603.3d): first one of that
// player's artifacts, creatures and lands; then, on the owner's Q23
// reading (docs/rulings/un-readings.md), one of the first target's types
// among artifact, creature and land is rolled, and an opponent of that
// player is rolled, and the second target is drawn among that opponent's
// permanents of that type (game/rolled_target.go). With nothing to draw
// for either, the trigger is removed. The exchange is all or nothing
// (CR 701.12a) and lasts indefinitely.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "159789a3-cef3-4260-9ea4-65856df5c523",
		Name:            "Power Struggle",
		Completeness:    effects.CompletenessFull,
		CaveatIsReading: true,
		Caveats:         []string{"\"The same type\" is read as artifact, creature or land, picked at random from the types the first permanent has."},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.AtEachUpkeep("Power Struggle — that player exchanges control of two random targets", powerStruggleExchange),
				effects.Clauses(
					effects.ChosenAtRandom(effects.ControlledByThatEventActor(effects.TargetPermanent("random target artifact, creature or land that player controls",
						effects.Or(effects.Artifact(), effects.Creature(), effects.Land())))),
					effects.OfRolledTypeARandomOpponentControls(effects.TargetPermanent("random target permanent of the same type that a random opponent controls"), 0),
				),
			),
		},
	})
}

// powerStruggleExchange exchanges control of the two targets if both are
// still legal (CR 608.2b, 701.12a).
func powerStruggleExchange(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	a, okA := ctx.ClauseTarget(0)
	b, okB := ctx.ClauseTarget(1)
	if !okA || !okB || len(ctx.LegalTargets()) != 2 {
		return nil
	}
	_, err := effects.ExchangeControl{A: a.ID, B: b.ID, Label: "Power Struggle — exchange control"}.ApplyAndReport(ctx)
	return err
}
