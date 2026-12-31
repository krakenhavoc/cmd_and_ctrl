package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_7817_test.go — #7817. "This creature gets +N/+N
// until end of turn" was a hand-written closure, so Steppe Lynx beside
// Akoum Hellhound asked for an order at every land drop. It is now a Do
// of effects.ThisGetsUntilEOT, which declares FootprintPumpSource, and
// Tunneling Geopede's ping is a Do of DamageEachOpponent.

func pushLandfallCard(t *testing.T, g *game.Game, owner *game.Player, name, typeLine string) uuid.UUID {
	t.Helper()
	o := effectstest.OracleByName(name)
	if o == "" {
		t.Fatalf("no catalog row for %s", name)
	}
	return effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, o, false)
}

func playAForest(t *testing.T, g *game.Game) {
	t.Helper()
	effectstest.B31PlayLand(t, g, "Forest", "Basic Land — Forest", effectstest.OracleByName("Forest"))
}

func TestSelfPumpRowsDeclareAPumpOfTheirSource(t *testing.T) {
	parallelUnlessRace(t)
	for _, c := range []struct {
		name string
		want []game.FootprintKind
	}{
		{"Steppe Lynx", []game.FootprintKind{game.FootprintPumpSource}},
		{"Akoum Hellhound", []game.FootprintKind{game.FootprintPumpSource}},
		{"Brazen Wolves", []game.FootprintKind{game.FootprintPumpSource}},
		{"Tunneling Geopede", []game.FootprintKind{game.FootprintDamageEachOpponent}},
		// +3/-3 can kill it: no footprint.
		{"Flowstone Charger", nil},
	} {
		rows := game.CatalogTriggers(effectstest.OracleByName(c.name))
		if len(rows) != 1 {
			t.Fatalf("%s: %d triggered rows, want 1", c.name, len(rows))
		}
		fp := rows[0].Footprint
		if len(fp) != len(c.want) {
			t.Errorf("%s: footprint %+v, want kinds %v", c.name, fp, c.want)
			continue
		}
		for i, k := range c.want {
			if fp[i].Kind != k {
				t.Errorf("%s: step %d is %s, want %s", c.name, i, fp[i].Kind, k)
			}
		}
	}
}

func TestANegativePumpDeclaresNothing(t *testing.T) {
	for _, s := range []effects.ThisGetsUntilEOT{{Power: 3, Toughness: -3}, {Power: -1, Toughness: 0}, {}} {
		if _, ok := effects.StepFootprints(s); ok {
			t.Errorf("%+v declares a footprint", s)
		}
	}
}

// Steppe Lynx beside Akoum Hellhound: no prompt, and each is +2/+2.
func TestTwoLandfallSelfPumpsDoNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	lynx := pushLandfallCard(t, g, me, "Steppe Lynx", "Creature — Cat")
	hound := pushLandfallCard(t, g, me, "Akoum Hellhound", "Creature — Elemental Hound")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	lynxP, houndP := effectstest.EffectivePower(t, g, lynx), effectstest.EffectivePower(t, g, hound)

	playAForest(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := effectstest.EffectivePower(t, g, lynx); got != lynxP+2 {
		t.Errorf("Steppe Lynx: power %d, want %d", got, lynxP+2)
	}
	if got := effectstest.EffectivePower(t, g, hound); got != houndP+2 {
		t.Errorf("Akoum Hellhound: power %d, want %d", got, houndP+2)
	}
}

// Tunneling Geopede beside Rampaging Baloths: no prompt, 1 damage to
// each opponent and a 4/4 Beast.
func TestGeopedeBesideBalothsDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	pushLandfallCard(t, g, me, "Tunneling Geopede", "Creature — Insect")
	pushLandfallCard(t, g, me, "Rampaging Baloths", "Creature — Beast")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)
	oppLife := opp.Life

	playAForest(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("a trigger-order prompt opened (why %q)", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if opp.Life != oppLife-1 {
		t.Errorf("opponent at %d, want %d", opp.Life, oppLife-1)
	}
	if got := effectstest.CountOnBattlefield(g, "Beast", me.ID); got != 1 {
		t.Errorf("%d Beasts, want 1", got)
	}
}
