package heuristic_test

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// team_base_x_hand_test.go is #6665's Config.PriceTeamBaseXHand:
// Jolrael, Mwonvuli Recluse's team X/X, X the cards in the bot's hand,
// is priced as Mirror Entity's is, by the combat it changes after blocks.

const jolraelRow = "{4}{G}{G}: Until end of turn, creatures you control have base power and toughness X/X, where X is the number of cards in your hand."

func noHandX() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceTeamBaseXHand = false
	return heuristic.NewWithConfig(c)
}

// jolraelTable: the bot (seat 0) has Jolrael, a 2/2 and six untapped
// Forests, with hand cards in hand; seat 1 is at life. attacking puts the
// 2/2 in combat at seat 1, unblocked, in the declare blockers step;
// otherwise it is the first main phase.
func jolraelTable(t *testing.T, hand, life int, attacking bool) (aiseat.Input, string) {
	t.Helper()
	j := creature(cardID(1), 0, "Jolrael, Mwonvuli Recluse", 1, 2)
	j.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: jolraelRow, ManaCost: "{4}{G}{G}",
		Purpose: &protocol.PurposeView{Answers: &[]string{"pump"}, TeamBaseX: true, TeamBaseXHand: true},
	}}
	atk := creature(cardID(2), 0, "Cat", 2, 2)
	step := "precombat_main"
	if attacking {
		atk.Tapped = true
		atk.AttackingTarget = seatID(1).String()
		atk.AttackingTargetKind = "player"
		step = "declare_blockers"
	}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, func(s *protocol.PlayerView) { s.Life = life })},
		withBattlefield(append([]protocol.CardView{j, atk}, manaLands(6, 0, 100)...)...), withTurn(8, 0, step))
	for i := 0; i < hand; i++ {
		v.Seats[0].Hand.Cards = append(v.Seats[0].Hand.Cards, protocol.CardView{
			InstanceID: cardID(200 + i), Name: fmt.Sprintf("Card %d", i), TypeLine: "Sorcery", ManaCost: "{8}",
		})
	}
	label := "Jolrael X/X"
	m := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(j.InstanceID), Cost: &legal.MoveCost{Mana: "{4}{G}{G}"},
		Params: mustJSON(t, map[string]any{"source_card_id": j.InstanceID, "ability_index": 0}),
	}
	return input(0, v, passMove(0), m), label
}

func TestJolraelTeamXByHandAfterBlocks(t *testing.T) {
	for _, tc := range []struct {
		name            string
		hand, life      int
		attacking, want bool
	}{
		// Five cards make the unblocked 2/2 a 5/5 for the kill at 5.
		{"after blocks, five cards, the kill at 5 life", 5, 5, true, true},
		// One card shrinks it to a 1/1.
		{"after blocks, one card", 1, 5, true, false},
		// Before combat the defender would block around it.
		{"first main phase, five cards", 5, 5, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in, label := jolraelTable(t, tc.hand, tc.life, tc.attacking)
			got := chose(t, in, decide(t, heuristic.New(), in))
			if tc.want && got != label {
				t.Errorf("chose %q, want %q", got, label)
			}
			if !tc.want && got != "Pass priority" {
				t.Errorf("chose %q, want a pass", got)
			}
		})
	}
	in, label := jolraelTable(t, 5, 5, true)
	if got := chose(t, in, decide(t, noHandX(), in)); got == label {
		t.Errorf("with PriceTeamBaseXHand off the heuristic still chose %q: the test shows nothing", got)
	}
}

func TestBaselineLeavesTeamBaseXHandOff(t *testing.T) {
	if heuristic.BaselineConfig().PriceTeamBaseXHand {
		t.Error("BaselineConfig prices Jolrael's team X/X; it is the pre-S66 heuristic")
	}
	if !heuristic.DefaultConfig().PriceTeamBaseXHand {
		t.Error("DefaultConfig leaves Jolrael's team X/X at the flat activation price")
	}
}
