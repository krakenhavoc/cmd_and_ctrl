package protocol

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// TriggerTurnsView is the order players choose for their triggered
// abilities in (#7468): the targets, modes and "you may" of a batch that
// triggered together, one player at a time in APNAP order (CR 101.4b).
// Every seat sees the same: the abilities have triggered in public.
type TriggerTurnsView struct {
	// Choosing is the seat whose abilities are being announced now.
	Choosing string `json:"choosing"`
	// Waiting is the seats after it, in turn order.
	Waiting []string `json:"waiting"`
}

// viewOfTriggerTurns is nil unless a player waits. Caller must hold g's
// read lock.
func viewOfTriggerTurns(g *game.Game) *TriggerTurnsView {
	order := g.TriggerAnnouncers()
	if len(order) < 2 {
		return nil
	}
	out := &TriggerTurnsView{Choosing: order[0].String()}
	for _, id := range order[1:] {
		out.Waiting = append(out.Waiting, id.String())
	}
	return out
}
