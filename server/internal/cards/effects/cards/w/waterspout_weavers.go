package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Waterspout Weavers — {3}{U}{U}, Creature — Merfolk Wizard, 3/3 (Morningtide, S82 OLD, #5592):
//
//	"Kinship — At the beginning of your upkeep, you may look at the top card
//	 of your library. If it shares a creature type with this creature, you may
//	 reveal it. If you do, each creature you control gains flying until end of turn."
//
// The shared kinship upkeep trigger (KinshipUpkeep): a private look, a reveal
// offered only for a card that shares a creature type, and the consequence only
// when it is revealed.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "7ab01e23-cbf5-458c-880c-50e061ece688",
		Name:         "Waterspout Weavers",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.KinshipUpkeep("Waterspout Weavers", weaversKinship, "each creature you control gains flying until end of turn"),
		},
	})
}

// weaversKinship is the consequence of the reveal. An on-disk key: never renamed, never
// reused.
var weaversKinship = effects.AskedPick("choose-cards/s82-old-d062-waterspout-weavers-kinship", func(ctx *effects.Context, r game.CardsChosen) error {
	if ok, err := effects.KinshipReveal(ctx, r, "Waterspout Weavers"); !ok || err != nil {
		return err
	}
	return effects.GrantKeywordUntilEOT{Match: effects.And(effects.Creature(), effects.YouControl()), Keywords: []string{"flying"}, Label: "Waterspout Weavers — flying until end of turn"}.Apply(ctx)
})
