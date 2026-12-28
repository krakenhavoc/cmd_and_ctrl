package testst

import (
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards" // every card: tests look cards up by name
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Fault 3 in its other shapes: what a card says after "create a token" waits
// until the tokens are there, and happens to every one of them (CR 608.2c).

const (
	rwtOrthionOracle = "31895957-5fa8-46dc-a76e-37bbdc6072ad"
	rwtMiragePhalanx = "d18dfca7-2947-4308-a9ef-501e1b4843f4"
	rwtEsixOracle    = "9d22960b-babc-4cf3-b228-d32e13bc6014"
)

// rwtHastyUntilTheEndStep checks there are `want` tokens of that name, each
// with haste, and that none is left after the active player's end step.
func rwtHastyUntilTheEndStep(t *testing.T, g *game.Game, name string, want int) {
	t.Helper()
	toks := effectstest.TokensNamed(g, name)
	if len(toks) != want {
		t.Fatalf("%d %s tokens, want %d", len(toks), name, want)
	}
	for _, c := range toks {
		if !effectstest.EffectiveAbilitiesContain(t, g, c.InstanceID, "haste") {
			t.Errorf("a %s token has no haste", name)
		}
	}
	effectstest.AdvanceToEndStepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	if n := len(effectstest.TokensNamed(g, name)); n != 0 {
		t.Errorf("%d %s tokens survived the end step", n, name)
	}
}

// Orthion's second ability: five tokens, five questions, one sacrifice.
func TestOrthionSacrificesFiveRiotCopies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	goblin := effectstest.RiotGoblin(g, me.ID)
	orthion := effectstest.B12Push(g, me.ID, "Orthion, Hero of Lavabrink", "Legendary Creature — Human Soldier", rwtOrthionOracle, 3, 3)
	effectstest.FloatForTest(g, me, "RRRRRRRRR")
	if err := g.ActivateCatalogAbility(me.ID, orthion, 1, game.ActivateAbilityParams{
		Targets: effectstest.CardTargets(goblin),
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.AnswerRiotsWithTheCounter(t, g); n != 5 {
		t.Fatalf("%d riot questions, want 5", n)
	}
	rwtHastyUntilTheEndStep(t, g, "Zhur-Taa Goblin", 5)
}

// With a token doubler, both tokens gain haste and both are exiled: the
// effect is told every token that entered (CR 614.1a).
func TestSaheeliRaiExilesBothRiotCopiesBesideParallelLives(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	goblin := effectstest.RiotGoblin(g, me.ID)
	effectstest.PushTokenReplacementCard(g, effectstest.ParallelLivesOracle, "Parallel Lives", "Enchantment", me.ID)
	saheeli := effectstest.PushWalkerForTest(g, me.ID, "Saheeli Rai", effectstest.SaheeliRaiOracle, 3)
	if err := g.ActivateCatalogAbility(me.ID, saheeli, 1, game.ActivateAbilityParams{
		Targets: effectstest.CardTargets(goblin),
	}); err != nil {
		t.Fatalf("-2: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.AnswerRiotsWithTheCounter(t, g); n != 2 {
		t.Fatalf("%d riot questions, want 2", n)
	}
	rwtHastyUntilTheEndStep(t, g, "Zhur-Taa Goblin", 2)
}

// Jaxis gives the token the blitz riders, "When this token dies, draw a
// card" among them.
func TestJaxisSacrificesARiotCopyAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	goblin := effectstest.RiotGoblin(g, me.ID)
	jaxis := effectstest.B12Push(g, me.ID, "Jaxis, the Troublemaker", "Legendary Creature — Human Warrior", effectstest.JaxisOracle, 2, 3)
	discard := effectstest.HandCardFull(me, "Filler", "Sorcery", "{1}", "", nil)
	effectstest.FloatForTest(g, me, "R")
	if err := g.ActivateCatalogAbility(me.ID, jaxis, 0, game.ActivateAbilityParams{
		Targets: effectstest.CardTargets(goblin), DiscardIDs: []uuid.UUID{discard},
	}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.AnswerRiotsWithTheCounter(t, g); n != 1 {
		t.Fatalf("%d riot questions, want 1", n)
	}
	hand := me.Hand.Size()
	rwtHastyUntilTheEndStep(t, g, "Zhur-Taa Goblin", 1)
	if me.Hand.Size() != hand+1 {
		t.Errorf("hand %d, want %d: the token's death draws a card", me.Hand.Size(), hand+1)
	}
}

func TestInallaExilesARiotCopy(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.InallaCopiesWizard(t, g, me, game.Card{Name: "Riot Wizard", TypeLine: "Creature — Human Wizard",
		Power: 1, Toughness: 1, Keywords: []string{game.KeywordRiot}})
	if n := effectstest.AnswerRiotsWithTheCounter(t, g); n != 1 {
		t.Fatalf("%d riot questions for the token, want 1", n)
	}
	rwtHastyUntilTheEndStep(t, g, "Riot Wizard", 1)
}

// "Exile it at end of combat" is the same rest at another step.
func TestMiragePhalanxExilesARiotCopyAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	goblin := effectstest.RiotGoblin(g, me.ID)
	effectstest.SbondPairCard(t, g, me, "Mirage Phalanx", "Creature — Human Soldier", rwtMiragePhalanx, 4, 4, goblin)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	if effectstest.TriggerOrderPrompt(g) != nil {
		effectstest.AnswerTriggerOrderInOfferedOrder(t, g)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.AnswerRiotsWithTheCounter(t, g); n != 1 {
		t.Fatalf("%d riot questions, want 1", n)
	}
	if n := len(effectstest.TokensNamed(g, "Zhur-Taa Goblin")); n != 1 {
		t.Fatalf("%d Goblin tokens, want 1", n)
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.B21SettleStack(t, g) // the two exiles are ordered first
	for _, name := range []string{"Zhur-Taa Goblin", "Mirage Phalanx"} {
		if n := len(effectstest.TokensNamed(g, name)); n != 0 {
			t.Errorf("%d %s tokens survived the end of combat", n, name)
		}
	}
}

// Not a copy at all: Esix asks before the Thopter is made, so the token
// Loyal Apprentice gives haste to does not exist yet when it resolves.
func TestLoyalApprenticesTokenHasHasteWhenEsixAsksFirst(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	golem := effectstest.PlainGolem(g, me.ID)
	effectstest.PushCatalogPermanent(g, me.ID, "Esix, Fractal Bloom", "Legendary Creature — Fractal", rwtEsixOracle, false)
	effectstest.B12Push(g, me.ID, "Loyal Apprentice", "Creature — Human Artificer", effectstest.Gl1bLoyalApprenticeOracle, 2, 1)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "My Commander", TypeLine: "Legendary Creature — Bear",
		Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID, IsCommander: true,
	})
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityUntilChoice(t, g)
	p := effectstest.CopyPrompt(g)
	if p == nil {
		t.Fatal("Esix did not ask")
	}
	if err := g.ResolveCopyTarget(p.ID, me.ID, golem); err != nil {
		t.Fatalf("ResolveCopyTarget: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	toks := effectstest.TokensNamed(g, "Test Golem")
	if len(toks) != 1 {
		t.Fatalf("%d Golem tokens, want 1", len(toks))
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, toks[0].InstanceID, "haste") {
		t.Error("the token has no haste")
	}
}
