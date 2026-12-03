package cardse

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Elvish Elegy — Kindred Sorcery — Elf {B/G} (Alchemy: Lorwyn Eclipsed, S82
// GAP7 f121, #6479):
//
//	"Mill three cards, then each creature card in your graveyard perpetually
//	 gets +1/+1. You may put an Elf or land card from among the milled cards
//	 into your hand."
//
// The milled cards are in the graveyard as the rest happens, so they get the
// +1/+1 as well when they are creature cards (S7-04); the pick is among the
// milled cards that are still in the graveyard, an Elf (a creature or a
// Kindred card) or a land.
//
// No simplification.
var elvishElegyMilled = effects.CardTail("tail/gap7-f121-elvish-elegy-milled", func(ctx *effects.Context, o game.TailOutcome) error {
	g := ctx.Game
	p := g.PlayerByIDForEffect(ctx.Controller())
	if p == nil || p.Graveyard == nil {
		return nil
	}
	var creatures []uuid.UUID
	for _, c := range p.Graveyard.Cards {
		if c.IsCreature() {
			creatures = append(creatures, c.InstanceID)
		}
	}
	for _, id := range creatures {
		if err := effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1)); err != nil {
			return err
		}
	}
	var offer []uuid.UUID
	for _, id := range o.IDs {
		c, ok := g.LookupCardForEffect(id)
		if !ok || !(c.IsLand() || c.HasSubtype(ctx.TextSubtype("Elf"))) {
			continue
		}
		if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
			continue
		}
		offer = append(offer, id)
	}
	if len(offer) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Source(),
		Question: "Elvish Elegy — you may put an Elf or land card from among the milled cards into your hand",
		Cards:    offer,
		Min:      0,
		Max:      1,
		LiveZone: game.ZoneGraveyard,
		ThenKey:  elvishElegyPick,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
})

var elvishElegyPick = effects.AskedPick("choose-cards/gap7-f121-elvish-elegy-take", func(ctx *effects.Context, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return effects.ReturnFromGraveyard{Target: r.Picked[0], Dest: game.ZoneHand}.Apply(ctx)
})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "fe815a34-6c47-4cb1-88b7-d9cb5480cfdd",
		Name:         "Elvish Elegy",
		Completeness: effects.CompletenessFull,
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			return effects.MillToZone{N: 3, ThenTail: ctx.ItemTail(elvishElegyMilled)}.Apply(ctx)
		},
	})
}
