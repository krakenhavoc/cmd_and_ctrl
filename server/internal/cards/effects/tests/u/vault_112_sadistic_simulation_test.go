package testsu

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const vault112ID = "480967df-a967-4093-a999-b71f6ee70688"

func vault112OnBattlefield(g *game.Game, me *game.Player, lore int) {
	effectstest.PushPermanent(g, me.ID, game.Card{
		Name: "Vault 112: Sadistic Simulation", OracleID: vault112ID, TypeLine: "Enchantment — Saga",
		Counters: map[string]int{game.CounterLore: lore},
	})
}

// Chapter I taps and stuns the chosen creature and gives two energy.
func TestVault112ChapterOneTapsStunsAndGetsEnergy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	bear := effectstest.PushCreatureToBattlefieldForTest(g, opp.ID, "Bear")
	effectstest.SetEnergy(t, g, me, 0)
	vault112OnBattlefield(g, me, 0)
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.SettleEnergy(t, g, me.ID, effectstest.ErPlay{Target: bear})
	if !effectstest.IsTapped(g, bear) {
		t.Error("the target creature is untapped")
	}
	if n := effectstest.CountersOn(g, bear, game.CounterStun); n != 1 {
		t.Errorf("stun counters = %d, want 1", n)
	}
	if got := effectstest.EnergyOf(me); got != 2 {
		t.Errorf("energy = %d, want 2", got)
	}
}

// Chapter III: paying two exiles two from the top, one may be cast free;
// the energy is spent.
func TestVault112ChapterThreePaysEnergyExilesAndCastsOneFree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.SetEnergy(t, g, me, 3)
	effectstest.PushLibraryTyped(me, "Bottom", "Creature — Bear")
	effectstest.PushLibraryTyped(me, "Spell A", "Sorcery")
	effectstest.PushLibraryTyped(me, "Spell B", "Sorcery")
	vault112OnBattlefield(g, me, 2)
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PayAmountPrompt(g, me.ID)
	if c == nil || c.PayAmount.Max != 3 {
		t.Fatalf("pay_amount prompt = %+v, want max 3", c)
	}
	if err := g.ResolvePayAmount(c.ID, me.ID, 2); err != nil {
		t.Fatal(err)
	}
	if got := effectstest.EnergyOf(me); got != 1 {
		t.Errorf("energy = %d, want 1", got)
	}
	exiled := 0
	for _, cd := range g.Exile.Cards {
		if cd.Owner == me.ID {
			exiled++
		}
	}
	if exiled != 2 {
		t.Errorf("exiled %d of my cards, want 2", exiled)
	}
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordPaidCast)
}

// Chapter III paying nothing exiles nothing.
func TestVault112ChapterThreePayingNothingDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	effectstest.SetEnergy(t, g, me, 3)
	effectstest.PushLibraryTyped(me, "Top", "Sorcery")
	vault112OnBattlefield(g, me, 2)
	effectstest.AdvanceToPrecombatMainOf(t, g, seat)
	effectstest.SettleEnergy(t, g, me.ID, effectstest.ErPlay{Amount: 0})
	if len(g.Exile.Cards) != 0 {
		t.Errorf("exile has %d cards, want 0", len(g.Exile.Cards))
	}
	if got := effectstest.EnergyOf(me); got != 3 {
		t.Errorf("energy = %d, want 3", got)
	}
}
