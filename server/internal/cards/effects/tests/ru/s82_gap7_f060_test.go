package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f060_test.go — Unknown Event, S82 gap7 batch f060 (#6479).

const (
	f060Incisor   = "dc25033c-4863-4619-886f-7b9976ae1c7c"
	f060Charm     = "50e3540f-963f-4c91-a205-c2f8259a969e"
	f060Isamaru   = "c22cb20a-f280-4e47-9556-ca8b465f9b17"
	f060Jeska     = "852d2a7f-5082-4668-978d-51776cad2cfd"
	f060JitteTop  = "6ca93de3-b2b0-435c-8a35-fb5518a12c25"
	f060TopOfJitt = "Jitte and Divining Top"
)

func TestF060EveryBuiltCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f060Incisor: "Incisor Steed", f060Charm: "Innistrad Charm", f060Isamaru: "Isamaru and Yoshimaru",
		f060Jeska: "Jeska and Kamahl", f060JitteTop: "Jitte and Divining Top",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v name=%q completeness=%s caveats=%v", name, ok, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f060Cast(t *testing.T, g *game.Game, p *game.Player, c game.Card, params game.CastSpellParams) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	if err := g.CastSpell(p.ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func TestF060IncisorSteedNeedsThreeArtifactsAndAnOpponentWithPoison(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	steed := effectstest.B12Push(g, me.ID, "Incisor Steed", "Artifact Creature — Phyrexian Horse", f060Incisor, 1, 4)
	if p := effectstest.EffectivePower(t, g, steed); p != 1 {
		t.Fatalf("power = %d, want 1", p)
	}
	// The Steed is one artifact; add two.
	effectstest.B12Push(g, me.ID, "Rock", "Artifact", "", 0, 0)
	effectstest.B12Push(g, me.ID, "Rock", "Artifact", "", 0, 0)
	if p := effectstest.EffectivePower(t, g, steed); p != 1 {
		t.Errorf("power with three artifacts and no poison = %d, want 1", p)
	}
	_ = g.AddPlayerCounter(opp.ID, game.CounterPoison, 3)
	if p := effectstest.EffectivePower(t, g, steed); p != 4 {
		t.Errorf("power with three artifacts and three poison = %d, want 4", p)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, steed, "vigilance") {
		t.Error("no vigilance")
	}
}

