package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// block_own_sweep.go is Config.BlockBeforeOwnSweep (#7140): a block the
// turn before the bot sweeps the board spends and kills bodies that are
// nearly gone already.
//
// At 27 with Supreme Verdict in hand, twelve lands and its own turn next,
// the bot traded its last untapped creature, a Rabbit token, with an
// attacking 1/1 Rabbit rather than stop a 4/4 Elemental
// (judged-42ac4ba2-2171-s3). The Verdict takes all three creatures a turn
// later, so the kill was worth nothing and the 4 damage was the only
// thing the block could buy.
//
// With the switch on, when the bot's turn is next, a sorcery-speed or
// instant sweeper in its hand is payable from what it untaps with
// (nextTurnMana), and the sweep is worth casting on today's board
// (sweepValue above PassThreshold), a creature the sweep removes counts
// for BlockSweptShare of itself: as the blocker lost (blockerLoss) and as
// the attacker killed (tradeKillValue). The damage a block stops keeps its
// price. The share is not zero, since the plan can change: a counterspell,
// or a better play next turn.

// blockSweptShare is what a creature the bot's own sweeper takes next
// turn is still worth in a block.
const blockSweptShare = 0.25

// ownNextSweep is the sweeps of the best sweeper the bot can cast on its
// next turn, when that turn comes next.
func (p *Policy) ownNextSweep(st *state) []protocol.SweepView {
	if !p.cfg.BlockBeforeOwnSweep || st.seat == nil || st.myTurn {
		return nil
	}
	if i := nextTurnSeat(st.view); i < 0 || st.view.Seats[i].ID != st.me {
		return nil
	}
	var best []protocol.SweepView
	bestVal := p.cfg.PassThreshold
	var units []manaUnit
	for i := range st.seat.Hand.Cards {
		c := &st.seat.Hand.Cards[i]
		if c.ManaCost == "" || c.Modes != nil || isPermanentSpell(c) {
			continue
		}
		sweeps := castPurpose(c, castParams{}).sweeps
		if len(sweeps) == 0 {
			continue
		}
		if units == nil {
			units = st.nextTurnMana(p.manaModel(st), nil)
		}
		if _, ok := payMana(append([]manaUnit(nil), units...), parseManaCost(c.ManaCost, 0), nil); !ok {
			continue
		}
		if v := p.sweepValue(st, sweeps, 0, nil); v > bestVal {
			best, bestVal = sweeps, v
		}
	}
	return best
}

// sweptNextTurn scales a creature's worth in a block by the share the
// bot's own next sweep leaves of it.
func (st *state) sweptNextTurn(c *protocol.CardView, v float64) float64 {
	gone := 0.0
	for i := range st.blockSweep {
		gone = max(gone, st.sweepRemoves(c, &st.blockSweep[i], st.me, 0))
	}
	return v * (1 - min(gone, 1)*(1-blockSweptShare))
}
