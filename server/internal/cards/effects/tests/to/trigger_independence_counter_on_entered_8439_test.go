package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_counter_on_entered_8439_test.go — #8439, ADR
// 0018's fifty-third amendment: "put a +1/+1 counter on the creature that
// entered" declares its footprint (game.FootprintCounterOnSubject), so
// Good-Fortune Unicorn and The Great Henge beside Soul Warden don't ask
// for an order, and a batch beside a counter watcher still does.

const (
	goodFortuneUnicornOracle = "1e0cdff3-3ec5-41fc-8053-f072bae156b3"
	theGreatHengeOracle      = "78427103-9543-41fb-b6d4-72963fe87275"
)

func TestCounterOnTheEnteredRowsDeclareTheirFootprint(t *testing.T) {
	for _, c := range []struct {
		name, oracle string
		want         []game.FootprintKind
	}{
		{"Good-Fortune Unicorn", goodFortuneUnicornOracle, []game.FootprintKind{game.FootprintCounterOnSubject}},
		{"The Great Henge", theGreatHengeOracle, []game.FootprintKind{game.FootprintCounterOnSubject, game.FootprintDraw}},
	} {
		rows := game.CatalogTriggers(c.oracle)
		if len(rows) != 1 || len(rows[0].Footprint) != len(c.want) {
			t.Fatalf("%s: rows %+v, want one row with footprint %v", c.name, rows, c.want)
		}
		for i, k := range c.want {
			if got := rows[0].Footprint[i]; got.Kind != k {
				t.Errorf("%s: step %d is %+v, want %s", c.name, i, got, k)
			}
		}
		if s := rows[0].Footprint[0]; s.N != 1 || s.Counter != game.CounterPlusOne {
			t.Errorf("%s: counter step %+v, want one +1/+1 counter", c.name, s)
		}
	}
}

// The issue's board: Raise the Alarm under Good-Fortune Unicorn and Soul
// Warden. Each Soldier gets its counter and I gain 2 in every order.
func TestRaiseTheAlarmUnderGoodFortuneUnicornAndSoulWardenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Good-Fortune Unicorn", "Creature — Unicorn", goodFortuneUnicornOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	life := me.Life
	effectstest.CastCatalogSpell(t, g, "Raise the Alarm", "Instant", effectstest.B43RaiseTheAlarmOracle, nil)
	if ch := t8341Settle(t, g); ch != nil {
		t.Fatalf("Raise the Alarm under Good-Fortune Unicorn and Soul Warden asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+2 {
		t.Errorf("life %d → %d, want +2", life, me.Life)
	}
	if got := t8341Counters(g, me.ID); got["Soldier"] != 2 || got["Soul Warden"] != 0 || got["Good-Fortune Unicorn"] != 0 {
		t.Errorf("counters %v, want one on each Soldier and none elsewhere", got)
	}
}

// The Great Henge: a nontoken creature enters beside Soul Warden. One
// counter, one card, one life, in either order.
func TestACreatureEnteringUnderTheGreatHengeAndSoulWardenDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "The Great Henge", "Legendary Artifact", theGreatHengeOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.ToMain(t, g)
	t8341Settle(t, g)
	life, hand := me.Life, len(me.Hand.Cards)
	effectstest.CastCatalogSpell(t, g, "Grizzly Bears", "Creature — Bear", effectstest.SocB7GrizzlyBearsOracle, nil)
	if ch := t8341Settle(t, g); ch != nil {
		t.Fatalf("a creature entering under The Great Henge and Soul Warden asked: %q", ch.TriggerOrderWhy)
	}
	if me.Life != life+1 || len(me.Hand.Cards) != hand+1 {
		t.Errorf("life %d → %d and hand %d → %d, want +1 and +1", life, me.Life, hand, len(me.Hand.Cards))
	}
	if got := t8341Counters(g, me.ID); got["Grizzly Bears"] != 1 {
		t.Errorf("counters %v, want one on the Bears", got)
	}
}

// The order still shows where it can: Simic Ascendancy watches +1/+1
// counters being put on creatures, so it triggers between the items.
func TestGoodFortuneUnicornBesideSimicAscendancyStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Good-Fortune Unicorn", "Creature — Unicorn", goodFortuneUnicornOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Soul Warden", "Creature — Human Cleric", effectstest.B04SoulWardenOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Simic Ascendancy", "Enchantment", effectstest.OracleByName("Simic Ascendancy"), false)
	effectstest.ToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Raise the Alarm", "Instant", effectstest.B43RaiseTheAlarmOracle, nil)
	if ch := t8341Settle(t, g); ch == nil {
		t.Fatal("Good-Fortune Unicorn beside Simic Ascendancy did not ask")
	}
}
