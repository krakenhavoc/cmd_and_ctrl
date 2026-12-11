package testsav

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// bin_chicken_test.go — S82 GAP12 (#6479): Bin Chicken, "You may treat Food
// tokens as though they were Junk tokens and vice versa" (the token
// treatment, game/token_treatment.go), from the real catalog.

const (
	binChickenOracle    = "1aaff371-bf7b-4abb-bdf6-3799f57a06a6"
	binChickenWitch     = "82284fe4-ecb3-4b27-bb03-27290ad15b17" // Tempting Witch
	binChickenTypeLine  = "Creature — Bird Pest"
	binChickenWitchType = "Creature — Human Warlock"
)

func TestBinChickenIsRegisteredFull(t *testing.T) {
	effectstest.StdRegisteredFull(t, binChickenOracle, "Bin Chicken")
}

// binChickenToken creates one token from template under owner and returns it.
func binChickenToken(t *testing.T, g *game.Game, owner uuid.UUID, template game.Card) uuid.UUID {
	t.Helper()
	before := map[uuid.UUID]bool{}
	for _, c := range g.Battlefield.Cards {
		before[c.InstanceID] = true
	}
	g.WithWriteLock(func() {
		if err := g.CreateTokenForEffect(owner, template, 1); err != nil {
			t.Fatal(err)
		}
	})
	for _, c := range g.Battlefield.Cards {
		if !before[c.InstanceID] {
			return c.InstanceID
		}
	}
	t.Fatal("no token was created")
	return uuid.Nil
}

// binChickenEnters casts nothing: it puts Bin Chicken onto the battlefield
// from my hand, answers its enters trigger's mode and resolves it.
func binChickenEnters(t *testing.T, g *game.Game, me *game.Player, mode int) uuid.UUID {
	t.Helper()
	id := effectstest.EnterFromHand(t, g, me.ID, "Bin Chicken", binChickenTypeLine, binChickenOracle)
	if effectstest.ModePickChoiceFor(g, me.ID) != nil {
		effectstest.Cmdr2S43ChooseMode(t, g, me.ID, mode)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func binChickenArmyCounters(g *game.Game, owner uuid.UUID) (int, bool) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == owner && c.HasSubtype("Army") {
			return c.Counters[game.CounterPlusOne], c.HasSubtype("Bird")
		}
	}
	return -1, false
}

// "Create a Food Token."
func TestBinChickenEntersAndCreatesAFood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	binChickenEnters(t, g, me, 0)
	foods := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Food") {
			foods++
		}
	}
	if foods != 1 {
		t.Errorf("Foods %d, want 1", foods)
	}
}

// "Amass Birds X, where X is the number of Foods you control": a Junk token
// I control counts, as a Food token I treat it as; an opponent's does not.
func TestBinChickenAmassCountsTheJunkItTreatsAsFood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	binChickenToken(t, g, me.ID, effects.FoodToken())
	binChickenToken(t, g, me.ID, effects.JunkToken())
	binChickenToken(t, g, opp.ID, effects.JunkToken())
	binChickenEnters(t, g, me, 1)
	n, bird := binChickenArmyCounters(g, me.ID)
	if n != 2 || !bird {
		t.Errorf("Army counters %d (Bird %v), want 2 on a Bird Army (a Food and a Junk)", n, bird)
	}
}

// The "may": switched off, the Junk token is only a Junk token.
func TestBinChickenAmassAfterTheTreatmentIsSwitchedOff(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	binChickenToken(t, g, me.ID, effects.FoodToken())
	binChickenToken(t, g, me.ID, effects.JunkToken())
	first := effectstest.B12Push(g, me.ID, "Bin Chicken", binChickenTypeLine, binChickenOracle, 3, 2)
	if err := g.PerformSpecialAction(me.ID, first, game.SpecialActionTreatTokens, game.SpecialActionParams{Strict: true, AutoTap: true}); err != nil {
		t.Fatalf("switch off: %v", err)
	}
	binChickenEnters(t, g, me, 1)
	if n, _ := binChickenArmyCounters(g, me.ID); n != 1 {
		t.Errorf("Army counters %d, want 1 (the Food only)", n)
	}
}

