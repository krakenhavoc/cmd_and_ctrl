package heuristic

import (
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_win_stack.go is Config.DrainWinCountsStack (#10358).
//
// drainWin's count starts from the life totals as they stand, and the
// bot's own drain triggers waiting on the stack count nothing in it.
// When a window's count finds a win, the sacrifice it makes adds more
// triggers. The next window, before any of them resolve, counts from
// the same life and finds the same win, so the bot sacrifices again. In
// seed 19100100 (Two-Headed Giant, round 8) the other team was on 14
// shared life. By the fourth sacrifice, twelve Cruel Celebrant and Elas
// il-Kor drains were waiting (24 life). The bot still sacrificed Wurmcoil
// Engine, Cruel Celebrant and its commander, Teysa Karlov, each to
// "drain win: 2 deaths …".
//
// With the switch on, drainWin makes no sacrifice while the bot's own
// waiting death drains already kill every opponent left. They resolve,
// and the stack ends the game. Only rows deathDrainRows reads count, and
// a waiting trigger counts only when its label names the row (the Elas
// "you gain 1 life" trigger is not the Elas drain). An each-opponent drain
// comes off a life total eachLossOn times (#9573, shared life). Targeted
// drains go to the lowest opponent first. What the opponents' own waiting
// death triggers gain goes back on first. Any doubt counts as not lethal,
// which is the old behaviour: the bot sacrifices.

// waitingDrainRow is the death-drain row of c that the waiting trigger
// it labels comes from, false when no row of c matches it.
func waitingDrainRow(c *protocol.CardView, it *protocol.StackItemView) (drainRow, bool) {
	if c == nil || c.Unimplemented || it.Label == "" {
		return drainRow{}, false
	}
	label := strings.ToLower(it.Label)
	for i := range c.AbilityRows {
		r := &c.AbilityRows[i]
		pp := r.Purpose
		if r.Kind != "triggered" || pp == nil || !pp.DeathPayoff || r.Label == "" {
			continue
		}
		if rl := strings.ToLower(r.Label); label != rl && !strings.HasSuffix(label, " — "+rl) {
			continue
		}
		d := drainRow{each: pp.LoseLifeEachOpponent + pp.DamageEachOpponent, gain: pp.LifeGain}
		if e := entryAt(pp, 0); e != nil {
			d.target = e.LifeLoss + e.Damage
		}
		return d, true
	}
	return drainRow{}, false
}

// waitingDrainsKill reports whether the bot's death drains on the stack,
// or waiting to go on it, take every opponent left to 0 (see the file
// comment).
func (st *state) waitingDrainsKill() bool {
	if st.view == nil {
		return false
	}
	seats, _, ok := st.winSeats()
	if !ok {
		return false
	}
	mine, target := false, 0
	for _, items := range [][]protocol.StackItemView{st.view.StackItems, st.view.PendingTriggers} {
		for i := range items {
			it := &items[i]
			if it.Kind != "triggered" {
				continue
			}
			src := st.bf[it.SourceCardID]
			if src == nil {
				src = st.graveyard[it.SourceCardID]
			}
			r, ok := waitingDrainRow(src, it)
			if !ok {
				continue
			}
			if it.Controller == st.me {
				mine = mine || r.each+r.target > 0
				for j := range seats {
					seats[j].life -= r.each * seats[j].each
				}
				target += r.target
				continue
			}
			for j := range seats {
				if st.sameLife(seats[j].id, it.Controller) {
					seats[j].life += r.gain
				}
			}
		}
	}
	if !mine {
		return false
	}
	sort.SliceStable(seats, func(i, j int) bool { return seats[i].life < seats[j].life })
	for i := range seats {
		s := &seats[i]
		if s.life <= 0 {
			continue
		}
		if s.shielded || target < s.life {
			return false
		}
		target -= s.life
	}
	return true
}
