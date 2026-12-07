package testsbr

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const catchOfTheDayOracle = "9681be84-240c-4ea9-9aa0-5563c7933ceb"

// catchEnters puts Catch of the Day onto the battlefield and runs its
// as-enters choice, returning the permanent. The three questions are left
// open for the caller.
func catchEnters(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	me := g.Seats[0]
	spec, _ := effects.Lookup(catchOfTheDayOracle)
	id := effectstest.PushPermanentForTest(g, me.ID, "Catch of the Day", catchOfTheDayOracle, "Creature — Serpent")
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				if err := spec.AsEnters(&g.Battlefield.Cards[i], effects.NewContext(g, nil)); err != nil {
					t.Fatalf("AsEnters: %v", err)
				}
			}
		}
	})
	return id
}

// catchAnswer answers the three questions in printed order, checking each
// offers its printed words.
func catchAnswer(t *testing.T, g *game.Game, picks [3]int) {
	t.Helper()
	me := g.Seats[0]
	want := []string{
		"Vigilance,Ward {3},Islandwalk",
		"Scry 2,Goad target creature an opponent controls,Tap target creature an opponent controls",
		"6/2,4/4,2/6",
	}
	for i, pick := range picks {
		c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
		if c == nil {
			t.Fatalf("question %d was not asked", i+1)
		}
		if c.Chooser != me.ID {
			t.Errorf("question %d asked of %v, want the controller", i+1, c.Chooser)
		}
		if got := strings.Join(effectstest.OptionWords(c), ","); got != want[i] {
			t.Errorf("question %d offers %q, want %q", i+1, got, want[i])
		}
		if err := g.ResolveOptionPick(c.ID, me.ID, pick); err != nil {
			t.Fatalf("question %d: %v", i+1, err)
		}
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceOptionPick) != nil {
		t.Fatal("a fourth question was asked")
	}
}

// catchAttack attacks the second seat with the Catch.
func catchAttack(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
}

func TestCatchOfTheDayHasNoChosenAbilityBeforeItsAnswers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := catchEnters(t, g)
	for _, kw := range []string{"vigilance", "ward", "islandwalk"} {
		if effectstest.HasKeywordOnBattlefield(t, g, id, kw) {
			t.Errorf("has %s before any answer", kw)
		}
	}
}

func TestCatchOfTheDayVigilanceScrySixTwo(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	id := catchEnters(t, g)
	catchAnswer(t, g, [3]int{0, 0, 0})
	if p, tough := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != 6 || tough != 2 {
		t.Errorf("Catch is %d/%d, want 6/2", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "vigilance") || effectstest.HasKeywordOnBattlefield(t, g, id, "ward") || effectstest.HasKeywordOnBattlefield(t, g, id, "islandwalk") {
		t.Error("want vigilance only")
	}
	catchAttack(t, g, id)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) == nil {
		t.Error("attacking did not scry 2")
	}
	if c, _ := effectstest.BattlefieldCard(g, id); c.Tapped {
		t.Error("a vigilant Catch tapped to attack")
	}
}

func TestCatchOfTheDayWardTapTwoSix(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	id := catchEnters(t, g)
	catchAnswer(t, g, [3]int{1, 2, 2})
	if p, tough := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != 2 || tough != 6 {
		t.Errorf("Catch is %d/%d, want 2/6", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "ward") || effectstest.HasKeywordOnBattlefield(t, g, id, "vigilance") {
		t.Error("want ward only")
	}
	catchAttack(t, g, id)
	effectstest.PickTriggerTarget(t, g, g.Seats[0].ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, theirs); !c.Tapped {
		t.Error("the opponent's creature was not tapped")
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceScry) != nil {
		t.Error("scried without choosing scry")
	}
}

func TestCatchOfTheDayIslandwalkGoadFourFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	theirs := effectstest.PushVanillaCreature(g, opp.ID, "Their Bear", 2, 2)
	id := catchEnters(t, g)
	catchAnswer(t, g, [3]int{2, 1, 1})
	if p, tough := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id); p != 4 || tough != 4 {
		t.Errorf("Catch is %d/%d, want 4/4", p, tough)
	}
	if !effectstest.HasKeywordOnBattlefield(t, g, id, "islandwalk") {
		t.Error("want islandwalk")
	}
	catchAttack(t, g, id)
	effectstest.PickTriggerTarget(t, g, g.Seats[0].ID, theirs)
	effectstest.PassPriorityAroundTable(t, g)
	if c, _ := effectstest.BattlefieldCard(g, theirs); !c.IsGoaded() || c.Tapped {
		t.Errorf("the opponent's creature: goaded %v, tapped %v; want goaded and untapped", c.IsGoaded(), c.Tapped)
	}
}
