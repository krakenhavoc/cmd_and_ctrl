package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	f162Monkey = "74fd970e-ccfe-43f0-9a47-6a037b0ecd21"
	f162ABC    = "6e3ffce2-9bdd-4af6-adf5-3788a3e13a52"
)

func TestF162CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{f162Monkey: "Monkey Monkey Monkey", f162ABC: "Now I Know My ABC's"} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestF162DistinctEnglishLettersIn(t *testing.T) {
	if got := effects.DistinctEnglishLettersIn("The quick onyx goblin jumps over the lazy dwarf"); got != 26 {
		t.Errorf("the pangram has %d letters, want 26", got)
	}
	if got := effects.DistinctEnglishLettersIn("Aaa", "bBb", "Ünï"); got != 3 {
		t.Errorf("letters across names = %d, want 3 (a, b, n and none of the accented ones)", got)
	}
	if got := effects.DistinctEnglishLettersIn(); got != 0 {
		t.Errorf("no names have %d letters", got)
	}
	if len(effects.LetterWords()) != 26 || effects.LetterWords()[0] != "A" || effects.LetterWords()[25] != "Z" {
		t.Error("LetterWords is not A to Z")
	}
}

func f162Answer(t *testing.T, g *game.Game, who uuid.UUID, letter string) {
	t.Helper()
	c := effectstest.LatestOptionPickFor(g, who)
	if c == nil {
		t.Fatalf("no as-enters option prompt for %s: %+v", who, g.PendingChoices)
	}
	if len(c.PickOptions) != 26 {
		t.Fatalf("the letter prompt offers %d options, want 26", len(c.PickOptions))
	}
	for i, o := range c.PickOptions {
		if o.Label == letter {
			if err := g.ResolveOptionPick(c.ID, who, i); err != nil {
				t.Fatalf("ResolveOptionPick(%s): %v", letter, err)
			}
			return
		}
	}
	t.Fatalf("%s is not offered", letter)
}

func TestF162MonkeyGetsPlusOnePerNonlandPermanentWithTheLetter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[0], g.Seats[1]
	effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 1, 1)
	effectstest.B12Creature(g, them.ID, "Bat", "Creature — Bat", 1, 1)
	effectstest.B12Creature(g, them.ID, "Wolf", "Creature — Wolf", 1, 1)
	effectstest.B12Permanent(g, me.ID, "Bog", "Basic Land — Swamp")
	monkey := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Monkey Monkey Monkey", TypeLine: "Creature — Monkey", OracleID: f162Monkey, Power: 1, Toughness: 1})
	if p, tough := effectstest.PtOf(t, g, monkey); p != 1 || tough != 1 {
		t.Errorf("before a letter is chosen the Monkey is %d/%d, want 1/1", p, tough)
	}
	f162Answer(t, g, me.ID, "B")
	// Bear and Bat (not the land Bog, not Wolf, not the Monkey itself).
	if p, tough := effectstest.PtOf(t, g, monkey); p != 3 || tough != 3 {
		t.Errorf("with B chosen the Monkey is %d/%d, want 3/3", p, tough)
	}
	effectstest.B12Creature(g, me.ID, "bear cub", "Creature — Bear", 1, 1)
	if p, _ := effectstest.PtOf(t, g, monkey); p != 4 {
		t.Errorf("a new permanent named with a b gave power %d, want 4", p)
	}
}

func TestF162MonkeyCountsItselfForTheLetterM(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	monkey := effectstest.EnterCard(t, g, me.ID, game.Card{Name: "Monkey Monkey Monkey", TypeLine: "Creature — Monkey", OracleID: f162Monkey, Power: 1, Toughness: 1})
	f162Answer(t, g, me.ID, "M")
	if p, tough := effectstest.PtOf(t, g, monkey); p != 2 || tough != 2 {
		t.Errorf("with M chosen the lone Monkey is %d/%d, want 2/2", p, tough)
	}
}

// f162AbcTable seeds the table at the start of my turn with the given
// permanents and runs my upkeep, so the beginning-of-upkeep trigger asks.
func f162AbcTable(t *testing.T, mine, theirs []string) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, them := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.AdvanceToMain(t, g)
	effectstest.B7Put(g, me.ID, "Now I Know My ABC's", "Enchantment", f162ABC, 0, 0)
	for _, n := range mine {
		effectstest.B12Creature(g, me.ID, n, "Creature — Bear", 1, 1)
	}
	for _, n := range theirs {
		effectstest.B12Creature(g, them.ID, n, "Creature — Bear", 1, 1)
	}
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	return g
}

func TestF162AbcsWinsWithAllTwentySixLettersAmongYourPermanents(t *testing.T) {
	g := f162AbcTable(t, []string{"The Quick Onyx Goblin", "Jumps Over The Lazy Dwarf"}, nil)
	if g.State != game.StateEnded || g.Outcome == nil || g.Outcome.Winner != g.Seats[g.Turn.ActiveSeat].ID {
		t.Fatalf("the game did not end with my win: state %v outcome %+v", g.State, g.Outcome)
	}
}

func TestF162AbcsDoesNotWinWithTheLettersSplitAcrossPlayersOrOneMissing(t *testing.T) {
	g := f162AbcTable(t, []string{"The Quick Onyx Goblin"}, []string{"Jumps Over The Lazy Dwarf"})
	if g.State == game.StateEnded {
		t.Error("the game ended with the letters split across two players")
	}
	g = f162AbcTable(t, []string{"The Quick Onyx Goblin", "Jumps Over The Lazy Dwar"}, nil) // no F
	if g.State == game.StateEnded {
		t.Error("the game ended with the letter F missing")
	}
}
