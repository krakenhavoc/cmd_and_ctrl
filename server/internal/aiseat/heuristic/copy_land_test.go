package heuristic_test

import (
	"context"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_land_test.go pins Config.PriceCopiedLand (#7260): Copy Land copies
// the land worth most to the bot, not the first one offered.

func copyLandFlat() *heuristic.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceCopiedLand = false
	return heuristic.NewWithConfig(cfg)
}

// copyLand is seat 0 choosing what Copy Land enters as, with `hand` in
// hand, among the cards of `board` at the indexes `offered`, in that order.
func copyLand(t *testing.T, hand, board []protocol.CardView, offered ...int) aiseat.Input {
	t.Helper()
	ch := protocol.PendingChoiceView{
		ID: copyChoiceID, Kind: "copy_target", Chooser: seatID(0).String(), FromPlayer: seatID(0).String(), Count: 1,
		Source: cardID(50),
	}
	var moves []legal.Move
	for _, i := range offered {
		ch.Options = append(ch.Options, board[i])
		moves = append(moves, choiceMove(t, 0, copyChoiceID, board[i].Name, map[string]any{"card_ids": []string{board[i].InstanceID}}))
	}
	moves = append(moves, choiceMove(t, 0, copyChoiceID, "nothing", map[string]any{"card_ids": []string{}}))
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2)},
		withTurn(7, 0, "precombat_main"), withBattlefield(board...), withChoice(ch))
	return input(0, v, moves...)
}

func tronLand(id string, seat int, name, piece, full, a, b string) protocol.CardView {
	c := manaLand(id, seat, name, "Land — Urza's "+piece, "")
	c.ManaAbilities[0].Label = "Add {C}, or " + full + " with an Urza's " + a + " and an Urza's " + b
	return c
}

func urzasMine(id string, seat int) protocol.CardView {
	return tronLand(id, seat, "Urza's Mine", "Mine", "{C}{C}", "Power-Plant", "Tower")
}

func urzasPowerPlant(id string, seat int) protocol.CardView {
	return tronLand(id, seat, "Urza's Power Plant", "Power-Plant", "{C}{C}", "Mine", "Tower")
}

func urzasTower(id string, seat int) protocol.CardView {
	return tronLand(id, seat, "Urza's Tower", "Tower", "{C}{C}{C}", "Mine", "Power-Plant")
}

// trickyTerrain is the bot's board in seed 250201, seat 1, turn 7.
func trickyTerrain() []protocol.CardView {
	var b []protocol.CardView
	for i := 0; i < 5; i++ {
		b = append(b, manaLand(cardID(10+i), 0, "Forest", "Basic Land — Forest", "{G}"))
	}
	return append(b,
		manaLand(cardID(20), 0, "Rejuvenating Springs", "Land", "{G|U}"),
		urzasMine(cardID(21), 0),
		urzasPowerPlant(cardID(22), 0),
	)
}

func arcaneDenial() []protocol.CardView {
	return []protocol.CardView{spell(cardID(1), 0, "Arcane Denial", "{1}{U}")}
}

func TestCopyLandTakesTheBlueSourceTheHandNeeds(t *testing.T) {
	for _, blue := range []protocol.CardView{
		manaLand(cardID(30), 1, "Sulfur Falls", "Land", "{U|R}"),
		manaLand(cardID(30), 1, "Command Tower", "Land", "{W|U|B|R|G}"),
		manaLand(cardID(30), 1, "Island", "Basic Land — Island", "{U}"),
	} {
		board := append(trickyTerrain(), blue)
		in := copyLand(t, arcaneDenial(), board, 0, 1, 2, 3, 4, 5, 6, 7, 8)
		got := chose(t, in, decide(t, heuristic.New(), in))
		// Rejuvenating Springs is itself a blue source.
		if got != blue.Name && got != "Rejuvenating Springs" {
			t.Errorf("%s on offer: copied %q, want a blue source", blue.Name, got)
		}
		if got := chose(t, in, decide(t, copyLandFlat(), in)); got != "Forest" {
			t.Errorf("PriceCopiedLand off copied %q, want the first Forest", got)
		}
		in = copyLand(t, arcaneDenial(), board, 0, 8)
		if got := chose(t, in, decide(t, heuristic.New(), in)); got != blue.Name {
			t.Errorf("copied %q, want %s over a sixth Forest", got, blue.Name)
		}
	}
}

// An opponent's Urza's Tower completes the bot's Tron: seven mana.
func TestCopyLandCompletesTron(t *testing.T) {
	board := append(trickyTerrain(),
		manaLand(cardID(30), 1, "Island", "Basic Land — Island", "{U}"),
		urzasTower(cardID(31), 1),
	)
	in := copyLand(t, arcaneDenial(), board, 0, 8, 9)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Urza's Tower" {
		t.Errorf("copied %q, want the Tower that completes Tron", got)
	}
	// With no Power Plant the Tower makes one colourless mana, whatever
	// its own controller has.
	board = []protocol.CardView{
		manaLand(cardID(10), 0, "Forest", "Basic Land — Forest", "{G}"),
		urzasMine(cardID(21), 0),
		manaLand(cardID(30), 1, "Island", "Basic Land — Island", "{U}"),
		urzasTower(cardID(31), 1), urzasMine(cardID(32), 1), urzasPowerPlant(cardID(33), 1),
	}
	in = copyLand(t, arcaneDenial(), board, 3, 2, 0)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Island" {
		t.Errorf("copied %q, want the Island: the bot has no Power Plant", got)
	}
}

