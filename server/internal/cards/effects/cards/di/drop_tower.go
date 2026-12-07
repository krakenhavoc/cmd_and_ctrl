package cardsdi

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Drop Tower — Artifact — Attraction (Unfinity, S82 gap8 g014, #6479 S8-04):
//
//	"Visit — Target creature gains flying until end of turn, or until any
//	 player rolls a 1, whichever comes first."
//
// A visit ability (CR 702.159a), targeted, so with no creature it is removed
// as it would be put on the stack (CR 603.3d). The grant lasts for
// game.UntilEndOfTurnOrRollOfOne: the cleanup step ends it, and so does the
// first die any player rolls whose final result is 1 (CR 706.2), the roll to
// visit included.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "54c4fd18-adf5-408b-a529-019ebc24ca8d",
		Name:         "Drop Tower",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Visit("Drop Tower", dropTowerVisit), effects.TargetCreature("target creature")),
		},
	})
}

func dropTowerVisit(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	return effects.ScopedEffectFor{
		Target:   id,
		Mods:     []game.Mod{game.AddKeywordsMod("flying")},
		Duration: g.UntilEndOfTurnOrRollOfOneDuration(),
		Label:    "Drop Tower — gains flying until end of turn or a roll of 1",
	}.Apply(ctx)
}
