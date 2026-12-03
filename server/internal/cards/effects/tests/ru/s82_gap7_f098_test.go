package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f098_test.go — GAP7 batch f098 (#6479): Alchemy cards.

const (
	f098MoltenImpact = "d419b184-3f2a-4287-937d-2218119ef743"
	f098ShoveAside   = "b7749034-08ae-420f-9259-f6927ef00226"
	f098Scorchwing   = "9b2826a1-d701-4e11-ba58-6d79a8312156"
	f098Cultivator   = "d35954f1-93c6-4574-9dcf-66de69645a16"
	f098Mothrider    = "7fd0fe87-81d6-48b8-8d04-a233ed446d0f"
	f098Dryad        = "858be62a-0fb0-48ba-ae95-3c583771fed3"
	f098Ursaguana    = "46e57f8f-e742-4913-b19e-80f57623ce38"
	f098Analyst      = "d23f3868-657d-4cbc-b7cf-4d77f0f2c642"
	f098Scrapper     = "4e5b0a2a-8fe2-459a-a9c9-12f612679146"
)

func TestF098CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{f098MoltenImpact: "Molten Impact", f098ShoveAside: "Shove Aside",
		f098Scorchwing: "Magmatic Scorchwing", f098Cultivator: "Forceful Cultivator", f098Mothrider: "Mothrider Cavalry",
		f098Dryad: "Sproutwatch Dryad", f098Ursaguana: "Rampaging Ursaguana", f098Analyst: "Thought-String Analyst",
		f098Scrapper: "Junkyard Scrapper"} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func TestF098MoltenImpactNotesExcessAndTheBoonDamagesAnOpposingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	big := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 5, 5)
	effectstest.CastCatalogSpell(t, g, "Molten Impact", "Sorcery", f098MoltenImpact, []game.TargetRef{{Kind: game.TargetCard, ID: big}})
	effectstest.PassPriorityAroundTable(t, g)
	if f098Boons(me) != 0 {
		t.Fatal("no excess damage, so no boon")
	}
	small := effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.CastCatalogSpell(t, g, "Molten Impact", "Sorcery", f098MoltenImpact, []game.TargetRef{{Kind: game.TargetCard, ID: small}})
	effectstest.PassPriorityAroundTable(t, g)
	if f098Boons(me) != 1 || me.Emblems.Cards[0].ChosenNumber != 3 {
		t.Fatalf("want one boon noting 3, got %d", f098Boons(me))
	}
	third := effectstest.B12Creature(g, opp.ID, "Titan", "Creature — Giant", 6, 8)
	f098Cast(t, g, "Stand-in", "Instant")
	effectstest.PickTriggerTarget(t, g, me.ID, third)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, third); got != 3 {
		t.Errorf("the boon dealt %d damage, want the noted 3", got)
	}
	if f098Boons(me) != 0 {
		t.Error("the boon should be spent")
	}
}

func f098Boons(p *game.Player) int {
	if p.Emblems == nil {
		return 0
	}
	return len(p.Emblems.Cards)
}

func f098Cast(t *testing.T, g *game.Game, name, typeLine string) uuid.UUID {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: "{1}",
		Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

func TestF098ShoveAsideHasFlashOnlyWhenYouAreNotTheStartingPlayer(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	if g.Turn.Step == game.StepPrecombatMain || g.Turn.Step == game.StepPostcombatMain {
		t.Skip("the catalog game starts in a main phase; flash is not observable")
	}
	target := effectstest.B12Creature(g, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)].ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "R")
	g.StartingSeat = g.Turn.ActiveSeat
	if _, err := effectstest.CastFromHandErr(g, me, "Shove Aside", "Sorcery", "{R}", f098ShoveAside,
		game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}}); err == nil {
		t.Fatal("the starting player cast a sorcery outside a main phase")
	}
	g.StartingSeat = (g.Turn.ActiveSeat + 1) % len(g.Seats)
	if _, err := effectstest.CastFromHandErr(g, me, "Shove Aside", "Sorcery", "{R}", f098ShoveAside,
		game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}}}); err != nil {
		t.Fatalf("a player who is not the starting player may cast it as though it had flash: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.Pr6Marked(g, target); got != 2 && got != -1 {
		t.Errorf("target damage %d, want it dealt 3 (a 2/2 dies)", got)
	}
}

func f098Library(p *game.Player, cards ...game.Card) []uuid.UUID {
	return effectstest.GsSetLibrary(p, cards...)
}

func TestF098ScorchwingShootsOnlyWithNoNonbasicLandInTheLibrary(t *testing.T) {
	for _, tc := range []struct {
		name string
		lib  []game.Card
		hit  bool
	}{
		{"basic lands only", []game.Card{{Name: "Forest", TypeLine: "Basic Land — Forest"}, {Name: "Bolt", TypeLine: "Instant"}}, true},
		{"a nonbasic land", []game.Card{{Name: "Forest", TypeLine: "Basic Land — Forest"}, {Name: "Cave", TypeLine: "Land"}}, false},
		{"an empty library", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			f098Library(me, tc.lib...)
			life := opp.Life
			effectstest.CastCatalogSpell(t, g, "Magmatic Scorchwing", "Creature — Dragon", f098Scorchwing, nil)
			effectstest.PassPriorityAroundTable(t, g)
			if tc.hit {
				effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
				effectstest.PassPriorityAroundTable(t, g)
			}
			if got := life - opp.Life; (got == 3) != tc.hit {
				t.Errorf("damage %d, want %v", got, tc.hit)
			}
		})
	}
}

