package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// symmetric_draw_test.go covers Config.PriceSymmetricDraws (#6714): a
// draw each player gets is charged what it gives the opponents.

const folioDraw = "Folio of Fancies: {X}{X}, {T}: Each player draws X cards."

func folioOfFancies(id string) protocol.CardView {
	return protocol.CardView{
		InstanceID: id, Name: "Folio of Fancies", TypeLine: "Artifact", ManaCost: "{1}{U}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		ActivatedAbilities: []protocol.ActivatedAbilityView{{
			Index: 0, Label: "{X}{X}, {T}: Each player draws X cards.", ManaCost: "{X}{X}", TapCost: true,
			Purpose: &protocol.PurposeView{Answers: &[]string{"value"}, EachPlayerDrawsX: true},
		}},
	}
}

func folioMove(t *testing.T, id string, x int) legal.Move {
	return legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: folioDraw, Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"source_card_id": id, "ability_index": 0, "x_value": x}),
	}
}

func folioBoard(life, held, seats int, step string) protocol.GameView {
	var hand []protocol.CardView
	for i := range held {
		hand = append(hand, creature(cardID(200+i), 0, "Bear", 2, 2))
	}
	ps := []protocol.PlayerView{newSeat(0, withLife(life), withHand(hand...))}
	ps[0].MaxHandSize = -1 // Folio: players have no maximum hand size
	for i := 1; i < seats; i++ {
		s := newSeat(i)
		s.MaxHandSize = -1
		ps = append(ps, s)
	}
	return newView(ps, withTurn(9, 0, step), withBattlefield(append(lands(10), folioOfFancies(cardID(1)))...))
}

// E 5020 un, seq 1726 and E 5023 un, seq 2429: Folio X=5 at 6 and 9
// life, four seats, holding a full hand: every opponent draws five too.
func TestFolioDoesNotFeedEveryOpponent(t *testing.T) {
	for _, tc := range []struct {
		name             string
		life, held, seat int
		step             string
	}{
		{"6 life, 11 cards, upkeep", 6, 11, 4, "upkeep"},
		{"9 life, 8 cards, main", 9, 8, 4, "precombat_main"},
		{"28 life, 11 cards, upkeep", 28, 11, 4, "upkeep"},
	} {
		in := input(0, folioBoard(tc.life, tc.held, tc.seat, tc.step), passMove(0), folioMove(t, cardID(1), 5))
		if got := chose(t, in, decide(t, heuristic.New(), in)); got == folioDraw {
			t.Errorf("%s: activated Folio for X=5, feeding each opponent five cards", tc.name)
		}
	}
	// The old price activated it in the main phase.
	in := input(0, folioBoard(9, 8, 4, "precombat_main"), passMove(0), folioMove(t, cardID(1), 5))
	off := heuristic.DefaultConfig()
	off.PriceSymmetricDraws = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != folioDraw {
		t.Errorf("freedraws chose %q; the old price activated Folio", got)
	}
}
