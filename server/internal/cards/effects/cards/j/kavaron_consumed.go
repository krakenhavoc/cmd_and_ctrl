package cardsj

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Kavaron Consumed — Sorcery {3}{R}{R} (Alchemy: Edge of Eternities, S82 GAP7
// f123, #6479):
//
//	"You may put an artifact or creature card from your hand onto the
//	 battlefield. It perpetually becomes an artifact creature with base power
//	 and toughness 4/4 and gains haste. Sacrifice it at the beginning of the
//	 next end step."
//
// The pick is the printed "you may" over the artifact and creature cards in
// the hand (permanent cards only, CR 110.4). The card enters as itself and
// only then does it perpetually become a 4/4 artifact creature that gains
// haste (S7-04), so an entering-artifact trigger sees what it printed; the
// change stays on the card after it is sacrificed. The sacrifice is a
// delayed trigger naming that object (CR 603.7).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "00078ea3-0462-4a6e-b7b1-25fea012b2b7",
		Name:         "Kavaron Consumed",
		Completeness: effects.CompletenessFull,
		OnResolve: func(item *game.StackItem, ctx *effects.Context) error {
			return effects.PutFromHandOntoBattlefield{
				Match:    func(_ *game.Game, _ uuid.UUID, c game.Card) bool { return c.IsArtifact() || c.IsCreature() },
				Optional: true,
				Label:    "Kavaron Consumed — you may put an artifact or creature card from your hand onto the battlefield",
				ThenTail: effects.Gap7F123KavaronEntered,
			}.Apply(ctx)
		},
	})
}
