package cardsth

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Thought Dissector — Artifact {4} (Darksteel, S82 OLD gap batch d068, #5605):
//
//	"{X}, {T}: Target opponent reveals cards from the top of their library until an
//	 artifact card or X cards are revealed, whichever comes first. If an artifact
//	 card is revealed this way, put it onto the battlefield under your control and
//	 sacrifice this artifact. Put the rest of the revealed cards into that player's
//	 graveyard."
//
// Telemin Performance's reveal run over the target opponent's library, capped at X
// cards (OldD068ThoughtDissector): the artifact card enters under the activator's
// control and this artifact is sacrificed (only if it is still the permanent that was
// activated, CR 400.7); every other revealed card goes to its owner's graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "6702fcdb-0b06-4b17-966a-3c5e033c3341",
		Name:         "Thought Dissector",
		Completeness: effects.CompletenessFull,
		XMatters:     true,
		Activated: []effects.ActivatedAbility{{
			Label:   "{X}, {T}: Target opponent reveals cards from the top of their library until an artifact card or X cards are revealed, whichever comes first. If an artifact card is revealed this way, put it onto the battlefield under your control and sacrifice this artifact. Put the rest of the revealed cards into that player's graveyard.",
			Cost:    effects.Plus(effects.ManaCost("{X}"), effects.TapCost()),
			Targets: effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				return effects.OldD068ThoughtDissector(g, item, ctx.X())
			},
		}},
	})
}
