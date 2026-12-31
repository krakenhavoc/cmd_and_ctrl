package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_avenger_8475_test.go — #8475. Avenger of
// Zendikar's two rows were hand-written closures, so a batch beside
// either asked "The game can't yet compare Avenger of Zendikar's
// trigger". They are now a Do of CreateTokensForEach (a 0/1 Plant for
// each land you control) and CounterOnEachOfTypeYouControl (a +1/+1
// counter on each Plant), so a batch asks only when its order shows.

func TestAvengerOfZendikarRowsDeclareFootprints(t *testing.T) {
	rows := game.CatalogTriggers(effectstest.OracleByName("Avenger of Zendikar"))
	if len(rows) != 2 {
		t.Fatalf("%d rows, want 2", len(rows))
	}
	var tokens bool
	for _, s := range rows[0].Footprint {
		if s.Kind == game.FootprintCreateToken {
			tokens = true
		}
	}
	if !tokens {
		t.Errorf("the enters row's footprint %+v creates no token", rows[0].Footprint)
	}
	fp := rows[1].Footprint
	if len(fp) != 1 || fp[0].Kind != game.FootprintCounterOnEachSubtype || fp[0].Subtype != "Plant" || fp[0].Counter != game.CounterPlusOne {
		t.Errorf("the landfall row's footprint %+v, want a +1/+1 counter on each Plant", fp)
	}
}

// The audit's 7474101 batch: a land drop under Avenger of Zendikar and
// Tireless Tracker. The Clue is no Plant, so the counters land on the
// same Plants in either order.
func TestAvengerLandfallBesideTirelessTrackerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushLandfallCard(t, g, me, "Avenger of Zendikar", "Creature — Elemental")
	pushLandfallCard(t, g, me, "Tireless Tracker", "Creature — Human Scout")
	plant := effectstest.B21Push(g, me.ID, "Plant", "Token Creature — Plant", "", 0, 1)
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)

	playAForest(t, g)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Avenger's landfall beside Tireless Tracker asked: %q", ch.TriggerOrderWhy)
	}
	if orders, _ := settleSayingYes(t, g); orders != 0 {
		t.Errorf("%d order prompts while the batch resolved, want 0", orders)
	}
	if got := effectstest.CounterCount(g, plant, game.CounterPlusOne); got != 1 {
		t.Errorf("the Plant has %d counters, want 1", got)
	}
	if n := countTokensNamed(g, me.ID, "Clue"); n != 1 {
		t.Errorf("%d Clues, want 1", n)
	}
}

// Khalni Garden's Plant enters beside Avenger's landfall: the counters
// find it only if the Garden's trigger resolves first, so the order
// shows and the seat is still asked.
func TestAvengerLandfallBesideANewPlantStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushLandfallCard(t, g, me, "Avenger of Zendikar", "Creature — Elemental")
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)

	effectstest.B31PlayLand(t, g, "Khalni Garden", "Land", effectstest.OracleByName("Khalni Garden"))
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("a new Plant beside Avenger's landfall counters must ask")
	}
}

// The audit's 7474101 enters batch: Avenger of Zendikar enters under
// Guardian Project. Avenger's Plants are described now, so the prompt no
// longer names it; it still asks because Guardian Project's "nontoken
// creature" filter isn't declared (left on #8475). The Plants are made
// as before: one for each land.
func TestAvengerPlantsBesideGuardianProjectNoLongerNameAvenger(t *testing.T) {
	parallelUnlessRace(t)
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	pushLandfallCard(t, g, me, "Guardian Project", "Enchantment")
	for i := 0; i < 3; i++ {
		effectstest.B21Push(g, me.ID, "Forest", "Basic Land — Forest", effectstest.OracleByName("Forest"), 0, 0)
	}
	effectstest.AangAdvanceToMain(t, g, g.Turn.ActiveSeat)
	effectstest.SettleWithoutPrompts(t, g)

	effectstest.CastAndResolveCreature(t, g, "Avenger of Zendikar", "Creature — Elemental", effectstest.OracleByName("Avenger of Zendikar"))
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch != nil && strings.Contains(ch.TriggerOrderWhy, "Avenger") {
		t.Fatalf("the prompt still names Avenger of Zendikar: %q", ch.TriggerOrderWhy)
	}
	settleSayingYes(t, g)
	if n := countTokensNamed(g, me.ID, "Plant"); n != 3 {
		t.Errorf("%d Plants, want 3 (one for each Forest)", n)
	}
}
