package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_15_test.go — S82 GAP9 seam S9-15 (#6479): spell marks, tallies
// and stamped facts, and the h026–h027 cards built on it.

const (
	s915EtaliOracle     = "7e8e28e4-8df4-45bf-a338-e5a6a30348e7"
	s915RunnerOracle    = "c1d8b17f-7a21-479f-9907-2276a035e289"
	s915BloodrageOracle = "fde9e060-68ae-469f-9ab4-25fccac78568"
	s915LupineOracle    = "a0494d84-06c8-4a79-a9bc-ff4e16bbc68e"
	s915ChampionsOracle = "628c2561-8464-49b1-bdaf-5d19f639bbd3"
	s915TwentyOracle    = "bb5d563f-ca42-4315-a4b7-d83482066103"
	s915HalanaOracle    = "65b9b9f2-f356-4ede-88dc-b191af2dc1e3"
)

func s915Active(g *game.Game) (*game.Player, *game.Player) {
	me := g.Seats[g.Turn.ActiveSeat]
	return me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func s915Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 16; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

func s915RegisteredFull(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

type s915Pool struct{ cards []game.Card }

func (p s915Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p s915Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func s915WithPool(t *testing.T, cards ...game.Card) {
	t.Helper()
	prev := game.CatalogCardPool
	game.CatalogCardPool = s915Pool{cards: cards}
	t.Cleanup(func() { game.CatalogCardPool = prev })
}

func s915InExile(g *game.Game, name string) (game.Card, bool) {
	for _, c := range g.Exile.Cards {
		if c.Name == name {
			return c, true
		}
	}
	return game.Card{}, false
}

// --- Etali, Primal Garden ----------------------------------------------

func TestS915EtaliPrimalGardenIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915EtaliOracle, "Etali, Primal Garden")
}

// Actualize: {1} less for each spell cast this game that was not from the
// starting deck. With none it needs all seven mana; with three, four do.
func TestS915EtaliActualizeCountsSpellsNotFromTheStartingDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	etali := effectstest.HandCardFull(me, "Etali, Primal Garden", "Legendary Creature — Elder Dinosaur", "{6}{G}", s915EtaliOracle, []string{"G"})
	effectstest.B06AddMana(me, "G", "G", "G", "G")
	if err := g.CastSpell(me.ID, etali, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Etali was cast for four mana with no spells from outside the starting deck")
	}
	g.WithWriteLock(func() { me.NonDeckSpellsCast = 3 })
	if err := g.CastSpell(me.ID, etali, game.CastSpellParams{Strict: true}); err != nil {
		t.Fatalf("Etali for four mana after three non-deck spells: %v", err)
	}
}

// Entering conjures a random Dinosaur from the catalog into exile, face up,
// and it may be cast this turn for free; a non-Dinosaur is never drawn.
func TestS915EtaliConjuresADinosaurIntoExileToCastFree(t *testing.T) {
	s915WithPool(t,
		game.Card{Name: "Pool Dinosaur", TypeLine: "Creature — Dinosaur", ManaCost: "{3}{G}{G}", OracleID: "pool-dino", Power: 5, Toughness: 5},
		game.Card{Name: "Pool Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", OracleID: "pool-bear", Power: 2, Toughness: 2},
	)
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "Etali, Primal Garden", "Legendary Creature — Elder Dinosaur", "{6}{G}", s915EtaliOracle, game.CastSpellParams{})
	s915Settle(t, g, me.ID)
	dino, ok := s915InExile(g, "Pool Dinosaur")
	if !ok || !dino.Conjured || dino.Owner != me.ID || dino.FaceDown {
		t.Fatalf("no face-up conjured Pool Dinosaur of mine in exile (%+v)", dino)
	}
	if _, ok := s915InExile(g, "Pool Bear"); ok {
		t.Fatal("a non-Dinosaur was conjured")
	}
	if err := g.CastSpell(me.ID, dino.InstanceID, game.CastSpellParams{FromZone: "exile", Strict: true}); err != nil {
		t.Fatalf("free cast of the conjured Dinosaur with an empty pool: %v", err)
	}
	s915Settle(t, g, me.ID)
	if !g.Battlefield.Contains(dino.InstanceID) {
		t.Fatal("the Dinosaur did not resolve onto the battlefield")
	}
}

