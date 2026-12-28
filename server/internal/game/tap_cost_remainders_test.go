package game

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

// tap_cost_remainders_test.go — tap42 (#8099): a multicoloured creature
// tapped for convoke pays the symbol the caster's lands can't.

const (
	testTap42Convoke = "test-tap42-convoke-spell"
	testTap42Forest  = "test-tap42-forest"
	testTap42IslandC = "test-tap42-convoke-island"
)

// tap42ConvokeBoard is seat 0's precombat main with a convoke spell of
// `cost` in hand and `lands` basics of `oracle` (a Forest or an Island).
func tap42ConvokeBoard(t *testing.T, cost, oracle string, lands int) (*Game, *Player, uuid.UUID, []uuid.UUID) {
	t.Helper()
	prevTap := CatalogTapPermanentsCost
	CatalogTapPermanentsCost = func(key string) *TapPermanentsCost {
		if key == testTap42Convoke {
			return convokeForTest()
		}
		if prevTap != nil {
			return prevTap(key)
		}
		return nil
	}
	t.Cleanup(func() { CatalogTapPermanentsCost = prevTap })
	withCatalogHook(t, func(oracleID string) []ManaAbilityShape {
		switch oracleID {
		case testTap42Forest:
			return []ManaAbilityShape{{TapCost: true, Produced: "{G}", Label: "Add {G}"}}
		case testTap42IslandC:
			return []ManaAbilityShape{{TapCost: true, Produced: "{U}", Label: "Add {U}"}}
		}
		return nil
	})
	g := newActiveGame(t)
	me := g.Seats[0]
	advanceTo(t, g, StepPrecombatMain)
	var ids []uuid.UUID
	for i := 0; i < lands; i++ {
		ids = append(ids, pushBattlefieldForTest(g, me.ID, "Basic", "Basic Land", oracle))
	}
	c := NewCard("Convoke Spell", me.ID)
	c.TypeLine = "Sorcery"
	c.ManaCost = cost
	c.OracleID = testTap42Convoke
	me.Hand.PushTop(c)
	return g, me, c.InstanceID, ids
}

func tap42Convoker(g *Game, me *Player, colours ...string) uuid.UUID {
	return pushTypedTestCard(g, Card{Name: "Convoker", TypeLine: "Creature — Elf", Owner: me.ID, Controller: me.ID,
		Power: 1, Toughness: 1, Colors: colours})
}

func tap42Price(t *testing.T, g *Game, me *Player, spell uuid.UUID, taps []uuid.UUID) string {
	t.Helper()
	var card Card
	for _, c := range me.Hand.Cards {
		if c.InstanceID == spell {
			card = c
		}
	}
	price, err := g.PriceCastForEffect(me.ID, card, CastSpellParams{TapIDs: taps})
	if err != nil {
		t.Fatalf("price: %v", err)
	}
	return price.Total.String()
}

// Guardian of Vitu-Ghazi ({6}{G}{W}, convoke) with seven Forests and a
// green-white creature: it pays the {W}, the Forests the {6}{G}.
func TestConvokeMulticolourCreaturePaysTheSymbolTheLandsCant(t *testing.T) {
	g, me, spell, forests := tap42ConvokeBoard(t, "{6}{G}{W}", testTap42Forest, 7)
	gw := tap42Convoker(g, me, "G", "W")
	if got := tap42Price(t, g, me, spell, []uuid.UUID{gw}); got != "{6}{G}" {
		t.Errorf("price with the green-white creature tapped = %s, want {6}{G}", got)
	}
	if err := g.CastSpell(me.ID, spell, CastSpellParams{Strict: true, AutoTap: true, TapIDs: []uuid.UUID{gw}}); err != nil {
		t.Fatalf("convoked Guardian with seven Forests: %v", err)
	}
	if !g.Stack.Contains(spell) {
		t.Fatal("the cast is not on the stack")
	}
	if n := untappedOf(g, forests); n != 0 {
		t.Errorf("%d Forests untapped, want all seven spent on {6}{G}", n)
	}
	if n := me.ManaPool.Total(); n != 0 {
		t.Errorf("%d mana floating, want none", n)
	}
}

