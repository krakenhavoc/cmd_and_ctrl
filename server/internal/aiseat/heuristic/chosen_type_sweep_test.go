package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// chosen_type_sweep_test.go is Config.ChosenTypeSweepPricesPick
// (chosen_type_sweep.go, #9123, bot254): seed 25400501's round 11. At 17
// life the bot held Kindred Dominance beside Yuriko (a Ninja, its
// commander) and a Beast token, against three opposing commanders and
// their tokens. The Dominance was priced at half of every creature
// (+3.59), so Fallen Shinobi (+5.46) was cast instead, though naming
// Ninja keeps Yuriko and destroys every opposing creature.

// kindredDominanceCast is the issue's window; gontiType, when set, is the
// type line of the opposing Gonti, and ownBeast keeps the bot's Beast token.
func kindredDominanceCast(t *testing.T, gontiType string, ownBeast bool) (aiseat.Input, int, int) {
	t.Helper()
	typed := func(cost, typeLine string) cardOpt {
		return func(c *protocol.CardView) { c.ManaCost, c.TypeLine = cost, typeLine }
	}
	wipe := sorcery(cardID(1), 0, "Kindred Dominance", "{5}{B}{B}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy", Partial: true, SparesChosenType: true}})
	shinobi := creature(cardID(2), 0, "Fallen Shinobi", 5, 4, typed("{3}{U}{B}", "Creature — Zombie Ninja"))
	if gontiType == "" {
		gontiType = "Legendary Creature — Aetherborn Rogue"
	}
	bf := []protocol.CardView{
		creature(cardID(10), 0, "Yuriko, the Tiger's Shadow", 1, 3, typed("{1}{U}{B}", "Legendary Creature — Human Ninja"), commander()),
		creature(cardID(11), 0, "Beast", 3, 3, typed("", "Token Creature — Beast"), func(c *protocol.CardView) { c.IsToken = true }),
		creature(cardID(20), 1, "Dragonlord Ojutai", 5, 4, typed("{3}{W}{U}", "Legendary Creature — Elder Dragon"), commander(), keywords("flying")),
		creature(cardID(21), 1, "Archivist of Oghma", 2, 2, typed("{1}{W}", "Creature — Halfling Cleric")),
		creature(cardID(22), 2, "Gonti, Canny Acquisitor", 5, 5, typed("{2}{U}{B}", gontiType), commander()),
		creature(cardID(23), 2, "Elephant", 3, 3, typed("", "Token Creature — Elephant"), func(c *protocol.CardView) { c.IsToken = true }),
		creature(cardID(24), 3, "Trostani, Selesnya's Voice", 2, 5, typed("{3}{G}{W}", "Legendary Creature — Dryad"), commander()),
		creature(cardID(25), 3, "Beast", 3, 3, typed("", "Token Creature — Beast"), func(c *protocol.CardView) { c.IsToken = true }),
	}
	if !ownBeast {
		bf = append(bf[:1], bf[2:]...)
	}
	bf = append(bf, ownIslands(100, 8)...)
	v := newView([]protocol.PlayerView{
		newSeat(0, withLife(17), withHand(wipe, shinobi)),
		newSeat(1, withLife(18), withHandCount(0)),
		newSeat(2, withLife(31), withHandCount(5)),
		newSeat(3, withLife(33), withHandCount(0)),
	}, withBattlefield(bf...), withTurn(41, 0, "precombat_main"))
	in := input(0, v, passMove(0),
		castMove(t, 0, cardID(1), "Cast Kindred Dominance"),
		castMove(t, 0, cardID(2), "Cast Fallen Shinobi"))
	return in, 1, 2
}

func TestKindredDominanceIsPricedAtTheTypeItNames(t *testing.T) {
	in, wipe, body := kindredDominanceCast(t, "", true)
	off := heuristic.DefaultConfig()
	off.ChosenTypeSweepPricesPick = false
	before := rankAll(off, in)
	if before[wipe] >= before[body] {
		t.Fatalf("switch off: Dominance %+.2f, Shinobi %+.2f; the test no longer shows the difference", before[wipe], before[body])
	}
	after := rankAll(heuristic.DefaultConfig(), in)
	if after[wipe] <= after[body] {
		t.Errorf("Dominance %+.2f is not above Shinobi %+.2f; naming Ninja keeps Yuriko and destroys three commanders", after[wipe], after[body])
	}
	if got := chose(t, in, decide(t, heuristic.New(), in)); got != "Cast Kindred Dominance" {
		t.Errorf("chose %q, want the Dominance", got)
	}
}

// The named type spares an opponent's creatures of it too. With Gonti a
// Human Ninja as well, every type that keeps Yuriko keeps Gonti, so the
// Dominance is worth less than when Gonti shares none of them. (The
// bot's Beast token is left out, so Yuriko's are the only types to name.)
func TestKindredDominanceSparesTheOpponentsOfTheNamedType(t *testing.T) {
	clean, wipe, _ := kindredDominanceCast(t, "", false)
	shared, _, _ := kindredDominanceCast(t, "Legendary Creature — Human Ninja", false)
	cfg := heuristic.DefaultConfig()
	a, b := rankAll(cfg, clean)[wipe], rankAll(cfg, shared)[wipe]
	if b >= a {
		t.Errorf("Dominance with Gonti of Yuriko's types %+.2f is not below the one that spares no opposing creature %+.2f", b, a)
	}
}