// --- The Caffeinated Runner ----------------------------------------------

func TestS915CaffeinatedRunnerIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915RunnerOracle, "The Caffeinated Runner")
}

func s915Foods(g *game.Game, owner uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.Name == "Food" {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

func s915Tapped(g *game.Game, id uuid.UUID) bool {
	c, _ := effectstest.BattlefieldCard(g, id)
	return c.Tapped
}

// Entering makes a Food. Sacrificing it gives the target haste, and the
// first time that creature becomes tapped this turn it untaps; the second
// time it stays tapped.
func TestS915CaffeinatedRunnerUntapsTheTargetTheNextTimeItTaps(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	runner := effectstest.CastFromHandForTest(t, g, me, "The Caffeinated Runner", "Legendary Creature — Elemental Gamer", "{1}{R}{W}", s915RunnerOracle, game.CastSpellParams{})
	s915Settle(t, g, me.ID)
	if n := len(s915Foods(g, me.ID)); n != 1 {
		t.Fatalf("%d Foods after the Runner entered, want 1", n)
	}
	bear := effectstest.PushVanillaCreature(g, me.ID, "My Bear", 2, 2)
	if err := g.ActivateCatalogAbility(me.ID, runner, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}, SacrificeIDs: s915Foods(g, me.ID), Strict: true,
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	s915Settle(t, g, me.ID)
	if len(s915Foods(g, me.ID)) != 0 {
		t.Fatal("the Food was not sacrificed")
	}
	c, _ := effectstest.BattlefieldCard(g, bear)
	if !slices.Contains(game.EffectiveOf(&c).Abilities, "haste") {
		t.Fatal("the target did not gain haste")
	}
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(bear) })
	s915Settle(t, g, me.ID)
	if s915Tapped(g, bear) {
		t.Fatal("the creature stayed tapped the first time")
	}
	g.WithWriteLock(func() { _ = g.TapTargetForEffect(bear) })
	s915Settle(t, g, me.ID)
	if !s915Tapped(g, bear) {
		t.Fatal("the creature untapped a second time; the trigger is for the next tap only")
	}
}

// With no Food the ability can't be activated.
func TestS915CaffeinatedRunnerNeedsAFood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	runner := effectstest.B27Push(g, me.ID, "The Caffeinated Runner", "Legendary Creature — Elemental Gamer", s915RunnerOracle, "{1}{R}{W}", 3, 2)
	if err := g.ActivateCatalogAbility(me.ID, runner, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: runner}}, Strict: true,
	}); err == nil {
		t.Fatal("activated without a Food to sacrifice")
	}
}

// --- Bloodrage Alpha --------------------------------------------------------

func TestS915BloodrageAlphaIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915BloodrageOracle, "Bloodrage Alpha")
}

