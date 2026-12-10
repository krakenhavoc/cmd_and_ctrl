package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	gap7F263Keeper = "94df7ab5-bc30-4825-b4bc-ea757cdc08f7"
	gap7F263Whack  = "de13c8ab-295c-4561-830e-b5235a164c92"
)

func TestGap7F263EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		gap7F263Keeper: "The Keeper of the Yellow Hat",
		gap7F263Whack:  "Buzzing Whack-a-Doodle",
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

func TestGap7F263KeeperCannotBeCastInYourFirstSevenTurns(t *testing.T) {
	for turns, wantOK := range map[int]bool{1: false, 4: false, 7: false, 8: true, 12: true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		me.TurnsBegun = turns
		effectstest.ToMainForCost(t, g)
		id := effectstest.HandCardFull(me, "The Keeper of the Yellow Hat", "Legendary Creature — Human Wizard", "{W}{U}", gap7F263Keeper, []string{"W", "U"})
		effectstest.FloatForTest(g, me, "WU")
		err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true})
		if wantOK && err != nil {
			t.Errorf("turn %d: cast refused: %v", turns, err)
		}
		if !wantOK && err == nil {
			t.Errorf("turn %d: cast allowed", turns)
		}
	}
}

func TestGap7F263KeeperCanBeCastOnSomeoneElsesEarlyTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	active := g.Seats[g.Turn.ActiveSeat]
	other := g.Seats[(g.Turn.ActiveSeat+1)%4]
	other.TurnsBegun = 0
	active.TurnsBegun = 1
	if effects.IsWithinYourFirstTurns(g, other.ID, 7) {
		t.Error("it is not the other player's turn")
	}
	if !effects.IsWithinYourFirstTurns(g, active.ID, 7) {
		t.Error("it is the active player's first turn")
	}
}

func TestGap7F263KeeperMakesAYellowHatThatGivesPlusFourAndLifelink(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	me.TurnsBegun = 8
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "The Keeper of the Yellow Hat", "Legendary Creature — Human Wizard", gap7F263Keeper, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var hat uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == me.ID && c.Name == "Yellow Hat" && c.IsToken() {
			hat = c.InstanceID
			if c.TypeLine != "Token Legendary Artifact — Equipment" {
				t.Errorf("Yellow Hat type line %q", c.TypeLine)
			}
		}
	}
	if hat == uuid.Nil {
		t.Fatal("no Yellow Hat token")
	}
	effectstest.B06AddMana(me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, hat, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}},
	}); err != nil {
		t.Fatalf("equip {2}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.EffectivePTOf(t, g, bear); p != 6 || tt != 6 {
		t.Errorf("the equipped Bear is %d/%d, want 6/6", p, tt)
	}
	if !effectstest.HasKeywordOf(g, bear, "lifelink") {
		t.Error("the equipped Bear has no lifelink")
	}
}

// gap7F263Cast puts Buzzing Whack-a-Doodle onto the battlefield and returns it. The AsEnters
// prompts are left open.
func gap7F263Cast(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, "Buzzing Whack-a-Doodle", "Artifact", gap7F263Whack, nil)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func gap7F263Round(t *testing.T, g *game.Game, id, me, opp uuid.UUID, mine, theirs int) {
	t.Helper()
	effectstest.AnswerOptionPick(t, g, me, mine)
	if got := g.ChosenOptionOf(id); got != "" {
		t.Fatalf("the ability was stamped (%q) before the opponent had chosen", got)
	}
	effectstest.AnswerOptionPick(t, g, opp, theirs)
}

func TestGap7F263WhackADoodleMatchingWhackGivesWhack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := gap7F263Cast(t, g)
	// Three opponents: the controller picks which one chooses with them.
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	gap7F263Round(t, g, id, me.ID, opp.ID, 0, 0)
	if got := g.ChosenOptionOf(id); got != "Whack" {
		t.Fatalf("chosen %q, want Whack", got)
	}
	life := opp.Life
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("Doodle was activatable on a Whack artifact")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 2, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("Buzz was activatable on a Whack artifact")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("Whack: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-2 {
		t.Errorf("opponent life %d, want %d", opp.Life, life-2)
	}
}

func TestGap7F263WhackADoodleMatchingDoodleGainsThree(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := gap7F263Cast(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	gap7F263Round(t, g, id, me.ID, opp.ID, 1, 1)
	if got := g.ChosenOptionOf(id); got != "Doodle" {
		t.Fatalf("chosen %q, want Doodle", got)
	}
	life := me.Life
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Doodle: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+3 {
		t.Errorf("life %d, want %d", me.Life, life+3)
	}
}

func TestGap7F263WhackADoodleDifferentChoicesGiveBuzz(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%4]
	id := gap7F263Cast(t, g)
	effectstest.AnswerOptionPick(t, g, me.ID, 0)
	gap7F263Round(t, g, id, me.ID, opp.ID, 0, 1)
	if got := g.ChosenOptionOf(id); got != "Buzz" {
		t.Fatalf("chosen %q, want Buzz", got)
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{
		Strict:  true,
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err == nil {
		t.Fatal("Whack was activatable on a Buzz artifact")
	}
	before := len(me.Hand.Cards)
	effectstest.B06AddMana(me, "W", "W")
	if err := g.ActivateCatalogAbility(me.ID, id, 2, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("Buzz: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != before+1 {
		t.Errorf("hand %d, want %d", len(me.Hand.Cards), before+1)
	}
}