func TestCopyLandReadsTheRows(t *testing.T) {
	forest := manaLand(cardID(10), 0, "Forest", "Basic Land — Forest", "{G}")
	wastes := manaLand(cardID(11), 1, "Wastes", "Basic Land", "{C}")
	passage := manaLand(cardID(12), 1, "Rogue's Passage", "Land", "{C}")
	passage.AbilityRows = []protocol.AbilityRowView{{Kind: "activated", Label: "{4}, {T}: Target creature can't be blocked this turn"}}
	tapped := manaLand(cardID(13), 1, "Tapped Wastes", "Land", "{C}")
	tapped.AbilityRows = []protocol.AbilityRowView{{Kind: "static", Label: "Enters tapped."}, {Kind: "triggered", Label: "1 damage to you"}}
	board := []protocol.CardView{forest, wastes, passage, tapped}
	in := copyLand(t, nil, board, 1, 3, 2)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Rogue's Passage" {
		t.Errorf("copied %q, want the land with a useful ability", got)
	}
	in = copyLand(t, nil, board, 1, 3)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Wastes" {
		t.Errorf("copied %q: a drawback row is not worth having", got)
	}
}

// A bounce land takes a land drop back, so its second mana is not a gain.
func TestCopyLandDoesNotCountABounceLandsSecondMana(t *testing.T) {
	growth := manaLand(cardID(11), 1, "Azorius Chancery", "Land", "{W}{U}")
	growth.Purpose = &protocol.PurposeView{LandEntry: "tapped", ReturnsLandOnEntry: true}
	tomb := manaLand(cardID(12), 1, "Ancient Tomb", "Land", "{C}{C}")
	in := copyLand(t, nil, []protocol.CardView{growth, tomb}, 0, 1)
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Ancient Tomb" {
		t.Errorf("copied %q, want the two mana that cost no land drop", got)
	}
}

// A prompt that also offers other permanents keeps copyTargetValue's one
// scale.
func TestACopyOfAnyPermanentKeepsItsPrice(t *testing.T) {
	board := []protocol.CardView{
		manaLand(cardID(10), 1, "Ancient Tomb", "Land", "{C}{C}{C}"),
		creature(cardID(11), 1, "Grizzly Bears", 2, 2),
	}
	in := copyLand(t, nil, board, 0, 1)
	want := chose(t, in, decide(t, copyLandFlat(), in))
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != want {
		t.Errorf("copied %q, want %q as before", got, want)
	}
}

// fiveColourCopyLand is seed 19711100's seq-672 window (#10419) cut down:
// a hand that needs {R}, {U}{U} and {W}{W} over four red and three blue
// sources, and four of an opponent's lands on offer that each tap for
// all five colours, so every one sums five different fractions: 1, 1/4,
// 1/5 and two 0.1s.
func fiveColourCopyLand(t *testing.T) aiseat.Input {
	t.Helper()
	hand := []protocol.CardView{
		spell(cardID(1), 0, "Lightning Bolt", "{R}"),
		spell(cardID(2), 0, "Counterspell", "{U}{U}"),
		spell(cardID(3), 0, "Wrath of God", "{2}{W}{W}"),
	}
	var board []protocol.CardView
	for i := 0; i < 4; i++ {
		board = append(board, manaLand(cardID(10+i), 0, "Mountain", "Basic Land — Mountain", "{R}"))
	}
	for i := 0; i < 3; i++ {
		board = append(board, manaLand(cardID(20+i), 0, "Island", "Basic Land — Island", "{U}"))
	}
	board = append(board,
		manaLand(cardID(30), 1, "Plains", "Basic Land — Plains", "{W|U|B|R|G}"),
		manaLand(cardID(31), 1, "Brushland", "Land", "{W|U|B|R|G}"),
		manaLand(cardID(32), 1, "Plains", "Basic Land — Plains", "{W|U|B|R|G}"),
		manaLand(cardID(33), 1, "Forest", "Basic Land — Forest", "{W|U|B|R|G}"),
	)
	return copyLand(t, hand, board, 7, 8, 9, 10, 0, 4)
}

// TestCopyLandPricesTiedLandsTheSameEveryTime pins #10419: lands whose
// colour fits tie, and two identical lands, get one price however Go
// ranges over their colours, so the first one offered is copied on every
// run. Before the fix the five fractions summed in map order, to 0.495 or
// 0.49499999999999994, and the copy changed from run to run.
func TestCopyLandPricesTiedLandsTheSameEveryTime(t *testing.T) {
	in := fiveColourCopyLand(t)
	for i := 0; i < 200; i++ {
		ranked := heuristic.New().Rank(context.Background(), in)
		vals := map[int]float64{}
		for _, c := range ranked {
			vals[c.Index] = c.Value
		}
		for j := 1; j < 4; j++ {
			if vals[j] != vals[0] {
				t.Fatalf("call %d: option %d priced %v, option 0 %v: tied lands must price the same", i, j, vals[j], vals[0])
			}
		}
		if got := decide(t, heuristic.New(), in); got.Index != 0 {
			t.Fatalf("call %d: copied option %d (%s), want the first offered Plains", i, got.Index, chose(t, in, got))
		}
	}
}
