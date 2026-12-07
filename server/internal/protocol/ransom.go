package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// RansomView is one ransomed card a seat owns in exile (S9-12;
// game/ransom.go): a row on the seat's own PlayerView, fired as
// `special_action {kind: "ransom", card_id: id, strict: true, auto_tap:
// true}` while the seat has priority.
type RansomView struct {
	// ID is the exiled card's ID; the action's card_id.
	ID string `json:"id"`
	// Name is the card's name.
	Name string `json:"name"`
	// Cost is the ransom, in brace notation ("{3}").
	Cost string `json:"cost"`
}

// viewOfRansoms projects the seat's ransoms from the engine's own
// accessor. Nil for nearly every seat. Runs under the read lock ViewOfGame
// already holds.
func viewOfRansoms(g *game.Game, seat uuid.UUID) []RansomView {
	var out []RansomView
	for _, o := range g.RansomOffersLocked(seat) {
		out = append(out, RansomView{ID: o.CardID.String(), Name: o.Name, Cost: o.Cost})
	}
	return out
}
