package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7779_test.go — #7779. "You lose N life" had no
// footprint step: Bitterblossom's GainLife{-1} and Phyrexian Arena's
// hand-written body left their rows undescribed, so the two side by side
// asked for an order at every upkeep. The controller's loss is now
// game.FootprintLoseLife, read like the other loss steps.

func pushUpkeepCard(t *testing.T, g *game.Game, owner *game.Player, name, typeLine string) {
	t.Helper()
	o := effectstest.OracleByName(name)
	if o == "" {
		t.Fatalf("no catalog row for %s", name)
	}
	effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, o, false)
}

// toMyNextUpkeep walks round the table to the active seat's next upkeep,
// with its triggers harvested.
func toMyNextUpkeep(t *testing.T, g *game.Game) {
	t.Helper()
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
}

func upkeepOrderPrompt(t *testing.T, g *game.Game) *game.PendingChoice {
	t.Helper()
	for i := 0; i < 4; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			return ch
		}
		if len(g.PendingTriggers) == 0 && len(g.StackMeta) > 0 {
			return nil
		}
		_ = g.PassPriority()
	}
	return effectstest.TriggerOrderPrompt(g)
}

func TestLoseLifeStepsDeclareAFootprint(t *testing.T) {
	for _, c := range []struct {
		name string
		want []game.FootprintStep
	}{
		{"Bitterblossom", []game.FootprintStep{{Kind: game.FootprintLoseLife, N: 1}}},
		{"Phyrexian Arena", []game.FootprintStep{{Kind: game.FootprintDraw, N: 1}, {Kind: game.FootprintLoseLife, N: 1}}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) != 1 {
			t.Fatalf("%s: %d triggered rows, want 1", c.name, len(rows))
		}
		fp := rows[0].Footprint
		if len(fp) < len(c.want) {
			t.Fatalf("%s: footprint %+v, want it to start %+v", c.name, fp, c.want)
		}
		for i, w := range c.want {
			if fp[i].Kind != w.Kind || fp[i].N != w.N {
				t.Errorf("%s: step %d is %+v, want %+v", c.name, i, fp[i], w)
			}
		}
	}
}

// Phyrexian Arena beside Bitterblossom: no prompt, one card drawn, a
// Faerie, and 2 life lost.
func TestArenaBesideBitterblossomDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Phyrexian Arena", "Enchantment")
	pushUpkeepCard(t, g, me, "Bitterblossom", "Kindred Enchantment — Faerie")
	toMyNextUpkeep(t, g)
	life, hand := me.Life, me.Hand.Size()

	if ch := upkeepOrderPrompt(t, g); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if me.Life != life-2 {
		t.Errorf("life %d, want %d", me.Life, life-2)
	}
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d", me.Hand.Size(), hand+1)
	}
	if got := effectstest.CountOnBattlefield(g, "Faerie Rogue", me.ID); got != 1 {
		t.Errorf("%d Faeries, want 1", got)
	}
}

// At 1 life a gain and a loss don't commute: Bitterblossom first ends the
// game for its controller before Fountain of Renewal's life (CR 704.5a).
// At 20 they do.
func TestBitterblossomBesideAnUpkeepGainAsksOnlyAtLowLife(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		life int
		ask  bool
	}{{1, true}, {20, false}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		pushUpkeepCard(t, g, me, "Bitterblossom", "Kindred Enchantment — Faerie")
		pushUpkeepCard(t, g, me, "Fountain of Renewal", "Artifact")
		me.Life = c.life
		toMyNextUpkeep(t, g)
		ch := upkeepOrderPrompt(t, g)
		if (ch != nil) != c.ask {
			t.Errorf("at %d life: prompt %v, want %v", c.life, ch != nil, c.ask)
		}
		if ch != nil && ch.TriggerOrderWhy == "" {
			t.Errorf("at %d life: the prompt gives no reason", c.life)
		}
	}
}

// Dark Confidant's loss is the revealed card's mana value, so which card
// it reveals, and so the order against Arena's draw, matters: it asks.
func TestArenaBesideDarkConfidantStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Phyrexian Arena", "Enchantment")
	pushUpkeepCard(t, g, me, "Dark Confidant", "Creature — Human Wizard")
	toMyNextUpkeep(t, g)
	if upkeepOrderPrompt(t, g) == nil {
		t.Fatal("no trigger-order prompt for Arena beside Dark Confidant")
	}
}
