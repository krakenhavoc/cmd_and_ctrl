package teststo

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_edgar_hierophant_8609_test.go — #8609: Edgar
// Markov's "put a +1/+1 counter on each Vampire you control" and Elenda's
// Hierophant's "create X 1/1 Vampire tokens, where X is its power" declare
// the footprints Cordial Vampire's and Elenda, the Dusk Rose's identical
// rows do (#8298), so a batch either is in goes on with no prompt where
// the order can't show, and still asks where it can.

const (
	edgarMarkovOracle        = "41e2790d-49f5-4e98-b8d9-04179f47f13a"
	elendasHierophantOracle  = "cb99c675-adc5-4dad-8be8-524f5f921213"
	viciousConquistadorOracl = "26b077df-7a05-459a-b5ff-bf27767bb519"
)

func TestEdgarAndElendasHierophantDeclareFootprints(t *testing.T) {
	var attack *game.TriggeredAbility
	rows := game.CatalogTriggers(edgarMarkovOracle)
	for i := range rows {
		if rows[i].Key == "Edgar Markov — a +1/+1 counter on each Vampire you control" {
			attack = &rows[i]
		}
	}
	if attack == nil {
		t.Fatal("Edgar Markov's attack row is missing")
	}
	if fp := attack.Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintCounterOnEachSubtype || fp[0].Subtype != "Vampire" || fp[0].N != 1 || fp[0].Counter != game.CounterPlusOne {
		t.Errorf("Edgar's attack row: %+v, want a +1/+1 counter on each Vampire", fp)
	}
	rows = game.CatalogTriggers(elendasHierophantOracle)
	if len(rows) != 2 {
		t.Fatalf("Elenda's Hierophant: %d rows, want 2", len(rows))
	}
	if fp := rows[1].Footprint; len(fp) != 1 || fp[0].Kind != game.FootprintCreateToken || !fp[0].AmountFromItem {
		t.Errorf("Elenda's Hierophant's token row: %+v, want Vampire tokens counted off the item", fp)
	}
}

// The 9090006 t7 shape: Edgar attacks beside another Vampire's described
// attack trigger. The counters land on the same two Vampires and the
// drain hits the same opponents in either order.
func TestEdgarsAttackBesideADescribedAttackTriggerDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	edgar := effectstest.PushCatalogPermanent(g, me.ID, "Edgar Markov", "Legendary Creature — Vampire Knight", edgarMarkovOracle, false)
	conq := effectstest.PushCatalogPermanent(g, me.ID, "Vicious Conquistador", "Creature — Vampire Soldier", viciousConquistadorOracl, false)
	oppLife := opp.Life

	effectstest.DeclareAttack(t, g, opp.ID, edgar, conq)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("Edgar's attack beside Vicious Conquistador's asked: %q", ch.TriggerOrderWhy)
	}
	if got := effectstest.CounterCount(g, edgar, game.CounterPlusOne); got != 1 {
		t.Errorf("Edgar has %d counters, want 1", got)
	}
	if got := effectstest.CounterCount(g, conq, game.CounterPlusOne); got != 1 {
		t.Errorf("Vicious Conquistador has %d counters, want 1", got)
	}
	if opp.Life != oppLife-1 {
		t.Errorf("opponent's life %d → %d, want -1", oppLife, opp.Life)
	}
}

// A wipe over Elenda's Hierophant and Blood Artist: X was frozen as the
// Hierophant's trigger was put on the stack, and no Vampire is left for
// anything to read, so no order differs.
func TestAWipeOverElendasHierophantAndBloodArtistDoesNotAsk(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Elenda's Hierophant", "Creature — Vampire Cleric", elendasHierophantOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Blood Artist", "Creature — Vampire", bloodArtistOracle, false)
	effectstest.PushVanillaCreature(g, opp.ID, "Bear B", 2, 2)
	effectstest.ToMain(t, g)

	if ch := wrath(t, g); ch != nil {
		t.Fatalf("Elenda's Hierophant beside Blood Artist after a wipe asked: %q", ch.TriggerOrderWhy)
	}
	if n := countTokensNamed(g, me.ID, "Vampire"); n != 1 {
		t.Errorf("%d Vampire tokens, want 1 (the Hierophant's power)", n)
	}
}

// The order still shows: the Hierophant dies alone under a living Cordial
// Vampire, whose counters land on its tokens only if its trigger resolves
// first.
func TestElendasHierophantUnderCordialVampireStillAsks(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "Cordial Vampire", "Creature — Vampire", cordialVampireOracle, false)
	h := effectstest.PushCatalogPermanent(g, me.ID, "Elenda's Hierophant", "Creature — Vampire Cleric", elendasHierophantOracle, false)
	effectstest.ToMain(t, g)
	if err := g.DestroyPermanentForEffect(h); err != nil {
		t.Fatal(err)
	}
	ch := effectstest.SettleUntilOrderPrompt(t, g)
	if ch == nil {
		t.Fatal("Elenda's Hierophant's Vampires and Cordial Vampire's counters must ask")
	}
	if ch.TriggerOrderWhy != "Cordial Vampire watches permanents entering the battlefield." {
		t.Errorf("the prompt says %q", ch.TriggerOrderWhy)
	}
}

// An item saved before X was frozen carries no Amount; it still makes a
// token for each point of the Hierophant's last-known power.
func TestElendasHierophantItemWithNoFrozenXReadsItsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	h := effectstest.PushCatalogPermanent(g, me.ID, "Elenda's Hierophant", "Creature — Vampire Cleric", elendasHierophantOracle, false)
	effectstest.ToMain(t, g)
	if err := g.DestroyPermanentForEffect(h); err != nil {
		t.Fatal(err)
	}
	found := false
	items := append([]*game.StackItem{}, g.PendingTriggers...)
	for _, item := range g.StackMeta {
		items = append(items, item)
	}
	for _, item := range items {
		if item != nil && item.SourceCardID == h {
			if item.Params.Amount != 1 {
				t.Errorf("the frozen X is %d, want 1", item.Params.Amount)
			}
			item.Params.Amount = 0
			found = true
		}
	}
	if !found {
		t.Fatal("the Hierophant's death trigger is not on the stack")
	}
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
		t.Fatalf("asked: %q", ch.TriggerOrderWhy)
	}
	if n := countTokensNamed(g, me.ID, "Vampire"); n != 1 {
		t.Errorf("%d Vampire tokens, want 1", n)
	}
}
