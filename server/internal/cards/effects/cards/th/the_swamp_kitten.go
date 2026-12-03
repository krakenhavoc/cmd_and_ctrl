package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// The Swamp Kitten — Legendary Creature — Cat {3}{B}, 2/2 (Unknown Event, S82
// gap7 f078, #6479):
//
//	"Land creatures and/or creatures you control with menace get +1/+1.
//	 At the beginning of combat on your turn, target Swamp you control becomes a
//	 0/0 black land creature and gains menace. It's still a land. Put a +1/+1
//	 counter on it. (It can't be blocked except by two or more creatures. It's
//	 dark and scary.)"
//
// The anthem is one layer-7c modify over every creature that is a land (any
// controller's) or that the Kitten's controller controls and that has menace,
// read through the layers on every pass, so a creature that is both gets +1/+1
// once ("and/or" is one set). The trigger is
// Oko's +1 shape on a Swamp: one scoped effect with no duration, pinned to the
// object (CR 611.2a, CR 400.7), adds the creature type in addition to land
// (CR 205.1b), makes it black (layer 5), gives menace (layer 6) and sets the
// base power and toughness to 0/0 (layer 7b), and the +1/+1 counter goes on
// afterwards, so the land is a 1/1 until something else changes it. A Swamp that
// is gone by resolution gets nothing.
//
// No simplification.
func init() {
	t := effects.Targeting(
		effects.AtBeginningOfYourCombat("The Swamp Kitten — target Swamp you control becomes a 0/0 black land creature with menace, then a +1/+1 counter",
			func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				mods := []game.Mod{
					game.AddTypesMod("Creature"),
					game.SetColorsMod(ctx.TextColors("B")...),
					game.AddKeywordsMod("menace"),
				}
				mods = append(mods, game.SetBasePTMods(0, 0)...)
				if err := (effects.ScopedEffectFor{
					Target:   id,
					Mods:     mods,
					Duration: game.IndefiniteDuration(),
					Label:    "The Swamp Kitten — becomes a 0/0 black land creature with menace",
				}).Apply(ctx); err != nil {
					return err
				}
				return effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}.Apply(ctx)
			}),
		effects.TargetPermanent("target Swamp you control", effects.Land(), effects.HasSubtype("Swamp"), effects.YouControl()))
	effects.Register(effects.Spec{
		OracleID:     "eba38613-bb48-4d96-b1c8-c87f1a1f9446",
		Name:         "The Swamp Kitten",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{t},
		Static: []game.StaticAbility{effects.B16Anthem(func(target *game.Card, _ *game.Game, source *game.Card) bool {
			if !target.IsCreature() {
				return false
			}
			return target.IsLand() || (target.Controller == source.Controller && game.HasKeyword(target, "menace"))
		}, 1, 1)},
	})
}
