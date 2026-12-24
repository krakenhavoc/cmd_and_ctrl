package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// later_answer_test.go is #6770's Config.LaterActivationsKeepAnswer
// (later_answer.go).

const laterMove = "the activation"

// laterTable is the bot with `lands` Mountains, a {R}{R} counterspell in
// hand, a summoning-sick creature and src with its one row on offer, facing
// `opps` opponents with cards in hand. active is whose turn it is.
func laterTable(t *testing.T, row protocol.ActivatedAbilityView, typeLine string, lands, opps, active int, step string) aiseat.Input {
	t.Helper()
	counter := counterspell(cardID(20))
	counter.ManaCost = "{R}{R}"
	src := enchantment(cardID(5), 0, "Source", "{2}")
	src.TypeLine = typeLine
	src.ActivatedAbilities = []protocol.ActivatedAbilityView{row}
	host := creature(cardID(6), 0, "Kami", 1, 3)
	host.SummoningSick = true
	seats := []protocol.PlayerView{newSeat(0, withHand(counter), withLife(40))}
	for i := range opps {
		seats = append(seats, newSeat(i+1, withHandCount(4)))
	}
	var targets []map[string]string
	if row.Equip {
		targets = append(targets, cardTarget(cardID(6)))
	}
	v := newView(seats, withBattlefield(append([]protocol.CardView{src, host}, manaLands(lands, 0, 100)...)...), withTurn(8, active, step))
	v.Turn.PriorityHolder = 0
	return input(0, v, passMove(0), activateMove(t, 0, cardID(5), laterMove, nil, targets...))
}

func sinkRow() protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{Label: "{2}: Manifest the top card of your library.", ManaCost: "{2}"}
}

func equipRow() protocol.ActivatedAbilityView {
	return protocol.ActivatedAbilityView{Label: "Equip {1}", ManaCost: "{1}", Equip: true, SorcerySpeed: true}
}

const pass = "Pass priority"

func TestLaterActivationsKeepACounterspellsMana(t *testing.T) {
	const enchant, equipment = "Enchantment", "Artifact — Equipment"
	sorcery := sinkRow()
	sorcery.SorcerySpeed = true
	for _, tc := range []struct {
		name     string
		row      protocol.ActivatedAbilityView
		typeLine string
		lands    int
		opps     int
		active   int
		step     string
		on, off  string
	}{
		{"a sink waits for the end step before the bot's turn", sinkRow(), enchant, 3, 2, 0, "precombat_main", pass, laterMove},
		{"and is paid there", sinkRow(), enchant, 3, 2, 2, "end", laterMove, laterMove},
		{"four lands pay for both", sinkRow(), enchant, 4, 2, 0, "precombat_main", laterMove, laterMove},
		{"one opponent's next spell is worth less than the sink", sinkRow(), enchant, 3, 1, 0, "precombat_main", laterMove, laterMove},
		{"a sorcery-speed row has no later window this turn cycle", sorcery, enchant, 3, 2, 0, "precombat_main", laterMove, laterMove},
		{"an equip after combat waits for the next turn", equipRow(), equipment, 2, 2, 0, "postcombat_main", pass, laterMove},
		{"an equip before combat does not", equipRow(), equipment, 2, 2, 0, "precombat_main", laterMove, laterMove},
		{"nor one that leaves the counterspell payable", equipRow(), equipment, 3, 2, 0, "postcombat_main", laterMove, laterMove},
		{"nor one beside a counterspell the mana can't cast", equipRow(), equipment, 1, 2, 0, "postcombat_main", laterMove, laterMove},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := laterTable(t, tc.row, tc.typeLine, tc.lands, tc.opps, tc.active, tc.step)
			d := decide(t, heuristic.New(), in)
			if got := chose(t, in, d); got != tc.on {
				t.Errorf("chose %q (%s), want %q", got, d.Reason, tc.on)
			}
			off := withConfig(func(c *heuristic.Config) { c.LaterActivationsKeepAnswer = false })
			if got := chose(t, in, decide(t, off, in)); got != tc.off {
				t.Errorf("with the switch off chose %q, want %q", got, tc.off)
			}
		})
	}
}
