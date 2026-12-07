package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S8-27: "choose one that wasn't chosen during your last combat"
// (game.ModeMemoryLastCombat) on By Elspeth's Command and Yotian Courier.

const (
	yotianCourierOracle      = "d5d719c0-d82c-4a84-a161-ebf66bd80f7a"
	byElspethsCommandOracle  = "7186ddbc-3db1-48ce-a3bc-8cd025120db4"
	lastCombatSoldierCardTyp = "Creature — Human Soldier"
)

func TestLastCombatCardsAreRegisteredFull(t *testing.T) {
	for _, id := range []string{yotianCourierOracle, byElspethsCommandOracle} {
		spec, ok := effects.Lookup(id)
		if !ok || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: registered=%v completeness=%v caveats=%v", id, ok, spec.Completeness, spec.Caveats)
		}
		if ms := spec.Triggered[0].Modes; ms == nil || ms.NotChosen != game.ModeMemoryLastCombat {
			t.Errorf("%s: the trigger's modes carry no last-combat memory", id)
		}
	}
}

// nextTurnOfMine walks to the same seat's next main phase.
func nextTurnOfMine(t *testing.T, g *game.Game) {
	t.Helper()
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMainOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToMainOf(t, g, seat)
}

func TestYotianCourierWithholdsTheBulletChosenDuringYourLastCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := effectstest.SeatsForCombat(g)
	courier := effectstest.B12Push(g, me.ID, "Yotian Courier", "Creature — Human Artificer", yotianCourierOracle, 2, 2)
	one := game.Card{InstanceID: uuid.New(), Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", Owner: me.ID, Controller: me.ID}
	two := game.Card{InstanceID: uuid.New(), Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}", Owner: me.ID, Controller: me.ID}
	effectstest.PushLibraryCardForTest(me, one)
	effectstest.PushLibraryCardForTest(me, two)

	// First combat: both bullets open; make a Powerstone.
	effectstest.DeclareAttack(t, g, opp.ID, courier)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, 0)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B16CountNamed(g, "Powerstone"); n != 1 {
		t.Fatalf("Powerstones = %d, want 1", n)
	}

	// Next combat: the Powerstone bullet was chosen during my last combat.
	nextTurnOfMine(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, courier)
	effectstest.ChooseModeNow(t, g, me.ID, []int{1}, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(one.InstanceID) {
		t.Error("the seek did not find the mana value 1 card (one Powerstone)")
	}
	if me.Hand.Contains(two.InstanceID) {
		t.Error("the seek took a card of the wrong mana value")
	}

	// The combat after: only the seek is withheld now.
	nextTurnOfMine(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, courier)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0}, 0)
	effectstest.PassPriorityAroundTable(t, g)

	// A combat in which it did not attack: the next one offers both again.
	nextTurnOfMine(t, g)
	effectstest.AdvanceTo(t, g, game.StepEnd)
	nextTurnOfMine(t, g)
	effectstest.DeclareAttack(t, g, opp.ID, courier)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, 0)
}

func TestByElspethsCommandWithholdsTheBulletChosenDuringYourLastCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.B12Push(g, me.ID, "By Elspeth's Command", "Enchantment", byElspethsCommandOracle, 0, 0)
	soldier := effectstest.B12Creature(g, me.ID, "Soldier of the Pantheon", lastCombatSoldierCardTyp, 2, 1)
	inHand := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: inHand, Name: "Elite Vanguard", TypeLine: lastCombatSoldierCardTyp, ManaCost: "{W}", Power: 2, Toughness: 1, Owner: me.ID, Controller: me.ID})

	// First combat: the token.
	effectstest.AdvanceUntilModePick(t, g, me.ID)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1, 2}, 2)
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.B16CountNamed(g, "Soldier"); n != 1 {
		t.Fatalf("Soldier tokens = %d, want 1", n)
	}

	// Next combat: the token bullet is withheld; the target bullet.
	nextTurnOfMine(t, g)
	effectstest.AdvanceUntilModePick(t, g, me.ID)
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, 0)
	effectstest.PickCard(t, g, me.ID, soldier)
	effectstest.PassPriorityAroundTable(t, g)
	ch := effectstest.EffectiveOf(t, g, soldier)
	if ch.Power != 3 || ch.Toughness != 2 {
		t.Errorf("the Soldier is %d/%d, want 3/2 (perpetually +1/+1)", ch.Power, ch.Toughness)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, soldier, "flying") {
		t.Error("the Soldier did not gain flying")
	}

	// The combat after: the token is open again, the target bullet is not;
	// the hand bullet makes the Soldier card in hand perpetually bigger.
	nextTurnOfMine(t, g)
	effectstest.AdvanceUntilModePick(t, g, me.ID)
	effectstest.ChooseModeNow(t, g, me.ID, []int{1, 2}, 1)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, inHand)
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := g.LookupCardForEffect(inHand)
	if !ok || len(c.Perpetual) == 0 {
		t.Fatalf("the Soldier card in hand has no perpetual change")
	}
	if !me.Hand.Contains(inHand) {
		t.Error("the Soldier card left the hand")
	}
}
