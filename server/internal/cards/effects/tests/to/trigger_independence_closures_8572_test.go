package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closures_8572_test.go — #8572 (the data116
// audit): Beast-Kin Ranger's "+1/+0 until end of turn" and Tataru Taru's
// "create a tapped Treasure token" were closures with no footprint, so a
// batch beside either asked "The game can't yet compare X's trigger"
// (11600801 t10 and t13; 11600703 t9). Each is now a Do step that
// declares its footprint.

func TestTheTwo8572RowsDeclareAFootprint(t *testing.T) {
	for _, c := range []struct {
		name string
		row  int
		want game.FootprintKind
	}{
		{"Beast-Kin Ranger", 0, game.FootprintPumpSource},
		{"Tataru Taru", 1, game.FootprintCreateToken},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) <= c.row || len(rows[c.row].Footprint) != 1 || rows[c.row].Footprint[0].Kind != c.want {
			t.Errorf("%s: %d rows, want row %d to declare one %q", c.name, len(rows), c.row, c.want)
		}
	}
}

// Beast-Kin Ranger beside Soul Warden as a creature enters: the pump is
// the Ranger's own, the life mine. No prompt.
func TestBeastKinRangerBesideSoulWardenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	ranger := effectstest.PushCatalogPermanent(g, me.ID, "Beast-Kin Ranger", "Creature — Elf Ranger", effectstest.OracleByName("Beast-Kin Ranger"), false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	life, power := me.Life, t8487Power(t, g, ranger)
	effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle, nil)
	if ch := t8341Settle(t, g); ch != nil {
		t.Fatalf("a creature entering under Beast-Kin Ranger and Soul Warden asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+1 {
		t.Errorf("life %d → %d, want Soul Warden's 1", life, me.Life)
	}
	if got := t8487Power(t, g, ranger); got != power+1 {
		t.Errorf("the Ranger's power %d → %d, want +1", power, got)
	}
}

// t8572OpponentDraws has the next seat draw a card on my turn, with
// Tataru Taru and Scrawling Crawler under me, and returns the first order
// prompt with the stack settled.
func t8572OpponentDraws(t *testing.T, oppLife int) (*game.Game, *game.Player, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	pushUpkeepCard(t, g, me, "Tataru Taru", "Legendary Creature — Dwarf Advisor")
	pushUpkeepCard(t, g, me, "Scrawling Crawler", "Artifact Creature — Phyrexian Construct")
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	opp.Life = oppLife
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(opp.ID, 1); err != nil {
			t.Fatalf("draw: %v", err)
		}
	})
	return g, me, opp, t8341Settle(t, g)
}

// The issue's batch (11600703 t9): an inert tapped Treasure beside the
// drawer's life loss. No prompt.
func TestTataruTaruBesideScrawlingCrawlerDoesNotAsk(t *testing.T) {
	g, me, opp, first := t8572OpponentDraws(t, 20)
	if first != nil {
		t.Fatalf("Tataru Taru beside Scrawling Crawler asked: %q", first.TriggerOrderWhy)
	}
	if opp.Life != 19 {
		t.Errorf("the drawer's life %d, want 19", opp.Life)
	}
	var tapped int
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Treasure" && c.Controller == me.ID && c.Tapped {
			tapped++
		}
	}
	if tapped != 1 {
		t.Errorf("%d tapped Treasures, want Tataru Taru's one", tapped)
	}
}