func TestF098CultivatorCostsTwoLessWithNoLandInHandAndFetchesATappedBasic(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	f098Library(me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"})
	forest := me.Library.Cards[0].InstanceID
	effectstest.B06AddMana(me, "G", "G")
	if _, err := effectstest.CastFromHandErr(g, me, "Forceful Cultivator", "Creature — Snake Shaman", "{2}{G}{G}", f098Cultivator,
		game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("{G}{G} should pay with no land card in hand: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	search := effectstest.ChkB1OpenSearch(g)
	if search == nil {
		t.Fatal("no search prompt")
	}
	if err := g.ResolveSearchLibrary(search.ID, me.ID, []uuid.UUID{forest}); err != nil {
		t.Fatal(err)
	}
	c, ok := effectstest.BattlefieldCard(g, forest)
	if !ok || !c.Tapped {
		t.Errorf("the basic land should be on the battlefield tapped (%v, %+v)", ok, c.Tapped)
	}
}

func TestF098CultivatorCostsFullWithALandInHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	f098Hand := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
	me.Hand.PushTop(f098Hand)
	effectstest.B06AddMana(me, "G", "G")
	if _, err := effectstest.CastFromHandErr(g, me, "Forceful Cultivator", "Creature — Snake Shaman", "{2}{G}{G}", f098Cultivator,
		game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("{G}{G} paid for it with a land card in hand")
	}
}

func TestF098MothriderCostsTwoLessWithOnlyItsOwnNameInHandAndPumpsOthers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	me.Hand.Cards = nil
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mothrider Cavalry", TypeLine: "Creature — Human Samurai", Owner: me.ID, Controller: me.ID})
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.B06AddMana(me, "W", "W")
	if _, err := effectstest.CastFromHandErr(g, me, "Mothrider Cavalry", "Creature — Human Samurai", "{2}{W}{W}", f098Mothrider,
		game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("{W}{W} should pay when the only other creature card is another Mothrider Cavalry: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.CurrentPower(t, g, bear); p != 3 {
		t.Errorf("the Bear has power %d, want 3", p)
	}
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", Owner: me.ID, Controller: me.ID})
	effectstest.B06AddMana(me, "W", "W")
	if _, err := effectstest.CastFromHandErr(g, me, "Mothrider Cavalry", "Creature — Human Samurai", "{2}{W}{W}", f098Mothrider,
		game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("{W}{W} paid with a different creature card in hand")
	}
}

func TestF098SproutwatchDryadGainsKeywordsFromCreaturesAndHandCards(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	dryad := effectstest.B12Push(g, me.ID, "Sproutwatch Dryad", "Creature — Dryad", f098Dryad, 3, 3)
	me.Hand.Cards = nil
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Flier", TypeLine: "Creature — Bird", Keywords: []string{"flying"}, Owner: me.ID, Controller: me.ID})
	b := effectstest.B12Creature(g, me.ID, "Trampler", "Creature — Beast", 2, 2)
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, b).Keywords = []string{"trample"}
		g.RecomputeLayersIfStaleLocked()
	})
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AssertKeywords(t, g, dryad, "flying", "trample")
}

func TestF098UrsaguanaGrowsByTwoPerAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ursa := effectstest.B12Push(g, me.ID, "Rampaging Ursaguana", "Creature — Bear Lizard Mutant", f098Ursaguana, 4, 4)
	effectstest.DeclareAttack(t, g, opp.ID, ursa)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.CurrentPower(t, g, ursa); p != 6 {
		t.Errorf("power %d after one attack, want 6", p)
	}
	effectstest.NextTurnOfMine(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, ursa)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.CurrentPower(t, g, ursa); p != 8 {
		t.Errorf("power %d after two attacks, want 8", p)
	}
}

func TestF098AnalystExilesFaceDownLosesLifeAndGrantsAnyTypePlay(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.B12Push(g, me.ID, "Thought-String Analyst", "Creature — Human Wizard", f098Analyst, 2, 2)
	ids := f098Library(opp, game.Card{Name: "Filler", TypeLine: "Sorcery"}, game.Card{Name: "Top Spell", TypeLine: "Sorcery", ManaCost: "{2}{U}{B}"})
	life := me.Life
	effectstest.AdvanceToMainOf(t, g, 1)
	for i := 0; i < 80 && effectstest.LatestPickTarget(g, me.ID) == nil; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ids[1]) {
		t.Fatal("the top card was not exiled")
	}
	if me.Life != life-4 {
		t.Errorf("life %d, want %d: the mana value of the exiled card", me.Life, life-4)
	}
	perm := effectstest.ExiledPermission(g, ids[1])
	if perm.Player != me.ID || !perm.AnyType {
		t.Errorf("%+v: its controller may play it with mana of any type", perm)
	}
}

func TestF098ScrapperExilesALesserNonlandArtifactWhenANontokenArtifactEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "Junkyard Scrapper", "Creature — Goblin Artificer", f098Scrapper, 3, 3)
	ids := f098Library(me,
		game.Card{Name: "Big Rock", TypeLine: "Artifact", ManaCost: "{4}"},
		game.Card{Name: "Small Rock", TypeLine: "Artifact", ManaCost: "{1}"},
		game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}"})
	effectstest.AdvanceToMain(t, g)
	rock := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: rock, Name: "Medium Rock", TypeLine: "Artifact", ManaCost: "{2}", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, rock, game.CastSpellParams{}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(ids[1]) {
		t.Fatal("the only lesser nonland artifact card was not exiled")
	}
	if g.Exile.Contains(ids[0]) || g.Exile.Contains(ids[2]) {
		t.Error("a greater artifact or a non-artifact was exiled")
	}
	perm := effectstest.ExiledPermission(g, ids[1])
	if perm.Player != me.ID || !perm.CastOnly {
		t.Errorf("%+v: you may cast it", perm)
	}
}
