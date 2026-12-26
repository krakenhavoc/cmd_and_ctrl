package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// alt_win_test.go is #8277's Config.PriceAltWins: removal and counters
// at a card whose declared alternate win (Purpose.WinsGame) holds now or
// is one step away.

func altWinPolicy(on bool) *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.HoldInstantRemoval = false
	c.PriceAltWins = on
	return heuristic.NewWithConfig(c)
}

// felidarTable is bot129's probe (#8277): four seats with 4 cards in
// hand, seat 1 at `life` with Felidar Sovereign (40 or more life wins at
// its upkeep), seat 2 with Serra Angel and seat 3 with Shivan Dragon, and
// the bot holding a Go for the Throat-like removal.
func felidarTable(t *testing.T, life int) aiseat.Input {
	t.Helper()
	felidar := creature(cardID(1), 1, "Felidar Sovereign", 4, 6, keywords("vigilance", "lifelink"))
	felidar.ManaCost, felidar.TypeLine = "{4}{W}{W}", "Creature — Cat Beast"
	felidar.Purpose = &protocol.PurposeView{WinsGame: &protocol.WinConditionView{Kind: "life_at_least", N: 40}}
	angel := creature(cardID(2), 2, "Serra Angel", 4, 4, keywords("flying", "vigilance"))
	angel.ManaCost, angel.TypeLine = "{3}{W}{W}", "Creature — Angel"
	dragon := creature(cardID(3), 3, "Shivan Dragon", 5, 5, keywords("flying"))
	dragon.ManaCost, dragon.TypeLine = "{4}{R}{R}", "Creature — Dragon"
	mine := cardID(20)
	v := newView(
		[]protocol.PlayerView{
			newSeat(0, withHand(myThroat(mine, "remove")), withHandCount(4)),
			newSeat(1, withHandCount(4), withLife(life)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4)),
		},
		withBattlefield(append([]protocol.CardView{felidar, angel, dragon}, manaLands(2, 0, 100)...)...),
		withTurn(7, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, mine, "Throat the Sovereign", cardTarget(felidar.InstanceID)),
		castMove(t, 0, mine, "Throat the Angel", cardTarget(angel.InstanceID)),
		castMove(t, 0, mine, "Throat the Dragon", cardTarget(dragon.InstanceID)))
}

// At 44 life the Sovereign wins at seat 1's next upkeep: the removal goes
// at it, not at the Dragon.
func TestRemovalGoesAtAMetFelidarSovereign(t *testing.T) {
	in := felidarTable(t, 44)
	if got := chose(t, in, decide(t, altWinPolicy(true), in)); got != "Throat the Sovereign" {
		t.Errorf("Felidar Sovereign at 44 life: chose %q, want the Sovereign", got)
	}
	if got := chose(t, in, decide(t, altWinPolicy(false), in)); got != "Throat the Dragon" {
		t.Errorf("switch off chose %q, want the Dragon the issue saw; the test no longer shows the difference", got)
	}
	on := rankValue(t, altWinPolicy(true), in, "Throat the Sovereign")
	near := rankValue(t, altWinPolicy(true), felidarTable(t, 37), "Throat the Sovereign")
	if !(on > near) {
		t.Errorf("met %.2f is not above one step away %.2f", on, near)
	}
}

// One step away (37 life, 3 short with a lifelinker) the Sovereign is
// priced at the lethal floor, beside the Dragon; far from it (30) it is
// the 4/6 it was.
func TestFelidarSovereignByHowNearItsWinIs(t *testing.T) {
	in := felidarTable(t, 37)
	on, off := rankValue(t, altWinPolicy(true), in, "Throat the Sovereign"), rankValue(t, altWinPolicy(false), in, "Throat the Sovereign")
	if on-off < 2 {
		t.Errorf("Felidar Sovereign at 37 life: %.2f on, %.2f off, want it raised to the lethal floor", on, off)
	}
	far := felidarTable(t, 30)
	if got := chose(t, far, decide(t, altWinPolicy(true), far)); got != "Throat the Dragon" {
		t.Errorf("Felidar Sovereign at 30 life: chose %q, want the Dragon", got)
	}
	if on, off := rankValue(t, altWinPolicy(true), far, "Throat the Sovereign"), rankValue(t, altWinPolicy(false), far, "Throat the Sovereign"); on != off {
		t.Errorf("a far win changed the Sovereign's price: %.2f on, %.2f off", on, off)
	}
}

// oracleTable: seat 1 casts Thassa's Oracle with `library` cards left and
// two other blue pips on its battlefield, and the bot holds Counterspell.
func oracleTable(t *testing.T, library int) aiseat.Input {
	t.Helper()
	oracle := creature(cardID(30), 1, "Thassa's Oracle", 1, 3)
	oracle.ManaCost, oracle.TypeLine = "{U}{U}", "Creature — Merfolk Wizard"
	oracle.Purpose = &protocol.PurposeView{WinsGame: &protocol.WinConditionView{Kind: "devotion_covers_library", Color: "U"}}
	pips := enchantment(cardID(31), 1, "Mystic Remora", "{U}")
	pips2 := creature(cardID(32), 1, "Spellseeker", 1, 1)
	pips2.ManaCost = "{2}{U}"
	counter := spell(cardID(2), 0, "Counterspell", "{U}{U}")
	item := protocol.StackItemView{ID: oracle.InstanceID, Kind: "spell", Controller: oracle.Controller, SourceCardID: oracle.InstanceID}
	v := newView(
		[]protocol.PlayerView{newSeat(0, withHand(counter)), newSeat(1, withHandCount(4), withLibraryCount(library)), newSeat(2, withHandCount(4)), newSeat(3, withHandCount(4))},
		withBattlefield(append([]protocol.CardView{pips, pips2}, manaLands(2, 0, 100)...)...),
		withStack(oracle), withStackItems(item),
		withTurn(9, 1, "precombat_main"),
	)
	return input(0, v, passMove(0), castMove(t, 0, counter.InstanceID, "Counter it", cardTarget(oracle.InstanceID)))
}

// Devotion 4 (the Oracle's two, Remora's one, Spellseeker's one) covers a
// library of 3: the Oracle wins as it enters, and the counter is spent.
// Without the read it is a 1/3 for two.
func TestCounterspellAnswersThassasOracleOnASmallLibrary(t *testing.T) {
	in := oracleTable(t, 3)
	if got := chose(t, in, decide(t, altWinPolicy(true), in)); got != "Counter it" {
		t.Errorf("Thassa's Oracle on a library of 3: chose %q, want the counter", got)
	}
	if got := chose(t, in, decide(t, altWinPolicy(false), in)); got != "Pass priority" {
		t.Errorf("switch off chose %q; the test no longer shows the difference", got)
	}
	// On a library of 40 it is the 1/3 it was.
	big := oracleTable(t, 40)
	if on, off := rankValue(t, altWinPolicy(true), big, "Counter it"), rankValue(t, altWinPolicy(false), big, "Counter it"); on != off {
		t.Errorf("a far Oracle changed the counter's price: %.2f on, %.2f off", on, off)
	}
}
