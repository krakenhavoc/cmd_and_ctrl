package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f095_cards_test.go — S82 GAP7 batch f095 (#6479): Alchemy cards of
// Edge of Eternities, Innistrad, Kamigawa and Forgotten Realms.

const (
	f095Stairwurm  = "ff5f333a-9294-4c1f-b3f4-4dfed78c639c"
	f095Serpent    = "37393857-a3a0-4d34-90a9-aba3c7c066b3"
	f095Dismissal  = "2f2a6a57-6919-405b-93df-a1d4c077da0f"
	f095Clomper    = "625fd230-475c-4caf-b2a1-6baf66846d97"
	f095Forces     = "5343ee78-44bd-4a0c-a50b-c54e803b280b"
	f095Sage       = "fbf48312-c94c-4024-a391-fc4e8f6b4638"
	f095Providence = "005354c1-7ee5-498d-87b7-b12cfb9ec12c"
	f095Oura       = "c578ac2f-1d38-4cee-8687-8566373b005d"
	f095Rimekin    = "6e924ac1-c9f1-4fd1-8c44-a933b82151fd"
)

func TestF095CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		f095Stairwurm: "Avoided Stairwurm", f095Serpent: "Banescale Serpent", f095Dismissal: "Machinist's Dismissal",
		f095Clomper: "Opulent Clomper", f095Forces: "Flourishing Forces", f095Sage: "Asymmetry Sage",
		f095Providence: "Providence of Night", f095Oura: "Oura, the Imitator", f095Rimekin: "Reflective Rimekin",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f095LibraryCreatures(p *game.Player, n int, typeLine string) {
	for i := 0; i < n; i++ {
		p.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Creature", TypeLine: typeLine, Power: 1, Toughness: 1, Owner: p.ID, Controller: p.ID})
	}
}

func f095CastCreature(t *testing.T, g *game.Game, me *game.Player, name, oracle, typeLine string, p, tough int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, OracleID: oracle, TypeLine: typeLine, Power: p, Toughness: tough, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell %s: %v", name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func TestF095AvoidedStairwurmShrinksForEachCreatureCardInYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	f095LibraryCreatures(me, 2, "Creature — Elf")
	w := f095CastCreature(t, g, me, "Avoided Stairwurm", f095Stairwurm, "Artifact Creature — Wurm", 5, 5)
	if p := effectstest.PowerOf(t, g, w); p != 3 {
		t.Errorf("with two creature cards in the library the Wurm has power %d, want 3", p)
	}
	f095LibraryCreatures(me, 1, "Creature — Elf")
	g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked() })
	if p := effectstest.PowerOf(t, g, w); p != 2 {
		t.Errorf("with three creature cards in the library the Wurm has power %d, want 2", p)
	}
}

func TestF095MachinistsDismissalCostsOneLessPerArtifactAndCountersANoncreatureSpell(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.PushDiesCreatureForTest(g, me.ID, "Gadget One", "", "Artifact", 0, 0)
	effectstest.PushDiesCreatureForTest(g, me.ID, "Gadget Two", "", "Artifact Creature — Construct", 1, 1)
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Spare Gadget", TypeLine: "Artifact", Owner: me.ID, Controller: me.ID})
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: g.Seats[1].ID}})
	card := game.Card{Name: "Machinist's Dismissal", TypeLine: "Instant", ManaCost: "{4}{U}", OracleID: f095Dismissal}
	// Three artifacts: {4}{U} costs {1}{U} ({U} + one generic).
	if err := effectstest.SocB19CastWithPool(g, me, card, "U", 1, game.CastSpellParams{Targets: effectstest.CardRefs(bolt)}); err == nil {
		t.Fatal("cast for one mana")
	}
	if err := effectstest.SocB19CastWithPool(g, me, card, "U", 2, game.CastSpellParams{Targets: effectstest.CardRefs(bolt)}); err != nil {
		t.Fatalf("cast for {1}{U}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Seats[1].Life != 40 {
		t.Errorf("the countered Bolt dealt damage: opponent has %d", g.Seats[1].Life)
	}
}

func TestF095FlourishingForcesMakesACadetForEveryThreeLifeGained(t *testing.T) {
	for _, tc := range []struct{ gain, want int }{{0, 1}, {2, 1}, {3, 2}, {7, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		if tc.gain > 0 {
			g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, tc.gain) })
		}
		effectstest.CastCatalogSpell(t, g, "Flourishing Forces", "Sorcery", f095Forces, nil)
		effectstest.PassPriorityAroundTable(t, g)
		if n := len(effectstest.SocB19Named(g, me.ID, "Cadet")); n != tc.want {
			t.Errorf("gained %d: %d Cadets, want %d", tc.gain, n, tc.want)
		}
	}
}

func TestF095AsymmetrySageSetsABasePowerOfThreeWhenYouCastAnInstant(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	sage := effectstest.PushDiesCreatureForTest(g, me.ID, "Asymmetry Sage", f095Sage, "Creature — Human Wizard", 0, 2)
	effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle,
		[]game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}})
	effectstest.AnswerPickTarget(t, g, sage)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PowerOf(t, g, sage); p != 3 {
		t.Errorf("the Sage has power %d, want 3", p)
	}
}