// The boon mode: the next Wolf spell gains the enters trigger, and the
// creature it becomes fights the chosen creature an opponent controls. The
// boon is used up.
func TestS915BloodrageAlphaBoonGivesAWolfSpellAFightingEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Bloodrage Alpha", "Creature — Wolf", "{3}{R}", s915BloodrageOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt for Bloodrage Alpha's enters trigger")
	}
	effectstest.AnswerMode(t, g, c, me.ID, 1)
	s915Settle(t, g, me.ID)
	var has bool
	g.ReadSnapshot(func() { has = g.PlayerHasBoonForEffect(me.ID) })
	if !has {
		t.Fatal("no boon after the second mode")
	}
	// A non-Wolf spell does not use it.
	effectstest.CastFromHandForTest(t, g, me, "A Bear", "Creature — Bear", "{1}{G}", "", game.CastSpellParams{})
	s915Settle(t, g, me.ID)
	g.ReadSnapshot(func() { has = g.PlayerHasBoonForEffect(me.ID) })
	if !has {
		t.Fatal("a Bear spell used the boon")
	}
	wolf := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: wolf, Name: "A Wolf", TypeLine: "Creature — Wolf", ManaCost: "{2}{G}",
			Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	})
	if err := g.CastSpell(me.ID, wolf, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the Wolf: %v", err)
	}
	for i := 0; i < 6 && effectstest.LatestPickTarget(g, me.ID) == nil; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
		effectstest.PassPriorityAroundTable(t, g)
	}
	p := effectstest.LatestPickTarget(g, me.ID)
	if p == nil {
		t.Fatal("the Wolf's granted enters trigger asked for no target")
	}
	if !effectstest.HasID(p.PickTargetCards, theirs) || p.PickTargetMin != 0 {
		t.Fatalf("pick: %v min %d, want up to one creature I don't control", p.PickTargetCards, p.PickTargetMin)
	}
	effectstest.PickCard(t, g, me.ID, theirs)
	s915Settle(t, g, me.ID)
	if !g.Battlefield.Contains(wolf) {
		t.Fatal("the Wolf is not on the battlefield")
	}
	if g.Battlefield.Contains(theirs) {
		t.Error("the Wolf did not fight their Bear")
	}
	g.ReadSnapshot(func() { has = g.PlayerHasBoonForEffect(me.ID) })
	if has {
		t.Error("the boon was not used up")
	}
}

// The fight mode: another Wolf I control fights a creature I don't control.
func TestS915BloodrageAlphaFightMode(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	wolf := effectstest.B27Push(g, me.ID, "My Wolf", "Creature — Wolf", "", "{2}{G}", 3, 3)
	effectstest.CastFromHandForTest(t, g, me, "Bloodrage Alpha", "Creature — Wolf", "{3}{R}", s915BloodrageOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no mode prompt")
	}
	effectstest.AnswerMode(t, g, c, me.ID, 0)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, wolf)
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickCard(t, g, me.ID, theirs)
	s915Settle(t, g, me.ID)
	if g.Battlefield.Contains(theirs) {
		t.Error("their Bear survived the fight with a 3/3 Wolf")
	}
	if w, _ := effectstest.BattlefieldCard(g, wolf); w.DamageMarked != 2 {
		t.Errorf("my Wolf has %d damage, want 2", w.DamageMarked)
	}
}

// --- Lupine Harbingers ---------------------------------------------------

func TestS915LupineHarbingersIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915LupineOracle, "Lupine Harbingers")
}

// Foretold, then cast after two more of my turns have begun: two counters.
// Cast from hand: none.
func TestS915LupineHarbingersCountsTurnsSinceItWasForetold(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	card := effectstest.HandCardForTest(me, "Lupine Harbingers", "Creature — Wolf", s915LupineOracle)
	me.ManaPool.AddMana(game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	if err := g.PerformSpecialAction(me.ID, card, game.SpecialActionForetell, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("foretell: %v", err)
	}
	g.WithWriteLock(func() {
		g.Turn.Seq++
		me.TurnsBegun += 2
	})
	if err := g.CastSpell(me.ID, card, game.CastSpellParams{FromZone: "exile", AlternativeCost: game.AltCostKeyForetell}); err != nil {
		t.Fatalf("cast the foretold card: %v", err)
	}
	s915Settle(t, g, me.ID)
	if n := effectstest.CounterCount(g, card, game.CounterPlusOne); n != 2 {
		t.Fatalf("%d +1/+1 counters, want 2", n)
	}
	hand := effectstest.CastFromHandForTest(t, g, me, "Lupine Harbingers", "Creature — Wolf", "{3}{G}", s915LupineOracle, game.CastSpellParams{})
	s915Settle(t, g, me.ID)
	if n := effectstest.CounterCount(g, hand, game.CounterPlusOne); n != 0 {
		t.Fatalf("%d +1/+1 counters on one cast from hand, want 0", n)
	}
}

// --- Champions of Tyr ----------------------------------------------------

func TestS915ChampionsOfTyrIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915ChampionsOracle, "Champions of Tyr")
}

