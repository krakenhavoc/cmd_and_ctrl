package heuristic_test

import (
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_draw_triggers_test.go is #7681: a card the bot gives an opponent is
// credited with the bot's own triggers on that draw
// (Config.CreditOwnDrawTriggers).

const loranDraw = "Loran of the Third Path: {T}: You and target opponent each draw a card. targeting Seat 1"

func drawTrigger(id string, controller int, name string, p protocol.PurposeView) protocol.CardView {
	p.Fires = "opponent_draw"
	return protocol.CardView{InstanceID: id, Name: name, TypeLine: "Enchantment", KnownByYou: true,
		Owner: seatID(controller).String(), Controller: seatID(controller).String(),
		AbilityRows: []protocol.AbilityRowView{{Kind: "triggered", Label: name, Purpose: &p}}}
}

func consecratedSphinx(controller int) protocol.CardView {
	return drawTrigger(cardID(30), controller, "Consecrated Sphinx", protocol.PurposeView{Draws: 2})
}

func titheOf(controller int) protocol.CardView {
	return drawTrigger(cardID(31), controller, "Smothering Tithe", protocol.PurposeView{Tokens: 1})
}

// loranInput is Loran's draw offered in seat 1's end step to a bot holding
// held cards, beside board.
func loranInput(t *testing.T, held int, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	loran := creature(cardID(1), 0, "Loran of the Third Path", 2, 1)
	loran.ActivatedAbilities = []protocol.ActivatedAbilityView{{Index: 0, Label: "{T}: You and target opponent each draw a card.", TapCost: true,
		Purpose: &protocol.PurposeView{Draws: 1, Targets: &[]protocol.TargetPurposeView{{Draws: 1}}}}}
	var hand []protocol.CardView
	for i := range held {
		hand = append(hand, creature(cardID(200+i), 0, "Bear", 2, 2))
	}
	seats := []protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(3))}
	for i := range seats {
		seats[i].MaxHandSize = 7
	}
	v := newView(seats, withBattlefield(append(board, loran)...), withTurn(9, 1, "end"))
	return input(0, v, passMove(0), legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate, Label: loranDraw,
		Source: uuid.MustParse(loran.InstanceID),
		Params: mustJSON(t, map[string]any{"source_card_id": loran.InstanceID, "ability_index": 0,
			"targets": []map[string]any{{"kind": "player", "id": seatID(1).String()}}}),
	})
}

func noOwnDrawCredit() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.CreditOwnDrawTriggers = false
	return heuristic.NewWithConfig(c)
}

// The table is heads-up. Since #8116 counts the last opponent once,
// "you and target opponent each draw" nets exactly zero there, so the
// switch's difference is shown at the old heads-up weight (1.5x), where
// the opponent's card is a loss.
func TestLoranDrawsForTheSphinx(t *testing.T) {
	cur := heuristic.DefaultConfig()
	cur.CountLastOpponentOnce = false
	off := cur
	off.CreditOwnDrawTriggers = false
	in := loranInput(t, 4, consecratedSphinx(0))
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(cur), in)); got != loranDraw {
		t.Errorf("chose %q beside Consecrated Sphinx, want Loran's draw", got)
	}
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got == loranDraw {
		t.Error("with CreditOwnDrawTriggers off Loran still draws; the test no longer shows the difference")
	}
	// Nobody's trigger, or an opponent's: the opponent's card is only a loss.
	for name, in := range map[string]aiseat.Input{"alone": loranInput(t, 4), "an opponent's Sphinx": loranInput(t, 4, consecratedSphinx(1))} {
		if got := chose(t, in, decide(t, heuristic.NewWithConfig(cur), in)); got == loranDraw {
			t.Errorf("%s: Loran gave an opponent a card for nothing", name)
		}
	}
}

// What each trigger is credited: the Sphinx's cards in the room Loran's own
// card leaves, and the Tithe's Treasure at half to an opponent who has mana
// to pay with.
func TestOwnDrawTriggerCredit(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	card, token := cfg.Weights.Hand, cfg.TokenWeight
	for _, tc := range []struct {
		name  string
		held  int
		board []protocol.CardView
		want  float64
	}{
		{"Sphinx, a hand of four", 4, []protocol.CardView{consecratedSphinx(0)}, 2 * card},
		// Room for two cards on an opponent's turn; Loran's is the first.
		{"Sphinx, a full hand", 7, []protocol.CardView{consecratedSphinx(0)}, 1.25 * card},
		{"Sphinx, nine cards", 9, []protocol.CardView{consecratedSphinx(0)}, 0.5 * card},
		{"Tithe, no open mana", 4, []protocol.CardView{titheOf(0)}, token},
		{"Tithe, open mana", 4, append(manaLands(2, 1, 90), titheOf(0)), token / 2},
		{"both", 4, []protocol.CardView{consecratedSphinx(0), titheOf(0)}, 2*card + token},
		{"the opponent's own", 4, []protocol.CardView{consecratedSphinx(1), titheOf(1)}, 0},
	} {
		in := loranInput(t, tc.held, tc.board...)
		got := rankValue(t, heuristic.New(), in, loranDraw) - rankValue(t, noOwnDrawCredit(), in, loranDraw)
		if math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("%s: credited %.3f, want %.3f", tc.name, got, tc.want)
		}
	}
}
