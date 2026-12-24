package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// empty_copy_rows_test.go pins Config.RefuseEmptyCopyRows (#7439): a row
// that copies a card exiled with its source is not activated while none
// is.

const vatRow = "{3}, {T}: Create a token that's a copy of a card exiled with this artifact. It gains haste. Exile it at the beginning of the next end step."

// mimicVat is Mimic Vat as the catalog declares its row: a hasty creature
// token.
func mimicVat(id string) protocol.CardView {
	c := artifact(id, 0, "Mimic Vat")
	c.ManaAbilities = nil
	c.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: vatRow, TapCost: true, ManaCost: "{3}",
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1},
	}}
	return c
}

func vatBoard(exiled ...protocol.CardView) protocol.GameView {
	return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(mimicVat(cardID(1)), land(cardID(10), 0), land(cardID(11), 0), land(cardID(12), 0)),
		withExile(exiled...), withTurn(1, 0, "precombat_main"))
}

// judged-ea036c30-2047-s1: Mimic Vat paid {3} with nothing imprinted and
// made no token.
func TestMimicVatWithNothingExiledIsNotActivated(t *testing.T) {
	move := activate(t, 0, cardID(1), "Mimic Vat: "+vatRow, nil)
	in := input(0, vatBoard(), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q: nothing is exiled with the Vat, so it makes no token", got)
	}
	off := heuristic.DefaultConfig()
	off.RefuseEmptyCopyRows = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != move.Label {
		t.Errorf("RefuseEmptyCopyRows off chose %q, want the declared token", got)
	}
}

// A card exiled with the Vat keeps the row's price; one exiled with
// something else does not count.
func TestMimicVatCopiesTheCardExiledWithIt(t *testing.T) {
	move := activate(t, 0, cardID(1), "Mimic Vat: "+vatRow, nil)
	imprinted := creature(cardID(20), 1, "Gray Merchant", 2, 4)
	imprinted.ExiledWith = cardID(1)
	in := input(0, vatBoard(imprinted), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("chose %q, want the copy of the imprinted creature", got)
	}
	elsewhere := creature(cardID(21), 1, "Gray Merchant", 2, 4)
	elsewhere.ExiledWith = cardID(30)
	in = input(0, vatBoard(elsewhere), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q: the exiled card is linked to another permanent", got)
	}
}

// A cost that exiles the card it copies (Dollhouse of Horrors) brings its
// own card.
func TestACopyRowWhoseCostExilesKeepsItsPrice(t *testing.T) {
	const row = "{1}, {T}, Exile a creature card from your graveyard: Create a token that's a copy of the exiled card, except it's a 0/0 Construct artifact in addition to its other types."
	house := artifact(cardID(1), 0, "Dollhouse of Horrors")
	house.ManaAbilities = nil
	house.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: row, TapCost: true, ManaCost: "{1}",
		Purpose: &protocol.PurposeView{Tokens: 1, CreatureTokens: 1},
	}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
		withBattlefield(house, land(cardID(10), 0)), withTurn(1, 0, "precombat_main"))
	move := activate(t, 0, cardID(1), "Dollhouse of Horrors: "+row, nil)
	in := input(0, v, passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("chose %q, want the copy its cost pays for", got)
	}
}

// #7459, judged-36d18f18-797-s0: Currency Converter tapped with no card
// exiled with it did nothing. One exiled with it keeps the row's price.
func TestAConverterWithNothingExiledIsNotTapped(t *testing.T) {
	const row = "{T}: Put a card exiled with this artifact into its owner's graveyard. If it's a land card, create a Treasure token. If it's a nonland card, create a 2/2 black Rogue creature token."
	converter := artifact(cardID(1), 0, "Currency Converter")
	converter.ManaAbilities = nil
	converter.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 1, Ref: "own:1", Label: row, TapCost: true,
		Purpose: &protocol.PurposeView{Answers: &[]string{"makes_blocker"}, NeedsExiledCard: true},
	}}
	board := func(exiled ...protocol.CardView) protocol.GameView {
		return newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(converter), withExile(exiled...), withTurn(1, 0, "precombat_main"))
	}
	move := activate(t, 0, cardID(1), "Currency Converter: "+row, map[string]any{"ability_index": 1})
	in := input(0, board(), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != passMove(0).Label {
		t.Errorf("chose %q: nothing is exiled with the Converter", got)
	}
	off := heuristic.DefaultConfig()
	off.RefuseEmptyCopyRows = false
	if got := chose(t, in, decide(t, heuristic.NewWithConfig(off), in)); got != move.Label {
		t.Errorf("RefuseEmptyCopyRows off chose %q, want the tap", got)
	}
	pitched := creature(cardID(20), 0, "Big Wurm", 6, 6)
	pitched.ExiledWith = cardID(1)
	in = input(0, board(pitched), passMove(0), move)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != move.Label {
		t.Errorf("chose %q, want the tap: a card is exiled with it", got)
	}
}

// judged-40c65b80-1701-s1 (#7613): Forger's Foundry paid {3}{U}{U} to cast
// spells from among no cards. With one exiled with it, the row is worth it.
func TestAFoundryWithNothingExiledIsNotActivated(t *testing.T) {
	const label = "{3}{U}{U}, {T}: You may cast any number of spells from among cards exiled with this artifact without paying their mana costs. Activate only as a sorcery."
	foundry := artifact(cardID(1), 0, "Forger's Foundry")
	foundry.ManaAbilities = nil
	foundry.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Index: 0, Ref: "own:0", Label: label, TapCost: true, ManaCost: "{3}{U}{U}",
		Purpose: &protocol.PurposeView{NeedsExiledCard: true},
	}}
	move := activate(t, 0, cardID(1), "Forger's Foundry: "+label, nil)
	exiled := spell(cardID(20), 0, "Preordain", "{U}")
	exiled.ExiledWith = cardID(1)
	for _, tc := range []struct {
		name  string
		exile []protocol.CardView
		want  string
	}{
		{"nothing exiled", nil, passMove(0).Label},
		{"a spell exiled with it", []protocol.CardView{exiled}, move.Label},
	} {
		v := newView([]protocol.PlayerView{newSeat(0), newSeat(1)},
			withBattlefield(foundry), withExile(tc.exile...), withTurn(1, 0, "precombat_main"))
		in := input(0, v, passMove(0), move)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != tc.want {
			t.Errorf("%s: chose %q, want %q", tc.name, got, tc.want)
		}
	}
}
