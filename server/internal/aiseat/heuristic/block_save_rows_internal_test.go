package heuristic

import (
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// block_save_rows_internal_test.go pins freeSaveCost's kept rows
// (data159, block_save_rows.go): the same answers as scanning the board,
// a memory that starts over when the board changes under the state, and
// a copy of the state that never reads its owner's.

func TestFreeSaveRowsAreKeptAndStartOver(t *testing.T) {
	p := NewWithConfig(DefaultConfig())
	survive := &protocol.PurposeView{Answers: &[]string{"survive"}, Saves: &protocol.SavesView{Matches: "creatures"}}
	spirit := odlCreature("spirit", seatB, 2, 1)
	spirit.ActivatedAbilities = []protocol.ActivatedAbilityView{{SacrificeSelf: true, Purpose: survive}}
	atk := odlCreature("atk", seatB, 4, 4)
	other := odlCreature("other", seatC, 3, 3)
	st := odlBoard(t, p, 40, odlSeat{handCount: 5, libCount: 60}, spirit, atk, other)
	want := p.tradeKillBase(st, st.bf["spirit"])
	for range 2 {
		if v, ok := p.freeSaveCost(st, st.bf["atk"], false); !ok || v != want {
			t.Errorf("the Spirit saves the 4/4: %.2f, %v; want %.2f, true", v, ok, want)
		}
		if _, ok := p.freeSaveCost(st, st.bf["other"], false); ok {
			t.Error("another seat's creature is saved by the Spirit")
		}
		if _, ok := p.freeSaveCost(st, st.bf["spirit"], false); ok {
			t.Error("the Spirit's row saves the Spirit itself")
		}
	}
	if st.freeSaves == nil || len(st.freeSaves.rows) != 1 {
		t.Fatalf("the rows are not kept by controller: %+v", st.freeSaves)
	}

	// The Spirit leaves in place: no save is left.
	st.view.Battlefield.Cards = slices.DeleteFunc(slices.Clone(st.view.Battlefield.Cards), func(c protocol.CardView) bool { return c.InstanceID == "spirit" })
	delete(st.bf, "spirit")
	if _, ok := p.freeSaveCost(st, st.bf["atk"], false); ok {
		t.Error("after the Spirit left, the 4/4 is still saved")
	}

	// A copy with its own board reads its own rows, and leaves its
	// owner's alone.
	fresh := odlBoard(t, p, 40, odlSeat{handCount: 5, libCount: 60}, spirit, atk, other)
	_, _ = p.freeSaveCost(fresh, fresh.bf["atk"], false)
	next := *fresh
	v := *fresh.view
	v.Battlefield.Cards = slices.DeleteFunc(slices.Clone(v.Battlefield.Cards), func(c protocol.CardView) bool { return c.InstanceID == "spirit" })
	next.view = &v
	next.bf = map[string]*protocol.CardView{}
	for i := range v.Battlefield.Cards {
		next.bf[v.Battlefield.Cards[i].InstanceID] = &v.Battlefield.Cards[i]
	}
	if _, ok := p.freeSaveCost(&next, next.bf["atk"], false); ok {
		t.Error("the copy without the Spirit still saves the 4/4")
	}
	if _, ok := p.freeSaveCost(fresh, fresh.bf["atk"], false); !ok {
		t.Error("the owner lost its save after its copy priced")
	}
}
