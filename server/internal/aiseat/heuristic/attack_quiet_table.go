package heuristic

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_quiet_table.go is Config.AttackQuietTable (#10432): the
// crack-back's keep-home charge eased on a table where no opponent has
// declared an attack for rounds.
//
// keepValue charges an attacker the crack-back it lets in: every
// opponent's whole board swinging at the bot, blocked by what stays home.
// On a four-seat table whose boards have grown past the point where any
// attack pays (seed 104 of TestFourHeuristicBotsPlayToAWinner: three
// seats of about 22 creatures each, rounds 12–51 without an attack), that
// charge grows with the opponents' boards, so even a flier whose attack
// gains +0.90 stays home behind a charge of 4.8–23, and every seat reads
// the others the same way. The heads-up form of this wall is broken by
// race.go and attrition.go (#1409); the three-seat form had nothing.
//
// The read assumes each opponent swings its whole board. An opponent
// that has passed up every attack for rounds, on the board the bot can
// see, is evidence against that. So once every living opponent has gone
// AttackQuietRounds rounds without declaring an attacker (at anyone),
// the crack-back part of keepValue is halved for each further quiet
// round (quietCrackFactor). The other home jobs (attack_home_jobs.go)
// are not eased. It is off:
//
//   - heads up (race.go's wall breaker reads it), at a team table, and
//     at or under Weights.DangerLife, where an opponent that has been
//     waiting has a reason to start;
//   - when the memo has not watched the table for the rounds it counts:
//     the view's log is a tail (protocol.PublicLogMax), so a decision
//     whose tail no longer holds the last entry the memo read starts
//     the watch again, rather than miss an attack that fell out of it.
//
// One attack by an opponent ends its quiet, and with it the easing; the
// bot's own attacks don't count, so a flier that chips a passive table
// keeps chipping it. The memo is per game and per seat
// (Policy.quietSeen), read from the public log only (ADR 0247 §3).

// quietMemo is what one seat's policy has watched of a game's attacks.
type quietMemo struct {
	// from is the first round the memo has watched without a gap.
	from int
	// lastSeq is the Seq of the newest log entry read.
	lastSeq uint64
	// attacked is, per seat index, the last round it declared an
	// attacker in.
	attacked map[int]int
}

// noteQuiet reads the view's log tail into the per-game memo. Called
// with p.mu held, on every decision.
func (p *Policy) noteQuiet(st *state) {
	if !p.cfg.AttackQuietTable || st.view == nil {
		return
	}
	v := st.view
	key := v.ID + "/" + st.me
	if p.quietSeen == nil {
		p.quietSeen = map[string]*quietMemo{}
	}
	m := p.quietSeen[key]
	round := v.Turn.Number
	log := v.Log
	if m == nil || (m.lastSeq > 0 && (len(log) == 0 || log[0].Seq > m.lastSeq)) {
		// New, or the tail moved past the last entry read: watch again
		// from this round.
		if m == nil && len(p.quietSeen) > 8 {
			clear(p.quietSeen) // an old game's memos
		}
		m = &quietMemo{from: round, attacked: map[int]int{}}
		p.quietSeen[key] = m
	}
	r := 0
	for i := range log {
		e := &log[i]
		if e.Kind == protocol.LogStep && e.Round > 0 {
			r = e.Round
		}
		if e.Seq <= m.lastSeq && m.lastSeq > 0 {
			continue
		}
		if e.Kind == protocol.LogAttack {
			at := r
			if at == 0 {
				at = round // before the tail's first step: this round at most
			}
			if at > m.attacked[e.Seat] {
				m.attacked[e.Seat] = at
			}
		}
	}
	if n := len(log); n > 0 && log[n-1].Seq > m.lastSeq {
		m.lastSeq = log[n-1].Seq
	}
}

// quietRounds is how many rounds every living opponent has gone without
// declaring an attacker, as far as the memo has watched: the least, over
// the opponents, of the rounds since its last attack or since the watch
// began. ok is false with no memo.
func (p *Policy) quietRounds(st *state) (int, bool) {
	if p.quietSeen == nil || st.view == nil {
		return 0, false
	}
	m := p.quietSeen[st.view.ID+"/"+st.me]
	if m == nil {
		return 0, false
	}
	round := st.view.Turn.Number
	index := map[string]int{}
	for i := range st.view.Seats {
		index[st.view.Seats[i].ID] = st.view.Seats[i].Seat
	}
	quiet := -1
	for _, o := range st.opps {
		if o == nil || o.Eliminated {
			continue
		}
		since := m.from
		if a, ok := m.attacked[index[o.ID]]; ok && a > since {
			since = a
		}
		if q := round - since; quiet < 0 || q < quiet {
			quiet = q
		}
	}
	return max(quiet, 0), quiet >= 0
}

// quietCrackFactor is what keepValue's crack-back charge is scaled by on
// a quiet table: 1 until every living opponent has gone
// AttackQuietRounds rounds without an attack, then half for each round
// past that.
func (p *Policy) quietCrackFactor(st *state) float64 {
	if !p.cfg.AttackQuietTable || p.cfg.AttackQuietRounds <= 0 {
		return 1
	}
	if st.teamOpponents() || st.myEval == nil {
		return 1
	}
	living := 0
	for _, o := range st.opps {
		if o != nil && !o.Eliminated {
			living++
		}
	}
	if living < 2 || st.myEval.Life <= st.w.DangerLife {
		return 1
	}
	q, ok := p.quietRounds(st)
	if !ok || q < p.cfg.AttackQuietRounds {
		return 1
	}
	f := 1.0
	for range q - p.cfg.AttackQuietRounds + 1 {
		f /= 2
		if f < 1.0/64 {
			break
		}
	}
	return f
}
