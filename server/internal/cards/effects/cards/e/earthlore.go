package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Earthlore — Enchantment — Aura {G} (Ice Age, #5636):
//
//	"Enchant land you control
//	 Tap enchanted land: Target blocking creature gets +1/+2 until end of
//	 turn. Activate only if enchanted land is untapped."
//
// The cost is "Tap enchanted land" (a tap-others cost on the permanent the
// Aura is attached to, not the {T} symbol), judged on the one land the Aura
// is on (TargetSpec.IsTheSourcesHost). The restriction "activate only if
// enchanted land is untapped" is the activation condition (CR 602.5b); the
// cost could not be paid by a tapped land anyway.
//
// No simplification.
func init() {
	const name = "Earthlore"
	effects.Register(effects.Spec{
		OracleID:     "91fbffd1-0886-45fa-bf3e-4c9864458431",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantLand(effects.YouControl()),
		Purpose:      game.Purpose{Aura: game.AuraBenefit},
		Activated: []effects.ActivatedAbility{{
			Label:   "Tap enchanted land: Target blocking creature gets +1/+2 until end of turn. Activate only if enchanted land is untapped.",
			Purpose: earthlorePurpose(),
			Cost:    effects.TapEnchantedLand(),
			Condition: func(g *game.Game, _, source uuid.UUID) bool {
				return effects.OldB816EnchantedCreatureIsUntapped(g, source)
			},
			Targets: effects.TargetCreature("target blocking creature", effects.BlockingCreature()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.BoostUntilEOT{Target: id, Power: 1, Toughness: 2, Label: name + " — +1/+2 until end of turn"}.Apply(ctx)
			},
		}},
	})
}

// earthlorePurpose declares the ability's target as a benefit of +1/+2 until
// end of turn, answering with a pump.
func earthlorePurpose() game.Purpose {
	p := effects.ForTargets(effects.BenefitUntilEOT(0, 1, 2))
	p.Answers = game.AnswerPump
	return p
}
