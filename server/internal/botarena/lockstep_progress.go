package botarena

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// idleRoundLimit is how many lockstep rounds in a row may commit moves
// without the game itself moving before stepTable calls it a stall
// (#10043). A commit that changes nothing visible is a pass, or a mana
// ability's tap, and a table that is playing reaches the next
// resolution or step within a lap of passes: a seat per round, so four
// rounds at a four-seat table. Fifty laps of that is not a slow table, it
// is a stuck one, where every pass applies and the stack never resolves.
const idleRoundLimit = 200

// progressKey fingerprints the parts of a game that a resolution, a
// step or a cast must change: the turn and step, every zone's size, the
// stack's items, the pending prompts and every life total. Priority is
// left out on purpose: passing it round the table is what a stuck table
// does. Tapping a land is left out too, since a seat can only do it a
// finite number of times.
func progressKey(g *game.Game) uint64 {
	var b strings.Builder
	g.ReadSnapshot(func() {
		fmt.Fprintf(&b, "%s|%d|%d|%s|%s|", g.State, g.Turn.Seq, g.Turn.ActiveSeat, g.Turn.Phase, g.Turn.Step)
		fmt.Fprintf(&b, "bf%d|ex%d|", zoneSize(g.Battlefield), zoneSize(g.Exile))
		if g.Stack != nil {
			for _, c := range g.Stack.Cards {
				fmt.Fprintf(&b, "s%s|", c.InstanceID)
			}
		}
		ids := make([]string, 0, len(g.StackMeta))
		for id := range g.StackMeta {
			ids = append(ids, id.String())
		}
		sort.Strings(ids)
		fmt.Fprintf(&b, "m%s|p%d|", strings.Join(ids, ","), len(g.PendingChoices))
		for _, p := range g.Seats {
			fmt.Fprintf(&b, "%d/%d/%d/%d/%d/%t|", p.Life, zoneSize(p.Library), zoneSize(p.Hand), zoneSize(p.Graveyard), p.Poison, p.Eliminated)
		}
	})
	h := fnv.New64a()
	_, _ = h.Write([]byte(b.String()))
	return h.Sum64()
}

func zoneSize(z *game.Zone) int {
	if z == nil {
		return 0
	}
	return len(z.Cards)
}

// progressWatch counts the lockstep rounds since the game last moved.
type progressWatch struct {
	last uint64
	idle int
}

// round reports whether this round leaves the table stuck: the room's
// sequence moved (moves were applied) but the game's fingerprint is the
// one it had idleRoundLimit rounds ago.
func (w *progressWatch) round(g *game.Game) bool {
	k := progressKey(g)
	if k != w.last {
		w.last, w.idle = k, 0
		return false
	}
	w.idle++
	return w.idle >= idleRoundLimit
}
