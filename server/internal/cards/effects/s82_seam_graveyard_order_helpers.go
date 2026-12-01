package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam_graveyard_order_helpers.go — the S82 "graveyard order prompt"
// group (#5458): "then reorder your graveyard as you choose" (Fossil Find).
// CR 404.2 keeps a graveyard's order fixed unless an effect says otherwise;
// the prompt is game.AskGraveyardOrderForEffect.

// S82SeamReorderYourGraveyard is "reorder your graveyard as you choose" as
// a continuation, for a clause that comes after a move that can pause: it
// asks Tail.Player for the order of their graveyard as it is once the move
// has settled. Tail.Word, when set, is the prompt's sentence. An on-disk
// key: never renamed, never reused.
var S82SeamReorderYourGraveyard = game.RegisterTail("s82-seam-graveyard-order/reorder-your-graveyard", func(g *game.Game, o game.TailOutcome) error {
	g.AskGraveyardOrderForEffect(o.Tail.Player, o.Tail.Source, o.Tail.Word)
	return nil
})

// S82SeamReturnAtRandomThenReorder is "Return a card at random from your
// graveyard to your hand, then reorder your graveyard as you choose": the
// card is picked from the persisted pick stream (#744), returned through
// the one keyed hand route (a commander's CR 903.9 offer can pause it),
// and only once that has settled is the order asked for.
func S82SeamReturnAtRandomThenReorder(question string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		player := item.Controller
		then := game.KeyedTail{Ref: S82SeamReorderYourGraveyard, Player: player, Source: item.SourceCardID, Word: question}
		p := g.PlayerByIDForEffect(player)
		if p == nil || p.Graveyard == nil {
			return nil
		}
		var pile []uuid.UUID
		for _, c := range p.Graveyard.Cards {
			pile = append(pile, c.InstanceID)
		}
		picked := g.ChooseAtRandomForEffect(game.RandomDraw{Player: player, Source: item.SourceCardID}, pile, 1)
		if len(picked) == 0 {
			g.AskGraveyardOrderForEffect(player, item.SourceCardID, question)
			return nil
		}
		return g.BounceCardsToHandKeyedForEffect(picked, then)
	}
}
