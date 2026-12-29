package aiseat

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// seen_loss.go is the log's count of what each source took from a seat
// outside combat over the last round (#10034). The heuristic's held
// removal (heuristic/seen_drain_lethal.go) and Layer A's held burn
// (rules/hold_burn.go) read the same count, so the filter escalates every
// board on which the heuristic would release a held kill.
//
// The view's log is public: every seat sees every life change, with the
// card that caused it. It is also the view's recent tail, so a round whose
// start has left it is counted from what is still there, which only
// undercounts.

// SeenLossBySource is, for each card ID, the life seat lost to it and the
// damage it dealt seat outside combat over the last round: the turns from
// the one a round ago (one turn for each seat still in the game) to now.
// Combat damage is left out, since blockers stop it, and so is a loss with
// no card behind it.
func SeenLossBySource(v *protocol.GameView, seat int) map[string]int {
	if v == nil {
		return nil
	}
	live := 0
	for i := range v.Seats {
		if !v.Seats[i].Eliminated {
			live++
		}
	}
	from := v.Turn.Seq - max(live, 1) + 1
	var out map[string]int
	for i := len(v.Log) - 1; i >= 0; i-- {
		e := &v.Log[i]
		if e.Turn != 0 && e.Turn < from {
			break
		}
		if e.Turn == 0 || e.CardID == "" {
			continue
		}
		n := 0
		switch {
		case e.Kind == protocol.LogLife && e.Seat == seat && e.Amount < 0:
			n = -e.Amount
		case e.Kind == protocol.LogDamage && !e.Combat && e.TargetSeat != nil && *e.TargetSeat == seat && e.Amount > 0:
			n = e.Amount
		}
		if n > 0 {
			if out == nil {
				out = map[string]int{}
			}
			out[e.CardID] += n
		}
	}
	return out
}