// CR 111.10b, 111.10t: a Junk token I treat as a Food token has the Food
// token's ability, and a Food token the Junk token's; an opponent's tokens do
// not; switched off, neither has.
func TestBinChickenTreatedTokensHaveTheOtherKindsAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bin := effectstest.B12Push(g, me.ID, "Bin Chicken", binChickenTypeLine, binChickenOracle, 3, 2)
	junk := binChickenToken(t, g, me.ID, effects.JunkToken())
	food := binChickenToken(t, g, me.ID, effects.FoodToken())
	oppJunk := binChickenToken(t, g, opp.ID, effects.JunkToken())
	g.RunStateChecksForTest()
	if !binChickenHasGrant(g, junk, "bin-chicken/food-ability") || !binChickenHasGrant(g, food, "bin-chicken/junk-ability") {
		t.Fatal("a treated token lacks the other kind's ability")
	}
	if binChickenHasGrant(g, oppJunk, "bin-chicken/food-ability") {
		t.Error("the opponent's Junk token has the Food ability")
	}
	// Two Bin Chickens give it once.
	effectstest.B12Push(g, me.ID, "Bin Chicken", binChickenTypeLine, binChickenOracle, 3, 2)
	g.RunStateChecksForTest()
	if n := binChickenGrantCount(g, junk, "bin-chicken/food-ability"); n != 1 {
		t.Errorf("with two Bin Chickens the Junk token has the Food ability %d times", n)
	}
	// Gain 3 life from the Junk token: the granted ability is the second row.
	life := me.Life
	effectstest.B06AddMana(me, "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, junk, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate the Food ability of the Junk token: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
	if err := g.PerformSpecialAction(me.ID, bin, game.SpecialActionTreatTokens, game.SpecialActionParams{}); err != nil {
		t.Fatal(err)
	}
	g.RunStateChecksForTest()
	if binChickenHasGrant(g, food, "bin-chicken/junk-ability") {
		t.Error("switched off, the Food token keeps the Junk ability")
	}
}

func binChickenGrantCount(g *game.Game, id uuid.UUID, key string) int {
	c, ok := effectstest.BattlefieldCard(g, id)
	if !ok {
		return 0
	}
	n := 0
	for _, gr := range c.Effective().GrantedAbilities {
		if gr.Key == game.GrantKeyPrefix+key {
			n++
		}
	}
	return n
}

func binChickenHasGrant(g *game.Game, id uuid.UUID, key string) bool {
	return binChickenGrantCount(g, id, key) > 0
}

// A real Food reader: Tempting Witch's "Sacrifice a Food" takes my Junk
// token, and not an opponent's Junk token for the opponent's Witch.
func TestBinChickenJunkPaysAnotherCardsFoodSacrifice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.B12Push(g, me.ID, "Bin Chicken", binChickenTypeLine, binChickenOracle, 3, 2)
	witch := effectstest.B12Push(g, me.ID, "Tempting Witch", binChickenWitchType, binChickenWitch, 2, 3)
	theirWitch := effectstest.B12Push(g, opp.ID, "Tempting Witch", binChickenWitchType, binChickenWitch, 2, 3)
	junk := binChickenToken(t, g, me.ID, effects.JunkToken())
	oppJunk := binChickenToken(t, g, opp.ID, effects.JunkToken())
	effectstest.B06AddMana(me, "C", "C")
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, witch, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{junk},
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("sacrifice my Junk as a Food: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-3 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-3)
	}
	// The opponent treats nothing: their Junk is no Food to their Witch.
	effectstest.B06AddMana(opp, "C", "C")
	if err := g.ActivateCatalogAbility(opp.ID, theirWitch, 0, game.ActivateAbilityParams{
		Strict: true, SacrificeIDs: []uuid.UUID{oppJunk},
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: me.ID}},
	}); err == nil {
		t.Error("the opponent sacrificed a Junk token as a Food")
	}
}

// "{3}{B}{B}, Exile an artifact card from your graveyard: Return this card
// from your graveyard to the battlefield."
func TestBinChickenReturnsFromTheGraveyardByExilingAnArtifactCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	me := g.Seats[0]
	bin := effectstest.PushCatalogGraveyardCard(me, "Bin Chicken", binChickenTypeLine, binChickenOracle, 3, 2)
	relic := effectstest.GyCard(me, "Dead Relic", "Artifact", "{2}", "")
	bear := effectstest.GyCard(me, "Dead Bear", "Creature — Bear", "{1}{G}", "")
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{B}{B}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, bin, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{bear}}); err == nil {
		t.Fatal("exiled a creature card to pay for it")
	}
	if err := g.ActivateCatalogAbility(me.ID, bin, 0, game.ActivateAbilityParams{Strict: true, ExileIDs: []uuid.UUID{relic}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !g.Exile.Contains(relic) {
		t.Error("the artifact card was not exiled as a cost")
	}
	if effectstest.ModePickChoiceFor(g, me.ID) == nil {
		effectstest.PassPriorityAroundTable(t, g)
	}
	if _, ok := effectstest.BattlefieldCard(g, bin); !ok {
		t.Fatal("Bin Chicken is not on the battlefield")
	}
}
