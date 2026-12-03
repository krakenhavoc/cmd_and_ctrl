package testss82m

import (
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 gap7 f173, seam S7-12 (#6479): the Un rule-bending one-offs.

const (
	s712BuriedOgreOracle = "d21cd679-b25c-4ff7-b65f-d2fd371b35cb"
	s712BloodPoetOracle  = "c74655d1-25a2-4208-8507-95fccff2a694"
	s712BearOracle       = "d89dfaa3-13ff-4336-97eb-592aaeb682d2"
)

func TestS712CardsAreFull(t *testing.T) {
	for id, name := range map[string]string{
		s712BuriedOgreOracle: "Buried Ogre", s712BloodPoetOracle: "Blood Poet", s712BearOracle: "Bear with Set's Mechanic",
	} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered %v, spec %+v", name, ok, spec.Name)
		}
	}
}

// --- Buried Ogre ------------------------------------------------------

// s712OgreTable seats two players; seat 0's deck holds `ogres` Buried Ogres.
func s712OgreTable(t *testing.T, ogres int) (*game.Game, []uuid.UUID) {
	t.Helper()
	g := game.NewGame()
	var ids []uuid.UUID
	for i := range 2 {
		cards := make([]game.Card, 20)
		for j := range cards {
			cards[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if i == 0 {
			for range ogres {
				c := game.Card{InstanceID: uuid.New(), Name: "Buried Ogre", TypeLine: "Creature — Zombie Ogre",
					ManaCost: "{1}{B}{B}{B}", OracleID: s712BuriedOgreOracle, Power: 6, Toughness: 4}
				ids = append(ids, c.InstanceID)
				cards = append(cards, c)
			}
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), cards); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	return g, ids
}

func s712OgrePrompts(g *game.Game, who uuid.UUID) []*game.PendingChoice {
	var out []*game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Kind == game.PendingChoiceConfirm && c.Chooser == who {
			out = append(out, c)
		}
	}
	return out
}

// "You may begin the game with Buried Ogre in your graveyard. If you do, you
// lose 1 life." Asked before the deal, one question a copy; the deal waits;
// a yes puts that copy in the graveyard (never the library or the hand) and
// costs 1 life, a no leaves the copy in the deck.
func TestBuriedOgreBeginsTheGameInTheGraveyard(t *testing.T) {
	g, _ := s712OgreTable(t, 2)
	me, opp := g.Seats[0], g.Seats[1]
	if g.PendingDealSeat == nil || me.Hand.Size() != 0 {
		t.Fatal("the deal did not wait for the question")
	}
	if got := s712OgrePrompts(g, opp.ID); len(got) != 0 {
		t.Fatalf("the opponent was asked %d questions", len(got))
	}
	prompts := s712OgrePrompts(g, me.ID)
	if len(prompts) != 2 {
		t.Fatalf("%d questions, want one for each Buried Ogre", len(prompts))
	}
	life := me.Life
	accepted, declined := prompts[0].Source, prompts[1].Source
	if err := g.ResolveConfirm(prompts[0].ID, me.ID, true); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat == nil {
		t.Fatal("the deal went on with a question still open")
	}
	if err := g.ResolveConfirm(prompts[1].ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil || me.Hand.Size() != 7 {
		t.Fatalf("the deal did not go on: pending %v, hand %d", g.PendingDealSeat, me.Hand.Size())
	}
	if !me.Graveyard.Contains(accepted) || me.Library.Contains(accepted) || me.Hand.Contains(accepted) {
		t.Fatal("the accepted Buried Ogre is not (only) in the graveyard")
	}
	if me.Graveyard.Contains(declined) || !(me.Library.Contains(declined) || me.Hand.Contains(declined)) {
		t.Fatal("the declined Buried Ogre left the deck")
	}
	if me.Life != life-1 {
		t.Fatalf("life %d, want %d", me.Life, life-1)
	}
	if me.Library.Size()+me.Hand.Size() != 21 {
		t.Fatalf("library %d + hand %d, want 21 cards left in the deck", me.Library.Size(), me.Hand.Size())
	}
	// The question is asked once: keeping hands does not ask again.
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	if len(s712OgrePrompts(g, me.ID)) != 0 {
		t.Fatal("asked again after the deal")
	}
}

func TestBuriedOgreDeclinedChangesNothing(t *testing.T) {
	g, ids := s712OgreTable(t, 1)
	me := g.Seats[0]
	life := me.Life
	prompts := s712OgrePrompts(g, me.ID)
	if len(prompts) != 1 || prompts[0].Source != ids[0] {
		t.Fatalf("questions %d", len(prompts))
	}
	if err := g.ResolveConfirm(prompts[0].ID, me.ID, false); err != nil {
		t.Fatal(err)
	}
	if g.PendingDealSeat != nil || me.Graveyard.Size() != 0 || me.Life != life {
		t.Fatalf("pending %v, graveyard %d, life %d (was %d)", g.PendingDealSeat, me.Graveyard.Size(), me.Life, life)
	}
}

func TestBuriedOgreAbsentAsksNothing(t *testing.T) {
	g, _ := s712OgreTable(t, 0)
	if g.PendingDealSeat != nil || g.Seats[0].Hand.Size() != 7 {
		t.Fatal("a deck without Buried Ogre waited")
	}
}

// --- Blood Poet -------------------------------------------------------

func s712Poet(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	poet := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Blood Poet", TypeLine: "Creature — Vampire Cleric", ManaCost: "{2}{B}",
		OracleID: s712BloodPoetOracle, Power: 3, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	return g, me, opp, poet
}

func s712Sparks(g *game.Game, p *game.Player) int {
	n := 0
	g.ReadSnapshot(func() { n = p.Counters[effects.CounterSpark] })
	return n
}

// +1 gives you a spark counter and lifelink; one spark ability a turn; only
// as a sorcery.
func TestBloodPoetPlusOneGivesASparkCounterAndLifelink(t *testing.T) {
	g, me, _, poet := s712Poet(t)
	// The draw step is not a sorcery window.
	if err := g.ActivateCatalogAbility(me.ID, poet, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a spark ability was activated outside a main phase")
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, poet, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("+1: %v", err)
	}
	if got := s712Sparks(g, me); got != 1 {
		t.Fatalf("spark counters %d after paying +1, want 1", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.HasEffectiveKeyword(t, g, poet, "lifelink") {
		t.Fatal("no lifelink")
	}
	// One spark ability per turn: neither may be activated again.
	g.WithWriteLock(func() { me.Counters[effects.CounterSpark] = 5 })
	if err := g.ActivateCatalogAbility(me.ID, poet, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("a second +1 this turn")
	}
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	if err := g.ActivateCatalogAbility(me.ID, poet, 1, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}}); err == nil {
		t.Fatal("a −3 after a +1 this turn")
	}
}

// −3 spends three of your spark counters (and can't be paid with fewer); the
// opponent discards a card of their choice and you gain life equal to its
// mana value.
func TestBloodPoetMinusThreeDiscardsAndGainsLife(t *testing.T) {
	g, me, opp, poet := s712Poet(t)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() {
		if me.Counters == nil {
			me.Counters = map[string]int{}
		}
		me.Counters[effects.CounterSpark] = 2
	})
	target := []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	err := g.ActivateCatalogAbility(me.ID, poet, 1, game.ActivateAbilityParams{Strict: true, Targets: target})
	if !errors.Is(err, game.ErrInsufficientPlayerCounters) {
		t.Fatalf("−3 with two spark counters: err %v, want ErrInsufficientPlayerCounters", err)
	}
	// Not an opponent: you.
	g.WithWriteLock(func() { me.Counters[effects.CounterSpark] = 4 })
	if err := g.ActivateCatalogAbility(me.ID, poet, 1, game.ActivateAbilityParams{Strict: true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}}}); err == nil {
		t.Fatal("−3 targeted its own controller")
	}
	opp.Hand.Cards = nil
	big := effectstest.HandCardOf(g, opp, "Big Spell", "Sorcery", "{3}{R}", "")
	effectstest.HandCardOf(g, opp, "Cheap Spell", "Instant", "{U}", "")
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, poet, 1, game.ActivateAbilityParams{Strict: true, Targets: target}); err != nil {
		t.Fatalf("−3: %v", err)
	}
	if got := s712Sparks(g, me); got != 1 {
		t.Fatalf("spark counters %d after paying −3 from 4, want 1", got)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, opp.ID, big)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(big) {
		t.Fatal("the chosen card was not discarded")
	}
	if me.Life != life+4 {
		t.Fatalf("life %d, want %d: the discarded card's mana value", me.Life, life+4)
	}
}

