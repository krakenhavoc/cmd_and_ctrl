package gamestats

// departed.go keeps what the final view lost about a seat that was out
// before the end (#9021). When a player leaves and the game goes on,
// every object they own leaves with them (CR 800.4a), so the final view
// holds none of their cards. The last replay frame before they left
// still holds them all, in the zones the final view of a seat that
// stayed is read from, so the record reads that seat's cards there.
//
// The live record and the backfill read the same replay, so they agree.

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// departedSeat is the cards a seat owned in the last frame before it
// left.
type departedSeat struct {
	cards []protocol.CardView
	// whole is false when that frame does not list every card of the
	// seat's library or hides one of its cards, so its deck cannot be
	// hashed.
	whole bool
}

// departures follows a game's frames, oldest first. An undone departure
// needs nothing: the seat's next one replaces what was kept.
type departures struct {
	prev  *protocol.GameView
	seats map[int]departedSeat
	// frame counts the frames, and left is the one each seat was first
	// out in: seats that left in one frame left in one commit.
	frame int
	left  map[int]int
}

func (d *departures) leftNow(seat int) {
	if d.left == nil {
		d.left = map[int]int{}
	}
	d.left[seat] = d.frame
}

func (d *departures) observe(v *protocol.GameView) {
	d.frame++
	if d.prev != nil {
		for _, seat := range leavers(d.prev, v) {
			if d.seats == nil {
				d.seats = map[int]departedSeat{}
			}
			d.leftNow(seat)
			d.seats[seat] = departedFrom(d.prev, seat)
		}
	} else {
		for i := range v.Seats {
			if v.Seats[i].Eliminated {
				d.leftNow(v.Seats[i].Seat)
			}
		}
	}
	d.prev = v
}

// leavers is the seats that are out in next and were not in prev.
func leavers(prev, next *protocol.GameView) []int {
	var out []int
	for i := range next.Seats {
		if !next.Seats[i].Eliminated {
			continue
		}
		for j := range prev.Seats {
			if prev.Seats[j].Seat == next.Seats[i].Seat && !prev.Seats[j].Eliminated {
				out = append(out, next.Seats[i].Seat)
			}
		}
	}
	return out
}

func departedFrom(v *protocol.GameView, seat int) departedSeat {
	out := departedSeat{whole: true}
	owner := ""
	for i := range v.Seats {
		if p := &v.Seats[i]; p.Seat == seat {
			owner = p.ID
			out.whole = p.Library.Count <= len(p.Library.Cards)
		}
	}
	for _, c := range cardsOf(v) {
		if c.Owner != owner {
			continue
		}
		if c.Name == "" && !c.IsToken {
			out.whole = false
		}
		out.cards = append(out.cards, c)
	}
	return out
}

// restore adds back to cards, the final view's cards, those of every
// seat that is out and owns nothing there. It returns the players whose
// deck it could not add back whole. A seat whose departure ended the
// game still has its cards in the final view, and that is what counts.
func (d *departures) restore(players []protocol.PlayerView, cards map[string]protocol.CardView) (partial map[string]bool) {
	owns := map[string]bool{}
	for _, c := range cards {
		if !c.IsToken {
			owns[c.Owner] = true
		}
	}
	partial = map[string]bool{}
	for _, p := range players {
		if !p.Eliminated || owns[p.ID] {
			continue
		}
		left, ok := d.seats[p.Seat]
		if !ok || !left.whole {
			partial[p.ID] = true
		}
		for _, c := range left.cards {
			if _, there := cards[c.InstanceID]; !there {
				cards[c.InstanceID] = c
			}
		}
	}
	return partial
}