func TestF060InnistradCharmAllThreeBullets(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	zombie := effectstest.PushCatalogGraveyardCard(me, "Walker", "Creature — Zombie", "", 2, 2)
	bear := effectstest.PushCatalogGraveyardCard(me, "Bear", "Creature — Bear", "", 2, 2)
	for i := 0; i < 3; i++ {
		effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	}
	cast := func(mode int, targets []game.TargetRef) {
		effectstest.B10AddMana(me, "B", "C")
		f060Cast(t, g, me, game.Card{Name: "Innistrad Charm", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: f060Charm},
			game.CastSpellParams{Strict: true, Modes: []int{mode}, Targets: targets})
		effectstest.PassPriorityAroundTable(t, g)
	}
	hand := me.Hand.Size()
	cast(0, effectstest.CardTarget(bear))
	if !me.Hand.Contains(bear) || me.Hand.Size() != hand+1 {
		t.Errorf("a non-Zombie: hand %d (want %d), contains=%v", me.Hand.Size(), hand+1, me.Hand.Contains(bear))
	}
	hand = me.Hand.Size()
	cast(0, effectstest.CardTarget(zombie))
	if !me.Hand.Contains(zombie) || me.Hand.Size() != hand+2 {
		t.Errorf("a Zombie draws too: hand %d (want %d)", me.Hand.Size(), hand+2)
	}
	// Human Frailty.
	human := effectstest.B12Creature(g, opp.ID, "Villager", "Creature — Human Peasant", 1, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.B10AddMana(me, "B", "C")
	if err := f060CastErr(g, me, game.CastSpellParams{Strict: true, Modes: []int{2}, Targets: effectstest.CardTarget(ogre)}); err == nil {
		t.Error("Human Frailty took a non-Human")
	}
	cast(2, effectstest.CardTarget(human))
	if g.Battlefield.Contains(human) {
		t.Error("the Human survived")
	}
	// Duress: the opponent holds a creature, a land and a noncreature spell.
	opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Beast", TypeLine: "Creature — Beast", Owner: opp.ID, Controller: opp.ID})
	opp.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Mountain", TypeLine: "Basic Land — Mountain", Owner: opp.ID, Controller: opp.ID})
	bolt := uuid.New()
	opp.Hand.PushTop(game.Card{InstanceID: bolt, Name: "Bolt", TypeLine: "Instant", Owner: opp.ID, Controller: opp.ID})
	effectstest.B10AddMana(me, "B", "C")
	f060Cast(t, g, me, game.Card{Name: "Innistrad Charm", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: f060Charm},
		game.CastSpellParams{Strict: true, Modes: []int{1}, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenPick(t, g)
	offered := map[uuid.UUID]bool{}
	for _, id := range pick.DiscardOptions {
		offered[id] = true
	}
	if !offered[bolt] {
		t.Errorf("Duress did not offer the noncreature, nonland card")
	}
	for _, cc := range opp.Hand.Cards {
		if (cc.Name == "Beast" || cc.Name == "Mountain") && offered[cc.InstanceID] {
			t.Errorf("Duress offered %s", cc.Name)
		}
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{bolt}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(bolt) {
		t.Error("the noncreature, nonland card is still in the opponent's hand")
	}
}

func f060CastErr(g *game.Game, p *game.Player, params game.CastSpellParams) error {
	c := game.Card{InstanceID: uuid.New(), Name: "Innistrad Charm", TypeLine: "Sorcery", ManaCost: "{1}{B}", OracleID: f060Charm, Owner: p.ID, Controller: p.ID}
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	return g.CastSpell(p.ID, c.InstanceID, params)
}

func TestF060IsamaruGrowsForLegendsAndOneDrops(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	iy := effectstest.B12Push(g, me.ID, "Isamaru and Yoshimaru", "Legendary Creature — Dog", f060Isamaru, 2, 2)
	enter := func(name, typeLine, mana string) {
		effectstest.B10AddMana(me, "W", "W", "W", "W")
		f060Cast(t, g, me, game.Card{Name: name, TypeLine: typeLine, ManaCost: mana, Power: 1, Toughness: 1}, game.CastSpellParams{Strict: true})
		effectstest.PassPriorityAroundTable(t, g)
	}
	enter("Two Drop", "Creature — Bear", "{1}{W}")
	if got := effectstest.CounterCount(g, iy, game.CounterPlusOne); got != 0 {
		t.Fatalf("counters after a mana value 2 creature = %d, want 0", got)
	}
	enter("One Drop", "Creature — Bear", "{W}")
	if got := effectstest.CounterCount(g, iy, game.CounterPlusOne); got != 1 {
		t.Errorf("counters after a mana value 1 creature = %d, want 1", got)
	}
	enter("Big Legend", "Legendary Creature — Bear", "{2}{W}{W}")
	if got := effectstest.CounterCount(g, iy, game.CounterPlusOne); got != 2 {
		t.Errorf("counters after a legendary creature = %d, want 2", got)
	}
	// Not for a creature an opponent controls, and not for a noncreature permanent.
	effectstest.B10AddMana(me, "W")
	f060Cast(t, g, me, game.Card{Name: "Cheap Relic", TypeLine: "Artifact", ManaCost: "{W}"}, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, iy, game.CounterPlusOne); got != 2 {
		t.Errorf("a mana value 1 artifact grew it: %d", got)
	}
}

func TestF060JeskaPingsOnlyOpponentsBattlesAndPlaneswalkers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	jk := effectstest.PushCatalogPermanent(g, me.ID, "Jeska and Kamahl", "Legendary Creature — Human Barbarian Warrior", f060Jeska, false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	pw := effectstest.P1g2Planeswalker(g, opp.ID, 5)
	if err := g.ActivateCatalogAbility(me.ID, jk, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("targeted a creature")
	}
	if err := g.ActivateCatalogAbility(me.ID, jk, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Error("targeted its own controller")
	}
	life := effectstest.LifeOf(g, opp.ID)
	if err := g.ActivateCatalogAbility(me.ID, jk, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatalf("activate on an opponent: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("opponent life = %d, want %d", got, life-2)
	}
	effectstest.P1g3Untap(g, jk)
	if err := g.ActivateCatalogAbility(me.ID, jk, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(pw)}); err != nil {
		t.Fatalf("activate on a planeswalker: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, pw, game.CounterLoyalty); got != 3 {
		t.Errorf("loyalty = %d, want 3", got)
	}
	for _, kw := range []string{"haste", "first strike"} {
		if !effectstest.HasKeywordOnBattlefield(t, g, jk, kw) {
			t.Errorf("no %s", kw)
		}
	}
}

func TestF060JitteAndTopBanksTwoCountersAndSpendsThem(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	jt := effectstest.PushCatalogPermanent(g, me.ID, f060TopOfJitt, "Legendary Artifact — Equipment", f060JitteTop, false)
	effectstest.B10AddMana(me, "C")
	if err := g.ActivateCatalogAbility(me.ID, jt, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}); err != nil {
		t.Fatalf("equip: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.Pr7bAttack(t, g, opp.ID, bear)
	effectstest.Pr7bDamageStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, jt, game.CounterCharge); got != 2 {
		t.Fatalf("charge counters = %d, want 2", got)
	}
	// Mode 0: gain 2 life.
	life := effectstest.LifeOf(g, me.ID)
	if err := g.ActivateCatalogAbility(me.ID, jt, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{0}}); err != nil {
		t.Fatalf("gain 2 life: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.LifeOf(g, me.ID); got != life+2 {
		t.Errorf("life = %d, want %d", got, life+2)
	}
	// Mode 2: tap, draw, tuck.
	top := effectstest.P8LibraryTop(g, me, game.Card{Name: "Drawn", TypeLine: "Sorcery", Owner: me.ID, Controller: me.ID})
	if err := g.ActivateCatalogAbility(me.ID, jt, 0, game.ActivateAbilityParams{Strict: true, Modes: []int{2}}); err != nil {
		t.Fatalf("tap, draw, tuck: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(top) {
		t.Error("the top card was not drawn")
	}
	if g.Battlefield.Contains(jt) {
		t.Error("the artifact is still on the battlefield")
	}
	if n := me.Library.Size(); n == 0 || me.Library.Cards[n-1].InstanceID != jt {
		t.Errorf("the artifact is not on top of its owner's library")
	}
}
