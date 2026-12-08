package protocol

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// ransom_view_test.go — S9-12: a ransomed card in exile is a `ransoms` row
// on its owner's own panel, and on nobody else's frame.

func TestRansomRowsAreTheOwnersOwn(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	c := game.NewCard("Lightning Bolt", me.ID)
	c.TypeLine = "Instant"
	g.Exile.PushTop(c)
	g.WithWriteLock(func() { g.RansomExiledCardForEffect(c.InstanceID, "{3}") })

	mine := ViewOfGameFor(g, me.ID.String())
	if rows := mine.Seats[0].Ransoms; len(rows) != 1 || rows[0].ID != c.InstanceID.String() || rows[0].Cost != "{3}" || rows[0].Name != "Lightning Bolt" {
		t.Fatalf("owner's ransoms = %+v, want the Bolt at {3}", rows)
	}
	theirs := ViewOfGameFor(g, opp.ID.String())
	for _, s := range theirs.Seats {
		if len(s.Ransoms) != 0 {
			t.Errorf("another seat's frame shows ransom rows: %+v", s.Ransoms)
		}
	}
}
