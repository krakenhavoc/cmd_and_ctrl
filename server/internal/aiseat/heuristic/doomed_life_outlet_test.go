package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// doomed_life_outlet_test.go is Config.DoomedLifeOutlets: a sacrifice
// outlet whose only other cost is a little life (Warren Soultrader's
// "Pay 1 life, Sacrifice another creature: Create a Treasure token.")
// is used on a creature losing its combat, as Viscera Seer is.
//
// Mixed-table study (#3615, seeds 38000–38712): of the creatures today's
// heuristic lost in combat while killing nothing, with an outlet offered
// after blocks, 24 of 31 were sacrificed first; 6 of the 7 left died
// beside an untapped Warren Soultrader, because the dying-anyway bar
// refused any cost with life in it.

func soultrader(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Warren Soultrader", 3, 3, rows("activated"))
	c.ManaCost = "{2}{B}"
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Label: "Pay 1 life, Sacrifice another creature: Create a Treasure token.",
		SacrificeLabel: "another creature", LifeCost: 1,
		Purpose: &protocol.PurposeView{Answers: &[]string{"sac_outlet"}, Tokens: 1},
	}}
	return c
}

func soultraderMove(t *testing.T, seat int, src, label, sac string, life int) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(seat), Kind: legal.KindActivate,
		Label: label, Source: uuid.MustParse(src),
		Params: mustJSON(t, map[string]any{"source_card_id": src, "ability_index": 0, "sacrifice_ids": []string{sac}}),
		Cost:   &legal.MoveCost{Life: life},
	}
}

func TestSoultraderSacrificesTheChumpBlocker(t *testing.T) {
	trader := soultrader(cardID(1), 0)
	wurm := creature(cardID(20), 1, "Wurm", 6, 6, attacking(0))
	chump := creature(cardID(3), 0, "Goblin", 1, 1, blocking(cardID(20)))
	board := func(life int, blocker protocol.CardView, attacker protocol.CardView) aiseat.Input {
		v := newView(
			[]protocol.PlayerView{newSeat(0, withLife(life)), newSeat(1)},
			withBattlefield(trader, attacker, blocker),
			withTurn(5, 1, "declare_blockers"),
		)
		return input(0, v, passMove(0), soultraderMove(t, 0, cardID(1), "Sacrifice "+blocker.Name, blocker.InstanceID, 1))
	}

	b := board(30, chump, wurm)
	if got := chose(t, b, decide(t, heuristic.New(), b)); got != "Sacrifice Goblin" {
		t.Errorf("chumping at 30 life, the heuristic chose %q, want Sacrifice Goblin", got)
	}
	off := heuristic.DefaultConfig()
	off.DoomedLifeOutlets = false
	if got := chose(t, b, decide(t, heuristic.NewWithConfig(off), b)); got != "Pass priority" {
		t.Errorf("with DoomedLifeOutlets off, the heuristic chose %q, want the old pass", got)
	}

	// A blocker that trades is not dying for nothing: sacrificed, the
	// kill is gone.
	bear := creature(cardID(21), 1, "Bear", 2, 2, attacking(0))
	trading := creature(cardID(3), 0, "Bear", 2, 2, blocking(cardID(21)))
	b = board(30, trading, bear)
	if got := chose(t, b, decide(t, heuristic.New(), b)); got != "Pass priority" {
		t.Errorf("trading, the heuristic chose %q, want a pass", got)
	}

	// At low life the point of life is not spent on a Treasure.
	b = board(4, chump, wurm)
	if got := chose(t, b, decide(t, heuristic.New(), b)); got != "Pass priority" {
		t.Errorf("chumping at 4 life, the heuristic chose %q, want a pass", got)
	}
}
