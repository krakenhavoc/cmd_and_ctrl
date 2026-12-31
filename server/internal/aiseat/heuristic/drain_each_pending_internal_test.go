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

// Seed 19410407, round 10 (#10379): a wipe put four Cruel Celebrant
// drains ("each opponent loses 1 life") and three Sanguinary Priest
// pings in one batch, both sources already in the graveyard. The pings
// all picked the seat on 3, the drains killed it, and all three were
// countered with the seat on 59 untouched.
func TestADeparturePingSkipsASeatTheBatchDrainsKill(t *testing.T) {
	me := uuid.NewString()
	low, high := uuid.NewString(), uuid.NewString()
	priest := protocol.CardView{InstanceID: uuid.NewString(), Name: "Sanguinary Priest", TypeLine: "Creature — Vampire Cleric",
		Controller: me, Owner: me,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "1 damage to any target",
			Purpose: &protocol.PurposeView{DeathPayoff: true, DeathPayoffOthersOnly: true}}}}
	celebrant := protocol.CardView{InstanceID: uuid.NewString(), Name: "Cruel Celebrant", TypeLine: "Creature — Vampire",
		Controller: me, Owner: me,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: "Each opponent loses 1 life, you gain 1 life",
			Purpose: &protocol.PurposeView{DeathPayoff: true, LoseLifeEachOpponent: 1, LifeGain: 1}}}}
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 36, Step: "precombat_main"},
		Seats: []protocol.PlayerView{{ID: me, Seat: 0, Life: 10,
			Graveyard: protocol.ZoneView{Kind: "graveyard", Count: 2, Cards: []protocol.CardView{priest, celebrant}}},
			{ID: low, Seat: 1, Life: 3}, {ID: high, Seat: 2, Life: 59}}}
	drain := func() protocol.StackItemView {
		return protocol.StackItemView{ID: uuid.NewString(), Kind: "triggered", Controller: me, SourceCardID: celebrant.InstanceID,
			Label: "Cruel Celebrant — each opponent loses 1 life, you gain 1 life"}
	}
	ping := func(seat string) protocol.StackItemView {
		return protocol.StackItemView{ID: uuid.NewString(), Kind: "triggered", Controller: me, SourceCardID: priest.InstanceID,
			Label: "Sanguinary Priest — 1 damage to any target", Targets: []protocol.TargetRefView{{Kind: "player", ID: seat}}}
	}
	ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: me, Source: priest.InstanceID,
		PickTarget: &protocol.LegalTargetsView{Players: []string{me, low, high}, Min: 1, Max: 1}}
	price := func(cfg Config, pending ...protocol.StackItemView) (lowV, highV float64) {
		v.PendingTriggers = pending
		p := NewWithConfig(cfg)
		st := p.newState(aiseat.Input{View: v, Seat: uuid.MustParse(me)})
		lowV, _ = p.departedDamageValue(st, ch, []targetRef{{Kind: "player", ID: low}})
		highV, _ = p.departedDamageValue(st, ch, []targetRef{{Kind: "player", ID: high}})
		return lowV, highV
	}
	cfg := DefaultConfig()
	if l, h := price(cfg, drain(), drain()); l <= h {
		t.Errorf("two drains beside it at the seat on 3: it scored %.2f against %.2f; the ping is still the kill", l, h)
	}
	if l, h := price(cfg, drain(), drain(), drain()); l >= h {
		t.Errorf("three drains beside it at the seat on 3: it scored %.2f against %.2f; the ping is countered", l, h)
	}
	if l, h := price(cfg, drain(), drain(), ping(low)); l >= h {
		t.Errorf("two drains and a ping already at the seat on 3: it scored %.2f against %.2f", l, h)
	}
	off := cfg
	off.DrainTargetCountsEach = false
	if l, h := price(off, drain(), drain(), drain()); l <= h {
		t.Errorf("switch off: it scored %.2f against %.2f; the old pick was the seat on 3", l, h)
	}
}
