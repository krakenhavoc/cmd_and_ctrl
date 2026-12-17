package heuristic_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_base_x_test.go is #6693's Config.PriceTeamBaseX: Mirror Entity's
// team X/X is priced by the combat it changes after blocks.

const mirrorRow = "{X}: Until end of turn, creatures you control have base power and toughness X/X and gain all creature types."

func noBaseX() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceTeamBaseX = false
	return heuristic.NewWithConfig(c)
}

// mirrorTable: the bot (seat 0) has Mirror Entity, an attacker of the
// given size and seven untapped Plains; seat 1 is at 30 life. attacking
// puts the attacker in combat at seat 1, unblocked, in the declare
// blockers step; otherwise it is the first main phase.
func mirrorTable(t *testing.T, power, x int, attacking bool) (aiseat.Input, string) {
	t.Helper()
	ent := creature(cardID(1), 0, "Mirror Entity", 1, 1)
	ent.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: mirrorRow, ManaCost: "{X}", DemandsX: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, TeamBaseX: true},
	}}
	atk := creature(cardID(2), 0, "Angel", power, power)
	step := "precombat_main"
	if attacking {
		atk.Tapped = true
		atk.AttackingTarget = seatID(1).String()
		atk.AttackingTargetKind = "player"
		step = "declare_blockers"
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, func(s *protocol.PlayerView) { s.Life = 30 })},
		withBattlefield(append([]protocol.CardView{ent, atk}, manaLands(7, 0, 100)...)...), withTurn(8, 0, step))
	label := "Mirror Entity X"
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(ent.InstanceID), Cost: &legal.MoveCost{Mana: "{X}"},
		Params: mustJSON(t, map[string]any{"source_card_id": ent.InstanceID, "ability_index": 0, "x_value": x}),
	}
	return input(0, v, passMove(0), m), label
}

func TestTeamBaseXWaitsForBlocks(t *testing.T) {
	for _, tc := range []struct {
		name      string
		power, x  int
		attacking bool
		act       bool
	}{
		// Before combat the X/X changes nothing the defender can't block around.
		{"first main phase, X=7 over a 2/2", 2, 7, false, false},
		// After blocks, an unblocked 2/2 hits for 7.
		{"after blocks, X=7 over an unblocked 2/2", 2, 7, true, true},
		// After blocks, X=1 shrinks an unblocked 9/9 to a 1/1.
		{"after blocks, X=1 over an unblocked 9/9", 9, 1, true, false},
		// The window the issue logged: X=1 over a 9/9 before combat.
		{"first main phase, X=1 over a 9/9", 9, 1, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := mirrorTable(t, tc.power, tc.x, tc.attacking)
			got := chose(t, in, decide(t, heuristic.New(), in))
			if tc.act && got != label {
				t.Errorf("chose %q, want %q", got, label)
			}
			if !tc.act && got != "Pass priority" {
				t.Errorf("chose %q, want a pass", got)
			}
		})
	}
	// The proxy took both of the windows the price passes in.
	for _, tc := range []struct {
		power, x  int
		attacking bool
	}{{2, 7, false}, {9, 1, false}} {
		in, label := mirrorTable(t, tc.power, tc.x, tc.attacking)
		if got := chose(t, in, decide(t, noBaseX(), in)); got != label {
			t.Errorf("power %d, X=%d: with the price off the heuristic chose %q, want %q: the test shows nothing", tc.power, tc.x, got, label)
		}
	}
}

func TestBaselinePricesTeamBaseXByTheProxy(t *testing.T) {
	if heuristic.BaselineConfig().PriceTeamBaseX {
		t.Error("BaselineConfig prices the team X/X; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().PriceTeamBaseX {
		t.Error("DefaultConfig prices Mirror Entity by the {X} proxy")
	}
}
