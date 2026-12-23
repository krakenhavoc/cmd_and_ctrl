package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// HandFromGraveyardView is one card in the viewer's own hand that would
// still be of use in their graveyard (#7242,
// game.HandFromGraveyardForEffect), so a bot can price discarding it.
type HandFromGraveyardView struct {
	// Card is the hand card's instance ID.
	Card string `json:"card"`
	// Playable is true for a land a standing permission would let its
	// owner play from the graveyard: a Forest under Titania.
	Playable bool `json:"playable,omitempty"`
	// ReturnedBy are the instance IDs of the owner's other hand cards and
	// of permanents they control whose declared reanimation would take
	// the card from the graveyard: Persist, Lord Windgrace.
	ReturnedBy []string `json:"returned_by,omitempty"`
}

// viewOfHandFromGraveyard projects a seat's rows. They name hand cards by
// what they are, so FilterViewFor sends them to that seat alone.
func viewOfHandFromGraveyard(g *game.Game, playerID uuid.UUID) []HandFromGraveyardView {
	rows := g.HandFromGraveyardForEffect(playerID)
	if len(rows) == 0 {
		return nil
	}
	out := make([]HandFromGraveyardView, len(rows))
	for i, r := range rows {
		out[i] = HandFromGraveyardView{Card: r.Card.String(), Playable: r.Playable, ReturnedBy: cardIDStrings(r.ReturnedBy)}
	}
	return out
}
