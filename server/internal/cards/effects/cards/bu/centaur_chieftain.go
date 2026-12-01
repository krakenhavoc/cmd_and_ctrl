package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Centaur Chieftain — Creature — Centaur {3}{G}, 3/3 (Eternal Masters, S82 gap
// batch c010, #5542):
//
//	"Haste
//	 Threshold — As long as there are seven or more cards in your graveyard,
//	 this creature has "When this creature enters, creatures you control get
//	 +1/+1 and gain trample until end of turn.""
//
// The granted enters ability exists only if the graveyard held seven cards as
// the Chieftain entered (ThresholdEntersTrigger); the creatures are the ones
// the controller has as it resolves, Chieftain included (CR 611.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "3010ff0c-8ee6-4df3-96c1-a58096586469",
		Name:            "Centaur Chieftain",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"haste"},
		Triggered: []game.TriggeredAbility{
			effects.ThresholdEntersTrigger("Centaur Chieftain — creatures you control get +1/+1 and gain trample until end of turn",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					match := effects.And(effects.Creature(), effects.YouControl())
					if err := (effects.BoostUntilEOT{Match: match, Power: 1, Toughness: 1, Label: "Centaur Chieftain — +1/+1"}).Apply(ctx); err != nil {
						return err
					}
					return effects.GrantKeywordUntilEOT{Match: match, Keywords: []string{"trample"}, Label: "Centaur Chieftain — trample"}.Apply(ctx)
				}),
		},
	})
}