func f095Divination(t *testing.T, g *game.Game, cost string) int {
	t.Helper()
	me := g.Seats[0]
	before := me.Hand.Size()
	effectstest.CastSpellWithCost(t, g, "Divination", "Sorcery", effectstest.Msc18DivinationOracle, cost, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return me.Hand.Size() - before
}

func TestF095ProvidenceOfNightCopiesASpellWithHybridManaOnly(t *testing.T) {
	for _, tc := range []struct {
		cost string
		want int
	}{{"{2}{U/R}", 4}, {"{2}{U}", 2}, {"{U/P}{2}{U}", 2}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.ToMain(t, g)
		effectstest.Msc18Library(me, 20)
		f095CastCreature(t, g, me, "Providence of Night", f095Providence, "Legendary Creature — Spirit Avatar", 5, 5)
		if got := f095Divination(t, g, tc.cost); got != tc.want {
			t.Errorf("cost %s: hand grew by %d, want %d", tc.cost, got, tc.want)
		}
	}
}

func TestF095OuraLetsYouLookAtAndCastAFaerieOrInstantOnTopOfYourLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.ToMain(t, g)
	effectstest.PushDiesCreatureForTest(g, me.ID, "Oura, the Imitator", f095Oura, "Legendary Creature — Faerie Noble", 2, 3)
	sorc := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: sorc, Name: "Some Sorcery", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	visible := func() bool {
		var v bool
		g.WithWriteLock(func() { g.RecomputeLayersIfStaleLocked(); v = g.LibraryTopVisibleToLocked(me.ID, me.ID) })
		return v
	}
	if visible() {
		t.Error("a sorcery on top is visible to its owner")
	}
	if err := g.CastSpell(me.ID, sorc, game.CastSpellParams{FromZone: "library", Strict: true}); err == nil {
		t.Error("cast a sorcery from the top of the library")
	}
	bolt := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: bolt, Name: "Lightning Bolt", TypeLine: "Instant", OracleID: effectstest.LightningBoltOracle, Owner: me.ID, Controller: me.ID})
	if !visible() {
		t.Error("an instant on top is not visible to its owner")
	}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{FromZone: "library", Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("cast an instant from the top of the library: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != 37 {
		t.Errorf("opponent life %d, want 37", opp.Life)
	}
	fae := uuid.New()
	me.Library.PushTop(game.Card{InstanceID: fae, Name: "Pixie", TypeLine: "Creature — Faerie", Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	if !visible() {
		t.Error("a Faerie on top is not visible to its owner")
	}
	if err := g.CastSpell(me.ID, fae, game.CastSpellParams{FromZone: "library"}); err != nil {
		t.Fatalf("cast a Faerie from the top of the library: %v", err)
	}
}

func TestF095ReflectiveRimekinBoonCopiesTheNextSmallInstantOrSorcery(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	effectstest.Msc18Library(me, 30)
	f095CastCreature(t, g, me, "Reflective Rimekin", f095Rimekin, "Creature — Elemental Wizard", 3, 2)
	if n := len(me.Emblems.Cards); n != 1 {
		t.Fatalf("boons = %d, want 1", n)
	}
	if got := f095Divination(t, g, "{2}{U}"); got != 4 {
		t.Errorf("the first small sorcery drew %d, want 4 (original and copy)", got)
	}
	if n := len(me.Emblems.Cards); n != 0 {
		t.Errorf("the boon was not used up: %d", n)
	}
	if got := f095Divination(t, g, "{2}{U}"); got != 2 {
		t.Errorf("the second spell drew %d, want 2 (no copy)", got)
	}
}

func TestF095BanescaleSerpentNotesTheMostPrevalentTypeOfEachOpponentLibrary(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	f095LibraryCreatures(opp, 3, "Creature — Elf")
	f095LibraryCreatures(opp, 1, "Creature — Goblin")
	id := effectstest.CastAndResolveCreature(t, g, "Banescale Serpent", "Creature — Serpent", f095Serpent)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, id, game.ProtectionFromCreaturesOfType("Elf")) {
		t.Error("the Serpent has no protection from Elves")
	}
	if effectstest.HasEffectiveKeyword(t, g, id, game.ProtectionFromCreaturesOfType("Goblin")) {
		t.Error("the Serpent has protection from Goblins, which are not the most prevalent")
	}
	_ = me
}

func TestF095OpulentClomperCountsColorsAndGainsARandomColorEachUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.ToMain(t, g)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Opulent Clomper", OracleID: f095Clomper, TypeLine: "Creature — Ouphe", Colors: []string{"G"}, Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.PowerOf(t, g, id); p != 1 {
		t.Errorf("a green Clomper alone has power %d, want 1", p)
	}
	colors := func() int {
		n := 0
		for _, col := range []string{"W", "U", "B", "R", "G"} {
			if c := effectstest.FindBattlefieldCardForTest(g, id); c != nil && c.HasColor(col) {
				n++
			}
		}
		return n
	}
	startTurn := g.Turn.Seq
	for i := 0; i < 400 && !(g.Turn.Seq > startTurn && g.Turn.ActiveSeat == 0 && g.Turn.Step == game.StepUpkeep); i++ {
		effectstest.PassPriorityAroundTable(t, g)
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := colors(); n != 2 {
		t.Fatalf("after one upkeep the Clomper has %d colors, want 2", n)
	}
	if p := effectstest.PowerOf(t, g, id); p != 2 {
		t.Errorf("the two-color Clomper has power %d, want 2", p)
	}
}
