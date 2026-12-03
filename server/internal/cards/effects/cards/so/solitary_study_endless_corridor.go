package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Solitary Study // Endless Corridor — Enchantment — Room (Alchemy: Duskmourn;
// S82 GAP7 batch f185, #6479; CR 709.5):
//
//	Solitary Study {1}{W}: "Creatures you control get +1/+0."
//	Endless Corridor {1}{W}: "When you unlock this door, conjure a duplicate
//	of this card into your hand. When you do, target creature you control
//	gains first strike until end of turn."
//
// Each door's ability is gated on its own door (Room). The duplicate
// (S7-13) is of this CARD: the whole Room, both halves, with its
// perpetual changes and none of its unlocked designations, conjured into
// the controller's hand wherever the Room is by then. "When you do" is a
// CR 603.12 reflexive trigger created only once the duplicate has
// landed; its target is chosen as it goes on the stack.
//
// No simplification.
func init() {
	effects.Register(effects.Room(effects.RoomSpec{
		OracleID:     "cf036c4c-4694-496d-8dc1-ff40a22cc757",
		Name:         "Solitary Study // Endless Corridor",
		Completeness: effects.CompletenessFull,
		Left:         effects.Door{Static: []game.StaticAbility{effects.B16Anthem(effects.B41CreatureYouControlStatic, 1, 0)}},
		Right: effects.Door{Triggered: []game.TriggeredAbility{effects.WhenYouUnlockThisDoor(game.DoorRight,
			"Endless Corridor — conjure a duplicate of this card into your hand",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				ids, err := effects.ConjureDuplicates(ctx, ctx.Controller(), game.ZoneHand, game.KeyedTail{}, ctx.Source())
				if err != nil || len(ids) == 0 {
					return err
				}
				return effects.WhenYouDo("Endless Corridor — target creature you control gains first strike until end of turn",
					endlessCorridorFirstStrike).Apply(ctx)
			})}},
	}))
}

// endlessCorridorFirstStrike is "When you do, target creature you control
// gains first strike until end of turn". An on-disk key.
var endlessCorridorFirstStrike = game.ReflexiveBody("s82-gap7-f185/endless-corridor-first-strike",
	effects.SimpleBody(func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		t, ok := effects.FirstLegalTarget(ctx)
		if !ok || t.Kind != game.TargetCard {
			return nil
		}
		return effects.GrantKeywordUntilEOT{Target: t.ID, Keywords: []string{"first strike"}, Label: "Endless Corridor — first strike"}.Apply(ctx)
	}),
	effects.ConstTargets(func() *game.TargetSpec {
		return effects.TargetCreature("target creature you control", effects.YouControl())
	}))
