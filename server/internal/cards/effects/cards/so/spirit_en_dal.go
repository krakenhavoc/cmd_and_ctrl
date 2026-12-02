package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spirit en-Dal — Creature — Spirit {2}{W}, 2/1 (Future Sight, #5594):
//
//	"Shadow (This creature can block or be blocked by only creatures with
//	 shadow.)
//	 Forecast — {1}{W}, Reveal this creature from your hand: Target creature
//	 gains shadow until end of turn. (Activate only during your upkeep and only
//	 once each turn.)"
//
// Forecast (CR 702.57a) is an activated ability that works from the hand, whose
// cost is the mana and showing this card (Sky Hussar's shape): the card is
// revealed as the cost is paid (CR 601.2h) and stays in the hand. The timing is
// the upkeep of the card's owner and once each turn, counted per object (CR
// 602.5d, CR 400.7). The target is any creature, chosen as it is activated and
// judged again as it resolves (CR 608.2b).
//
// No simplification.
func init() {
	const label = "Forecast — {1}{W}, Reveal this creature from your hand: Target creature gains shadow until end of turn."
	effects.Register(effects.Spec{
		OracleID:        "54730a15-0f03-4064-89dc-24de05117e7c",
		Name:            "Spirit en-Dal",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"shadow"},
		Activated: []effects.ActivatedAbility{{
			Label:     label,
			Purpose:   effects.ForTargets(effects.BenefitUntilEOT(0, 0, 0, "shadow")),
			Zones:     []game.ZoneKind{game.ZoneHand},
			Cost:      effects.Plus(effects.ManaCost("{1}{W}"), game.AbilityCost{RevealThis: true}),
			Targets:   effects.TargetCreature("target creature"),
			Condition: effects.AllConditions(effects.DuringYourUpkeep(), effects.OncePerTurnActivation(label)),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				id, ok := effects.B16FirstLegalTargetCard(ctx)
				if !ok {
					return nil
				}
				return effects.GrantKeywordUntilEOT{Target: id, Keywords: []string{"shadow"}, Label: "Spirit en-Dal — shadow until end of turn"}.Apply(ctx)
			},
		}},
	})
}
