package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_punisher_lethal_test.go is #7633's Config.PriceLethalDrawPunisher.

func drawPunisherFlat() *heuristic.Policy {
	c := heuristic.DefaultConfig()
	c.PriceLethalDrawPunisher = false
	return heuristic.NewWithConfig(c)
}

// crawler is Scrawling Crawler's shape: a 3/2 that makes an opponent of its
// controller lose 1 life for each card they draw.
func crawler(id string, controller int) protocol.CardView {
	c := creature(id, controller, "Crawler", 3, 2)
	c.AbilityRows = []protocol.AbilityRowView{{Kind: "triggered", Label: "That player loses 1 life",
		Purpose: &protocol.PurposeView{Fires: "opponent_draw", DrawerLosesLife: 1}}}
	return c
}

// crawlerTable is the bot at `life` with one removal spell, facing the
// punisher c and a 6/6 trampler, on turn `turn` with `lib` cards left.
func crawlerTable(t *testing.T, life, turn, lib int, removal, c protocol.CardView) aiseat.Input {
	t.Helper()
	wurm := creature(cardID(2), 1, "Wurm", 6, 6, keywords("trample"))
	v := newView(
		[]protocol.PlayerView{newSeat(0, withLife(life), withLibraryCount(lib), withHand(removal)),
			newSeat(1, withHandCount(3)), newSeat(2, withHandCount(3))},
		withBattlefield(append([]protocol.CardView{c, wurm}, manaLands(3, 0, 100)...)...),
		withTurn(turn, 0, "precombat_main"),
	)
	return input(0, v, passMove(0),
		castMove(t, 0, removal.InstanceID, "Murder the Crawler", cardTarget(c.InstanceID)),
		castMove(t, 0, removal.InstanceID, "Murder the Wurm", cardTarget(wurm.InstanceID)))
}

// At 4 life, losing four cards a turn to the table, the Crawler kills the bot
// before it acts again and the Wurm does not. With the switch off the Wurm
// goes, and so it does with the switch on at 30 life, or with one card a turn.
func TestRemovalTakesADrawPunisherThatKillsNextTurn(t *testing.T) {
	murder := mySorceryRemoval(cardID(20))
	// pick decides turn 9 after a turn 8 that saw `drawn` more cards in the
	// library, which is how the policy learns the table's draws.
	pick := func(p *heuristic.Policy, life, drawn int) string {
		decide(t, p, crawlerTable(t, 30, 8, 40+drawn, murder, crawler(cardID(1), 1)))
		in := crawlerTable(t, life, 9, 40, murder, crawler(cardID(1), 1))
		return chose(t, in, decide(t, p, in))
	}
	if got := pick(heuristic.New(), 4, 4); got != "Murder the Crawler" {
		t.Errorf("at 4 life and four cards a turn the heuristic chose %q, want the Crawler", got)
	}
	if got := pick(drawPunisherFlat(), 4, 4); got != "Murder the Wurm" {
		t.Errorf("with the switch off the heuristic chose %q, want the Wurm: the test shows nothing", got)
	}
	if got := pick(heuristic.New(), 30, 4); got != "Murder the Wurm" {
		t.Errorf("at 30 life the heuristic chose %q, want the Wurm", got)
	}
	if got := pick(heuristic.New(), 4, 1); got != "Murder the Wurm" {
		t.Errorf("at 4 life and one card a turn the heuristic chose %q, want the Wurm", got)
	}
}

// The nearer the draws are to killing the bot, the more the punisher's
// removal is worth. A clock past three turns, a permanent that declares no
// life loss for a draw, and one the bot controls keep the price they had.
func TestDrawPunisherClockPrices(t *testing.T) {
	murder := mySorceryRemoval(cardID(20))
	price := func(p *heuristic.Policy, life int, c protocol.CardView) float64 {
		return rankValue(t, p, crawlerTable(t, life, 9, 40, murder, c), "Murder the Crawler")
	}
	theirs := crawler(cardID(1), 1)
	one, two, flat := price(heuristic.New(), 1, theirs), price(heuristic.New(), 2, theirs), price(drawPunisherFlat(), 2, theirs)
	if !(one > two && two > flat) {
		t.Errorf("priced %.2f one draw from dead and %.2f two, want them falling to %.2f", one, two, flat)
	}
	ping := crawler(cardID(1), 1)
	ping.AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "opponent_draw", Targets: &[]protocol.TargetPurposeView{{Damage: 1}}}
	for _, tc := range []struct {
		name string
		life int
		c    protocol.CardView
	}{
		{"four draws from dead", 4, theirs},
		{"a ping its controller aims", 1, ping},
		{"the bot's own", 1, crawler(cardID(1), 0)},
	} {
		if on, off := price(heuristic.New(), tc.life, tc.c), price(drawPunisherFlat(), tc.life, tc.c); on != off {
			t.Errorf("%s: priced %.2f, want the old %.2f", tc.name, on, off)
		}
	}
}

// Instant removal at it is cast now, not held for an opponent's turn, once
// the next turn's draws kill.
func TestInstantRemovalAtALethalDrawPunisherIsNotHeld(t *testing.T) {
	pick := func(p *heuristic.Policy, life int) string {
		in := crawlerTable(t, life, 9, 40, myMortify(cardID(20)), crawler(cardID(1), 1))
		in.Moves = in.Moves[:2]
		return chose(t, in, decide(t, p, in))
	}
	if got := pick(heuristic.New(), 1); got != "Murder the Crawler" {
		t.Errorf("one draw from dead the heuristic chose %q, want the Crawler", got)
	}
	for name, got := range map[string]string{
		"switch off": pick(drawPunisherFlat(), 1),
		"at 30 life": pick(heuristic.New(), 30),
	} {
		if got == "Murder the Crawler" {
			t.Errorf("%s: the instant was not held", name)
		}
	}
}