// --- Bear with Set's Mechanic -----------------------------------------

// Aggressive: after the first combat phase of your turn there is an
// additional combat phase, and only creatures with aggressive may attack in
// it.
func TestBearWithSetsMechanicHasAnAggressiveCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	opp := g.Seats[(seat+1)%len(g.Seats)]
	bear := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bear with Set's Mechanic", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		OracleID: s712BearOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	plain := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Plain Bear", TypeLine: "Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	if !effectstest.HasEffectiveKeyword(t, g, bear, "aggressive") || !effectstest.HasEffectiveKeyword(t, g, bear, "vigilance") {
		t.Fatal("the bear lacks vigilance or aggressive")
	}
	effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
	first, turn := g.Turn.PhaseID, g.Turn.Seq
	// In the first combat both may attack.
	if err := g.DeclareAttacker(plain, opp.ID); err != nil {
		t.Fatalf("the plain creature can't attack in the first combat: %v", err)
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("the bear can't attack in the first combat: %v", err)
	}
	second := s712NextDeclareAttackers(t, g, first, turn)
	if err := g.DeclareAttacker(plain, opp.ID); err == nil {
		t.Fatal("a creature without aggressive attacked in the aggressive combat")
	}
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("the bear can't attack in the aggressive combat: %v", err)
	}
	// Only one additional combat: the turn moves on to a main phase.
	for g.Turn.Seq == turn && game.PhaseOf(g.Turn.Step) == game.PhaseCombat {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.Seq != turn || game.PhaseOf(g.Turn.Step) == game.PhaseCombat || g.Turn.PhaseID == second {
		t.Fatalf("after the aggressive combat: turn %d step %v", g.Turn.Seq, g.Turn.Step)
	}
}

