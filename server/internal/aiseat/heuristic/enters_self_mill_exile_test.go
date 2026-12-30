package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// enters_self_mill_exile_test.go covers #10201: a card cast from exile
// shows no ability rows, so #8375's enters-mill refusal reads the seat's
// own decklist for it.

const hiddenChantLabel = "Cemetery Tampering: Cast Deadbridge Chant from exile"

// hiddenChantBoard is data173's seed 17301012, round 15, made small: seat
// 0's upkeep, Deadbridge Chant face down in Cemetery Tampering's hideaway
// exile, castable for {0} until the bot passes, and `library` cards left.
// The exiled card shows no rows, as the live view sends it.
func hiddenChantBoard(t *testing.T, library int) ([]legal.Move, protocol.GameView) {
	t.Helper()
	id := cardID(40)
	chant := protocol.CardView{InstanceID: id, Name: "Deadbridge Chant", TypeLine: "Enchantment", ManaCost: "{4}{B}{G}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		FaceDown: true, FaceDownKind: "hideaway", FaceVisible: true,
		ExilePlay: &protocol.ExilePlayView{Player: seatID(0).String(), CastOnly: true, CostOverride: "{0}", ClosesOnPass: true}}
	v := newView([]protocol.PlayerView{newSeat(0, withLife(7), withLibraryCount(library)), newSeat(1, withLife(20))},
		withBattlefield(swamps(6, 50)...), withExile(chant), withTurn(57, 0, "upkeep"))
	cast := legal.Move{
		Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: hiddenChantLabel,
		Source: uuid.MustParse(id),
		Params: mustJSON(t, map[string]any{"instance_id": id, "from_zone": "exile", "auto_tap": true, "strict": true}),
	}
	return []legal.Move{passMove(0), cast}, v
}

func chantDeck() []aiseat.DeckCard {
	return []aiseat.DeckCard{
		{Name: "Deadbridge Chant", ManaValue: 6, EntersSelfMills: 10, Count: 1},
		{Name: "Swamp", Land: true, Count: 30},
	}
}

func TestAnExiledCastReadsItsEntersMillFromTheOwnDeck(t *testing.T) {
	for _, tc := range []struct {
		library int
		want    string
	}{
		{9, "Pass priority"},
		{60, hiddenChantLabel},
	} {
		moves, v := hiddenChantBoard(t, tc.library)
		p := heuristic.New()
		p.SetOwnDeck(seatID(0), chantDeck())
		if got := chosen(t, p, v, moves...); got != tc.want {
			t.Errorf("library %d: chose %q, want %q", tc.library, got, tc.want)
		}
	}
	// Not told its deck, the bot can't read the mill: the old cast.
	moves, v := hiddenChantBoard(t, 9)
	if got := chosen(t, heuristic.New(), v, moves...); got != hiddenChantLabel {
		t.Errorf("no own deck: chose %q, want the old %q; the test no longer shows the difference", got, hiddenChantLabel)
	}
	// The switch off, the cast is priced as before.
	p := castMillsFree()
	p.SetOwnDeck(seatID(0), chantDeck())
	if got := chosen(t, p, v, moves...); got != hiddenChantLabel {
		t.Errorf("switch off: chose %q, want %q", got, hiddenChantLabel)
	}
	// Another seat's deck says nothing about this seat's cards.
	q := heuristic.New()
	q.SetOwnDeck(seatID(1), chantDeck())
	if got := chosen(t, q, v, moves...); got != hiddenChantLabel {
		t.Errorf("another seat's deck: chose %q, want %q", got, hiddenChantLabel)
	}
}