func s915CastCreature(t *testing.T, g *game.Game, p *game.Player, name string, power, toughness int) uuid.UUID {
	t.Helper()
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
			Power: power, Toughness: toughness, Owner: p.ID, Controller: p.ID})
	})
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
	return id
}

// The boon marks the next creature spell; as it enters its controller picks
// the counter (lifelink here), and the boon is used up: the creature after it
// gets no choice.
func TestS915ChampionsOfTyrBoonCounterIsChosenAsItEnters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "Champions of Tyr", "Creature — Angel Knight", "{2}{W}{W}", s915ChampionsOracle, game.CastSpellParams{})
	s915Settle(t, g, me.ID)
	var has bool
	g.ReadSnapshot(func() { has = g.PlayerHasBoonForEffect(me.ID) })
	if !has {
		t.Fatal("no boon after Champions of Tyr entered")
	}
	bear := s915CastCreature(t, g, me, "Bear One", 2, 2)
	var pick *game.PendingChoice
	for i := 0; i < 8 && pick == nil; i++ {
		effectstest.PassPriorityAroundTable(t, g)
		pick = effectstest.LatestOptionPickFor(g, me.ID)
	}
	if pick == nil {
		t.Fatal("no counter choice as the creature entered")
	}
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the choice was asked before the creature entered")
	}
	if len(pick.PickOptions) != 3 {
		t.Fatalf("%d options, want 3 (+1/+1, flying, lifelink)", len(pick.PickOptions))
	}
	effectstest.AnswerOptionPick(t, g, me.ID, 2)
	s915Settle(t, g, me.ID)
	if n := effectstest.CounterCount(g, bear, game.CounterLifelink); n != 1 {
		t.Fatalf("%d lifelink counters, want 1", n)
	}
	if effectstest.CounterCount(g, bear, game.CounterPlusOne) != 0 || effectstest.CounterCount(g, bear, game.CounterFlying) != 0 {
		t.Error("a counter that was not chosen was put on")
	}
	g.ReadSnapshot(func() { has = g.PlayerHasBoonForEffect(me.ID) })
	if has {
		t.Fatal("the boon was not used up")
	}
	second := s915CastCreature(t, g, me, "Bear Two", 2, 2)
	s915Settle(t, g, me.ID)
	if !g.Battlefield.Contains(second) || effectstest.LatestOptionPickFor(g, me.ID) != nil {
		t.Fatal("a second creature was offered a counter")
	}
}

// --- Twenty Lessons --------------------------------------------------------

func TestS915TwentyLessonsIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915TwentyOracle, "Twenty Lessons")
}

func s915Outside(p *game.Player, name string) (game.Card, bool) {
	if p.Sideboard == nil {
		return game.Card{}, false
	}
	for _, c := range p.Sideboard.Cards {
		if c.Name == name {
			return c, true
		}
	}
	return game.Card{}, false
}

// The only Lesson in the pool has X in its cost: it is put outside the game
// as my card, cast free during the resolution, and its X is 3 though 0 was
// announced. A non-Lesson is never drawn.
func TestS915TwentyLessonsCastsARandomLessonWithXThree(t *testing.T) {
	s915WithPool(t,
		game.Card{Name: "Pool Lesson", TypeLine: "Sorcery — Lesson", ManaCost: "{X}{R}", OracleID: "pool-lesson"},
		game.Card{Name: "Pool Sorcery", TypeLine: "Sorcery", ManaCost: "{X}{R}", OracleID: "pool-sorcery"},
	)
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "Twenty Lessons", "Sorcery", "{3}", s915TwentyOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	lesson, ok := s915Outside(me, "Pool Lesson")
	if !ok || lesson.Owner != me.ID || lesson.CardCopy {
		t.Fatalf("no Pool Lesson card of mine outside the game (%+v)", lesson)
	}
	if _, ok := s915Outside(me, "Pool Sorcery"); ok {
		t.Fatal("a non-Lesson was drawn")
	}
	if err := g.CastSpell(me.ID, lesson.InstanceID, game.CastSpellParams{FromZone: "outside", Strict: true}); err != nil {
		t.Fatalf("free cast of the Lesson with an empty pool: %v", err)
	}
	item := g.StackMeta[lesson.InstanceID]
	if item == nil {
		t.Fatal("the Lesson is not on the stack")
	}
	if item.XValue != 3 {
		t.Fatalf("X is %d, want 3", item.XValue)
	}
}

