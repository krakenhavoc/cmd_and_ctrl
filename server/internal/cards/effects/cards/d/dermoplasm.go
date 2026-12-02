package cardsd

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Dermoplasm — Creature — Shapeshifter {2}{U}, 1/1 (Legions, S82 gap batch
// d032, #5609):
//
//	"Flying
//	 Morph {2}{U}{U}
//	 When this creature is turned face up, you may put a creature card with a
//	 morph ability from your hand onto the battlefield face up. If you do,
//	 return this creature to its owner's hand."
//
// Root Elemental's put with a morph ability as the clause (WithMorphAbility, a
// morph or megamorph declaration, CR 702.37); the card enters face up (CR
// 708.2). "If you do" is the put's keyed tail (PutFromHandTail), told whether a
// card arrived, and returns the Dermoplasm only while it is still on the
// battlefield (CR 400.7).
//
// No simplification.
func init() {
	const label = "Dermoplasm — you may put a creature card with a morph ability from your hand onto the battlefield face up; if you do, return this creature to its owner's hand"
	effects.Register(effects.Spec{
		OracleID:         "963d4712-51b2-4102-9626-d810e4696b70",
		Name:             "Dermoplasm",
		Completeness:     effects.CompletenessFull,
		PrintedKeywords:  []string{"flying"},
		AlternativeCosts: []game.AlternativeCost{effects.Morph("{2}{U}{U}")},
		Triggered: []game.TriggeredAbility{
			effects.WhenThisIsTurnedFaceUp(label, func(g *game.Game, item *game.StackItem) error {
				return effects.PutFromHandOntoBattlefield{
					Match:    effects.And(effects.Creature(), effects.WithMorphAbility()),
					Optional: true,
					Label:    "Dermoplasm — you may put a creature card with a morph ability from your hand onto the battlefield face up",
					ThenTail: dermoplasmReturn,
				}.Apply(effects.NewContext(g, item))
			}),
		},
	})
}

// dermoplasmReturn is "If you do, return this creature to its owner's hand". An
// on-disk key: never renamed, never reused.
var dermoplasmReturn = effects.PutFromHandTail("put-from-hand/s82-old-d032-dermoplasm-return", func(ctx *effects.Context, res effects.PutFromHandResult) error {
	if res.Entered == uuid.Nil || !effects.OnBattlefield(ctx.Game, res.Source) {
		return nil
	}
	return effects.BounceToHand{Target: res.Source}.Apply(ctx)
})
