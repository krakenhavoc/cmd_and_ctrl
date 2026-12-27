package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Workshop Warchief — Creature — Rhino Warrior {3}{G}{G}, 5/3:
//
//	"Trample
//	 When this creature enters, you gain 3 life.
//	 When this creature dies, create a 4/4 green Rhino Warrior creature
//	 token.
//	 Blitz {4}{G}{G}"
//
// Blitz (CR 702.152, #3772): blitzed, the Warchief gains 3 life, swings
// with haste, and at the end step leaves a 4/4 and a card behind.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:         "0695af85-7405-4512-bb97-42517a532ada",
		Name:             "Workshop Warchief",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"trample"},
		AlternativeCosts: []game.AlternativeCost{effects.Blitz("{4}{G}{G}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Workshop Warchief — you gain 3 life", effects.Do(effects.GainLife{Amount: 3})),
			// #8834: the 4/4 it leaves is declared.
			effects.TriggerWithPurpose(effects.WhenThisDies("Workshop Warchief — create a 4/4 green Rhino Warrior",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("4/4 green Rhino Warrior"), N: 1})),
				game.Purpose{Fires: game.FiresSelfDies, Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 4}),
		},
	})
}
