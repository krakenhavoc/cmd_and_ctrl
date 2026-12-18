package heuristic_test

import (
	"context"
	"fmt"
	"math"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// #6593: a draw whose amount is X, a count or a pile split is priced by
// the cards it puts into the hand on this board, not by its mana value.

func pullFromTomorrow(id string) protocol.CardView {
	c := sorcery(id, 0, "Pull from Tomorrow", "{X}{U}{U}",
		&protocol.PurposeView{DrawsIsX: true, Discards: 1, Answers: &[]string{"value"}})
	c.TypeLine = "Instant"
	return c
}

func shamanicRevelation(id string) protocol.CardView {
	return sorcery(id, 0, "Shamanic Revelation", "{3}{G}{G}",
		&protocol.PurposeView{DrawsCounted: "creatures", Answers: &[]string{"value"}})
}

func factOrFiction(id string) protocol.CardView {
	c := sorcery(id, 0, "Fact or Fiction", "{3}{U}", &protocol.PurposeView{PileSplit: 5, Answers: &[]string{"value"}})
	c.TypeLine = "Instant"
	return c
}

// drawRank prices casting c (at X=x when x >= 0) in seat 0's main phase,
// with `held` other cards in hand and `bf` on the battlefield.
func drawRank(t *testing.T, cfg heuristic.Config, c protocol.CardView, x, held int, bf ...protocol.CardView) float64 {
	t.Helper()
	bf = append([]protocol.CardView(nil), bf...)
	for i := range 8 {
		bf = append(bf, land(cardID(40+i), 0))
	}
	hand := []protocol.CardView{c}
	for i := range held {
		hand = append(hand, spell(cardID(70+i), 0, fmt.Sprintf("Filler %d", i), "{9}"))
	}
	v := newView([]protocol.PlayerView{newSeat(0, withHand(hand...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(bf...), withTurn(6, 0, "precombat_main"))
	params := map[string]any{"instance_id": c.InstanceID, "from_zone": "hand"}
	if x >= 0 {
		params["x_value"] = x
	}
	m := legal.Move{Type: legal.TypeCastSpell, Player: seatID(0), Kind: legal.KindCast,
		Label: "Cast " + c.Name, Source: uuid.MustParse(c.InstanceID), Params: mustJSON(t, params)}
	for _, r := range heuristic.NewWithConfig(cfg).Rank(context.Background(), input(0, v, passMove(0), m)) {
		if r.Index == 1 {
			return r.Value
		}
	}
	t.Fatal("cast not ranked")
	return 0
}

func TestPullFromTomorrowIsPricedByItsX(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	p := pullFromTomorrow(cardID(1))
	// X=2 and up clear the SpellFloor, so each X is a card.
	x2, x5 := drawRank(t, cfg, p, 2, 1), drawRank(t, cfg, p, 5, 1)
	if d, want := x5-x2, 3*cfg.Weights.Hand; d < want-1e-9 {
		t.Errorf("X=5 is %.2f above X=2, want three cards (%.2f)", d, want)
	}
	off := cfg
	off.PriceCountedDraws = false
	if a, b := drawRank(t, off, p, 1, 1), drawRank(t, off, p, 4, 1); b-a > 3*cfg.SpellPerMana+1e-9 {
		t.Errorf("PriceCountedDraws off: X moves the price by more than the proxy (%.2f -> %.2f)", a, b)
	}
}

func TestShamanicRevelationIsPricedByTheCreatures(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	s := shamanicRevelation(cardID(1))
	none := drawRank(t, cfg, s, -1, 1)
	var bodies []protocol.CardView
	for i := range 5 {
		bodies = append(bodies, creature(cardID(20+i), 0, fmt.Sprintf("Elf %d", i), 1, 1))
	}
	two := drawRank(t, cfg, s, -1, 1, bodies[:2]...)
	five := drawRank(t, cfg, s, -1, 1, bodies...)
	if none >= five {
		t.Errorf("Shamanic Revelation with no creatures %.2f, with five %.2f — want it worth more with five", none, five)
	}
	// An opponent's creatures draw nothing.
	theirs := append([]protocol.CardView(nil), bodies...)
	for i := range theirs {
		theirs[i].Controller = seatID(1).String()
	}
	if got := drawRank(t, cfg, s, -1, 1, theirs...); got != none {
		t.Errorf("an opponent's creatures move the price %.2f -> %.2f", none, got)
	}
	// Two creatures and up clear the SpellFloor, so each is a card.
	if want := 3 * cfg.Weights.Hand; five-two < want-1e-9 {
		t.Errorf("three more creatures add %.2f, want three cards (%.2f)", five-two, want)
	}
}

func TestReturnOfTheWildspeakerCountsTheGreatestNonHumanPower(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	w := sorcery(cardID(1), 0, "Return of the Wildspeaker", "{4}{G}",
		&protocol.PurposeView{DrawsCounted: "greatest_power_non_human", Answers: &[]string{"value"}})
	beast := creature(cardID(20), 0, "Beast", 4, 4)
	human := creature(cardID(21), 0, "Knight", 6, 6)
	human.TypeLine = "Creature — Human Knight"
	withBeast := drawRank(t, cfg, w, -1, 1, beast)
	both := drawRank(t, cfg, w, -1, 1, beast, human)
	if both != withBeast {
		t.Errorf("a 6-power Human moves the price %.2f -> %.2f; it is not counted", withBeast, both)
	}
	if none := drawRank(t, cfg, w, -1, 1, human); none >= withBeast {
		t.Errorf("only a Human: %.2f, a 4-power Beast: %.2f — want the Beast worth more", none, withBeast)
	}
	bear := creature(cardID(22), 0, "Bear", 2, 2)
	if d, want := withBeast-drawRank(t, cfg, w, -1, 1, bear), 2*cfg.Weights.Hand; d < want-1e-9 {
		t.Errorf("power 4 is %.2f above power 2, want two cards (%.2f)", d, want)
	}
}

// Fact or Fiction keeps the pile worth more of its five, so it is priced
// at half of them, 2.5 cards (Config.PricePileHalf); off, at two, the
// same as a Divination of its cost.
func TestFactOrFictionIsPricedAsHalfItsCards(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	fof := drawRank(t, cfg, factOrFiction(cardID(1)), -1, 1)
	two := drawRank(t, cfg, sorcery(cardID(1), 0, "Divination", "{3}{U}", &protocol.PurposeView{Draws: 2}), -1, 1)
	if d, want := fof-two, 0.5*cfg.Weights.Hand; math.Abs(d-want) > 1e-9 {
		t.Errorf("Fact or Fiction %.2f, a two-card draw %.2f: want half a card (%.2f) more", fof, two, want)
	}
	off := cfg
	off.PricePileHalf = false
	if fof, two := drawRank(t, off, factOrFiction(cardID(1)), -1, 1),
		drawRank(t, off, sorcery(cardID(1), 0, "Divination", "{3}{U}", &protocol.PurposeView{Draws: 2}), -1, 1); fof != two {
		t.Errorf("PricePileHalf off: Fact or Fiction %.2f, a two-card draw %.2f, want the same", fof, two)
	}
}

// A card past the hand the bot can keep through cleanup is a quarter of
// one: Pull from Tomorrow for five with a full grip is worth far less
// than with an empty one.
func TestDrawsPastTheHandSizeAreWorthAQuarter(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	p := pullFromTomorrow(cardID(1))
	empty, full := drawRank(t, cfg, p, 5, 0), drawRank(t, cfg, p, 5, 7)
	// Empty: room 7+1, all five kept. Full: room 7-7+1 = 1, four at a quarter.
	if d, want := empty-full, 4*0.75*cfg.Weights.Hand; d < want-1e-9 {
		t.Errorf("five cards into a full hand are %.2f below an empty one, want %.2f", d, want)
	}
	off := cfg
	off.PriceDrawRoom = false
	if a, b := drawRank(t, off, p, 5, 0), drawRank(t, off, p, 5, 7); a != b {
		t.Errorf("PriceDrawRoom off: the hand size moves the price %.2f -> %.2f", a, b)
	}
}

func TestCountedDrawSwitchesAreOnOnlyInDefaultConfig(t *testing.T) {
	if d := heuristic.DefaultConfig(); !d.PriceCountedDraws || !d.PriceDrawRoom {
		t.Error("DefaultConfig does not price counted draws and the draw room; want both on")
	}
	if b := heuristic.BaselineConfig(); b.PriceCountedDraws || b.PriceDrawRoom {
		t.Error("BaselineConfig prices counted draws or the draw room; want both off")
	}
}

// #6790: Garruk, Primal Hunter's −3 counts every creature's power, a
// Human's too.
func TestGreatestPowerCountsEveryCreature(t *testing.T) {
	cfg := heuristic.DefaultConfig()
	w := sorcery(cardID(1), 0, "Garruk's draw", "{4}{G}",
		&protocol.PurposeView{DrawsCounted: "greatest_power", Answers: &[]string{"value"}})
	beast := creature(cardID(20), 0, "Beast", 4, 4)
	human := creature(cardID(21), 0, "Knight", 6, 6)
	human.TypeLine = "Creature — Human Knight"
	withBeast := drawRank(t, cfg, w, -1, 1, beast)
	if both := drawRank(t, cfg, w, -1, 1, beast, human); both <= withBeast {
		t.Errorf("a 6-power Human: %.2f, a 4-power Beast alone: %.2f — want the Human counted", both, withBeast)
	}
}
