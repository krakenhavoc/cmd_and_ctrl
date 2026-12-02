package cardsh

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Haunted House — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Return target creature card from your graveyard to the
//	 battlefield. It gains haste. Exile it at the beginning of your next end
//	 step."
//
// Puppeteer Clique's shape for the return: the haste has no stated duration, so
// it lasts as long as the creature is that object (CR 611.2a, 400.7), and the
// exile is a delayed trigger for the controller's next end step naming the
// returned object.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fcd0ef3b-46dc-4a1c-8163-8c2319769419",
		Name:         "Haunted House",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.Visit("Haunted House", hauntedHouseReturn),
				effects.TargetCardInGraveyard("target creature card from your graveyard", effects.Creature(), effects.YouOwn())),
		},
	})
}

func hauntedHouseReturn(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	id, ok := effects.B16FirstLegalTargetCard(ctx)
	if !ok {
		return nil
	}
	if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield}).Apply(ctx); err != nil {
		return err
	}
	if !effects.OnBattlefield(g, id) {
		return nil
	}
	if err := (effects.ScopedEffectFor{
		Target:   id,
		Mods:     []game.Mod{game.AddKeywordsMod("haste")},
		Duration: g.PinnedTo(game.IndefiniteDuration(), id),
		Label:    "Haunted House — it gains haste",
	}).Apply(ctx); err != nil {
		return err
	}
	return effects.ScheduleDelayedTrigger{
		Label:              "Haunted House — exile it",
		Cards:              []uuid.UUID{id},
		Body:               effects.ExileListedCardsBody,
		ControllerTurnOnly: true,
	}.Apply(ctx)
}
