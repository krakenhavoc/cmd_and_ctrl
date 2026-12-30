package heuristic

import (
	"sort"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// retaliation.go is Weights.Retaliation (#9938, owner decision of
// 2026-12-30): a seat that attacked the bot gets a modest bonus in the
// bot's attack-target choice, fading over about a round, with the threat
// read still in charge.
//
// Before it the heuristic had no memory of who hit it. The aggression
// rotation (threat.go) chose its focus by Weights.Threat alone, so a seat
// that had just swung at the bot was no likelier to be hit back than a
// seat that had left it alone. Against bots that costs nothing; against
// people it makes the bot the free target, because hitting back is how a
// Commander player makes attacking it cost something.
//
// The memory is the turn each opponent last declared an attacker at the
// bot (or at a permanent it controls), read off the view's log on every
// decision and kept for the game. The bonus multiplies the seat's threat
// when the rotation picks its focus:
//
//	threat × (1 + Retaliation × fade)
//
// fade is 1 for an attack within the last round (as many turns as there
// are live seats) and falls linearly to 0 over the round after it. At the
// default 0.25 (under Config.Retaliate) an attacker is preferred only over a seat whose threat is
// less than a quarter above its own: the threat read still dominates,
// the rotation's cooldown still applies, and the lethal and open-seat
// rules that move a swing off the focus are unchanged. In danger
// (Weights.DangerLife or less) the bonus is not given. Zero is off.

// hitMemo is the turn (Turn.Seq) each opponent last attacked the bot.
type hitMemo struct {
	game string
	last map[string]int
}

// noteHits records the attacks at the bot that the view's log shows. The
// log is the view's recent tail; the memo keeps what has left it.
func (p *Policy) noteHits(st *state) {
	if !p.cfg.Retaliate || st.w.Retaliation <= 0 || st.view == nil {
		return
	}
	game := st.view.ID + "/" + st.me
	m := p.hits
	if m == nil || m.game != game {
		m = &hitMemo{game: game, last: map[string]int{}}
		p.hits = m
	}
	bySeat := make(map[int]string, len(st.view.Seats))
	for i := range st.view.Seats {
		bySeat[st.view.Seats[i].Seat] = st.view.Seats[i].ID
	}
	for i := range st.view.Log {
		e := &st.view.Log[i]
		if e.Kind != protocol.LogAttack || e.Turn == 0 {
			continue
		}
		attacker := bySeat[e.Seat]
		if attacker == "" || attacker == st.me || st.mates[attacker] {
			continue
		}
		if !st.attackAtMe(e) {
			continue
		}
		if e.Turn > m.last[attacker] {
			m.last[attacker] = e.Turn
		}
	}
}

// attackAtMe reports whether the attack e names the bot, or a permanent
// the bot controls (a planeswalker or battle it protects).
func (st *state) attackAtMe(e *protocol.LogEvent) bool {
	if e.TargetSeat != nil {
		for i := range st.view.Seats {
			if st.view.Seats[i].Seat == *e.TargetSeat {
				return st.view.Seats[i].ID == st.me
			}
		}
		return false
	}
	if e.Target == "" {
		return false
	}
	c := st.bf[e.Target]
	return c != nil && c.Controller == st.me
}

// retaliationFade is how much of the bonus an attack on turn hit still
// earns on turn now, at a table of round live seats.
func retaliationFade(now, hit, round int) float64 {
	if hit <= 0 || now < hit || round <= 0 {
		return 0
	}
	age := now - hit
	if age <= round {
		return 1
	}
	return max(0, 1-float64(age-round)/float64(round))
}

// focusCandidates is st.opps as the aggression rotation reads it: with
// Weights.Retaliation on, each opponent that attacked the bot recently is
// ranked by its threat raised by the bonus. Off, or with nobody to hold
// it against, it is st.opps itself.
func (p *Policy) focusCandidates(st *state) []*SeatEval {
	w := st.w
	if !p.cfg.Retaliate || w.Retaliation <= 0 || p.hits == nil || len(p.hits.last) == 0 || len(st.opps) < 2 {
		return st.opps
	}
	// Hitting back is a deterrent: it makes the next attack on the bot
	// cost something. In danger (Weights.DangerLife or less) the bot has
	// no later turns to protect and plays its best out instead
	// (judged-806a72d5-2043-s1: at 4 life it swung at the 42-life seat
	// that hit it, not the 14-life one its out was against).
	if st.myEval == nil || st.myEval.Life <= w.DangerLife {
		return st.opps
	}
	round := 0
	for i := range st.view.Seats {
		if !st.view.Seats[i].Eliminated {
			round++
		}
	}
	bonus := make(map[string]float64, len(st.opps))
	for _, o := range st.opps {
		if f := retaliationFade(st.turn, p.hits.last[o.ID], round); f > 0 {
			bonus[o.ID] = 1 + w.Retaliation*f
		}
	}
	if len(bonus) == 0 {
		return st.opps
	}
	out := append([]*SeatEval(nil), st.opps...)
	score := func(e *SeatEval) float64 {
		s := w.Threat(e) * emperorScale(e)
		if b, ok := bonus[e.ID]; ok && s > 0 {
			s *= b
		}
		return s
	}
	sort.SliceStable(out, func(i, j int) bool {
		// The Star table's enemies still rank above its allies
		// (rankOpponents, ADR 0252 §6).
		if ai, aj := starAllyOfConvenience(out[i]), starAllyOfConvenience(out[j]); ai != aj {
			return aj
		}
		si, sj := score(out[i]), score(out[j])
		if si != sj {
			return si > sj
		}
		return out[i].Seat < out[j].Seat
	})
	return out
}
