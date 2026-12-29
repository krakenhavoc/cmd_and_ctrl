package heuristic

import (
	"context"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// The look25 window: seed 2525100 (curated table 2, develop 9c5cdc3a5),
// round 9, mono-green-stompy (seat 0) at 7 life declaring at heuristic1
// on 31, with Kalonian Hydra (8 counters), Goreclaw and seven Plants with
// two counters each. heuristic3 (34 life, about 30 power) is left.

func withoutOwnAttackDoubling() Config {
	c := DefaultConfig()
	c.OwnAttackDoubling = false
	return c
}

// TestTheHydraSwingStopsOnceTheDoubledAttackKills: with seven attackers
// declared, the Hydra's doubling already puts 31 through heuristic1's
// blocks, so the bot keeps the other six home. Without the switch it
// read 19 and sent another Plant "all-in for the kill", and in the game
// every creature went.
func TestTheHydraSwingStopsOnceTheDoubledAttackKills(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look25-hydra-swing-seven-declared.json.gz")
	d, err := NewWithConfig(DefaultConfig()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; got != "Pass priority" {
		t.Fatalf("on: picked %q (%s), want the pass that keeps the rest home", got, d.Reason)
	}
	d, err = NewWithConfig(withoutOwnAttackDoubling()).Decide(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if got := in.Moves[d.Index].Label; !strings.HasPrefix(got, "Attack heuristic1 with") {
		t.Fatalf("off: picked %q (%s), want the old all-in attack", got, d.Reason)
	}
}

// TestTheHydraSwingCountsTheDoubledKill: before anything is declared,
// the whole team's swing through heuristic1's blocks reads the doubling:
// the Hydra's 8 more trample damage and the Plants' and Avenger's
// counters again.
func TestTheHydraSwingCountsTheDoubledKill(t *testing.T) {
	in := loadTestdataInput(t, "testdata/look25-hydra-swing-none-declared.json.gz")
	swing := func(cfg Config) int {
		p := NewWithConfig(cfg)
		st := p.newState(in)
		var def *SeatEval
		for _, o := range st.opps {
			if o.Life == 31 {
				def = o
			}
		}
		if def == nil {
			t.Fatal("no seat on 31")
		}
		var team []*protocol.CardView
		for _, c := range st.bf {
			if c.Controller == st.me && isCreature(c) && c.Name != "Birds of Paradise" {
				team = append(team, c)
			}
		}
		return lethalCombat(st, def.ID, team, defenderBlockers(st, def.ID))
	}
	on, off := swing(DefaultConfig()), swing(withoutOwnAttackDoubling())
	if on-off < 25 {
		t.Fatalf("team swing on %d, off %d: want the doubling to add at least 25", on, off)
	}
}

func doublingFixture(step string) (*state, []*protocol.CardView) {
	hydra := &protocol.CardView{InstanceID: "hydra", Name: "Kalonian Hydra", Controller: "me", TypeLine: "Creature — Hydra",
		Power: 8, Toughness: 8, Counters: map[string]int{"+1/+1": 8},
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", DoublesTeamCounters: true}}}}
	plant := &protocol.CardView{InstanceID: "plant", Name: "Plant", Controller: "me", TypeLine: "Creature — Plant",
		Power: 2, Toughness: 3, Counters: map[string]int{"+1/+1": 2}}
	bear := &protocol.CardView{InstanceID: "bear", Name: "Bear", Controller: "me", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
	st := &state{me: "me", myTurn: true, step: step, ownAttackDoubling: true}
	return st, []*protocol.CardView{hydra, plant, bear}
}

// TestOwnAttackDoubledAddsTheCountersOnce pins the arithmetic and its
// guards: the counters again, once per row, only with the row's source
// in the swing, only the bot's own, only before the swing is declared.
func TestOwnAttackDoubledAddsTheCountersOnce(t *testing.T) {
	st, team := doublingFixture("precombat_main")
	got := ownAttackDoubled(st, team)
	if got[0].Power != 16 || got[0].Toughness != 16 || got[1].Power != 4 || got[1].Toughness != 5 || got[2].Power != 2 {
		t.Fatalf("doubled %d/%d, %d/%d, %d: want 16/16, 4/5, 2", got[0].Power, got[0].Toughness, got[1].Power, got[1].Toughness, got[2].Power)
	}
	if team[0].Power != 8 || team[1].Power != 2 {
		t.Fatal("the view was changed")
	}
	if got := ownAttackDoubled(st, team[1:]); got[0].Power != 2 {
		t.Errorf("without the Hydra in the swing the Plant is %d, want 2", got[0].Power)
	}
	st.ownAttackDoubling = false
	if got := ownAttackDoubled(st, team); got[0].Power != 8 {
		t.Errorf("switch off: Hydra %d, want 8", got[0].Power)
	}
	st.ownAttackDoubling = true
	st.myTurn = false
	if got := ownAttackDoubled(st, team); got[0].Power != 8 {
		t.Errorf("on another seat's turn: Hydra %d, want 8", got[0].Power)
	}
	st, team = doublingFixture("combat_damage")
	if got := ownAttackDoubled(st, team); got[0].Power != 8 {
		t.Errorf("after the swing is declared: Hydra %d, want 8 (the view already shows it)", got[0].Power)
	}
	st, team = doublingFixture("precombat_main")
	team[0].Controller = "them"
	if got := ownAttackDoubled(st, team); got[0].Power != 8 {
		t.Errorf("an opponent's Hydra: %d, want 8", got[0].Power)
	}
}
