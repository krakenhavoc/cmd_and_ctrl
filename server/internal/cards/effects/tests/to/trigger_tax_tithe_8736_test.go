package teststo

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_tax_tithe_8736_test.go — #8736, the owner's yes of 2026-12-27:
// Smothering Tithe's {2}, which the drawer pays or declines, is a declared
// step beside items that aren't taxes. It still asks when another item
// changes the payer's mana, reads or reacts to the Treasure, or could take
// the payer out of the game.

// titheTable seats Smothering Tithe and the named permanents under the
// active seat, and gives the next seat, the drawer, life and two lands.
func titheTable(t *testing.T, life int, names ...[2]string) (g *game.Game, me, opp *game.Player) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	opp = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushDrawPunisher(t, g, me, "Smothering Tithe", "Enchantment")
	for _, n := range names {
		pushDrawPunisher(t, g, me, n[0], n[1])
	}
	effectstest.PushLands(g, opp.ID, 2)
	effectstest.SettleWithoutPrompts(t, g)
	opp.Life = life
	return g, me, opp
}

// settleTithes resolves the stack, declining every tax (pay=false) or
// paying it, and fails on any other prompt. It returns how many taxes
// were asked.
func settleTithes(t *testing.T, g *game.Game, payer uuid.UUID, pay bool) int {
	t.Helper()
	asked := 0
	for i := 0; i < 200; i++ {
		if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
			t.Fatalf("an order prompt opened: %q", ch.TriggerOrderWhy)
		}
		switch {
		case len(g.PendingChoices) == 0 && effectstest.StackFullyEmpty(g):
			return asked
		case len(g.PendingChoices) == 0:
			if err := g.PassPriority(); err != nil && !errors.Is(err, game.ErrChoicePending) {
				t.Fatalf("PassPriority: %v", err)
			}
		case g.PendingChoices[0].Kind == game.PendingChoicePayUnless:
			ch := g.PendingChoices[0]
			if ch.Chooser != payer || ch.PayCost != "{2}" {
				t.Fatalf("the tax asks %s for %s, want the drawer for {2}", ch.Chooser, ch.PayCost)
			}
			asked++
			if err := g.ResolvePayUnless(ch.ID, payer, pay); err != nil {
				t.Fatalf("ResolvePayUnless: %v", err)
			}
		default:
			t.Fatalf("unexpected prompt: %+v", g.PendingChoices[0])
		}
	}
	t.Fatal("the stack never settled")
	return 0
}

func TestSmotheringTitheDeclaresItsTaxAndTreasure(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Smothering Tithe"))
	if len(rows) != 1 {
		t.Fatalf("%d rows", len(rows))
	}
	r := rows[0]
	if r.ManaTax != (game.ManaTax{Mana: "{2}", Treasures: 1}) {
		t.Errorf("ManaTax %+v", r.ManaTax)
	}
	want := game.FootprintTokenStep(game.FootprintCreateToken, 1, effects.TreasureToken())
	if len(r.ManaTaxDecline) != 1 || r.ManaTaxDecline[0].Kind != want.Kind || r.ManaTaxDecline[0].TokenKey != want.TokenKey || !r.ManaTaxDecline[0].TokenNonland {
		t.Errorf("ManaTaxDecline %+v, want %+v", r.ManaTaxDecline, want)
	}
}

// The issue's case: an opponent draws beside Sheoldred's "that player
// loses 2 life". At 20 nothing asks, whether the drawer pays or not, for
// one card and for two.
func TestSmotheringTitheBesideSheoldredDoesNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	sheoldred := [2]string{"Sheoldred, the Apocalypse", "Legendary Creature — Phyrexian Praetor"}
	for _, n := range []int{1, 2} {
		for _, pay := range []bool{false, true} {
			g, me, opp := titheTable(t, 20, sheoldred)
			if pay {
				effectstest.PushLands(g, opp.ID, 2)
			}
			g.WithWriteLock(func() {
				if err := g.DrawNForEffect(opp.ID, n); err != nil {
					t.Fatalf("DrawNForEffect: %v", err)
				}
			})
			if ch := effectstest.TriggerOrderPrompt(g); ch != nil {
				t.Fatalf("draw %d pay=%v: an order prompt opened (why %q)", n, pay, ch.TriggerOrderWhy)
			}
			if asked := settleTithes(t, g, opp.ID, pay); asked != n {
				t.Errorf("draw %d pay=%v: %d taxes asked, want %d", n, pay, asked, n)
			}
			wantTreasures := n
			if pay {
				wantTreasures = 0
			}
			if got := treasuresOf(g, me.ID); got != wantTreasures {
				t.Errorf("draw %d pay=%v: %d Treasures, want %d", n, pay, got, wantTreasures)
			}
			if opp.Life != 20-2*n {
				t.Errorf("draw %d pay=%v: the drawer is at %d, want %d", n, pay, opp.Life, 20-2*n)
			}
		}
	}
}

// Still asks: the drawer at 2, whom Sheoldred's loss can take out before
// they pay; and a permanent that reacts to the Treasure entering.
func TestSmotheringTitheStillAsksWhenTheOrderCanShow(t *testing.T) {
	parallelUnlessRace(t)
	sheoldred := [2]string{"Sheoldred, the Apocalypse", "Legendary Creature — Phyrexian Praetor"}
	for _, c := range []struct {
		name   string
		life   int
		others [][2]string
	}{
		{"the drawer at 2", 2, [][2]string{sheoldred}},
		{"an artifact-entry reactor", 20, [][2]string{sheoldred, {"Quicksmith Genius", "Creature — Human Artificer"}}},
	} {
		g, _, opp := titheTable(t, c.life, c.others...)
		g.WithWriteLock(func() {
			if err := g.DrawNForEffect(opp.ID, 1); err != nil {
				t.Fatalf("DrawNForEffect: %v", err)
			}
		})
		ch := effectstest.SettleUntilOrderPrompt(t, g)
		if ch == nil {
			t.Errorf("%s: no order prompt", c.name)
			continue
		}
		t.Logf("%s: %q", c.name, ch.TriggerOrderWhy)
	}
}
