package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// pending_drains_internal_test.go is data180's seed 18011006: a board
// wipe killed fifteen creatures, and every Falkenrath Noble drain in the
// batch picked the seat on 5, "closest to dead". Ten were countered on
// resolution (CR 608.2b) while the other opponent sat on 46.
func TestADrainBatchMovesOnFromASeatItAlreadyKills(t *testing.T) {
	me := uuid.NewString()
	low, high := uuid.NewString(), uuid.NewString()
	noble := protocol.CardView{InstanceID: uuid.NewString(), Name: "Falkenrath Noble", TypeLine: "Creature — Vampire",
		Controller: me, Owner: me,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			DeathPayoff: true, LifeGain: 1, Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}}
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 27, Step: "precombat_main"},
		Seats:       []protocol.PlayerView{{ID: me, Seat: 0, Life: 13}, {ID: low, Seat: 1, Life: 5}, {ID: high, Seat: 2, Life: 46}},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 1, Cards: []protocol.CardView{noble}}}
	drainAt := func(seat string) protocol.StackItemView {
		return protocol.StackItemView{ID: uuid.NewString(), Kind: "triggered", Controller: me, SourceCardID: noble.InstanceID,
			Label: "Falkenrath Noble — drain 1", Targets: []protocol.TargetRefView{{Kind: "player", ID: seat}}}
	}
	ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: me, Source: noble.InstanceID}
	pick := func(pending int) (lowV, highV float64) {
		v.PendingTriggers = nil
		for range pending {
			v.PendingTriggers = append(v.PendingTriggers, drainAt(low))
		}
		cfg := DefaultConfig()
		st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(me)})
		lowV, _ = st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: low}})
		highV, _ = st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: high}})
		return lowV, highV
	}
	if l, h := pick(4); l <= h {
		t.Errorf("four drains already at the seat on 5: it scored %.2f against %.2f; the fifth is the kill", l, h)
	}
	if l, h := pick(5); l >= h {
		t.Errorf("five drains already at the seat on 5: it scored %.2f against %.2f; a sixth is countered", l, h)
	}
	// On the stack, not just announced, counts the same.
	v.StackItems = []protocol.StackItemView{drainAt(low), drainAt(low), drainAt(low), drainAt(low), drainAt(low)}
	if l, h := pick(0); l >= h {
		t.Errorf("five drains on the stack at the seat on 5: it scored %.2f against %.2f", l, h)
	}
}
