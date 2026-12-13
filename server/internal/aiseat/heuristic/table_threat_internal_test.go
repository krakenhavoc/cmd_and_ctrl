package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// TestStateTableIsBuiltOnceFromTheView: st.table() is the threat model
// of the decision's own view, for the deciding seat, and a second call
// returns the same model rather than building another.
func TestStateTableIsBuiltOnceFromTheView(t *testing.T) {
	me := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	opp := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	v := protocol.GameView{
		Seats: []protocol.PlayerView{
			{ID: me.String(), Seat: 0, Life: 40},
			{ID: opp.String(), Seat: 1, Life: 40},
		},
		Battlefield: protocol.ZoneView{Cards: []protocol.CardView{{
			InstanceID: "c1", Name: "Bear", TypeLine: "Creature — Bear",
			Owner: opp.String(), Controller: opp.String(), Power: 2, Toughness: 2,
		}}},
	}
	st := New().newState(aiseat.Input{View: v, Seat: me})
	tt := st.table()
	if tt.Me != me.String() || tt.Leader() == nil || tt.Leader().ID != opp.String() || tt.Leader().Power != 2 {
		t.Fatalf("table() = %+v; want seat 1 leading with 2 power, for seat 0", tt)
	}
	if st.table() != tt {
		t.Error("table() built a second model for the same decision")
	}
}
