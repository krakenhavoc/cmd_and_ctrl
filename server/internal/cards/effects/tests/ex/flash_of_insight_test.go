package testsex

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// flash_of_insight_test.go — #5458 (S82): "Look at the top X cards of your
// library. Put one of them into your hand and the rest on the bottom of
// your library in any order. Flashback—{1}{U}, Exile X blue cards from
// your graveyard."

const flashOfInsightOracle = "9196c8dc-bca6-4c35-949e-8c14a699a41d"

func flashOfInsightGraveyard(g *game.Game, me *game.Player, name, oracle, cost string, colors ...string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, OracleID: oracle, TypeLine: "Instant",
			ManaCost: cost, Colors: colors, Owner: me.ID, Controller: me.ID})
	})
	return id
}

// The clause it was skipped for: flashback with X = 2 exiles exactly two
// blue cards (never itself, never a red one), and the spell looks at the
// top two.
func TestFlashOfInsightFlashbackExilesXBlueCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	spell := flashOfInsightGraveyard(g, me, "Flash of Insight", flashOfInsightOracle, "{X}{1}{U}", "U")
	blueA := flashOfInsightGraveyard(g, me, "Blue A", "", "{U}", "U")
	blueB := flashOfInsightGraveyard(g, me, "Blue B", "", "{1}{U}", "U")
	red := flashOfInsightGraveyard(g, me, "Red", "", "{R}", "R")
	effectstest.PushLibraryTyped(me, "Third", "Sorcery")
	second := effectstest.PushLibraryTyped(me, "Second", "Sorcery")
	first := effectstest.PushLibraryTyped(me, "First", "Sorcery")
	effectstest.FillPoolColored(me, "U", 2)
	for name, p := range map[string]game.CastSpellParams{
		"a red card":       {XValue: 1, AltCostIDs: []uuid.UUID{red}},
		"the spell itself": {XValue: 1, AltCostIDs: []uuid.UUID{spell}},
		"one card for X=2": {XValue: 2, AltCostIDs: []uuid.UUID{blueA}},
	} {
		p.Strict, p.FromZone, p.AlternativeCost = true, "graveyard", "flashback"
		if err := g.CastSpell(me.ID, spell, p); err == nil {
			t.Fatalf("%s: cast accepted", name)
		}
		if !me.Graveyard.Contains(spell) || !me.Graveyard.Contains(blueA) || !me.Graveyard.Contains(red) || me.ManaPool.Total() != 2 {
			t.Fatalf("%s: a refused cast paid something", name)
		}
	}
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "graveyard", AlternativeCost: "flashback",
		XValue: 2, AltCostIDs: []uuid.UUID{blueA, blueB}}); err != nil {
		t.Fatalf("flashback X = 2: %v", err)
	}
	if me.Graveyard.Contains(blueA) || me.Graveyard.Contains(blueB) || !me.Graveyard.Contains(red) {
		t.Fatal("not exactly the two blue cards were exiled")
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, second)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(second) || me.Hand.Contains(first) {
		t.Error("the chosen card of the top two did not reach the hand alone")
	}
	if me.Graveyard.Contains(spell) {
		t.Error("a flashed-back Flash of Insight went to the graveyard instead of exile (CR 702.34a)")
	}
}

// Cast from hand for {X}{1}{U} with X = 3: one of the top three.
func TestFlashOfInsightFromHandLooksAtTheTopX(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: id, Name: "Flash of Insight", OracleID: flashOfInsightOracle, TypeLine: "Instant",
			ManaCost: "{X}{1}{U}", Owner: me.ID, Controller: me.ID})
	})
	effectstest.PushLibraryTyped(me, "Fourth", "Sorcery")
	third := effectstest.PushLibraryTyped(me, "Third", "Sorcery")
	effectstest.PushLibraryTyped(me, "Second", "Sorcery")
	effectstest.PushLibraryTyped(me, "First", "Sorcery")
	effectstest.FillPoolColored(me, "U", 5)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 3}); err != nil {
		t.Fatalf("cast X = 3: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, third)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(third) {
		t.Error("the third card from the top, one of the top X = 3, did not reach the hand")
	}
}
