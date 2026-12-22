package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// player_picks_test.go is #7148: a player pick goes to the seat that
// gains the bot the most (Oblivion Sower's lands in exile), and a mill
// goes to the bot itself when its graveyard pays.

// playerPickHarm is today's heuristic with the switch off, as the
// arena's `heuristic-playerpickharm` seats it.
func playerPickHarm() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PricePlayerPickGains = false
	return heuristic.NewWithConfig(cfg)
}

func playerPickMoves(t *testing.T, seats ...int) []legal.Move {
	t.Helper()
	var moves []legal.Move
	for _, s := range seats {
		moves = append(moves, choiceMove(t, 0, "c1", "target", map[string]any{"target": map[string]string{"kind": "player", "id": seatID(s).String()}}))
	}
	return moves
}

// judged-a56e3e03-1049-s2: Oblivion Sower at the opponent who already
// has two lands in exile, not the low-life leader with none.
func TestOblivionSowerTakesTheSeatWithLandsInExile(t *testing.T) {
	sower := creature(cardID(2), 0, "Oblivion Sower", 5, 8)
	ch := protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "target opponent",
		SharedTargetKey: "x|triggered|0|Oblivion Sower — target opponent exiles four, you take their lands from exile|step0",
		PickTarget:      &protocol.LegalTargetsView{}}
	forest := land(cardID(30), 1)
	desert := land(cardID(31), 1)
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1, withLife(30)), newSeat(2, withLife(8))},
		withBattlefield(sower, creature(cardID(20), 2, "Craterhoof Behemoth", 5, 5), creature(cardID(21), 2, "Ghalta", 12, 12)),
		withTurn(9, 0, "precombat_main"), withChoice(ch))
	v.Exile.Cards = []protocol.CardView{forest, desert}
	v.Exile.Count = 2
	moves := playerPickMoves(t, 1, 2)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Fatalf("picked %d (%s), want the seat with two lands in exile", i, why)
	}
	if i, why := decideOn(t, playerPickHarm(), v, moves...); i != 1 {
		t.Errorf("with the switch off picked %d (%s), want the threat pick it made before #7148", i, why)
	}
}

// crabBoard is Hedron Crab's "target player mills three cards" with the
// bot's library and graveyard payoffs given.
func crabBoard(library int, payoffs ...string) protocol.GameView {
	crab := creature(cardID(2), 0, "Hedron Crab", 0, 2)
	board := []protocol.CardView{crab, creature(cardID(20), 1, "Ghalta", 12, 12)}
	for i, label := range payoffs {
		c := creature(cardID(40+i), 0, "Payoff", 2, 2)
		c.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: label}}
		board = append(board, c)
	}
	ch := protocol.PendingChoiceView{ID: "c1", Kind: "pick_target", Source: cardID(2), Reason: "target player",
		SharedTargetKey: "x|triggered|0|Hedron Crab — target player mills three cards|step0",
		PickTarget:      &protocol.LegalTargetsView{}}
	me := newSeat(0)
	me.Library.Count = library
	return newView([]protocol.PlayerView{me, newSeat(1, withLife(2))},
		withBattlefield(board...), withTurn(9, 0, "precombat_main"), withChoice(ch))
}

// judged-e2348c1f-1374-s3: with Lazav and Mirko reading the graveyard
// and 81 cards in the library, the mill goes to the bot itself.
func TestSelfMillDeckMillsItself(t *testing.T) {
	v := crabBoard(81, "{X}: Lazav becomes a copy of target creature card in your graveyard with mana value X",
		"You may return target creature card from your graveyard to the battlefield")
	moves := playerPickMoves(t, 0, 1)
	if i, why := decideOn(t, heuristic.New(), v, moves...); i != 0 {
		t.Fatalf("picked %d (%s), want the bot's own library milled", i, why)
	}
	if i, why := decideOn(t, playerPickHarm(), v, moves...); i != 1 {
		t.Errorf("with the switch off picked %d (%s), want the opponent it milled before #7148", i, why)
	}
}

// Without the payoffs, or without the library to spare, the opponent is
// still milled.
func TestNoSelfMillWithoutPayoffsOrLibrary(t *testing.T) {
	moves := playerPickMoves(t, 0, 1)
	if i, why := decideOn(t, heuristic.New(), crabBoard(81), moves...); i != 1 {
		t.Errorf("no payoffs: picked %d (%s), want the opponent", i, why)
	}
	few := crabBoard(20, "a creature card in your graveyard", "from your graveyard to the battlefield")
	if i, why := decideOn(t, heuristic.New(), few, moves...); i != 1 {
		t.Errorf("20 cards left: picked %d (%s), want the opponent", i, why)
	}
}
