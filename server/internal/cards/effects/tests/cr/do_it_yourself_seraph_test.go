package testscr

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// do_it_yourself_seraph_test.go — Do-It-Yourself Seraph and S82 seam S11-01
// (game/text_box_grant.go): the attack trigger's linked exile, and the
// exiled cards' text boxes on the Seraph — a static over other creatures,
// a mana ability, a keyword — gone when the card leaves exile.

const (
	diySeraphOracle      = "d69a899e-a77b-40eb-a9e0-2d9c5056122d"
	diyAkromasMemorial   = "967e8b3f-8266-4d9a-a38b-d0e10184e1e4"
	diySolRingOracle     = "6ad8011d-3471-4369-9d68-b264cc027487"
	diySeraphTypeLine    = "Artifact Creature — Cyborg Angel"
	diyMemorialTypeLine  = "Legendary Artifact"
	diyMemorialName      = "Akroma's Memorial"
	diySolRingName       = "Sol Ring"
	diyBearTypeLine      = "Creature — Bear"
	diyDeathtouchArtName = "Deathtouch Gizmo"
)

func TestDoItYourselfSeraphIsFull(t *testing.T) {
	spec, ok := effects.Lookup(diySeraphOracle)
	if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("want Full with no caveats, got %v %v (registered %v)", spec.Completeness, spec.Caveats, ok)
	}
}

// diySeraphTable is the Seraph under the active seat, a bear beside it and
// an opposing bear, with a library holding Akroma's Memorial and a Forest.
func diySeraphTable(t *testing.T) (g *game.Game, me, opp *game.Player, seraph, bear, theirBear, memorial uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me = g.Seats[g.Turn.ActiveSeat]
	opp = g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ids := effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: diyMemorialName, TypeLine: diyMemorialTypeLine, ManaCost: "{7}", OracleID: diyAkromasMemorial})
	memorial = ids[1]
	seraph = effectstest.GaPut(g, me.ID, "Do-It-Yourself Seraph", diySeraphTypeLine, diySeraphOracle)
	bear = effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "My Bear", TypeLine: diyBearTypeLine, Power: 2, Toughness: 2})
	theirBear = effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Their Bear", TypeLine: diyBearTypeLine, Power: 2, Toughness: 2})
	return g, me, opp, seraph, bear, theirBear, memorial
}

// diyExileLinked exiles `id` linked to the Seraph object, as its attack
// trigger does.
func diyExileLinked(t *testing.T, g *game.Game, seraph, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		c, ok := g.LookupCardForEffect(seraph)
		if !ok {
			t.Fatal("no Seraph")
		}
		if err := g.ExileLinkedForEffect(game.ObjectRef{ID: seraph, Epoch: c.ObjectEpoch}, id); err != nil {
			t.Fatalf("exile linked: %v", err)
		}
	})
}

func TestDoItYourselfSeraphAttackExilesAnArtifactAndHasItsTextBox(t *testing.T) {
	g, me, opp, seraph, bear, theirBear, memorial := diySeraphTable(t)
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "trample") {
		t.Fatal("the bear has trample before anything was exiled")
	}
	effectstest.DeclareAttack(t, g, opp.ID, seraph)
	effectstest.PassPriorityAroundTable(t, g)
	ask := effectstest.SearchChoiceFor(g, me.ID)
	if ask == nil {
		t.Fatal("no search prompt after the Seraph attacked")
	}
	if effectstest.SearchOptionNamed(g, ask, "Forest") != uuid.Nil {
		t.Error("a non-artifact card was offered")
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, diyMemorialName)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(memorial)
	if !ok || !effectstest.AssistCardInZone(g, memorial, game.ZoneExile) || c.ExiledWith.ID != seraph {
		t.Fatalf("the Memorial is not exiled with the Seraph (in exile %v, link %v)",
			effectstest.AssistCardInZone(g, memorial, game.ZoneExile), c.ExiledWith)
	}
	// "Creatures you control have ..." is the Seraph's now, and "you" is
	// the Seraph's controller.
	for _, kw := range []string{"trample", "haste", "first strike", "protection from red"} {
		if !effectstest.EffectiveAbilitiesContain(t, g, bear, kw) {
			t.Errorf("my bear lacks %s: %v", kw, effectstest.EffectiveAbilities(t, g, bear))
		}
		if !effectstest.EffectiveAbilitiesContain(t, g, seraph, kw) {
			t.Errorf("the Seraph lacks %s", kw)
		}
		if effectstest.EffectiveAbilitiesContain(t, g, theirBear, kw) {
			t.Errorf("the opponent's bear has %s", kw)
		}
	}
	// The card leaving exile ends the lend at once.
	g.WithWriteLock(func() {
		if err := g.PutCardIntoGraveyardForEffect(memorial); err != nil {
			t.Fatalf("move: %v", err)
		}
	})
	if effectstest.EffectiveAbilitiesContain(t, g, bear, "trample") {
		t.Error("the bear still has trample after the Memorial left exile")
	}
}

func TestDoItYourselfSeraphLendsManaAbilitiesAndKeywordsOfEachExiledCard(t *testing.T) {
	g, me, _, seraph, _, _, _ := diySeraphTable(t)
	sol := effectstest.PushGraveyardTyped(me, diySolRingName, "Artifact")
	gizmo := effectstest.PushGraveyardTyped(me, diyDeathtouchArtName, "Artifact Creature — Construct", "deathtouch")
	g.WithWriteLock(func() {
		for i := range me.Graveyard.Cards {
			if me.Graveyard.Cards[i].InstanceID == sol {
				me.Graveyard.Cards[i].OracleID = diySolRingOracle
			}
		}
	})
	if effectstest.EffectiveAbilitiesContain(t, g, seraph, "deathtouch") {
		t.Fatal("deathtouch before anything was exiled")
	}
	diyExileLinked(t, g, seraph, sol)
	diyExileLinked(t, g, seraph, gizmo)
	if !effectstest.EffectiveAbilitiesContain(t, g, seraph, "deathtouch") {
		t.Errorf("the Seraph lacks the exiled card's deathtouch: %v", effectstest.EffectiveAbilities(t, g, seraph))
	}
	found := false
	g.ReadSnapshot(func() {
		c, _ := g.LookupCardForEffect(seraph)
		for _, m := range game.ManaAbilitiesOf(&c) {
			if strings.Contains(m.Label, "{C}{C}") {
				found = true
			}
		}
	})
	if !found {
		t.Error("the Seraph has no Sol Ring mana ability")
	}
	// A card exiled by something else is not "exiled with this creature".
	other := effectstest.PushGraveyardTyped(me, "Other Gizmo", "Artifact Creature — Construct", "lifelink")
	g.WithWriteLock(func() {
		if err := g.ExileCardForEffect(other); err != nil {
			t.Fatalf("exile: %v", err)
		}
	})
	if effectstest.EffectiveAbilitiesContain(t, g, seraph, "lifelink") {
		t.Error("an unlinked exiled card lends its text box")
	}
}
