package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7984_test.go — #7984. The "at the beginning of
// each player's draw step, that player draws an additional card" rows
// were hand-written closures, so two of them (Howling Mine beside Rites
// of Flourishing, Kami of the Crescent Moon beside Dictate of Kruphix)
// asked their controller for an order on every player's draw step,
// though both draw for the same player. Their rows now declare
// TheDrawStepPlayerDraws, read off the triggering draw step.

var drawStepRows = []struct {
	name, typeLine string
	n              int
}{
	{"Howling Mine", "Artifact", 1},
	{"Rites of Flourishing", "Enchantment", 1},
	{"Kami of the Crescent Moon", "Legendary Creature — Spirit", 1},
	{"Dictate of Kruphix", "Enchantment", 1},
	{"Font of Mythos", "Artifact", 2},
	{"Well of Ideas", "Enchantment", 1},
	{"Spiteful Visions", "Enchantment", 1},
	{"Nekusar, the Mindrazer", "Legendary Creature — Zombie Wizard", 1},
}

func TestDrawStepRowsDeclareTheirStep(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range drawStepRows {
		found := false
		for _, r := range game.CatalogTriggers(effectstest.OracleByName(c.name)) {
			for _, s := range r.Footprint {
				if s.Kind == game.FootprintDrawStepPlayerDraws && s.N == c.n {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s: no row declares the draw-step player's draw of %d", c.name, c.n)
		}
	}
}

// beginDrawStep announces who's draw step it is and returns the prompt
// the batch raises, if any.
func beginDrawStep(t *testing.T, g *game.Game, who *game.Player) *game.PendingChoice {
	t.Helper()
	g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventBeginDrawStep, Actor: who.ID}) })
	return effectstest.SettleUntilOrderPrompt(t, g)
}

func pushDrawStepCard(t *testing.T, g *game.Game, owner *game.Player, name string) {
	t.Helper()
	for _, c := range drawStepRows {
		if c.name == name {
			o := effectstest.OracleByName(name)
			if o == "" {
				t.Fatalf("no catalog row for %s", name)
			}
			effectstest.PushCatalogPermanent(g, owner.ID, name, c.typeLine, o, false)
			return
		}
	}
	t.Fatalf("%s is not a draw-step row", name)
}

// Two draw-step rows on one player's draw step, an opponent's or their
// controller's own: no prompt, and the player draws both.
func TestTwoDrawStepRowsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, pair := range [][2]string{
		{"Howling Mine", "Rites of Flourishing"},
		{"Kami of the Crescent Moon", "Dictate of Kruphix"},
		{"Font of Mythos", "Howling Mine"},
	} {
		for _, own := range []bool{false, true} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[g.Turn.ActiveSeat]
			drawer := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			if own {
				drawer = me
			}
			want := 0
			for _, name := range pair {
				pushDrawStepCard(t, g, me, name)
				for _, c := range drawStepRows {
					if c.name == name {
						want += c.n
					}
				}
			}
			effectstest.SettleWithoutPrompts(t, g)
			hand := drawer.Hand.Size()
			if ch := beginDrawStep(t, g, drawer); ch != nil {
				t.Fatalf("%v (own %v): a trigger-order prompt opened (why %q)", pair, own, ch.TriggerOrderWhy)
			}
			effectstest.SettleWithoutPrompts(t, g)
			if got := drawer.Hand.Size() - hand; got != want {
				t.Errorf("%v (own %v): the drawer drew %d, want %d", pair, own, got, want)
			}
		}
	}
}

// Howling Mine tapped after it triggers draws nothing (CR 603.4), and
// Rites still draws.
func TestATappedHowlingMineStillStopsItsDraw(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushDrawStepCard(t, g, me, "Howling Mine")
	pushDrawStepCard(t, g, me, "Rites of Flourishing")
	effectstest.SettleWithoutPrompts(t, g)
	hand := opp.Hand.Size()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventBeginDrawStep, Actor: opp.ID})
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].Name == "Howling Mine" {
				g.Battlefield.Cards[i].Tapped = true
			}
		}
	})
	effectstest.SettleWithoutPrompts(t, g)
	if got := opp.Hand.Size() - hand; got != 1 {
		t.Errorf("drew %d with the Mine tapped in response, want 1 (Rites only)", got)
	}
}
