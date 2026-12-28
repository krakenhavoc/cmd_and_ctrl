package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_seen_trick.go is Config.BlockTrickReadsSeenHand (#9257, #8362
// look-ahead lineage, ADR 0247 §3): a block's trick risk reads the cards
// of the attacker's controller's hand that the bot's seat has seen.
//
// trickRisk (block_trade.go, #6797) guessed a pump from the board alone:
// with mana open and a card in hand, a blocker that lives by one point of
// toughness or less risks BlockTrickShare of itself. It read the same
// whether the bot had seen a Giant Growth in that hand (a reveal, a
// Ninja's hit, a card returned to hand in sight) or had seen every card
// there and none was a trick. So a 2/5 blocked a 3/3 into a Giant Growth
// it had been shown, and lost.
//
// With the switch on, the controller's hand is read as the view shows it
// (KnownByYou), and nothing else:
//
//   - a known instant-speed pump (an instant or a flash card whose
//     declared target effect, or team pump, gives power until end of
//     turn) that the controller's open mana pays for widens the window
//     to the pump's power, and a blocker in that window risks
//     counterKnownShare of itself, the share a seen counter is given;
//   - when every card in that hand is known and none of them can be cast
//     at instant speed with the open mana, there is no trick to fear and
//     the risk is zero;
//   - otherwise the board-only guess stands.
//
// A free survivor's block (block_free.go) is spared the risk only when
// no seen pump is ready. An unseen card in hand, and every library, never
// move the price (block_seen_trick_internal_test.go).

// seenTrick is what the bot knows of seat's hand for a block's trick
// risk: the most power a known instant-speed pump its open mana pays for
// adds (0 when none), and whether the whole hand is known with nothing in
// it castable at instant speed now.
func (st *state) seenTrick(seat string) (pump int, none bool) {
	pv := st.oneDrawSeat(seat)
	o := st.evals[seat]
	if pv == nil || o == nil || seat == st.me {
		return 0, false
	}
	known, castable := 0, 0
	for i := range pv.Hand.Cards {
		c := &pv.Hand.Cards[i]
		if !c.KnownByYou || c.Name == "" {
			continue
		}
		known++
		if !instantSpeed(c) || !st.knownCostPayable(seat, c.ManaCost) {
			continue
		}
		castable++
		pump = max(pump, seenPumpPower(c))
	}
	return pump, known > 0 && known >= o.Hand && castable == 0
}

// seenPumpPower is the power c gives a creature until end of turn: its
// declared target pump, or its team pump.
func seenPumpPower(c *protocol.CardView) int {
	pv := c.Purpose
	if pv == nil {
		return 0
	}
	r := 0
	if tp := pv.TeamPump; tp != nil {
		r = max(r, tp.Power)
	}
	if pv.Targets != nil {
		for _, e := range *pv.Targets {
			if e.Pump != nil && e.UntilEndOfTurn == targetBenefit {
				r = max(r, e.Pump.Power)
			}
		}
	}
	return r
}

// seenTrickWindow is trickRisk's window and share for an attack by seat:
// how far past lethal damage a blocker may live and still be at risk, and
// the share of it risked. ok is false when the bot knows there is no
// trick.
func (p *Policy) seenTrickWindow(st *state, seat string) (window int, share float64, ok bool) {
	window, share = 1, p.cfg.BlockTrickShare
	if !p.cfg.BlockTrickReadsSeenHand {
		return window, share, true
	}
	pump, none := st.seenTrick(seat)
	if none {
		return 0, 0, false
	}
	if pump > 0 {
		return max(window, pump), max(share, counterKnownShare), true
	}
	return window, share, true
}

// seenPumpReady reports whether the bot has seen a pump in seat's hand
// that its open mana pays for now.
func (p *Policy) seenPumpReady(st *state, seat string) bool {
	if !p.cfg.BlockTrickReadsSeenHand {
		return false
	}
	pump, _ := st.seenTrick(seat)
	return pump > 0
}
