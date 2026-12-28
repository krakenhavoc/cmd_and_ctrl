package heuristic_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// restrict_rows_test.go is #9466's Config.RestrictRowStopsCombat, on the
// shape of seed 13571000's turn 8: Endbringer's "can't attack or block this
// turn" at Drana, Liberator of Malakir, whose controller the bot did not
// attack.

func restrictingEndbringer() protocol.CardView {
	c := endbringer(cardID(1), true)
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:1", Label: "{C}, {T}: Target creature can't attack or block this turn.", TapCost: true, ManaCost: "{C}",
		Purpose: &protocol.PurposeView{
			Answers: &[]string{"restrict"},
			Targets: &[]protocol.TargetPurposeView{{UntilEndOfTurn: "harm"}},
		},
	}}
	return c
}

func restrictedDrana(controller int) protocol.CardView {
	return creature(cardID(80), controller, "Drana, Liberator of Malakir", 5, 6, func(c *protocol.CardView) {
		c.Abilities = []string{"flying", "first strike"}
		c.ManaCost = "{1}{B}{B}"
	})
}

// restrictInput offers a pass and Endbringer's row at Drana.
func restrictInput(t *testing.T, active int, step string, seats []protocol.PlayerView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	bf := append([]protocol.CardView{restrictingEndbringer()}, board...)
	for i := range 6 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	v := newView(seats, withBattlefield(bf...), withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "restrict Drana", Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0,
			"targets": []map[string]string{{"kind": "card", "id": cardID(80)}}}),
	})
}

func restrictValue(t *testing.T, p *heuristic.Policy, in aiseat.Input) float64 {
	t.Helper()
	for _, r := range p.Rank(context.Background(), in) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("the row is not ranked")
	return 0
}

func restrictPolicies() (on, off *heuristic.Policy) {
	return heuristic.New(), withConfig(func(c *heuristic.Config) { c.RestrictRowStopsCombat = false })
}

func restrictSeats() []protocol.PlayerView {
	return []protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)}
}

func TestEndbringerRestrictsNobodyItDoesNotFight(t *testing.T) {
	on, off := restrictPolicies()
	for _, tc := range []struct {
		name   string
		active int
		step   string
		board  []protocol.CardView
	}{
		// Turn 8: only Endbringer could attack, and the row taps it.
		{"its own main, no attack of its own", 0, "precombat_main", []protocol.CardView{restrictedDrana(1)}},
		{"its own upkeep", 0, "upkeep", []protocol.CardView{restrictedDrana(1)}},
		// Turn 9: seat 2 has no creature, so the attack goes there.
		{"its own main, the attack goes elsewhere", 0, "precombat_main",
			[]protocol.CardView{restrictedDrana(1), creature(cardID(2), 0, "Hill Giant", 3, 3)}},
		// Turn 10: Athreos of seat 3 in seat 1's upkeep.
		{"seat 1's upkeep, seat 3's creature", 1, "upkeep", []protocol.CardView{restrictedDrana(3)}},
	} {
		in := restrictInput(t, tc.active, tc.step, restrictSeats(), tc.board...)
		if v := restrictValue(t, off, in); v <= 1 {
			t.Errorf("%s: with the switch off %.2f, want the old removal price", tc.name, v)
		}
		if v := restrictValue(t, on, in); v >= 0 {
			t.Errorf("%s: %.2f, want less than passing", tc.name, v)
		}
		if got := chose(t, in, decide(t, on, in)); got != "Pass priority" {
			t.Errorf("%s: chose %q", tc.name, got)
		}
	}
	// The game's turn 8 activation, with the switch off.
	in := restrictInput(t, 0, "precombat_main", restrictSeats(), restrictedDrana(1))
	if got := chose(t, in, decide(t, off, in)); got != "restrict Drana" {
		t.Errorf("with the switch off chose %q, want the game's activation", got)
	}
}

