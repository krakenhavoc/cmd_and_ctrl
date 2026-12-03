package cardshu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Innistrad Charm — Sorcery {1}{B} (Unknown Event, S82 gap7 batch f060, #6479):
//
//	"Choose one —
//	 • Cemetery Recruitment (Return a creature card from graveyard to hand, draw a
//	   card if it's a Zombie.)
//	 • Duress (Look at their hand, make them discard a noncreature, nonland.)
//	 • Human Frailty (Destroy target Human.)"
//
// Each bullet is the card its name and reminder text refer to: Cemetery
// Recruitment returns target creature card from your graveyard to your hand and
// draws if it is a Zombie card; Duress has target opponent reveal their hand, you
// choose a noncreature, nonland card from it and that player discards it; Human
// Frailty destroys target Human creature.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "50e3540f-963f-4c91-a205-c2f8259a969e",
		Name:         "Innistrad Charm",
		Completeness: effects.CompletenessFull,
		Modes: effects.ChooseOne(
			effects.ModeDoing("Cemetery Recruitment — Return target creature card from your graveyard to your hand. If it's a Zombie card, draw a card.",
				effects.TargetCardInGraveyard("target creature card in your graveyard", effects.YouOwn(), effects.Creature()),
				innistradCharmRecruit),
			effects.ModeDoing("Duress — Target opponent reveals their hand. You choose a noncreature, nonland card from it. That player discards that card.",
				effects.TargetPlayer("target opponent", effects.Opponent()),
				effects.ModeTargetRevealsYouChooseDiscard(effects.And(effects.Noncreature(), effects.Nonland()), "Innistrad Charm — Duress")),
			effects.ModeDoing("Human Frailty — Destroy target Human creature.",
				effects.TargetCreature("target Human creature", effects.OfCreatureType("Human")),
				effects.DestroyTheModesTarget),
		),
	})
}

// innistradCharmRecruit is the first bullet: the card is read as it lies in the
// graveyard (a Zombie card is judged by its own types), returned, and a Zombie
// draws.
func innistradCharmRecruit(_ *game.StackItem, ctx *effects.Context, occ int) error {
	t, ok := effects.ModeTarget(ctx, occ)
	if !ok || t.Kind != game.TargetCard {
		return nil
	}
	c, ok := ctx.Game.LookupCardForEffect(t.ID)
	if !ok {
		return nil
	}
	zombie := c.HasSubtype(ctx.TextSubtype("Zombie"))
	if err := (effects.ReturnFromGraveyard{Target: t.ID, Dest: game.ZoneHand}).Apply(ctx); err != nil {
		return err
	}
	if !zombie {
		return nil
	}
	return effects.DrawCards{Player: ctx.Controller(), N: 1}.Apply(ctx)
}
