package testsst

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The counters a permanent enters with are not copiable values (CR 707.2): a
// copy of a Spark Double, or of a Dominion Saboteur, that copied a
// planeswalker enters with the printed loyalty and no more (#9033).

func enterAsCopy(t *testing.T, g *game.Game, name, typeLine string, of uuid.UUID) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, name, typeLine, effectstest.OracleByName(name), nil)
	effectstest.ResolveWithCopyChoice(t, g, of)
	return id
}

func wantLoyalty(t *testing.T, g *game.Game, what string, id uuid.UUID, want int) {
	t.Helper()
	if got := effectstest.LoyaltyCount(g, id); got != want {
		t.Errorf("%s has %d loyalty, want %d", what, got, want)
	}
}

func TestSparkDoublesExtraLoyaltyIsNotCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	walker := effectstest.SemestersEndWalker(g, me.ID, "Walker", "Legendary Planeswalker — Test", 6, 2, 0, 0)
	double := enterAsCopy(t, g, "Spark Double", "Creature — Illusion", walker)
	wantLoyalty(t, g, "Spark Double", double, 7)
	impostor := enterAsCopy(t, g, "Clever Impersonator", "Creature — Shapeshifter", double)
	wantLoyalty(t, g, "a copy of Spark Double", impostor, 6)
	second := enterAsCopy(t, g, "Spark Double", "Creature — Illusion", double)
	wantLoyalty(t, g, "a Spark Double copying a Spark Double", second, 7)
}

// Printed loyalty and the extra counter are one placement: Doubling Season
// doubles the sum, and Pir adds one to it, not one to each part.
func TestSparkDoublesLoyaltyIsOnePlacement(t *testing.T) {
	for name, want := range map[string]int{"Doubling Season": 8, "Pir, Imaginative Rascal": 5, "Oath of Gideon": 5} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			walker := effectstest.SemestersEndWalker(g, me.ID, "Walker", "Legendary Planeswalker — Test", 3, 3, 0, 0)
			effectstest.SeedReplacementPermanent(g, effectstest.OracleByName(name), name, me.ID)
			wantLoyalty(t, g, "Spark Double", enterAsCopy(t, g, "Spark Double", "Creature — Illusion", walker), want)
		})
	}
}

// A walker with no printed loyalty is not given a starting one, so Spark
// Double's counter and Oath of Gideon's are ordinary "enters with" counters.
func TestSparkDoubleOfAWalkerWithNoLoyaltyGetsBothCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	jeska := effectstest.SemestersEndWalker(g, me.ID, "Jeska", "Legendary Planeswalker — Jeska", 0, 3, 0, 0)
	effectstest.SeedReplacementPermanent(g, effectstest.OracleByName("Oath of Gideon"), "Oath of Gideon", me.ID)
	wantLoyalty(t, g, "Spark Double", enterAsCopy(t, g, "Spark Double", "Creature — Illusion", jeska), 2)
}

// With two different counter replacements the controller orders them once (CR
// 616.1), and the loyalty is placed once.
func TestSparkDoublesLoyaltyAsksOnceForTheOrder(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	walker := effectstest.SemestersEndWalker(g, me.ID, "Walker", "Legendary Planeswalker — Test", 3, 3, 0, 0)
	for _, name := range []string{"Doubling Season", "Pir, Imaginative Rascal"} {
		effectstest.SeedReplacementPermanent(g, effectstest.OracleByName(name), name, me.ID)
	}
	double := enterAsCopy(t, g, "Spark Double", "Creature — Illusion", walker)
	asked := 0
	for i := 0; i < 8; i++ {
		p := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceReplacementOrder, me.ID)
		if p == nil {
			break
		}
		asked++
		if err := g.ResolveReplacementOrder(p.ID, me.ID, p.ReplacementEffectIDs); err != nil {
			t.Fatal(err)
		}
	}
	if got := effectstest.LoyaltyCount(g, double); asked != 1 || (got != 9 && got != 10) {
		t.Errorf("asked %d times, %d loyalty; want one question and 9 or 10", asked, got)
	}
}

func TestDominionSaboteursCopiedCountersAreNotCopied(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	walker := effectstest.SemestersEndWalker(g, me.ID, "Walker", "Legendary Artifact Planeswalker — Test", 6, 2, 0, 0)
	saboteur := enterAsCopy(t, g, "Dominion Saboteur", "Creature — Shapeshifter", walker)
	wantLoyalty(t, g, "Dominion Saboteur", saboteur, 8)
	wantLoyalty(t, g, "a copy of Dominion Saboteur", enterAsCopy(t, g, "Clever Impersonator", "Creature — Shapeshifter", saboteur), 6)
}