// The cast is an instruction: the prompt can't be declined while the Lesson
// can be cast.
func TestS915TwentyLessonsCastIsNotOptional(t *testing.T) {
	s915WithPool(t, game.Card{Name: "Pool Lesson", TypeLine: "Sorcery — Lesson", ManaCost: "{1}{R}", OracleID: "pool-lesson"})
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "Twenty Lessons", "Sorcery", "{3}", s915TwentyOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	var prompt *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == me.ID && c.Kind == game.PendingChoiceResolutionCast {
			prompt = c
		}
	}
	if prompt == nil {
		t.Fatal("no resolution cast prompt")
	}
	if !prompt.MustCast {
		t.Error("the cast offer is optional")
	}
}

// --- Halana and Alena and Gisa and Geralf -------------------------------

func TestS915HalanaIsRegisteredFull(t *testing.T) {
	s915RegisteredFull(t, s915HalanaOracle, "Halana and Alena and Gisa and Geralf")
}

// At the beginning of combat four cards are milled; the creature card among
// them is cast from the graveyard, and "when you do" makes it a hasty Zombie
// that enters with three +1/+1 counters (Halana's power).
func TestS915HalanaCastsAMilledCreatureAsAHastyZombieWithCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s915Active(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.B27Push(g, me.ID, "Halana and Alena and Gisa and Geralf", "Legendary Creature — Human Ranger Wizard", s915HalanaOracle, "{R}{G}{U}{B}", 3, 5)
	ogre := uuid.New()
	g.WithWriteLock(func() {
		for i := 0; i < 3; i++ {
			me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Filler Sorcery", TypeLine: "Sorcery", ManaCost: "{1}", Owner: me.ID, Controller: me.ID})
		}
		me.Library.PushTop(game.Card{InstanceID: ogre, Name: "Gray Ogre", TypeLine: "Creature — Ogre", ManaCost: "{2}{R}",
			Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	})
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	var prompt *game.PendingChoice
	for i := 0; i < 8 && prompt == nil; i++ {
		for _, c := range g.PendingChoices {
			if c != nil && c.Chooser == me.ID && c.Kind == game.PendingChoiceResolutionCast {
				prompt = c
			}
		}
		if prompt == nil {
			effectstest.PassPriorityAroundTable(t, g)
		}
	}
	if prompt == nil {
		t.Fatal("no offer to cast a milled creature")
	}
	if !me.Graveyard.Contains(ogre) || me.Graveyard.Size() < 4 {
		t.Fatalf("the mill did not put four cards, the Ogre among them, into the graveyard (%d)", me.Graveyard.Size())
	}
	effectstest.B06AddMana(me, "R", "R", "R")
	if err := g.CastSpell(me.ID, ogre, game.CastSpellParams{FromZone: "graveyard", AlternativeCost: game.AltCostKeyGrantedCost}); err != nil {
		t.Fatalf("cast the Ogre from the graveyard: %v", err)
	}
	s915Settle(t, g, me.ID)
	c, ok := effectstest.BattlefieldCard(g, ogre)
	if !ok {
		t.Fatal("the Ogre is not on the battlefield")
	}
	eff := game.EffectiveOf(&c)
	if !slices.Contains(eff.Abilities, "haste") {
		t.Error("the Ogre did not gain haste")
	}
	if !slices.Contains(eff.Subtypes, "Zombie") || !slices.Contains(eff.Subtypes, "Ogre") {
		t.Errorf("subtypes %v, want Ogre and Zombie", eff.Subtypes)
	}
	if n := effectstest.CounterCount(g, ogre, game.CounterPlusOne); n != 3 {
		t.Errorf("%d +1/+1 counters, want 3", n)
	}
}