// Without a permanent with aggressive there is no additional combat, and an
// opponent's aggressive creature gives you none.
func TestAggressiveIsOnlyOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	opp := g.Seats[(seat+1)%len(g.Seats)]
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Bear with Set's Mechanic", TypeLine: "Creature — Bear", ManaCost: "{1}{G}",
		OracleID: s712BearOracle, Power: 2, Toughness: 2, Owner: opp.ID, Controller: opp.ID,
	})
	effectstest.AdvanceToDeclareAttackersOf(t, g, seat)
	turn := g.Turn.Seq
	combats := 0
	last := 0
	for g.Turn.Seq == turn {
		if game.PhaseOf(g.Turn.Step) == game.PhaseCombat && g.Turn.PhaseID != last {
			combats++
			last = g.Turn.PhaseID
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if combats != 1 {
		t.Fatalf("%d combat phases on a turn whose player controls no aggressive permanent", combats)
	}
}

// s712NextDeclareAttackers walks to the declare attackers step of the next
// combat phase of this turn, failing if the turn ends first.
func s712NextDeclareAttackers(t *testing.T, g *game.Game, from, turn int) int {
	t.Helper()
	for i := 0; i < 40; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
		if g.Turn.Seq != turn {
			t.Fatal("the turn ended without an additional combat phase")
		}
		if g.Turn.Step == game.StepDeclareAttackers && g.Turn.PhaseID != from {
			return g.Turn.PhaseID
		}
	}
	t.Fatal("never reached the additional combat")
	return 0
}
