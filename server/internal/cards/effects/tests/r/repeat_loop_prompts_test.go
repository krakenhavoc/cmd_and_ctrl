package testsr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// S82 seam repeat-loop-prompts (#5458): Forbidden Ritual's "you may repeat
// this process any number of times" and Oath of Lim-Dûl's "for each 1 life
// you lost, sacrifice ... unless you discard a card" (CR 118.12a, CR 609.3).

const (
	repeatLoopForbiddenRitualOracle = "4b5d9c76-8be8-4e25-b978-9750df3d8c15"
	repeatLoopOathOfLimDulOracle    = "64e163c2-2378-4e4c-aefe-5e0d2fd19988"
)

func TestRepeatLoopCardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		repeatLoopForbiddenRitualOracle: "Forbidden Ritual",
		repeatLoopOathOfLimDulOracle:    "Oath of Lim-Dûl",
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

// repeatLoopPermanent puts a plain permanent onto the battlefield.
func repeatLoopPermanent(g *game.Game, owner uuid.UUID, name, typeLine string) uuid.UUID {
	return effectstest.BlbB1Push(g, owner, name, typeLine, "", 1, 1)
}

// repeatLoopClearHand empties a player's hand.
func repeatLoopClearHand(g *game.Game, p *game.Player) {
	g.WithWriteLock(func() { p.Hand.Cards = nil })
}

// repeatLoopOptionLabels is the option list a player is being asked.
func repeatLoopOptionLabels(t *testing.T, g *game.Game, chooser uuid.UUID) []string {
	t.Helper()
	pick := effectstest.LatestOptionPickFor(g, chooser)
	if pick == nil {
		t.Fatalf("%v is not asked: %+v", chooser, g.PendingChoices)
	}
	var out []string
	for _, o := range pick.PickOptions {
		out = append(out, o.Label)
	}
	return out
}

// --- Forbidden Ritual --------------------------------------------------------

// The whole loop: the caster sacrifices a nontoken permanent (the token is
// not offered), the target opponent sacrifices a land rather than lose 2
// life, the caster repeats, and the second time the opponent, with nothing
// left to sacrifice, loses the life. With only a token left, no repeat is
// offered: no pass could be made.
func TestForbiddenRitualRepeatsTheProcessUntilNothingIsLeft(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, other := effectstest.BlbB1Seats(g)
	a := repeatLoopPermanent(g, me.ID, "Altar", "Artifact")
	b := repeatLoopPermanent(g, me.ID, "Bear", "Creature — Bear")
	token := repeatLoopPermanent(g, me.ID, "Goblin", "Token Creature — Goblin")
	land := repeatLoopPermanent(g, opp.ID, "Swamp", "Basic Land — Swamp")
	repeatLoopClearHand(g, opp)
	effectstest.PushHandCard(g, opp)

	effectstest.CastCatalogSpell(t, g, "Forbidden Ritual", "Sorcery", repeatLoopForbiddenRitualOracle,
		[]game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)

	sac := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if sac == nil {
		t.Fatal("the caster is not asked to sacrifice")
	}
	if slices.Contains(sac.ChooseCards, token) || !slices.Contains(sac.ChooseCards, a) || !slices.Contains(sac.ChooseCards, b) {
		t.Fatalf("offered %v, want the two nontoken permanents only", sac.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, a)
	if g.Battlefield.Contains(a) {
		t.Fatal("the altar was not sacrificed")
	}
	if effectstest.LatestOptionPickFor(g, other.ID) != nil {
		t.Fatal("an opponent who was not targeted is asked")
	}
	if got := repeatLoopOptionLabels(t, g, opp.ID); !slices.Equal(got, []string{"Lose 2 life", "Sacrifice a permanent", "Discard a card"}) {
		t.Fatalf("the opponent is offered %v", got)
	}
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.BlbSTPickOption(t, g, opp.ID, "Sacrifice a permanent")
	effectstest.AnswerChooseCards(t, g, opp.ID, land)
	if g.Battlefield.Contains(land) {
		t.Fatal("a land is a permanent: the opponent's Swamp was not sacrificed")
	}
	if effectstest.LifeOf(g, opp.ID) != life {
		t.Fatal("the opponent sacrificed and still lost life")
	}

	effectstest.AnswerConfirmFor(t, g, me, true)
	effectstest.AnswerChooseCards(t, g, me.ID, b)
	if got := repeatLoopOptionLabels(t, g, opp.ID); slices.Contains(got, "Sacrifice a permanent") {
		t.Fatalf("the opponent has no permanent and is offered %v", got)
	}
	effectstest.BlbSTPickOption(t, g, opp.ID, "Lose 2 life")
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Fatalf("the opponent is at %d, want %d", got, life-2)
	}
	if effectstest.LatestConfirmFor(g, me.ID) != nil {
		t.Fatal("a repeat is offered with only a token left to sacrifice")
	}
	if !g.Battlefield.Contains(token) {
		t.Fatal("the token was sacrificed")
	}
}

