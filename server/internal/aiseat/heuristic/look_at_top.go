package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// look_at_top.go is #3615 data52's Config.PriceLookAtTop: "look at the
// top N cards of your library, then put them back in any order" (Ponder,
// Index, Sensei's Divining Top, Spy Network, Sage Owl, Crystal Seer and
// the other LookAtTop rows) puts the best next draw on top.
//
// The prompt is its own kind, look_at_top, and no branch of the choice
// pricer read it: every answer scored "unrecognised choice" at zero, so
// the first, "leave the order alone", always won: 29 of 29 prompts in
// data52's 264 games. In seed 7560811 A, turn 14, the bot left a Plains
// on top of Sawhorn Nemesis and Aurora Shifter.
//
// The enumerator offers "leave the order alone" and "put card i on top"
// for each other card, so the answers differ only in the card left on
// top. That card is the bot's next draw, priced as a scry's or an
// ordered put_in_library's top card is: a tenth of drawValue. A
// look at an opponent's library (none in the catalog today) is charged
// as opp_library_top.go charges Portent's, under that file's switch.

// choiceLookAtTop is the look_at_top kind on the wire.
const choiceLookAtTop = "look_at_top"

// lookAtTopValue prices one answer to a look_at_top prompt by the card
// it leaves on top. ok is false with the switch off or a top card the
// bot cannot see, which keeps the enumerator's first answer.
func (p *Policy) lookAtTopValue(st *state, order []string, lookup func(string) *protocol.CardView) (float64, bool) {
	if !p.cfg.PriceLookAtTop || len(order) == 0 {
		return 0, false
	}
	c := lookup(order[0])
	if c == nil || c.Name == "" {
		return 0, false
	}
	if c.Owner == "" || c.Owner == st.me {
		return 0.1 * st.drawValue(p.cfg, c), true
	}
	if p.cfg.OpponentTopWorst {
		return -0.1 * st.opponentTopCost(p.cfg, c), true
	}
	return 0, false
}
