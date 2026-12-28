package testsso

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.2, 707.9e: Spark Double's "additional loyalty counter" is a counter,
// not a copiable value, so a copy of the Spark Double starts on the printed
// loyalty.

const (
	copyA2Impersonator = "d4ec0df9-a4a3-48cf-a0aa-b1aea5c49142"
	copyA2Saboteur     = "af03149b-9307-443c-aefa-69bda52607ba"
)

func copyA2Walker(g *game.Game, owner uuid.UUID, typeLine string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Walker", TypeLine: typeLine, OracleID: "oracle-copy-a2-walker",
		ManaCost: "{2}{U}", Power: 4, Toughness: 4, Owner: owner, Controller: owner, StartingLoyalty: 3,
		Counters: map[string]int{game.CounterLoyalty: 3},
	})
}

func copyA2Loyalty(t *testing.T, g *game.Game, id uuid.UUID) int {
	t.Helper()
	c := effectstest.DcCard(t, g, id)
	if c.Name != "Test Walker" {
		t.Fatalf("entered as %q, want a Test Walker", c.Name)
	}
	return c.Counters[game.CounterLoyalty]
}

// Control: the original copied directly gives 3, and Spark Double itself 4.
func TestCopyA2SparkDoubleItselfHasOneMoreLoyalty(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	walker := copyA2Walker(g, me.ID, "Planeswalker — Test")
	imp := effectstest.CastCatalogSpell(t, g, "Clever Impersonator", "Creature — Shapeshifter", copyA2Impersonator, nil)
	effectstest.ResolveWithCopyChoice(t, g, walker)
	if n := copyA2Loyalty(t, g, imp); n != 3 {
		t.Errorf("Clever Impersonator of the walker entered with loyalty %d, want 3", n)
	}
	double := effectstest.CastCatalogSpell(t, g, "Spark Double", "Creature — Illusion", effectstest.OracleSparkDoubl, nil)
	effectstest.ResolveWithCopyChoice(t, g, walker)
	if n := copyA2Loyalty(t, g, double); n != 4 {
		t.Errorf("Spark Double entered with loyalty %d, want 4", n)
	}
}

func TestCopyA2ACopyOfASparkDoubleWalkerHasThePrintedLoyalty(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	walker := copyA2Walker(g, me.ID, "Planeswalker — Test")
	double := effectstest.CastCatalogSpell(t, g, "Spark Double", "Creature — Illusion", effectstest.OracleSparkDoubl, nil)
	effectstest.ResolveWithCopyChoice(t, g, walker)

	imp := effectstest.CastCatalogSpell(t, g, "Clever Impersonator", "Creature — Shapeshifter", copyA2Impersonator, nil)
	effectstest.ResolveWithCopyChoice(t, g, double)
	if n := copyA2Loyalty(t, g, imp); n != 3 {
		t.Errorf("a copy of the Spark Double entered with loyalty %d, want the printed 3", n)
	}

	second := effectstest.CastCatalogSpell(t, g, "Spark Double", "Creature — Illusion", effectstest.OracleSparkDoubl, nil)
	effectstest.ResolveWithCopyChoice(t, g, double)
	if n := copyA2Loyalty(t, g, second); n != 4 {
		t.Errorf("a second Spark Double copying the first entered with loyalty %d, want 4", n)
	}
}

// Dominion Saboteur does the same with every loyalty counter it matches: a
// creature planeswalker on 3 is copied as 3 + 3, and a copy of that Saboteur
// should start on 3, not 6.
func TestCopyA2ACopyOfADominionSaboteurWalkerHasThePrintedLoyalty(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	walker := copyA2Walker(g, me.ID, "Creature Planeswalker — Test")
	sab := effectstest.CastCatalogSpell(t, g, "Dominion Saboteur", "Creature — Shapeshifter", copyA2Saboteur, nil)
	effectstest.ResolveWithCopyChoice(t, g, walker)
	if n := copyA2Loyalty(t, g, sab); n != 6 {
		t.Fatalf("Dominion Saboteur entered with loyalty %d, want 6", n)
	}
	clone := effectstest.CastCatalogSpell(t, g, "Clone", "Creature — Shapeshifter", effectstest.OracleClone, nil)
	effectstest.ResolveWithCopyChoice(t, g, sab)
	if n := copyA2Loyalty(t, g, clone); n != 3 {
		t.Errorf("a Clone of the Saboteur entered with loyalty %d, want the printed 3", n)
	}
}

// The extra counter is part of the entry (CR 306.5b, 614.1c), so Doubling Season
// sees one placement of 3 + 1.
func TestCopyA2SparkDoubleUnderDoublingSeason(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	walker := copyA2Walker(g, me.ID, "Planeswalker — Test")
	effectstest.B12Push(g, me.ID, "Doubling Season", "Enchantment", effectstest.OracleDoublingSeason, 0, 0)
	double := effectstest.CastCatalogSpell(t, g, "Spark Double", "Creature — Illusion", effectstest.OracleSparkDoubl, nil)
	effectstest.ResolveWithCopyChoice(t, g, walker)
	if n := copyA2Loyalty(t, g, double); n != 8 {
		t.Errorf("Spark Double entered with loyalty %d, want 8", n)
	}
}