// The order the cost is written in no longer decides it.
func TestConvokeMulticolourCreatureEitherCostOrder(t *testing.T) {
	for _, cost := range []string{"{1}{G}{U}", "{1}{U}{G}"} {
		t.Run(cost, func(t *testing.T) {
			g, me, spell, _ := tap42ConvokeBoard(t, cost, testTap42IslandC, 2)
			gu := tap42Convoker(g, me, "G", "U")
			if err := g.CastSpell(me.ID, spell, CastSpellParams{Strict: true, AutoTap: true, TapIDs: []uuid.UUID{gu}}); err != nil {
				t.Fatalf("%s with a green-blue convoker and two Islands: %v", cost, err)
			}
		})
	}
}

// Guard: a remainder payable as the matching leaves it keeps the
// matching's set. With Forests and an Island, {1}{G}{U} under the
// green-blue creature is priced {1}{U} as before.
func TestConvokeKeepsTheMatchingsSetWhenItPays(t *testing.T) {
	g, me, spell, _ := tap42ConvokeBoard(t, "{1}{G}{U}", testTap42IslandC, 2)
	gu := tap42Convoker(g, me, "G", "U")
	if got := tap42Price(t, g, me, spell, []uuid.UUID{gu}); got != "{1}{U}" {
		t.Errorf("price = %s, want the matching's {1}{U}", got)
	}
}

// Guard: a mono-coloured creature has one symbol to pay, and with no
// mana to pay any remainder the price is the matching's.
func TestConvokeMonoColouredAndUnpayableUnchanged(t *testing.T) {
	g, me, spell, _ := tap42ConvokeBoard(t, "{6}{G}{W}", testTap42Forest, 0)
	gw := tap42Convoker(g, me, "G", "W")
	if got := tap42Price(t, g, me, spell, []uuid.UUID{gw}); got != "{6}{W}" {
		t.Errorf("price with no lands = %s, want the matching's {6}{W}", got)
	}
	g2, me2, spell2, _ := tap42ConvokeBoard(t, "{6}{G}{W}", testTap42Forest, 7)
	g1 := tap42Convoker(g2, me2, "G")
	if got := tap42Price(t, g2, me2, spell2, []uuid.UUID{g1}); got != "{6}{W}" {
		t.Errorf("price with a green creature = %s, want {6}{W}", got)
	}
}

func TestTapPermanentsRemaindersListsEachSetOnce(t *testing.T) {
	cost := parseCostForTapTest(t, "{2}{G}{G}{W}")
	payers := []Card{{Colors: []string{"G", "W"}}, {Colors: []string{"G", "W"}}}
	got := tapPermanentsRemainders(cost, convokeForTest(), payers, 0)
	if len(got) != 2 {
		t.Fatalf("%d remainders, want 2 ({2}{W} and {2}{G}): %v", len(got), got)
	}
	if got[0].String() != tapPermanentsAdjusted(cost, convokeForTest(), payers, 0).String() {
		t.Errorf("first remainder %s is not the matching's", got[0])
	}
}

// tap88 (#9534): asked to pay fewer coloured symbols, two black
// creatures convoking {2}{B}{B} may also leave {1}{B} (one on a {B},
// one on a {1}) and {B}{B} (both on the {2}), most coloured first.
func TestTapPermanentsRemaindersPayingFewerColouredSymbols(t *testing.T) {
	cost := parseCostForTapTest(t, "{2}{B}{B}")
	payers := []Card{{Colors: []string{"B"}}, {Colors: []string{"B"}}}
	var got []string
	for _, c := range tapPermanentsRemaindersPaying(cost, convokeForTest(), payers, 0, 0) {
		got = append(got, c.String())
	}
	want := []string{"{2}", "{1}{B}", "{B}{B}"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("remainders = %v, want %v", got, want)
	}
	// The default is the matching's count only.
	if n := len(tapPermanentsRemainders(cost, convokeForTest(), payers, 0)); n != 1 {
		t.Errorf("%d remainders at the matching's count, want 1", n)
	}
}

// A creature left off a coloured symbol must have a generic one to
// pay: {B}{B} with two black creatures has no {1}, so nothing fewer.
func TestTapPermanentsRemaindersPayingFewerNeedsGeneric(t *testing.T) {
	cost := parseCostForTapTest(t, "{1}{B}{B}")
	payers := []Card{{Colors: []string{"B"}}, {Colors: []string{"B"}}}
	var got []string
	for _, c := range tapPermanentsRemaindersPaying(cost, convokeForTest(), payers, 0, 0) {
		got = append(got, c.String())
	}
	want := []string{"{1}", "{B}"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("remainders = %v, want %v (both creatures on {1} is one too many)", got, want)
	}
}
