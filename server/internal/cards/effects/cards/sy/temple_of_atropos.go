package cardssy

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Temple of Atropos — Plane — Time (Doctor Who, S82 #5473):
//
//	"At the beginning of each of your postcombat main phases, there is an
//	 additional beginning phase after this phase. (The beginning phase
//	 includes the untap, upkeep, and draw steps.)
//	 When chaos ensues, reverse the game's turn order. Then planeswalk.
//	 (For example, if play had proceeded clockwise around the table, it now
//	 goes counterclockwise.)"
//
// A plane (ADR 0216 §6). The first ability is Sphinx of the Second Sun's
// trigger read from the command zone: "your" is the planar controller, the
// active player (CR 901.6), so it fires in every postcombat main phase of
// that player's turn, including one another effect added. The chaos
// ability is Aeon Engine's turn-order reversal (#6223), then the planar
// controller planeswalks (CR 701.31).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "9c925057-ac3d-461e-b505-f80e2fd38c8c",
		Name:         "Temple of Atropos",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.AtYourPostcombatMain("Temple of Atropos — an additional beginning phase", effects.Do(effects.AddPhases{
				Anchor: game.PhaseAnchor{Kind: game.AnchorThisPhase},
				Kinds:  []game.PhaseKind{game.PhaseKindBeginning},
			})),
			effects.WheneverChaosEnsues("Temple of Atropos — reverse the game's turn order, then planeswalk",
				func(g *game.Game, item *game.StackItem) error {
					g.ReverseTurnOrderForEffect()
					return g.PlaneswalkForEffect(item.Controller)
				}),
		},
	})
}
