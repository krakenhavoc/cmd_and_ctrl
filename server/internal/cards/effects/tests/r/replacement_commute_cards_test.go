package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// replacement_commute_cards_test.go — #7549 on the real cards. Two
// different cards that declare the same modification give the same event
// in every order, so the CR 616 ordering prompt is not asked; two whose
// order shows still ask.

const (
	commuteAuthorityOracle = "55f3c721-e13a-406e-bc8e-d6cdc91ac477"
	commuteObedienceOracle = "5d998c09-7d89-4265-ada4-6d80cbf56dae"
	commuteRIPOracle       = "087f9ad7-e74f-40e2-8102-1ed2925d0418"
	commuteLeylineOracle   = "f4e32fc1-1b8d-441e-8e76-71f19f98e925"
	commuteDauthiOracle    = "f1c2dbe2-fbe0-4058-bdf1-91d1b1832786"
	commuteScalesOracle    = "a1f3da21-af6d-450e-bf0b-985d158418e6"
	commuteHydraOracle     = "01dbf1bc-ca62-4fb6-959c-ef7c0dc03bb0"
	commuteSeasonOracle    = "01546b7d-a233-4176-8843-d732074dc5b6"
	commuteFurnaceOracle   = "68715465-6cf9-4006-87e9-31f227fe9ed3"
	commuteGiselaOracle    = "66f9f325-5e8e-4ebf-b5b3-c6410d80f2c5"
	commuteTorbranOracle   = "8c3495bf-02e7-4ad9-949d-92eb3d2b662a"
)

func replacementOrderPrompts(g *game.Game) int {
	n := 0
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceReplacementOrder {
			n++
		}
	}
	return n
}

// Seed 7625000 table A: an opponent's creature enters under Authority of
// the Consuls and Blind Obedience. It enters tapped, and its controller
// is asked nothing.
func TestAuthorityAndBlindObedienceTapAnEnteringCreatureWithoutAPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Authority of the Consuls", "Enchantment", commuteAuthorityOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Blind Obedience", "Enchantment", commuteObedienceOracle)
	bear := effectstest.HandCard(opp, "Bear", "Creature — Bear")
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: opp.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bear); err != nil {
		t.Fatalf("MoveCardByID: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 0 {
		t.Fatalf("replacement-order prompts = %d, want 0", n)
	}
	card, ok := effectstest.BattlefieldCard(g, bear)
	if !ok || !card.Tapped {
		t.Fatalf("bear on battlefield %v, tapped %v; want it there tapped", ok, card.Tapped)
	}
}

// Rest in Peace and Leyline of the Void both exile an opponent's dying
// creature. Its controller is not asked to order them.
func TestRestInPeaceAndLeylineExileWithoutAPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Rest in Peace", "Enchantment", commuteRIPOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Leyline of the Void", "Enchantment", commuteLeylineOracle)
	bear := effectstest.SeedCreature(g, "Bear", opp.ID)
	if err := g.DestroyPermanentForEffect(bear); err != nil {
		t.Fatalf("destroy: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 0 {
		t.Fatalf("replacement-order prompts = %d, want 0", n)
	}
	if !g.Exile.Contains(bear) || opp.Graveyard.Contains(bear) {
		t.Fatalf("bear in exile %v, in graveyard %v; want exile", g.Exile.Contains(bear), opp.Graveyard.Contains(bear))
	}
}

// Dauthi Voidwalker exiles with a void counter, which Rest in Peace does
// not: the order shows, so the creature's controller is still asked.
func TestRestInPeaceAndDauthiVoidwalkerStillPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Rest in Peace", "Enchantment", commuteRIPOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Dauthi Voidwalker", "Creature — Dauthi Minion", commuteDauthiOracle)
	bear := effectstest.SeedCreature(g, "Bear", opp.ID)
	if err := g.DestroyPermanentForEffect(bear); err != nil {
		t.Fatalf("destroy: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 1 {
		t.Fatalf("replacement-order prompts = %d, want 1", n)
	}
}

// Hardened Scales and Benevolent Hydra each add one: three counters, no
// prompt.
func TestHardenedScalesAndBenevolentHydraAddWithoutAPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Hardened Scales", "Enchantment", commuteScalesOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Benevolent Hydra", "Creature — Hydra", commuteHydraOracle)
	bear := effectstest.SeedCreature(g, "Bear", me.ID)
	if err := g.AddCounter(bear, game.CounterPlusOne, 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 0 {
		t.Fatalf("replacement-order prompts = %d, want 0", n)
	}
	card, _ := effectstest.BattlefieldCard(g, bear)
	if got := card.Counters[game.CounterPlusOne]; got != 3 {
		t.Errorf("+1/+1 counters = %d, want 3", got)
	}
}

// Hardened Scales and Doubling Season: 4 or 3, so the prompt stays.
func TestHardenedScalesAndDoublingSeasonStillPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Hardened Scales", "Enchantment", commuteScalesOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Doubling Season", "Enchantment", commuteSeasonOracle)
	bear := effectstest.SeedCreature(g, "Bear", me.ID)
	if err := g.AddCounter(bear, game.CounterPlusOne, 1); err != nil {
		t.Fatalf("AddCounter: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 1 {
		t.Fatalf("replacement-order prompts = %d, want 1", n)
	}
}

// Seed 7625200 table C: Furnace of Rath and Gisela, Blade of Goldnight
// both double damage to an opponent. 3 becomes 12 in either order, and
// nobody is asked.
func TestFurnaceOfRathAndGiselaDoubleWithoutAPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Furnace of Rath", "Enchantment", commuteFurnaceOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Gisela, Blade of Goldnight", "Legendary Creature — Angel", commuteGiselaOracle)
	src := effectstest.SeedCreature(g, "Shock Source", me.ID)
	life := opp.Life
	if err := g.DealDamageToPlayerForEffect(src, opp.ID, 3); err != nil {
		t.Fatalf("damage: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 0 {
		t.Fatalf("replacement-order prompts = %d, want 0", n)
	}
	if got := life - opp.Life; got != 12 {
		t.Errorf("damage dealt = %d, want 12 (3 doubled twice)", got)
	}
}

// Gisela's doubling and Torbran's +2 on a red source's damage to an
// opponent: 3 is 10 or 8, so the order shows and is asked.
func TestGiselaAndTorbranStillPrompt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.SeedPermanentWithOracle(g, me.ID, "Gisela, Blade of Goldnight", "Legendary Creature — Angel", commuteGiselaOracle)
	effectstest.SeedPermanentWithOracle(g, me.ID, "Torbran, Thane of Red Fell", "Legendary Creature — Dwarf Noble", commuteTorbranOracle)
	src := effectstest.SeedColoredCreature(g, me.ID, "Red Source", []string{"R"}, 0)
	if err := g.DealDamageToPlayerForEffect(src, opp.ID, 3); err != nil {
		t.Fatalf("damage: %v", err)
	}
	if n := replacementOrderPrompts(g); n != 1 {
		t.Fatalf("replacement-order prompts = %d, want 1", n)
	}
}
