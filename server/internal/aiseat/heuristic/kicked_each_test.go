package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// kickedCast is a cast of card id paying its one multikicker n times,
// at total mana cost.
func kickedCast(t *testing.T, id, label string, n int, cost string) legal.Move {
	m := castMove(t, 0, id, label)
	kicks := make([]int, n)
	m.Params = mustJSON(t, map[string]any{"instance_id": id, "from_zone": "hand", "optional_costs": kicks})
	m.Cost = &legal.MoveCost{Mana: cost}
	return m
}

// #7823: judged-643d1bf9-495-s2. Wolfbriar Elemental with five mana up
// was cast unkicked: its Wolves were not declared, so every kick count
// was the same 4/4 at a dearer price.
func TestWolfbriarPaysItsKicks(t *testing.T) {
	wolfbriar := creature(cardID(2), 0, "Wolfbriar Elemental", 4, 4)
	wolfbriar.ManaCost = "{2}{G}{G}"
	wolfbriar.Purpose = &protocol.PurposeView{KickedEach: true, Kicked: &protocol.PurposeView{
		Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2,
	}}
	lands := make([]protocol.CardView, 0, 7)
	for i := range 7 {
		lands = append(lands, land(cardID(10+i), 0))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(wolfbriar)), newSeat(1)},
		withTurn(6, 0, "precombat_main"), withBattlefield(lands...))
	plain := kickedCast(t, cardID(2), "Cast Wolfbriar Elemental", 0, "{2}{G}{G}")
	plain.Params = mustJSON(t, map[string]any{"instance_id": cardID(2), "from_zone": "hand"})
	in := input(0, v, passMove(0), plain,
		kickedCast(t, cardID(2), "Cast Wolfbriar Elemental (Multikicker {G})", 1, "{3}{G}{G}"),
		kickedCast(t, cardID(2), "Cast Wolfbriar Elemental (Multikicker {G} ×2)", 2, "{4}{G}{G}"),
		kickedCast(t, cardID(2), "Cast Wolfbriar Elemental (Multikicker {G} ×3)", 3, "{5}{G}{G}"),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Wolfbriar Elemental (Multikicker {G} ×3)" {
		t.Errorf("chose %q, want the three Wolves", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceKickedEach = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != plain.Label {
		t.Errorf("switch off: chose %q, want the unkicked cast it chose before #7823", got)
	}
}

// #7823: seed 5959004, game e3ded107, turn 11. Marshal's Anthem cast
// unkicked over Evolution Sage and Captivating Crew in the graveyard.
func TestMarshalsAnthemReturnsItsCreatures(t *testing.T) {
	anthem := protocol.CardView{
		InstanceID: cardID(2), Name: "Marshal's Anthem",
		Owner: seatID(0).String(), Controller: seatID(0).String(),
		TypeLine: "Enchantment", ManaCost: "{2}{W}{W}", KnownByYou: true,
		Purpose: &protocol.PurposeView{KickedEach: true, Kicked: &protocol.PurposeView{
			GraveyardReturn: &protocol.GraveyardReturnView{Kind: "creature", Cards: 1},
		}},
	}
	crew := creature(cardID(30), 0, "Captivating Crew", 4, 3)
	crew.ManaCost = "{3}{R}"
	sage := creature(cardID(31), 0, "Evolution Sage", 3, 2)
	sage.ManaCost = "{2}{G}"
	lands := make([]protocol.CardView, 0, 8)
	for i := range 8 {
		lands = append(lands, land(cardID(10+i), 0))
	}
	me := newSeat(0, withHand(anthem))
	me.Graveyard = protocol.ZoneView{Kind: "graveyard", Count: 2, Cards: []protocol.CardView{crew, sage}}
	v := newView([]protocol.PlayerView{me, newSeat(1)}, withTurn(11, 0, "precombat_main"), withBattlefield(lands...))
	plain := castMove(t, 0, cardID(2), "Cast Marshal's Anthem")
	plain.Cost = &legal.MoveCost{Mana: "{2}{W}{W}"}
	in := input(0, v, passMove(0), plain,
		kickedCast(t, cardID(2), "Cast Marshal's Anthem (Multikicker {1}{W})", 1, "{3}{W}{W}{W}"),
		kickedCast(t, cardID(2), "Cast Marshal's Anthem (Multikicker {1}{W} ×2)", 2, "{4}{W}{W}{W}{W}"),
	)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Marshal's Anthem (Multikicker {1}{W} ×2)" {
		t.Errorf("chose %q, want both creatures back", got)
	}
	// With one creature card in the graveyard, a second kick returns
	// nothing more.
	me.Graveyard = protocol.ZoneView{Kind: "graveyard", Count: 1, Cards: []protocol.CardView{crew}}
	in.View = newView([]protocol.PlayerView{me, newSeat(1)}, withTurn(11, 0, "precombat_main"), withBattlefield(lands...))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Marshal's Anthem (Multikicker {1}{W})" {
		t.Errorf("one creature card: chose %q, want one kick", got)
	}
}
