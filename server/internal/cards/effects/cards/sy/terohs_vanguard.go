package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Teroh's Vanguard — Creature — Human Nomad {3}{W}, 2/3 (Torment, #5612):
//
//	"Flash
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature has "When this creature enters, creatures you control gain
//	 protection from black until end of turn.""
//
// Cephalid Sage's shape (ThresholdEntersTrigger): the granted enters ability
// exists only if the graveyard held seven cards as the Vanguard entered. The
// creatures you control are read as the trigger resolves, so the Vanguard
// itself is included, and a creature that arrives later is not (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "32b0fc43-b5ce-4869-a780-946289305e5a",
		Name:            "Teroh's Vanguard",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"flash"},
		Purpose:         game.Purpose{Answers: game.AnswerProtect},
		Triggered: []game.TriggeredAbility{
			effects.ThresholdEntersTrigger("Teroh's Vanguard — creatures you control gain protection from black until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					return effects.GrantKeywordUntilEOT{
						Match:    effects.And(effects.Creature(), effects.YouControl()),
						Keywords: []string{game.ProtectionFromColor("B")},
						Label:    "Teroh's Vanguard — protection from black",
					}.Apply(effects.NewContext(g, item))
				}),
		},
	})
}
