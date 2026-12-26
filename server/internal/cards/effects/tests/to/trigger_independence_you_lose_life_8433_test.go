package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_you_lose_life_8433_test.go — #8433: the step
// "you lose N life" (effects.YouLoseLife) was a closure, so every row
// that used it declared no footprint and every batch it was in asked for
// an order. It is now the GainLife primitive with a negative amount, which
// declares game.FootprintLoseLife (Bitterblossom's form, #7779).

const skemfarAvengerOracle = "47c67df1-52f5-459f-b83e-6b971be9b294"

func TestYouLoseLifeRowsDeclareTheirFootprint(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         []game.FootprintStep
	}{
		{"Skemfar Avenger", skemfarAvengerOracle, []game.FootprintStep{{Kind: game.FootprintDraw, N: 1}, {Kind: game.FootprintLoseLife, N: 1}}},
		{"Phyrexian Gargantua", effectstest.OracleByName("Phyrexian Gargantua"), []game.FootprintStep{{Kind: game.FootprintDraw, N: 2}, {Kind: game.FootprintLoseLife, N: 2}}},
		{"Necrogen Scudder", effectstest.OracleByName("Necrogen Scudder"), []game.FootprintStep{{Kind: game.FootprintLoseLife, N: 3}}},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) != 1 {
			t.Fatalf("%s: %d triggered rows, want 1", c.name, len(rows))
		}
		fp := rows[0].Footprint
		if len(fp) != len(c.want) {
			t.Fatalf("%s: footprint %+v, want %+v", c.name, fp, c.want)
		}
		for i, w := range c.want {
			if fp[i].Kind != w.Kind || fp[i].N != w.N {
				t.Errorf("%s: step %d is %+v, want %+v", c.name, i, fp[i], w)
			}
		}
	}
}

// skemfarBoard is the audit's board: Skemfar Avenger, a nontoken Elf and
// Blood Artist. A Wrath of God kills all three; the Avenger sees the Elf
// die as it leaves too (CR 603.10a) and Blood Artist sees all three.
func skemfarBoard(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Skemfar Avenger", "Creature — Elf Berserker", skemfarAvengerOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Elvish Mystic", "Creature — Elf Druid", "", false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.ToMain(t, g)
	return g, me, opp
}

// Three drains and one draw-and-lose: the same game in every order, at a
// life total the batch's loss can't bring to 0.
func TestAWipeOverSkemfarAvengerBesideBloodArtistDoesNotAsk(t *testing.T) {
	g, me, opp := skemfarBoard(t)
	life, oppLife, hand := me.Life, opp.Life, len(me.Hand.Cards)
	if ch := wrath(t, g); ch != nil {
		t.Fatalf("a wipe over Skemfar Avenger beside Blood Artist asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+2 || opp.Life != oppLife-3 {
		t.Errorf("life %d → %d and %d → %d, want +2 (three drains, one loss) and -3", life, me.Life, oppLife, opp.Life)
	}
	if got := len(me.Hand.Cards); got != hand+1 {
		t.Errorf("hand %d → %d, want one card drawn", hand, got)
	}
}

// At 1 life the Avenger's loss could end the game for its controller
// between two resolutions (CR 704.5a), so where it goes in the batch
// shows: the prompt stays.
func TestAWipeOverSkemfarAvengerAtOneLifeStillAsks(t *testing.T) {
	g, me, _ := skemfarBoard(t)
	me.Life = 1
	ch := wrath(t, g)
	if ch == nil {
		t.Fatal("a wipe over Skemfar Avenger at 1 life did not ask")
	}
	if ch.Chooser != me.ID {
		t.Errorf("the prompt went to %s, want the Avenger's controller", ch.Chooser)
	}
}
