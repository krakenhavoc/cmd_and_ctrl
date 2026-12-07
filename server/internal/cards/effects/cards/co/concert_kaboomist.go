package cardsco

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Concert Kaboomist — Creature — Goblin Artificer {1}{R}{R}, 4/2 (ymkm):
//
//	"Trample
//	 When Concert Kaboomist enters or is turned face up, it deals X damage
//	 to target opponent, where X is the number of noncreature spells
//	 you've cast since the beginning of your last turn.
//	 Disguise {R}"
//
// Built under the owner's Q23 reading (docs/rulings/un-readings.md,
// #6479): on your own turn, "since the beginning of your last turn" counts
// from the start of the current turn
// (NoncreatureSpellsCastSinceYourLastTurnBegan). X is counted as the
// trigger resolves. One trigger watches both the entry and the turning
// face up (Offender at Large's shape).
func init() {
	effects.Register(effects.Spec{
		OracleID:         "e821f6fd-3a55-4571-b9d2-3bba5842ebb4",
		Name:             "Concert Kaboomist",
		Completeness:     effects.CompletenessFull,
		CaveatIsReading:  true,
		Caveats:          []string{"During your own turn, only the noncreature spells you've cast this turn are counted."},
		PrintedKeywords:  []string{"trample"},
		AlternativeCosts: []game.AlternativeCost{effects.Disguise("{R}")},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.OnAny([]game.EventKind{game.EventETB, game.EventTurnedFaceUp}, effects.Self,
					"Concert Kaboomist — deals X damage to target opponent, where X is the number of noncreature spells you've cast since the beginning of your last turn",
					func(g *game.Game, item *game.StackItem) error {
						x := effects.NoncreatureSpellsCastSinceYourLastTurnBegan(g, item.Controller)
						if x <= 0 {
							return nil
						}
						return effects.DamageToFirstTargetStep(x)(item, effects.NewContext(g, item))
					}),
				effects.TargetPlayer("target opponent", effects.Opponent())),
		},
	})
}
