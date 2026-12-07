package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Auntie Flint — Legendary Creature — Goblin {2}{B}, 2/2 (Unknown Event playtest):
//
//	"Mono Eminence — If Auntie Flint is on the battlefield or in the command zone and your deck's color identity is mono-black,
//	 creatures you control get +1/+0.
//	 Whenever Auntie Flint attacks, another target creature gains fear until end of turn.
//	 Partner (You can have two commanders if both have partner.)"
//
// The anthem is a layer-7c static declared twice, for the battlefield and for the command zone (CR 113.6,
// game/static_zones.go), each gated on "your deck's color identity is mono-black": the combined colour identity
// of the commanders you own is black and nothing else (CR 903.4, effects.DeckColorIdentityIs). A partner
// beside her of another colour turns it off, as the card says. "Another target creature" is any creature but
// this one, anyone's.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "4a4d667e-13c8-4d00-b552-611e8cfdd400",
		Name:            "Auntie Flint",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"partner"},
		Static: effects.MonoEminenceStatics("B",
			"Mono Eminence — creatures you control get +1/+0.",
			effects.TribalAnthem(effects.TribeFilter{YoursOnly: true}, 1, 0)),
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(
				effects.WheneverThisAttacks("Auntie Flint — another target creature gains fear until end of turn",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						id, ok := effects.B16FirstLegalTargetCard(ctx)
						if !ok {
							return nil
						}
						return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"fear"}, Label: "Auntie Flint — fear until end of turn"}.Apply(ctx)
					}),
				effects.Another(effects.TargetCreature("another target creature"))),
				effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "fear"))),
		},
	})
}
