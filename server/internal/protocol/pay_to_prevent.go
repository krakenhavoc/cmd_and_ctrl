package protocol

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// PayToPreventView is one "you may pay {1} any time you could cast an
// instant. If you do, prevent the next 1 damage that would be dealt to that
// permanent or player this turn" payment a seat may make (S82, #5458,
// Guardian Angel; game/pay_to_prevent.go): a row on the seat's own
// PlayerView, fired as `special_action {kind: "pay_to_prevent", card_id:
// target, strict: true, auto_tap: true}` while the seat may take it.
type PayToPreventView struct {
	// Target is the recipient's ID, a permanent or a player; the action's
	// card_id.
	Target string `json:"target"`
	// TargetName is what the recipient is called ("Grizzly Bears", a
	// player's name).
	TargetName string `json:"target_name"`
	// Cost is what one payment costs, in brace notation ("{1}").
	Cost string `json:"cost"`
	// Amount is the damage one payment prevents.
	Amount int `json:"amount"`
	// SourceName is the card that granted it ("Guardian Angel").
	SourceName string `json:"source_name,omitempty"`
}

// viewOfPayToPrevent projects the seat's payments from the engine's own
// accessor. Nil for nearly every seat. Runs under the read lock ViewOfGame
// already holds.
func viewOfPayToPrevent(g *game.Game, seat uuid.UUID) []PayToPreventView {
	var out []PayToPreventView
	for _, o := range g.PayToPreventOffersLocked(seat) {
		out = append(out, PayToPreventView{
			Target:     o.Target.String(),
			TargetName: o.TargetName,
			Cost:       o.Cost,
			Amount:     o.Amount,
			SourceName: o.SourceName,
		})
	}
	return out
}
