package cardslu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Marsh Flitter — Creature — Faerie Rogue {3}{B} 1/1 (Lorwyn, #5593):
//
//	"Flying
//	 When this creature enters, create two 1/1 black Goblin Rogue creature
//	 tokens.
//	 Sacrifice a Goblin: This creature has base power and toughness 3/3 until
//	 end of turn."
//
// The tokens are the table's 1/1 black Goblin Rogue. The sacrifice is any
// Goblin its controller controls (a Goblin Rogue token is one; Marsh Flitter
// is not), and the base power and toughness is a layer 7b change that
// counters and later pumps still add to (CR 613.4b). It does nothing if the
// Flitter has left the battlefield.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "02f8ec49-f490-408b-a76e-58e160a5a5a7",
		Name:            "Marsh Flitter",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flying"},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Marsh Flitter — create two 1/1 black Goblin Rogue creature tokens",
				effects.Do(effects.CreateToken{Template: effects.TokenCard("1/1 black Goblin Rogue"), N: 2})),
		},
		Activated: []effects.ActivatedAbility{{
			Label:   "Sacrifice a Goblin: This creature has base power and toughness 3/3 until end of turn.",
			Purpose: game.Purpose{Answers: game.AnswerSacOutlet},
			Cost:    effects.B25SacrificeAGoblin(),
			Effect: func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				return effects.UntilEndOfTurn(effects.NewContext(g, item), item.SourceCardID, nil,
					"Marsh Flitter — base power and toughness 3/3 until end of turn", game.SetBasePTMods(3, 3)...)
			},
		}},
	})
}
