package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestSpellsCastThisTurnIsOnEachSeat is #8334's wire half: each seat
// carries its own CastTally.Total, so the heuristic can sum the storm
// count (CR 702.40a), and a seat that cast nothing leaves it off.
func TestSpellsCastThisTurnIsOnEachSeat(t *testing.T) {
	g := buildActiveGame(t)
	me, them := g.Seats[0], g.Seats[1]
	g.WithWriteLock(func() {
		if g.SpellsCastThisTurn == nil {
			g.SpellsCastThisTurn = make(map[uuid.UUID]game.CastTally)
		}
		g.SpellsCastThisTurn[me.ID] = game.CastTally{Total: 3, Noncreature: 2}
	})
	v := ViewOfGameFor(g, them.ID.String())
	got := map[string]int{}
	for _, s := range v.Seats {
		got[s.ID] = s.SpellsCastThisTurn
	}
	if got[me.ID.String()] != 3 || got[them.ID.String()] != 0 {
		t.Errorf("spells_cast_this_turn = %v; want 3 for the caster and 0 for the other seat", got)
	}
	raw, err := json.Marshal(v.Seats)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(raw), `"spells_cast_this_turn":`); n != 1 {
		t.Errorf("spells_cast_this_turn appears %d times on the wire; want once (omitted at 0)", n)
	}
}
