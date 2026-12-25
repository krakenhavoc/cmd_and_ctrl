package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_closure_rows_8160_test.go — #8160: three rows did
// what a declared primitive does through a closure, so they declared no
// footprint and every batch they were in asked (trig52 audit: Sazh's
// Chocobo in 94 prompts, seed 5201001; Bitterbloom Bearer in 6, seed
// 5202008). They are now a Do of the primitive in the same slot.

func TestClosureRows8160DeclareTheirFootprint(t *testing.T) {
	for _, c := range []struct {
		name string
		want []game.FootprintStep
	}{
		{"Sazh's Chocobo", []game.FootprintStep{{Kind: game.FootprintCounterOnSource, N: 1, Counter: "+1/+1"}}},
		{"Bitterbloom Bearer", []game.FootprintStep{{Kind: game.FootprintLoseLife, N: 1}}},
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
			if fp[i].Kind != w.Kind || fp[i].N != w.N || fp[i].Counter != w.Counter {
				t.Errorf("%s: step %d is %+v, want %+v", c.name, i, fp[i], w)
			}
		}
	}
	gimli := game.CatalogTriggers(effectstest.OracleByName("Gimli of the Glittering Caves"))
	if len(gimli) != 2 || len(gimli[0].Footprint) != 1 || gimli[0].Footprint[0].Kind != game.FootprintCounterOnSource {
		t.Errorf("Gimli's counter row declares %+v, want one counter-on-source step", gimli)
	}
}

// Bitterbloom Bearer beside Phyrexian Arena on your upkeep, as
// Bitterblossom beside it (#7779): no prompt, a card, a Faerie, 2 life.
func TestBitterbloomBearerBesideArenaDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushUpkeepCard(t, g, me, "Phyrexian Arena", "Enchantment")
	pushUpkeepCard(t, g, me, "Bitterbloom Bearer", "Creature — Faerie Rogue")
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
	if got := effectstest.CountOnBattlefield(g, "Faerie", me.ID); got != 1 {
		t.Errorf("%d Faeries, want 1", got)
	}
}

// Sazh's Chocobo beside Tatyova and Tireless Provisioner on one land: a
// counter on itself, a draw and a gain, and a Treasure. No prompt, and the
// counter lands.
func TestSazhsChocoboBesideTatyovaDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	landfallBoard(t, g, me)
	sazh := effectstest.PushCatalogPermanent(g, me.ID, "Sazh's Chocobo", "Creature — Bird", effectstest.OracleByName("Sazh's Chocobo"), false)
	effectstest.ToMain(t, g)
	effectstest.B34LandEntersByEffect(t, g, me, "Forest", "Basic Land — Forest")
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	if before, _ := settleLandfall(t, g, me, uuid.Nil); before != 0 {
		t.Fatalf("%d order prompts, want none", before)
	}
	if c := effectstest.FindBattlefieldCardForTest(g, sazh); c == nil || c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("Sazh's Chocobo has %v, want one +1/+1 counter", c)
	}
}