func TestEndbringerStopsABlockThatMatters(t *testing.T) {
	on, _ := restrictPolicies()
	seats := []protocol.PlayerView{newSeat(0), newSeat(1, withLife(6))}
	giants := []protocol.CardView{restrictedDrana(1), creature(cardID(2), 0, "Hill Giant", 3, 3), creature(cardID(3), 0, "Hill Giant", 3, 3)}
	in := restrictInput(t, 0, "precombat_main", seats, giants...)
	if v := restrictValue(t, on, in); v <= 1 {
		t.Errorf("the block between two 3/3s and a kill: %.2f, want it stopped", v)
	}
	if got := chose(t, in, decide(t, on, in)); got != "restrict Drana" {
		t.Errorf("chose %q", got)
	}
	// A tapped creature blocks nothing.
	giants[0].Tapped = true
	if v := restrictValue(t, on, restrictInput(t, 0, "precombat_main", seats, giants...)); v >= 0 {
		t.Errorf("a tapped blocker: %.2f, want less than passing", v)
	}
}

// With one of two blockers already named by the bot's own row on the stack,
// the row at the other opens the attack that neither would alone.
func TestEndbringerCountsTheBlockerItAlreadyStops(t *testing.T) {
	on, _ := restrictPolicies()
	wall := creature(cardID(81), 1, "Ancient Stone Idol", 12, 12)
	giant := creature(cardID(2), 0, "Hill Giant", 3, 3)
	in := restrictInput(t, 0, "precombat_main", []protocol.PlayerView{newSeat(0), newSeat(1, withLife(3))}, restrictedDrana(1), wall, giant)
	if v := restrictValue(t, on, in); v >= 0 {
		t.Errorf("with the Idol there to block: %.2f, want less than passing", v)
	}
	second := restrictingEndbringer()
	second.InstanceID, second.Tapped = cardID(5), true
	in.View.Battlefield.Cards = append(in.View.Battlefield.Cards, second)
	in.View.StackItems = []protocol.StackItemView{{ID: "lock", Kind: "activated", Controller: seatID(0).String(), SourceCardID: cardID(5),
		Label: second.ActivatedAbilities[0].Label, Targets: []protocol.TargetRefView{{Kind: "card", ID: wall.InstanceID}}}}
	if v := restrictValue(t, on, in); v <= 1 {
		t.Errorf("with the Idol stopped: %.2f, want the kill it opens", v)
	}
}

func TestEndbringerStopsAnAttackBeforeItIsDeclared(t *testing.T) {
	on, _ := restrictPolicies()
	at := func(step string, edit func(c *protocol.CardView)) float64 {
		d := restrictedDrana(1)
		if edit != nil {
			edit(&d)
		}
		return restrictValue(t, on, restrictInput(t, 1, step, restrictSeats(), d))
	}
	idle := at("declare_attackers", nil)
	if idle >= 0 {
		t.Errorf("attackers declared: %.2f, want less than passing", idle)
	}
	if v := at("begin_combat", nil); v <= idle {
		t.Errorf("the active player's attacker: %.2f, want more than %.2f", v, idle)
	}
	for name, edit := range map[string]func(c *protocol.CardView){
		"tapped":    func(c *protocol.CardView) { c.Tapped = true },
		"defender":  func(c *protocol.CardView) { c.Abilities = append(c.Abilities, "defender") },
		"just cast": func(c *protocol.CardView) { c.SummoningSick = true },
	} {
		if v := at("begin_combat", edit); v >= 0 {
			t.Errorf("%s: %.2f, want less than passing", name, v)
		}
	}
}

// At a Two-Headed Giant table both players of the active team attack.
func TestEndbringerStopsTheActiveTeamsAttack(t *testing.T) {
	on, _ := restrictPolicies()
	team := func(attacker int) float64 {
		seats := restrictSeats()
		for i := range seats {
			seats[i].Team = 1 + i%2
		}
		return restrictValue(t, on, restrictInput(t, 1, "begin_combat", seats, restrictedDrana(attacker)))
	}
	if a, b := team(1), team(3); a != b || b <= restrictValue(t, on, restrictInput(t, 1, "begin_combat", restrictSeats(), restrictedDrana(3))) {
		t.Errorf("the active player's %.2f and its teammate's %.2f: want the same, above an onlooker's", a, b)
	}
}

func TestRestrictRowStopsCombatIsOffInTheBaseline(t *testing.T) {
	if !heuristic.DefaultConfig().RestrictRowStopsCombat || heuristic.BaselineConfig().RestrictRowStopsCombat {
		t.Error("want RestrictRowStopsCombat on in the defaults and off in the baseline")
	}
}
