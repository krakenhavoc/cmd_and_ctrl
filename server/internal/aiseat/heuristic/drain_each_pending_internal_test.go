package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// drain_each_pending_internal_test.go is data194's seed 19410801, round
// 5 (#10379): a Wrath of God's deaths put Syr Konrad's "1 damage to
// each opponent" and Blood Artist's "target player loses 1 life" in one
// batch. The Blood Artist drains all picked the seat on 18 that the
// Konrad pings already killed, and all eighteen were countered.
func TestADrainBatchCountsTheEachOpponentDrainsBesideIt(t *testing.T) {
	me := uuid.NewString()
	low, high := uuid.NewString(), uuid.NewString()
	artist := protocol.CardView{InstanceID: uuid.NewString(), Name: "Blood Artist", TypeLine: "Creature — Vampire",
		Controller: me, Owner: me,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			DeathPayoff: true, DeathPayoffAnyCreature: true, LifeGain: 1, Targets: &[]protocol.TargetPurposeView{{Slot: 0, LifeLoss: 1}}}}}}
	konrad := protocol.CardView{InstanceID: uuid.NewString(), Name: "Syr Konrad, the Grim", TypeLine: "Legendary Creature — Human Knight",
		Controller: me, Owner: me,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			DeathPayoff: true, DeathPayoffAnyCreature: true, DeathPayoffOthersOnly: true, DamageEachOpponent: 1}}}}
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 19, Step: "precombat_main"},
		Seats:       []protocol.PlayerView{{ID: me, Seat: 0, Life: 38}, {ID: low, Seat: 1, Life: 3}, {ID: high, Seat: 2, Life: 24}},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 2, Cards: []protocol.CardView{artist, konrad}}}
	ping := func() protocol.StackItemView {
		return protocol.StackItemView{ID: uuid.NewString(), Kind: "triggered", Controller: me, SourceCardID: konrad.InstanceID,
			Label: "Syr Konrad, the Grim — 1 damage to each opponent"}
	}
	ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: me, Source: artist.InstanceID}
	pick := func(cfg Config, pings int, stacked bool) (lowV, highV float64) {
		v.PendingTriggers, v.StackItems = nil, nil
		for range pings {
			if stacked {
				v.StackItems = append(v.StackItems, ping())
			} else {
				v.PendingTriggers = append(v.PendingTriggers, ping())
			}
		}
		st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(me)})
		lowV, _ = st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: low}})
		highV, _ = st.drainTargetValue(cfg, ch, []targetRef{{Kind: "player", ID: high}})
		return lowV, highV
	}
	cfg := DefaultConfig()
	if l, h := pick(cfg, 2, false); l <= h {
		t.Errorf("two Konrad pings beside it at the seat on 3: it scored %.2f against %.2f; the drain is the kill", l, h)
	}
	if l, h := pick(cfg, 3, false); l >= h {
		t.Errorf("three Konrad pings beside it at the seat on 3: it scored %.2f against %.2f; the drain is countered", l, h)
	}
	if l, h := pick(cfg, 3, true); l >= h {
		t.Errorf("three Konrad pings on the stack at the seat on 3: it scored %.2f against %.2f", l, h)
	}
	// The bot's own life isn't an opponent's: a ping doesn't reach it.
	st := NewWithConfig(cfg).newState(aiseat.Input{View: v, Seat: uuid.MustParse(me)})
	if n := st.pendingDrainsAt(cfg, me); n != 0 {
		t.Errorf("the bot's own seat: %d pending, want 0", n)
	}
	off := cfg
	off.DrainTargetCountsEach = false
	if l, h := pick(off, 3, false); l <= h {
		t.Errorf("switch off: it scored %.2f against %.2f; the old pick was the seat on 3", l, h)
	}
}
