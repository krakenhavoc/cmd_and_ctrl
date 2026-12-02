package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam5_c_helpers.go — shared shapes for the S82 GAP5 seam group C
// (#5458): Psychotic Episode's "reveals their hand and the top card of
// their library. You choose a card revealed this way."

// RevealHandAndTopYouChooseToBottom is Psychotic Episode's body: the
// targeted player reveals their hand and the top card of their library
// (CR 701.20a, one reveal to every player), the controller chooses one of
// the revealed cards, and that player puts it on the bottom of their
// library. The choice is a choose_cards pick over the revealed cards, so
// the candidates are the hand AND the library's top card; with nothing
// revealed nothing is chosen (CR 609.3). A target that has become illegal
// makes the spell do nothing (CR 608.2b), which the resolution frame
// already enforces.
func RevealHandAndTopYouChooseToBottom(question string) func(*game.StackItem, *Context) error {
	return func(_ *game.StackItem, ctx *Context) error {
		player := TargetedPlayer(ctx)
		if player == uuid.Nil || ctx.Game.PlayerByIDForEffect(player) == nil {
			return nil
		}
		revealed := AllHandCardIDs(ctx.Game, player)
		if p := ctx.Game.PlayerByIDForEffect(player); p.Library != nil && p.Library.Size() > 0 {
			revealed = append(revealed, p.Library.Cards[p.Library.Size()-1].InstanceID)
		}
		if len(revealed) == 0 {
			return nil
		}
		ctx.Game.RevealForEffect(game.RevealSpec{
			Player: player,
			Source: ctx.Source(),
			Reason: question,
			Cards:  revealed,
		})
		ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
			Chooser:    ctx.Controller(),
			FromPlayer: player,
			Source:     ctx.Source(),
			Question:   question,
			Cards:      revealed,
			Min:        1,
			Max:        1,
			ThenKey:    revealedCardToOwnersLibraryBottom,
			Carry:      []uuid.UUID{player},
		})
		return nil
	}
}

// revealedCardToOwnersLibraryBottom is the chosen revealed card put on the
// bottom of its owner's library, from their hand or from the top of that
// library (a card moved within the library changes no zone, so it is lifted
// and placed, game.PutOnBottomInRandomOrderForEffect). Carry[0] is the
// player who revealed. An on-disk key.
var revealedCardToOwnersLibraryBottom = game.RegisterChooseCardsThen("choose-cards/s82-seam5-c-revealed-card-to-library-bottom",
	func(g *game.Game, r game.CardsChosen) error {
		if len(r.Picked) == 0 || len(r.Carry) == 0 {
			return nil
		}
		player := r.Carry[0]
		p := g.PlayerByIDForEffect(player)
		if p == nil {
			return nil
		}
		id := r.Picked[0]
		switch {
		case p.Hand != nil && p.Hand.Contains(id):
			return g.PutOnBottomInRandomOrderForEffect(player, game.ZoneHand, []uuid.UUID{id})
		case p.Library != nil && p.Library.Contains(id):
			return g.PutOnBottomInRandomOrderForEffect(player, game.ZoneLibrary, []uuid.UUID{id})
		}
		return nil
	})
