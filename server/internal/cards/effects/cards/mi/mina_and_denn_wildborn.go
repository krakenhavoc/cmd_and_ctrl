package cardsmi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Mina and Denn, Wildborn — Legendary Creature — Elf Ally {2}{R}{G}, 4/4 (Secret Lair
// Drop):
//
//	"You may play an additional land on each of your turns.
//	 {R}{G}, Return a land you control to its owner's hand: Target creature gains
//	 trample until end of turn."
//
// The extra land play is the printed AdditionalLandPlays (Song of Creation's), one for
// each of its controller's turns while it is on the battlefield. The ability's cost is
// Floodbringer's: {R}{G} and a land its controller chooses at announce, returned
// to its owner's hand before the ability goes on the stack (a land that has gone
// can't be returned, so the cost can't be paid). The target creature, any player's,
// gains trample until end of turn.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:            "e091718c-0c26-46d9-b694-f95effbac3e5",
		Name:                "Mina and Denn, Wildborn",
		Completeness:        effects.CompletenessFull,
		AdditionalLandPlays: 1,
		Purpose:             game.Purpose{ExtraLandDrops: 1},
		Activated: []effects.ActivatedAbility{{
			Label: "{R}{G}, Return a land you control to its owner's hand: Target creature gains trample until end of turn.",
			Cost: effects.Plus(
				effects.ManaCost("{R}{G}"),
				effects.ReturnAPermanentToHand("a land you control", effects.Land()),
			),
			Targets: effects.TargetCreature("target creature"),
			Purpose: effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "trample")),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"trample"}, Label: "Mina and Denn — trample until end of turn"}.Apply(ctx)
			},
		}},
	})
}
