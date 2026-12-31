package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_punisher_hold.go is Config.CastPunisherReleasesHold (#8506):
// instant removal held for an opponent's turn is not held from
// an opposing cast payoff that hurts the bot while that payoff is firing,
// in its controller's own turn.
//
// #6596 (hold_removal.go) keeps instant removal for the end step before
// the bot's turn, and #6691 (stack_hold.go) keeps it held through an
// opponent's stack item that doesn't target its pick. In data113's
// three-seat Planechase game 11311002 (turn 10) the dsc-death-toll seat
// held Putrefy through the izzet-spellslinger seat's whole main phase.
// Guttersnipe, doubled by Veyran, Voice of Duality, pinged it for 4 on
// each of eight instants and sorceries, and it went from 17 life to 1.
// Putrefy at Veyran was priced +22.80 in every window and never cast, and
// the seat died the next round. The end step the hold waits for comes
// after the casts it should have stopped.
//
// Killing the source doesn't counter a trigger already on the stack (CR
// 113.7a), but it stops the triggers the controller's next casts would
// add. So with the switch on, held removal at an opposing permanent is let
// go when the stack holds a trigger of that player's, in that player's own
// turn, from a cast payoff whose declared damage or life loss reaches each
// opponent (CastPayoffView), and the trigger is the pick's own or an extra
// one the pick made (Veyran's, CR 603.2d). Such a cast is offered once, as
// stack_graveyard_kill.go's is: no hold sets it aside, and neither does
// #6626's reserve for a bigger threat (keep_answers.go), which in 11311002
// kept Putrefy off Guttersnipe at 13 life. A cast payoff that only pays
// its controller, an opponent's turn that isn't the punisher's, and a
// punisher whose trigger isn't on the stack all leave the hold as it was.
// Since #10369 (Config.PunisherNeedsCasts) so does a punisher whose
// controller has no card in hand or in the command zone: seed 484801204,
// round 8, let a Cyclonic Rift go at Firebrand Archer while mono-red had
// nothing left to cast.

// castPunisherFiring reports whether opposing permanent c is, or doubles,
// a cast payoff hurting the bot whose trigger is on the stack now in c's
// controller's turn.
func (st *state) castPunisherFiring(cfg Config, c *protocol.CardView) bool {
	if !cfg.CastPunisherReleasesHold || c == nil || c.Controller == st.me || c.Unimplemented || st.activeID() != c.Controller {
		return false
	}
	if cfg.PunisherNeedsCasts && !st.hasCastsLeft(c.Controller) {
		// #10369 (held_sweep_pick.go): with no card in hand or in the
		// command zone its controller casts nothing more this turn, so
		// there are no next triggers to stop.
		return false
	}
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Kind != "triggered" || it.Controller != c.Controller {
			continue
		}
		if it.SourceCardID != c.InstanceID && it.DoubledBy != c.InstanceID {
			continue
		}
		if castPunishes(st.bf[it.SourceCardID]) > 0 {
			return true
		}
	}
	return false
}

// castPunishes is the damage and life loss c's declared cast payoffs deal
// each opponent of its controller per spell cast.
func castPunishes(c *protocol.CardView) int {
	if c == nil || c.Unimplemented {
		return 0
	}
	n := 0
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		if r.Kind == "triggered" && r.Purpose != nil && r.Purpose.CastPayoff != nil {
			n += max(r.Purpose.CastPayoff.DamageEachOpponent, 0) + max(r.Purpose.CastPayoff.LoseLifeEachOpponent, 0)
		}
	}
	return n
}

// answersFiringPunisher reports whether m is a cast whose removal pick is
// a permanent castPunisherFiring names, so it is not held.
func (p *Policy) answersFiringPunisher(st *state, m legal.Move) bool {
	if !(p.cfg.CastPunisherReleasesHold || p.cfg.DrainReleasesHold) || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 {
		return false
	}
	cp := decode[castParams](m.Params)
	card := castFaceOf(st.castSource(cp.InstanceID), cp.Face)
	if card == nil {
		return false
	}
	for _, t := range spellTargets(card, cp) {
		// #10375 (drain_punisher_hold.go): or a drain looping on the stack.
		if t.Kind == "card" && removalPick(card, cp, t) && (st.castPunisherFiring(p.cfg, st.bf[t.ID]) || st.drainPunisherFiring(p.cfg, st.bf[t.ID])) {
			return true
		}
	}
	return false
}
