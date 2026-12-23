package heuristic_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// delve_saves_test.go is #7318's Config.DelveSavesMana: which payment a
// delve spell the bot casts is paid with.

const (
	cruiseFull   = "Cast Treasure Cruise"
	cruiseDelved = "Cast Treasure Cruise delving 7"
)

// cruiseWindow is the bot's main phase with nMana lands, Treasure Cruise
// and `hand` in hand, and eight dead instants plus `yard` in the
// graveyard, with both payments of the Cruise on offer.
func cruiseWindow(t *testing.T, nMana int, hand, yard, bf []protocol.CardView) aiseat.Input {
	t.Helper()
	cruise := protocol.CardView{InstanceID: cardID(1), Name: "Treasure Cruise", TypeLine: "Sorcery", ManaCost: "{7}{U}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true,
		Delve:   &protocol.DelveView{Max: 7},
		Purpose: &protocol.PurposeView{Draws: 3}}
	var ids []string
	for i := range 8 {
		c := cruise
		c.InstanceID, c.Name, c.TypeLine, c.ManaCost, c.Delve, c.Purpose = cardID(200+i), "Spent Murder", "Instant", "{1}{B}{B}", nil, nil
		yard = append(yard, c)
		ids = append(ids, c.InstanceID)
	}
	board := append(manaLands(nMana, 0, 100), bf...)
	v := newView([]protocol.PlayerView{newSeat(0, withHand(append([]protocol.CardView{cruise}, hand...)...), withGraveyard(yard...)), newSeat(1)},
		withBattlefield(board...), withTurn(16, 0, "precombat_main"))
	full := castMove(t, 0, cruise.InstanceID, cruiseFull)
	full.Cost = &legal.MoveCost{Mana: "{7}{U}"}
	delved := legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast, Label: cruiseDelved,
		Source: uuid.MustParse(cruise.InstanceID), Cost: &legal.MoveCost{Mana: "{U}"},
		Params: mustJSON(t, map[string]any{"instance_id": cruise.InstanceID, "from_zone": "hand", "delve_ids": ids[:7]})}
	return input(0, v, passMove(0), full, delved)
}

func TestADelveSpellIsPaidWithDeadCardsWhenTheManaHasAUse(t *testing.T) {
	negate := protocol.CardView{InstanceID: cardID(20), Name: "Negate", TypeLine: "Instant", ManaCost: "{1}{U}",
		Owner: seatID(0).String(), Controller: seatID(0).String(), KnownByYou: true}
	other := negate
	other.InstanceID, other.Name = cardID(23), "Essence Scatter"
	reanimate := negate
	reanimate.InstanceID, reanimate.Name, reanimate.TypeLine, reanimate.ManaCost = cardID(21), "Reanimate", "Sorcery", "{B}"
	reanimate.LegalTargets = &protocol.LegalTargetsView{Cards: []string{cardID(200)}, Min: 1, Max: 1}
	dig := negate
	dig.InstanceID, dig.Name, dig.ManaCost, dig.Delve = cardID(22), "Dig Through Time", "{6}{U}{U}", &protocol.DelveView{}
	flashback := negate
	flashback.InstanceID, flashback.Name, flashback.CastableHere = cardID(300), "Think Twice", true
	reader := creature(cardID(400), 0, "Reader", 1, 1, sick())
	reader.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Gets +1/+1 for each card in your graveyard"}}
	drain := creature(cardID(401), 0, "Blood Artist", 0, 1, sick())
	drain.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "Whenever a creature is put into a graveyard from the battlefield, drain 1"}}

	type cards = []protocol.CardView
	for _, tc := range []struct {
		name           string
		mana           int
		hand, yard, bf cards
		want           string
	}{
		{"two instants are held up, one paid for", 10, cards{negate, other}, nil, nil, cruiseDelved},
		{"an instant is held up, nothing left for it", 8, cards{negate}, nil, nil, cruiseDelved},
		{"a death trigger does not use the graveyard", 10, cards{negate, other}, nil, cards{drain}, cruiseDelved},
		{"the hand is empty", 10, nil, nil, nil, cruiseFull},
		{"the mana pays for both already", 12, cards{negate, other}, nil, nil, cruiseFull},
		{"Reanimate wants a card there", 10, cards{negate, other, reanimate}, nil, nil, cruiseFull},
		{"another delve spell wants them", 10, cards{negate, other, dig}, nil, nil, cruiseFull},
		{"a graveyard card can be cast", 10, cards{negate, other}, cards{flashback}, nil, cruiseFull},
		{"a permanent counts the graveyard", 10, cards{negate, other}, nil, cards{reader}, cruiseFull},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := cruiseWindow(t, tc.mana, tc.hand, tc.yard, tc.bf)
			if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
				t.Errorf("chose %q, want %q", got, tc.want)
			}
			off := heuristic.DefaultConfig()
			off.DelveSavesMana = false
			if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != cruiseFull {
				t.Errorf("with DelveSavesMana off chose %q; the test no longer shows the difference", got)
			}
		})
	}
	if heuristic.BaselineConfig().DelveSavesMana {
		t.Error("want DelveSavesMana off in BaselineConfig")
	}
}
