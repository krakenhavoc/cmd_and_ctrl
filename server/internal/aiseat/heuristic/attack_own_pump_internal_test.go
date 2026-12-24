package heuristic

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// ownPumpState is the bot declaring attackers against one seat, with its
// Vampires and the seat's creatures on the battlefield.
func ownPumpState(life int, offered *protocol.CardView, cards ...protocol.CardView) (*state, []legal.Move) {
	params, _ := json.Marshal(attackParams{Attacker: offered.InstanceID, Target: "them"})
	moves := []legal.Move{{Kind: legal.KindPass}, {Type: legal.TypeDeclareAttacker, Kind: legal.KindAttack, Params: params}}
	view := &protocol.GameView{}
	view.Battlefield.Cards = cards
	def, me := &SeatEval{ID: "them", Life: 11}, &SeatEval{ID: "me", Life: life}
	st := &state{me: "me", myTurn: true, step: "declare_attackers", landChoices: moves, view: view, w: DefaultWeights(),
		opps: []*SeatEval{def}, evals: map[string]*SeatEval{"them": def, "me": me}, myEval: me, bf: map[string]*protocol.CardView{}}
	for i := range view.Battlefield.Cards {
		st.bf[view.Battlefield.Cards[i].InstanceID] = &view.Battlefield.Cards[i]
	}
	return st, moves
}

func ownPumpBoard(flyer bool) (edgar protocol.CardView, cards []protocol.CardView) {
	edgar = protocol.CardView{InstanceID: uuid.NewString(), Name: "Edgar", Controller: "me", TypeLine: "Creature — Vampire", Power: 4, Toughness: 4,
		Abilities: []string{"first strike"},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{
			Fires: "self_attacks", TeamPump: &protocol.PumpView{Power: 1, Toughness: 1}, TeamPumpSubtype: "Vampire",
		}}}}
	sent := protocol.CardView{InstanceID: "sent", Controller: "me", TypeLine: "Creature — Vampire", Power: 4, Toughness: 4, Tapped: true, AttackingTarget: "them"}
	if flyer {
		sent.Abilities = []string{"flying"}
	}
	return edgar, []protocol.CardView{edgar, sent,
		{InstanceID: "big", Controller: "them", TypeLine: "Creature — Human", Power: 5, Toughness: 5},
		{InstanceID: "small", Controller: "them", TypeLine: "Creature — Dryad", Power: 2, Toughness: 2},
	}
}

// The pump's extra power counts on an attacker already declared only when
// nothing there can block it, and the view is not changed.
func TestOwnPumpAddsDamageNothingBlocks(t *testing.T) {
	for _, c := range []struct {
		name          string
		on, flyer     bool
		declared      bool
		power         int
		wantPointsOut float64
	}{
		{"a flier", true, true, false, 5, 1},
		{"a blockable attacker", true, false, false, 5, 0},
		{"switch off", false, true, false, 4, 0},
		{"the attack is declared", true, true, true, 4, 0},
	} {
		edgar, cards := ownPumpBoard(c.flyer)
		st, _ := ownPumpState(30, &edgar, cards...)
		if c.declared {
			st.landChoices = nil
		}
		cfg := DefaultConfig()
		cfg.AttackPricesOwnPumps = c.on
		up, gain := NewWithConfig(cfg).ownPumpedAttack(st, st.bf[edgar.InstanceID])
		if up.Power != c.power || math.Abs(gain-c.wantPointsOut*cfg.DamageToOpponent) > 1e-9 {
			t.Errorf("%s: %d power and %+.2f, want %d and %.0f damage", c.name, up.Power, gain, c.power, c.wantPointsOut)
		}
		if st.bf[edgar.InstanceID].Power != 4 || st.bf["sent"].Power != 4 {
			t.Errorf("%s: the view's cards were changed", c.name)
		}
	}
}

// Edgar joins a declared race: no block kills him as a 5/5 first striker.
// He stays home when a block does, or when the life left doesn't cover the
// crack-back.
func TestPumpingAttackerJoinsADeclaredRace(t *testing.T) {
	for _, c := range []struct {
		name string
		on   bool
		life int
		big  int
		want bool
	}{
		{"joins", true, 19, 5, true},
		{"switch off", false, 19, 5, false},
		{"a blocker kills him", true, 19, 6, false},
		{"no life to spare", true, 11, 5, false},
	} {
		edgar, cards := ownPumpBoard(true)
		cards[2].Power, cards[2].Toughness = c.big, c.big
		st, moves := ownPumpState(c.life, &edgar, cards...)
		cfg := DefaultConfig()
		cfg.AttackPricesOwnPumps = c.on
		cfg.AttackKeepsBlockers = false
		plan := &racePlan{target: "them", swing: []*protocol.CardView{st.bf["sent"]}, crack: 7}
		d, ok := NewWithConfig(cfg).racePumpExtra(st, moves, plan)
		if ok != c.want {
			t.Errorf("%s: sent %v (%s), want %v", c.name, ok, d.Reason, c.want)
		}
	}
}

// A wide swing blocks and connects as its own pump leaves it.
func TestWideSwingCountsItsPump(t *testing.T) {
	edgar, cards := ownPumpBoard(true)
	st, _ := ownPumpState(30, &edgar, cards...)
	value := func(on bool) (float64, int) {
		cfg := DefaultConfig()
		cfg.AttackPricesOwnPumps, cfg.AttackKeepsBlockers = on, false
		return NewWithConfig(cfg).wideValue(st, st.opps[0], []*protocol.CardView{st.bf["sent"]}, []*protocol.CardView{st.bf[edgar.InstanceID]})
	}
	on, hit := value(true)
	off, was := value(false)
	if on <= off || hit <= was {
		t.Errorf("pumped %+.2f with %d through, unpumped %+.2f with %d", on, hit, off, was)
	}
}
