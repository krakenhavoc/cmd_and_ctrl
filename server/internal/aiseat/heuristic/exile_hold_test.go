package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_hold_test.go is #10351: bot386's seed 38610401, round 8, seq
// 1417, cut down. The bot's own precombat main, three lands open, an
// opponent's 6/6 flyer, and Mortify (standing in for Gonti's Putrefy) the
// bot may cast with any mana while it stays exiled. A cheap enchantment
// (Phyrexian Arena at the table) is on offer for the same mana. With the
// removal in hand the bot keeps its mana open; from exile it must too.
func exileHoldTable(t *testing.T, fromExile bool) aiseat.Input {
	t.Helper()
	return exileHoldTableOn(t, fromExile, manaLandsAnyColour(3), "{1}{W}{B}")
}

// exileHoldTableOn is exileHoldTable on the given lands, the enchantment
// at the given cost.
func exileHoldTableOn(t *testing.T, fromExile bool, lands []protocol.CardView, arenaCost string) aiseat.Input {
	t.Helper()
	dragon := creature(cardID(1), 1, "Dragon", 6, 6, func(c *protocol.CardView) { c.Abilities = []string{"flying"} })
	mortify := myMortify(cardID(20))
	arena := spell(cardID(21), 0, "Arena", arenaCost)
	arena.TypeLine = "Enchantment"
	opts := []viewOpt{withBattlefield(append([]protocol.CardView{dragon}, lands...)...), withTurn(9, 0, "precombat_main")}
	hand := []protocol.CardView{arena}
	if fromExile {
		mortify.Owner = seatID(1).String()
		mortify.ExilePlay = &protocol.ExilePlayView{Player: seatID(0).String(), AnyColor: true, Until: "while_exiled"}
		opts = append(opts, withExile(mortify))
	} else {
		hand = append(hand, mortify)
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1, withHandCount(5)), newSeat(2, withHandCount(5))}, opts...)
	cast := castMove(t, 0, mortify.InstanceID, "Cast Mortify targeting Dragon", cardTarget(dragon.InstanceID))
	if fromExile {
		cast.Params = mustJSON(t, map[string]any{"instance_id": mortify.InstanceID, "from_zone": "exile",
			"targets": []map[string]string{cardTarget(dragon.InstanceID)}, "auto_tap": true, "strict": true})
	}
	return input(0, v, passMove(0), cast, castMove(t, 0, arena.InstanceID, "Cast Arena"))
}

func TestHeldRemovalCastableFromExileKeepsItsMana(t *testing.T) {
	hand := exileHoldTable(t, false)
	d := decide(t, heuristic.New(), hand)
	t.Logf("in hand: chose %q (%s)", chose(t, hand, d), d.Reason)
	if got := chose(t, hand, d); got == "Cast Arena" {
		t.Fatalf("with Mortify in hand the bot cast the Arena (%s): the table shows nothing", d.Reason)
	}
	ex := exileHoldTable(t, true)
	d = decide(t, heuristic.New(), ex)
	t.Logf("from exile: chose %q (%s)", chose(t, ex, d), d.Reason)
	if got := chose(t, ex, d); got == "Cast Arena" {
		t.Errorf("from exile: chose %q (%s), want the mana kept for Mortify", got, d.Reason)
	}
	off := heuristic.DefaultConfig()
	off.HoldLastingExileCasts = false
	d = decide(t, heuristic.NewWithConfig(off), ex)
	t.Logf("switch off: chose %q (%s)", chose(t, ex, d), d.Reason)
	if got := chose(t, ex, d); got != "Cast Arena" {
		t.Errorf("switch off: chose %q; the test no longer shows #10351", got)
	}
}

// A grant that ends this turn is no hold: the card must be cast now or
// lost (#8253), so this switch leaves it alone.
func TestRemovalCastableFromExileOnlyThisTurnIsNoHold(t *testing.T) {
	ex := exileHoldTable(t, true)
	for i := range ex.View.Exile.Cards {
		ex.View.Exile.Cards[i].ExilePlay.Until = "end_of_turn"
	}
	on := decide(t, heuristic.New(), ex)
	off := heuristic.DefaultConfig()
	off.HoldLastingExileCasts = false
	if a, b := chose(t, ex, on), chose(t, ex, decide(t, heuristic.NewWithConfig(off), ex)); a != b {
		t.Errorf("an end-of-turn grant: chose %q with the switch, %q without; it should not change", a, b)
	}
}

// Gonti's grant lets mana of any type pay: on three Mountains Mortify's
// {1}{W}{B} is still three mana to keep open. Without the grant's any
// mana the Mountains cannot pay it, so nothing is held.
func TestAnyManaExileHoldIsPaidByAnyLand(t *testing.T) {
	ex := exileHoldTableOn(t, true, manaLands(3, 0, 100), "{2}{R}")
	d := decide(t, heuristic.New(), ex)
	t.Logf("any mana: chose %q (%s)", chose(t, ex, d), d.Reason)
	if got := chose(t, ex, d); got == "Cast Arena" {
		t.Errorf("any mana: chose %q (%s), want the mana kept for Mortify", got, d.Reason)
	}
	ex.View.Exile.Cards[0].ExilePlay.AnyColor = false
	if got := chose(t, ex, decide(t, heuristic.New(), ex)); got != "Cast Arena" {
		t.Errorf("coloured mana only: chose %q; three Mountains cannot pay Mortify", got)
	}
}
