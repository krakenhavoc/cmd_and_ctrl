package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Second Stage of Magic Design and The Horizon Seeker (S82 gap8 g024, seam
// S8-12): keywords and ability words read off oracle text.

const (
	secondStageOracle   = "951f6b64-81f6-438a-a28e-dfdab127d20c"
	horizonSeekerOracle = "e6b3188b-3648-4fbb-866a-766e50e79c3b"
)

func TestSecondStageAndHorizonSeekerAreFull(t *testing.T) {
	for _, oracle := range []string{secondStageOracle, horizonSeekerOracle} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: %+v", oracle, spec)
		}
	}
}

func installKeywordTexts(t *testing.T) {
	effectstest.InstallOracleFacts(t, effectstest.FakeOracleFacts{
		"flyer":  {Name: "Flyer", Text: "Flying", Keywords: []string{"Flying"}},
		"lander": {Name: "Lander", Text: "Landfall — Whenever a land you control enters, draw a card.", Keywords: []string{"Landfall"}},
		"scryer": {Name: "Scryer", Text: "Scry 2.", Keywords: []string{"Scry"}},
		"aura":   {Name: "Aura", Text: "Enchant creature", Keywords: []string{"Enchant"}},
		"plain":  {Name: "Plain", Text: "Draw a card."},
	})
}

func secondStageCast(t *testing.T, g *game.Game, me *game.Player, oracle string) int {
	t.Helper()
	before := me.Hand.Size()
	effectstest.CastCatalogSpell(t, g, oracle, "Sorcery", oracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return me.Hand.Size() - before
}

func TestSecondStageDrawsOnlyForANewKeyword(t *testing.T) {
	installKeywordTexts(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.Msc18Library(me, 10)
	effectstest.PushCatalogPermanent(g, me.ID, "Second Stage of Magic Design", "Enchantment", secondStageOracle, false)
	bird := effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, bird).Keywords = []string{"flying"} })
	g.BumpLayerVersionForTest()

	if n := secondStageCast(t, g, me, "lander"); n != 1 {
		t.Errorf("landfall, new: drew %d, want 1", n)
	}
	if n := secondStageCast(t, g, me, "flyer"); n != 0 {
		t.Errorf("flying, shared with the Bird: drew %d, want 0", n)
	}
	if n := secondStageCast(t, g, me, "plain"); n != 0 {
		t.Errorf("no keyword: drew %d, want 0", n)
	}
	// The resolved Lander is now a card in my graveyard: landfall is shared.
	if n := secondStageCast(t, g, me, "lander"); n != 0 {
		t.Errorf("landfall, now in the graveyard: drew %d, want 0", n)
	}
}

func TestTheHorizonSeekerCountsDifferentKeywordNames(t *testing.T) {
	installKeywordTexts(t)
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	seeker := effectstest.PushCatalogPermanent(g, me.ID, "The Horizon Seeker", "Legendary Creature — Human Gamer", horizonSeekerOracle, false)
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, seeker)
		c.Power, c.Toughness, c.OracleID = 0, 0, horizonSeekerOracle
	})
	pt := func() int {
		g.BumpLayerVersionForTest()
		return effectstest.LayeredCard(t, g, seeker).Effective().Power
	}
	if got := pt(); got != 1 {
		t.Fatalf("alone: power %d, want 1 (horsemanship)", got)
	}
	bird := effectstest.B12Creature(g, me.ID, "Bird", "Creature — Bird", 1, 1)
	other := effectstest.B12Creature(g, me.ID, "Other Bird", "Creature — Bird", 1, 1)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, bird).Keywords = []string{"flying", "trample"}
		effectstest.FindBattlefieldCardForTest(g, other).Keywords = []string{"flying"}
	})
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bat", 1, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, theirs).Keywords = []string{"lifelink"} })
	if got := pt(); got != 3 {
		t.Fatalf("with flying and trample: power %d, want 3", got)
	}
	aura := effectstest.B12Permanent(g, me.ID, "Aura", "Enchantment — Aura")
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, aura).OracleID = "aura"
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Scryer", TypeLine: "Sorcery", OracleID: "scryer", Owner: me.ID, Controller: me.ID})
		me.Graveyard.PushTop(game.Card{InstanceID: uuid.New(), Name: "Lander", TypeLine: "Creature — Elf", OracleID: "lander", Owner: me.ID, Controller: me.ID})
	})
	if got := pt(); got != 4 {
		t.Fatalf("with a scry sorcery in the graveyard (enchant and a creature card not counted): power %d, want 4", got)
	}
}
