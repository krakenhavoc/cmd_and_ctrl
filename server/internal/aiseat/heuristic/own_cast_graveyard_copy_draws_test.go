package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// own_cast_graveyard_copy_draws_test.go: Arcane Bombardment's copies are
// cast, so each sets off the bot's you_cast draw rows, and the library
// clock counts them (own_cast_draws.go, graveyardCopyCasts).

// niv is Niv-Mizzet, Parun's "whenever you cast an instant or sorcery
// spell, draw a card".
func niv(id string) protocol.CardView {
	c := creature(id, 0, "Niv-Mizzet, Parun", 5, 5)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Niv-Mizzet, Parun — draw a card",
		Purpose: &protocol.PurposeView{Fires: "you_cast", CastSpells: "instant_or_sorcery", Draws: 1}}}
	return c
}

var bombardmentPay = protocol.CastPayoffView{Spells: "instant_or_sorcery", FirstEachTurn: true, GraveyardCopy: true}

// bombardmentTable is seed 19301002's turn 16 in small: Niv-Mizzet and
// Arcane Bombardment on the bot's battlefield, `exiled` cards already
// exiled with Bombardment, an instant in the graveyard and a library of
// lib. The bot's sorcery (move 1) is its first instant or sorcery of the
// turn.
func bombardmentTable(t *testing.T, lib, exiled int) aiseat.Input {
	t.Helper()
	bomb := copyEngine(cardID(800), "Arcane Bombardment", bombardmentPay)
	in := withOwnLibrary(engineTable(t, 3, nil, niv(cardID(700)), bomb), lib)
	v := &in.View
	me := v.Seats[0].ID
	gy := spell(cardID(900), 0, "Shock", "{R}")
	gy.TypeLine = "Instant"
	v.Seats[0].Graveyard = protocol.ZoneView{Kind: "graveyard", Owner: me, Count: 1, Cards: []protocol.CardView{gy}}
	v.Exile = protocol.ZoneView{Kind: "exile"}
	for i := 0; i < exiled; i++ {
		ex := spell(cardID(910+i), 0, "Lightning Strike", "{1}{R}")
		ex.TypeLine = "Instant"
		ex.ExiledWith = bomb.InstanceID
		v.Exile.Cards = append(v.Exile.Cards, ex)
	}
	v.Exile.Count = len(v.Exile.Cards)
	return in
}

func withoutGraveyardCopyCasts() heuristic.Config {
	c := heuristic.DefaultConfig()
	c.PriceGraveyardCopyCasts = false
	return c
}

// The cast draws one through Niv and Bombardment casts three copies (two
// exiled on earlier turns, one exiled now), each drawing one more: four
// cards. At a library of four that leaves none for the next draw step.
func TestBombardmentCopiesDrawsAreCountedAgainstTheLibrary(t *testing.T) {
	if v := valueOfMove(t, heuristic.New(), bombardmentTable(t, 4, 2), 1); !lostCast(v) {
		t.Errorf("at 4 cards the cast drawing 4 scored %.2f; want it refused", v)
	}
	if v := valueOfMove(t, heuristic.New(), bombardmentTable(t, 5, 2), 1); lostCast(v) {
		t.Errorf("at 5 cards the cast drawing 4 scored %.2f; want it priced", v)
	}
	// Nothing exiled yet: Niv's draw and one copy's, two cards.
	if v := valueOfMove(t, heuristic.New(), bombardmentTable(t, 3, 0), 1); lostCast(v) {
		t.Errorf("with nothing exiled at 3 cards the cast drawing 2 scored %.2f; want it priced", v)
	}
	// The Bear casts nothing that Bombardment copies.
	if v := valueOfMove(t, heuristic.New(), bombardmentTable(t, 2, 2), 2); lostCast(v) {
		t.Errorf("the Bear at 2 cards scored %.2f; it draws nothing", v)
	}
	// Switch off: only Niv's own draw is counted, as on develop.
	if v := valueOfMove(t, heuristic.NewWithConfig(withoutGraveyardCopyCasts()), bombardmentTable(t, 4, 2), 1); lostCast(v) {
		t.Errorf("with PriceGraveyardCopyCasts off the cast scored %.2f; the test no longer shows the difference", v)
	}
}

// A first-each-turn Bombardment already spent this turn copies nothing.
func TestASpentBombardmentAddsNoCopyDraws(t *testing.T) {
	in := bombardmentTable(t, 4, 2)
	in.View.Seats[0].SpellsCastThisTurn = 1
	in.View.Log = append(in.View.Log, protocol.LogEvent{Seq: 90, Turn: in.View.Turn.Seq, Seat: in.View.Seats[0].Seat,
		Kind: protocol.LogTrigger, CardID: cardID(800), Label: "Arcane Bombardment"})
	if v := valueOfMove(t, heuristic.New(), in, 1); lostCast(v) {
		t.Errorf("under a spent Bombardment at 4 cards the cast drawing 1 scored %.2f; want it priced", v)
	}
}
