package legal

import (
	"sort"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// lethalFirstDistribution reshapes the even split a divided clause is
// offered with (#1563) so it kills first (#6626): each creature or
// planeswalker target takes what is lethal to it, cheapest first, while
// the amount lasts, and what is left goes to a player target, else to
// the cheapest target not yet killed. "X damage divided among any
// number of target creatures" with X = 3 over a 1/1 and a 2/2 is 1 and
// 2, not the even 2 and 1 that kills only one of them.
//
// The reshaped split is answered only when it kills more targets than
// the even one; otherwise the even split stands, so no division that
// already worked moves.
//
// One answer per target set, as before: the shares are reshaped, never
// multiplied into more moves, so the move list and its labels do not
// change. Only a division aimed wholly at the opponents is reshaped:
// the clause does not say what it divides, and a division over the
// seat's own creatures is counters (Biogenic Upgrade, Bounty of the
// Hunt), where lethal means nothing. The shares still sum to the even
// split's total and give every target at least 1 (CR 601.2d), so the
// engine accepts whatever this answers.
func lethalFirstDistribution(g *game.Game, seat uuid.UUID, targets []game.TargetRef, dist map[uuid.UUID]int) map[uuid.UUID]int {
	if len(dist) < 2 {
		return dist
	}
	total := 0
	for _, v := range dist {
		total += v
	}
	type slot struct {
		id     uuid.UUID
		need   int // the damage lethal to it; 0 for a player
		player bool
	}
	var slots []slot
	for _, t := range targets {
		if _, ok := dist[t.ID]; !ok {
			continue
		}
		if t.Kind == game.TargetPlayer {
			if t.ID == seat {
				return dist
			}
			slots = append(slots, slot{id: t.ID, player: true})
			continue
		}
		c := findBattlefield(g, t.ID)
		if c == nil || c.Controller == seat {
			return dist
		}
		switch {
		case c.IsCreature():
			slots = append(slots, slot{id: t.ID, need: max(c.LethalDamageThreshold()-c.DamageMarked, 1)})
		case c.IsPlaneswalker():
			slots = append(slots, slot{id: t.ID, need: max(c.Counters[game.CounterLoyalty], 1)})
		default:
			return dist
		}
	}
	if len(slots) != len(dist) {
		return dist
	}
	out := make(map[uuid.UUID]int, len(slots))
	left := total
	for _, s := range slots {
		out[s.id] = 1
		left--
	}
	if left < 0 {
		return dist
	}
	order := make([]int, 0, len(slots))
	for i, s := range slots {
		if !s.player {
			order = append(order, i)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return slots[order[a]].need < slots[order[b]].need })
	killed := make(map[uuid.UUID]bool, len(order))
	for _, i := range order {
		s := slots[i]
		if extra := s.need - 1; extra <= left {
			out[s.id] += extra
			left -= extra
			killed[s.id] = true
		}
	}
	evenKills := 0
	for _, i := range order {
		if dist[slots[i].id] >= slots[i].need {
			evenKills++
		}
	}
	if len(killed) <= evenKills {
		return dist
	}
	if left > 0 {
		sink := uuid.Nil
		for _, s := range slots {
			if s.player {
				sink = s.id
				break
			}
		}
		if sink == uuid.Nil {
			for _, i := range order {
				if !killed[slots[i].id] {
					sink = slots[i].id
					break
				}
			}
		}
		if sink == uuid.Nil {
			sink = slots[0].id
		}
		out[sink] += left
	}
	return out
}
