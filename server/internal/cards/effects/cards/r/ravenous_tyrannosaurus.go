package cardsr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Ravenous Tyrannosaurus — "Devour 3 (As this creature enters, you may
// sacrifice any number of creatures. It enters with three times that
// many +1/+1 counters on it.) Whenever this creature attacks, it deals
// damage equal to its power to up to one other target creature. Excess
// damage is dealt to that creature's controller instead."
//
// Devour is devour.go's. The attack trigger splits the damage at CR
// 120.4a's lethal line (DamageExcessToControllerInstead). Power is read as the trigger resolves,
// as it last was if the Tyrannosaurus has left (CR 608.2h). No simplifications.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9cfac390-4638-4654-8b50-65c0f0886b18",
		Name:         "Ravenous Tyrannosaurus",
		Completeness: effects.CompletenessFull,
		Replacements: []game.ReplacementEffect{effects.Devour("Ravenous Tyrannosaurus", 3)},
		Triggered: []game.TriggeredAbility{{
			Watches: []game.EventKind{game.EventAttack},
			AppliesTo: func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.AttackDeclared(ev, source)
			},
			Key:     "Ravenous Tyrannosaurus — damage equal to its power to up to one other target creature, excess to its controller",
			Purpose: game.Purpose{DamagesUntargetedPlayer: true},
			Targets: effects.Another(effects.TargetCreature("up to one other target creature")).WithCount(0, 1),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				_, err := effects.DamageExcessToControllerInstead(ctx, item.SourceCardID, id, effects.SourcePowerOrLastKnown(ctx))
				return err
			},
		}},
	})
}