// Declining the repeat ends the spell after one pass.
func TestForbiddenRitualStopsWhenTheCasterDeclines(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	a := repeatLoopPermanent(g, me.ID, "Altar", "Artifact")
	b := repeatLoopPermanent(g, me.ID, "Bear", "Creature — Bear")
	effectstest.CastCatalogSpell(t, g, "Forbidden Ritual", "Sorcery", repeatLoopForbiddenRitualOracle,
		[]game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerChooseCards(t, g, me.ID, a)
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.BlbSTPickOption(t, g, opp.ID, "Lose 2 life")
	effectstest.AnswerConfirmFor(t, g, me, false)
	if !g.Battlefield.Contains(b) {
		t.Error("the bear was sacrificed after the caster stopped")
	}
	if got := effectstest.LifeOf(g, opp.ID); got != life-2 {
		t.Errorf("the opponent is at %d, want %d", got, life-2)
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("still asking after a decline: %+v", g.PendingChoices)
	}
}

// "If you do": with no nontoken permanent to sacrifice the opponent is
// asked nothing.
func TestForbiddenRitualWithNothingToSacrificeDoesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp, _ := effectstest.BlbB1Seats(g)
	repeatLoopPermanent(g, me.ID, "Goblin", "Token Creature — Goblin")
	life := effectstest.LifeOf(g, opp.ID)
	effectstest.CastCatalogSpell(t, g, "Forbidden Ritual", "Sorcery", repeatLoopForbiddenRitualOracle,
		[]game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestOptionPickFor(g, opp.ID) != nil || effectstest.ChooseCardsChoiceFor(g, me.ID) != nil {
		t.Fatalf("something was asked: %+v", g.PendingChoices)
	}
	if effectstest.LifeOf(g, opp.ID) != life {
		t.Error("the opponent lost life although nothing was sacrificed")
	}
}

// The target is an opponent: the caster is refused (CR 115.1).
func TestForbiddenRitualCannotTargetItsCaster(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _, _ := effectstest.BlbB1Seats(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "B", 4)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Forbidden Ritual", "Sorcery", repeatLoopForbiddenRitualOracle,
		[]game.TargetRef{effectstest.PlayerTarget(me.ID)}); err == nil {
		t.Error("Forbidden Ritual targeted its caster")
	}
}

// --- Oath of Lim-Dûl ---------------------------------------------------------

// Two life lost: two questions, one after the other. The first is answered
// with the only card in hand; the second, with an empty hand, is the
// sacrifice without a question, and the Oath itself is not offered.
func TestOathOfLimDulAsksOncePerLifeLost(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	oath := effectstest.PushCatalogPermanent(g, me.ID, "Oath of Lim-Dûl", "Enchantment", repeatLoopOathOfLimDulOracle, false)
	bear := repeatLoopPermanent(g, me.ID, "Bear", "Creature — Bear")
	repeatLoopClearHand(g, me)
	card := effectstest.PushHandCard(g, me)

	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, -2) })
	effectstest.PassPriorityAroundTable(t, g)

	if got := repeatLoopOptionLabels(t, g, me.ID); !slices.Equal(got, []string{"Sacrifice a permanent", "Discard a card"}) {
		t.Fatalf("offered %v", got)
	}
	effectstest.BlbSTPickOption(t, g, me.ID, "Discard a card")
	effectstest.AnswerDiscard(t, g, me.ID, card)
	if me.Hand.Size() != 0 {
		t.Fatal("the card was not discarded")
	}
	if !g.Battlefield.Contains(bear) {
		t.Fatal("the bear went with the discard")
	}
	sac := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if sac == nil {
		t.Fatalf("the second point asks no sacrifice: %+v", g.PendingChoices)
	}
	if slices.Contains(sac.ChooseCards, oath) {
		t.Fatal("the Oath offered itself")
	}
	effectstest.AnswerChooseCards(t, g, me.ID, bear)
	if g.Battlefield.Contains(bear) || !g.Battlefield.Contains(oath) {
		t.Fatal("the bear should be gone and the Oath stay")
	}
	if len(g.PendingChoices) != 0 {
		t.Fatalf("a third question for two life: %+v", g.PendingChoices)
	}
}

// With no other permanent and no card in hand there is nothing to do, and
// a life gain triggers nothing.
func TestOathOfLimDulWithNothingToGiveAsksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	oath := effectstest.PushCatalogPermanent(g, me.ID, "Oath of Lim-Dûl", "Enchantment", repeatLoopOathOfLimDulOracle, false)
	repeatLoopClearHand(g, me)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, 3) })
	effectstest.PassPriorityAroundTable(t, g)
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, me.ID, -3) })
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) != 0 {
		t.Fatalf("asked with nothing to give: %+v", g.PendingChoices)
	}
	if !g.Battlefield.Contains(oath) {
		t.Fatal("the Oath sacrificed itself")
	}
}

// An opponent losing life does not trigger it.
func TestOathOfLimDulIgnoresAnotherPlayersLoss(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, me.ID, "Oath of Lim-Dûl", "Enchantment", repeatLoopOathOfLimDulOracle, false)
	repeatLoopPermanent(g, me.ID, "Bear", "Creature — Bear")
	g.WithWriteLock(func() { _ = g.ChangePlayerLifeForEffect(uuid.Nil, opp.ID, -2) })
	effectstest.PassPriorityAroundTable(t, g)
	if len(g.PendingChoices) != 0 {
		t.Fatalf("an opponent's loss asked: %+v", g.PendingChoices)
	}
}
