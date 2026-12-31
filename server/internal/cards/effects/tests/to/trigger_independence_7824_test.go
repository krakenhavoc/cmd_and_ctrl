package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7824_test.go — #7824. The "whenever an opponent
// draws a card" punishers were hand-written closures, so Sheoldred, the
// Apocalypse beside Underworld Dreams asked for an order on every card
// an opponent drew. Their rows are now Dos of DamageThePlayerWhoDrew and
// ThePlayerWhoDrewLosesLife, read off the triggering draw.

func pushDrawPunisher(t *testing.T, g *game.Game, owner *game.Player, name, typeLine string) {
	t.Helper()
	o := effectstest.OracleByName(name)
	if o == "" {
		t.Fatalf("no catalog row for %s", name)
	}
	effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, o, false)
}

func TestDrawPunishersDeclareTheirStep(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		row  int
		want game.FootprintStep
	}{
		{"Underworld Dreams", 0, game.FootprintStep{Kind: game.FootprintDamageDrawer, N: 1}},
		{"Fate Unraveler", 0, game.FootprintStep{Kind: game.FootprintDamageDrawer, N: 1}},
		{"Nekusar, the Mindrazer", 1, game.FootprintStep{Kind: game.FootprintDamageDrawer, N: 1}},
		{"Ob Nixilis, the Hate-Twisted", 0, game.FootprintStep{Kind: game.FootprintDamageDrawer, N: 1}},
		{"Razorkin Needlehead", 0, game.FootprintStep{Kind: game.FootprintDamageDrawer, N: 1}},
		{"Sheoldred, the Apocalypse", 1, game.FootprintStep{Kind: game.FootprintDrawerLosesLife, N: 2}},
		{"Scrawling Crawler", -1, game.FootprintStep{Kind: game.FootprintDrawerLosesLife, N: 1}},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		found := false
		for i, r := range rows {
			if c.row >= 0 && i != c.row {
				continue
			}
			if len(r.Footprint) == 1 && r.Footprint[0].Kind == c.want.Kind && r.Footprint[0].N == c.want.N {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: no row declares %+v", c.name, c.want)
		}
	}
}

// drawForOpponent has the seat after the active one draw a card and
// returns the prompt the batch raises, if any.
func drawForOpponent(t *testing.T, g *game.Game, opp *game.Player) *game.PendingChoice {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.DrawNForEffect(opp.ID, 1); err != nil {
			t.Fatalf("DrawNForEffect: %v", err)
		}
	})
	return effectstest.SettleUntilOrderPrompt(t, g)
}

// Sheoldred beside Underworld Dreams, and Fate Unraveler beside it: an
// opponent's draw costs them 3 or 2 life with no prompt, at 20 and at 2.
func TestDrawPunishersOnOneDrawDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name  string
		cards [][2]string
		loss  int
	}{
		{"Sheoldred and Underworld Dreams", [][2]string{{"Sheoldred, the Apocalypse", "Legendary Creature — Phyrexian Praetor"}, {"Underworld Dreams", "Enchantment"}}, 3},
		{"Fate Unraveler and Underworld Dreams", [][2]string{{"Fate Unraveler", "Enchantment Creature — Hag"}, {"Underworld Dreams", "Enchantment"}}, 2},
	} {
		for _, life := range []int{20, 2} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			for _, card := range c.cards {
				pushDrawPunisher(t, g, me, card[0], card[1])
			}
			effectstest.SettleWithoutPrompts(t, g)
			opp.Life = life

			if ch := drawForOpponent(t, g, opp); ch != nil {
				t.Fatalf("%s at %d: a trigger-order prompt opened (why %q)", c.name, life, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if opp.Life != life-c.loss {
				t.Errorf("%s at %d: the opponent is at %d, want %d", c.name, life, opp.Life, life-c.loss)
			}
		}
	}
}

// An item made before #7824 carries the drawer its Build copied into
// Params.Player. Restored, it still resolves on that player, and the
// check refuses to describe it (its Params are not plain).
func TestARestoredDrawPunisherResolvesOnThePlayerItNamed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	named, other := g.Seats[1], g.Seats[2]
	src := effectstest.PushBattlefieldCreature(g, me.ID)
	var source game.Card
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == src {
			source = c
		}
	}
	item := game.NewTriggeredItem(&source, "Sheoldred, the Apocalypse — an opponent loses 2 life")
	item.Params.Player = named.ID
	item.Trigger = &game.TriggerContext{Event: game.Event{Kind: game.EventDrawCard, Actor: other.ID}}
	namedLife, otherLife := named.Life, other.Life
	var err error
	g.WithWriteLock(func() {
		err = effects.ThePlayerWhoDrewLosesLife{N: 2}.Apply(effects.NewContext(g, item))
	})
	if err != nil {
		t.Fatal(err)
	}
	if named.Life != namedLife-2 || other.Life != otherLife {
		t.Errorf("life %d and %d, want %d and %d", named.Life, other.Life, namedLife-2, otherLife)
	}
}
