package cardsco

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Compleated Clone Shell — Artifact Creature — Phyrexian Shapeshifter {5},
// 3/3 (Unknown Event playtest, S82 seam S8-11, #6479):
//
//	"Imprint — When Compleated Clone Shell enters the battlefield, look at
//	 four random cards from your sideboard and exile one face down.
//	 When Compleated Clone Shell dies, turn the exiled card face up. You may
//	 cast it without paying its mana cost."
//
// Clone Shell's two halves with the sideboard in place of the library. The
// four cards are drawn at random from the owner's outside pool
// (game.LookAtRandomOutsideCardsForEffect): a seated sideboard's own cards,
// or, for a deck that seated none, random cards of the C2 catalog (ADR 0198,
// GAP7 Q2), which is how Wormhole Warp reads "your sideboard". One must be
// exiled; it goes from outside the game to exile face down, seen only by the
// Shell's controller (the imprint kind, CR 406.3) and linked to this Shell
// object (CR 607.2a, game.ExileFromOutsideForEffect). The others stay outside
// the game. The dies trigger reads the exile as the Shell last existed, turns
// the card face up for the table, and offers its controller a free cast of
// it during the resolution (CR 608.2g); a land, or a card not cast, stays in
// exile face up.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "d7125892-71f2-4baa-ba2f-065b2595eb8f",
		Name:         "Compleated Clone Shell",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenThisEnters("Compleated Clone Shell — look at four random cards from your sideboard and exile one face down", compleatedCloneShellImprint),
			effects.WhenThisDies("Compleated Clone Shell — turn the exiled card face up; you may cast it without paying its mana cost", compleatedCloneShellFlip),
		},
	})
}

func compleatedCloneShellImprint(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	looked := g.LookAtRandomOutsideCardsForEffect(ctx.Controller(), item.SourceCardID, 4)
	if len(looked) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    ctx.Controller(),
		FromPlayer: ctx.Controller(),
		Source:     item.SourceCardID,
		Question:   "Compleated Clone Shell — exile one face down",
		Cards:      looked,
		Min:        1,
		Max:        1,
		LiveZone:   game.ZoneOutside,
		ThenKey:    compleatedCloneShellPicked,
		Carry:      []uuid.UUID{ref.ID},
		CarryNums:  []int{ref.Epoch},
	})
	return nil
}

// compleatedCloneShellPicked is the pick answered: the card goes from outside
// the game to exile face down, linked to the Shell object. An on-disk key:
// never renamed, never reused.
var compleatedCloneShellPicked = game.RegisterChooseCardsThen("choose-cards/s82-seam8-11-compleated-clone-shell-imprint", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Carry) == 0 || len(r.Nums) == 0 || len(r.Picked) == 0 {
		return nil
	}
	g.ExileFromOutsideForEffect(game.OutsideExile{
		Player:   r.Chooser,
		CardID:   r.Picked[0],
		Source:   r.Source,
		FaceDown: game.FaceDownHidden,
		Link:     game.PermissionCardRef{ID: r.Carry[0], Epoch: r.Nums[0]},
	})
	return nil
})

func compleatedCloneShellFlip(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	ref, ok := ctx.SourceRef()
	if !ok {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.ExiledWithForEffect(game.PermissionCardRef(ref)) {
		ids = append(ids, c.InstanceID)
	}
	for _, id := range ids {
		g.TurnExiledFaceUpForEffect(item.SourceCardID, id, "Compleated Clone Shell — turn the exiled card face up")
		if err := g.CastExiledFreeKeepingForEffect(ctx.Controller(), item.SourceCardID, id); err != nil {
			return err
		}
	}
	return nil
}
