package heuristic

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// Seed 19510603, round 11, seq 1932–1934 (#10389, data195): combat damage
// set off three Wrathful Raptors triggers, for 10, 8 and 5, from a Dinosaur
// Beast token and two other Dinosaurs. The bot was on 24, one opponent on
// 5 and the other on 15. All three picked the seat on 5, because data180's
// pendingReflectsAt counted the 10 already waiting there as 1. The 10
// killed it and the 8 and the 5 were countered, with the seat on 15
// untouched.
func TestThatMuchDamageCountsEachPendingTriggersAmount(t *testing.T) {
	me, low, high := uuid.NewString(), uuid.NewString(), uuid.NewString()
	raptors := protocol.CardView{InstanceID: uuid.NewString(), Name: "Wrathful Raptors", TypeLine: "Creature — Dinosaur",
		Controller: me, Owner: me, Power: 5, Toughness: 5,
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{ReflectsDamageOf: "dinosaur"}}}}
	v := protocol.GameView{State: "active", Turn: protocol.TurnView{Number: 40, Step: "combat_damage"},
		Seats:       []protocol.PlayerView{{ID: me, Seat: 1, Life: 24}, {ID: low, Seat: 2, Life: 5}, {ID: high, Seat: 3, Life: 15}},
		Battlefield: protocol.ZoneView{Kind: "battlefield", Count: 1, Cards: []protocol.CardView{raptors}}}
	pending := func(amounts ...int) []protocol.StackItemView {
		var out []protocol.StackItemView
		for _, n := range amounts {
			out = append(out, protocol.StackItemView{ID: uuid.NewString(), Kind: "triggered", Controller: me,
				SourceCardID: raptors.InstanceID, EventDamage: n,
				Label:   "Wrathful Raptors — the damaged Dinosaur deals that much damage to any non-Dinosaur target",
				Targets: []protocol.TargetRefView{{Kind: "player", ID: low}}})
		}
		return out
	}
	price := func(dmg int, batch []protocol.StackItemView) (lowV, highV float64) {
		v.PendingTriggers = batch
		ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: me, Source: raptors.InstanceID, TriggerDamage: dmg}
		p := NewWithConfig(DefaultConfig())
		st := p.newState(aiseat.Input{View: v, Seat: uuid.MustParse(me)})
		lowV, _ = p.triggerDamageValue(st, ch, []targetRef{{Kind: "player", ID: low}})
		highV, _ = p.triggerDamageValue(st, ch, []targetRef{{Kind: "player", ID: high}})
		return lowV, highV
	}
	// seq 1932: nothing waiting, so the 10 that kills the seat on 5 is fine.
	if l, h := price(10, nil); l <= h {
		t.Errorf("nothing pending: the seat on 5 scored %.2f against %.2f; 10 kills it", l, h)
	}
	// seq 1933: the 10 is already at the seat on 5.
	if l, h := price(8, pending(10)); l >= h {
		t.Errorf("a pending 10 at the seat on 5: it scored %.2f against %.2f for the seat on 15; the 8 is countered there", l, h)
	}
	// Two pending 2s still leave the seat on 5 alive on 1: the next one goes there.
	if l, h := price(3, pending(2, 2)); l <= h {
		t.Errorf("pending 2 and 2 at the seat on 5: it scored %.2f against %.2f; the 3 finishes it", l, h)
	}
	// The branch's first cut sent the 8 at the dying seat's Drake instead:
	// it leaves the game with its player, so it is worth nothing either.
	drake := protocol.CardView{InstanceID: uuid.NewString(), Name: "Drake", TypeLine: "Token Creature — Drake",
		Controller: low, Owner: low, Power: 2, Toughness: 2, IsToken: true, Abilities: []string{"flying"}}
	v.Battlefield.Cards = append(v.Battlefield.Cards, drake)
	v.Battlefield.Count++
	creature := func(dmg int, batch []protocol.StackItemView) float64 {
		v.PendingTriggers = batch
		ch := &protocol.PendingChoiceView{Kind: "pick_target", Chooser: me, Source: raptors.InstanceID, TriggerDamage: dmg}
		p := NewWithConfig(DefaultConfig())
		st := p.newState(aiseat.Input{View: v, Seat: uuid.MustParse(me)})
		cv, _ := p.triggerDamageValue(st, ch, []targetRef{{Kind: "card", ID: drake.InstanceID}})
		return cv
	}
	if d := creature(8, nil); d <= 0 {
		t.Errorf("nothing pending: 8 at the Drake scored %.2f; it kills an opposing flyer", d)
	}
	if d := creature(8, pending(10)); d != 0 {
		t.Errorf("a pending 10 kills the Drake's controller: 8 at the Drake scored %.2f, want 0", d)
	}
	// A pending item with no amount on the wire still counts 1 (data180).
	v.Seats[1].Life = 1
	if l, h := price(4, pending(0)); l >= h {
		t.Errorf("a pending trigger with no amount at the seat on 1: it scored %.2f against %.2f; it counts at least 1", l, h)
	}
}
