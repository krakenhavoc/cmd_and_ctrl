package testscr

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// deploy_creatures_test.go: CR 804.2, the deploy creatures option every
// Emperor game uses (CR 809.3b, ADR 0250 §6), and CR 102.3's "target
// opponent" at a table with teams.

// newEmperorCatalogGame is a started six-seat Emperor game on its first
// main phase. Start's seat 0 maps to its team's emperor (CR 809.4), so
// seat 1 is active.
func newEmperorCatalogGame(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{Emperor: &on}); err != nil {
		t.Fatal(err)
	}
	for i := range game.EmperorSeats {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(fmt.Sprintf("P%d", i), deck); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatal(err)
	}
	for i := range g.Seats {
		if err := g.KeepHand(g.Seats[(g.StartingSeat+i)%len(g.Seats)].ID); err != nil {
			t.Fatal(err)
		}
	}
	for g.Turn.Step != game.StepPrecombatMain {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Turn.ActiveSeat != 1 {
		t.Fatalf("active seat %d, want the emperor on seat 1", g.Turn.ActiveSeat)
	}
	return g
}

func deploy(g *game.Game, who, creature, to uuid.UUID, idx int, ref string) error {
	return g.ActivateCatalogAbility(who, creature, idx, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: to}},
		Ref:     ref,
		Strict:  true,
	})
}

// CR 804.2: each creature has "{T}: Target teammate gains control of this
// creature. Activate only as a sorcery." The emperor hands a creature to
// a general, who then controls it.
func TestDeployGivesTheCreatureToATeammate(t *testing.T) {
	g := newEmperorCatalogGame(t)
	emperor, general := g.Seats[1], g.Seats[2]
	bear := effectstest.SeedCreature(g, "Bear", emperor.ID)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if idx < 0 {
		t.Fatal("a creature at an Emperor table has no deploy ability")
	}
	if err := deploy(g, emperor.ID, bear, general.ID, idx, ref); err != nil {
		t.Fatalf("deploy to the general: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, bear)
	if !ok || c.Controller != general.ID {
		t.Fatalf("the bear is controlled by %v, want the general %v", c.Controller, general.ID)
	}
	if !c.Tapped {
		t.Error("deploying should tap the creature ({T} is its cost)")
	}
}

// CR 804.2's "target teammate": an opponent is not a legal target, and
// nor is a teammate out of range (CR 801.4; every teammate is in range
// at the start, so this checks the opponent).
func TestDeployRefusesAnOpponent(t *testing.T) {
	g := newEmperorCatalogGame(t)
	emperor := g.Seats[1]
	bear := effectstest.SeedCreature(g, "Bear", emperor.ID)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if err := deploy(g, emperor.ID, bear, g.Seats[3].ID, idx, ref); err == nil {
		t.Fatal("deployed a creature to an opponent")
	}
	if c, _ := effectstest.BattlefieldCard(g, bear); c.Controller != emperor.ID || c.Tapped {
		t.Error("a refused deploy changed the creature")
	}
}

// CR 804.2's "Activate only as a sorcery": not while the stack is not
// empty, and not in another player's turn.
func TestDeployIsSorcerySpeed(t *testing.T) {
	g := newEmperorCatalogGame(t)
	general := g.Seats[0]
	bear := effectstest.SeedCreature(g, "Bear", general.ID)
	idx, ref := effectstest.GrantedActivatedIndex(t, g, bear)
	if err := deploy(g, general.ID, bear, g.Seats[1].ID, idx, ref); err == nil {
		t.Fatal("a general deployed in the emperor's turn")
	}
}

// A free-for-all table grants nothing.
func TestNoDeployWithoutEmperor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	bear := effectstest.SeedCreature(g, "Bear", g.Seats[0].ID)
	if idx, _ := effectstest.GrantedActivatedIndex(t, g, bear); idx >= 0 {
		t.Error("a creature at a free-for-all table has a granted ability")
	}
}

// CR 102.3: a teammate is not "target opponent".
func TestTargetOpponentIsNotATeammate(t *testing.T) {
	g := newEmperorCatalogGame(t)
	spec := effects.TargetPlayer("target opponent", effects.Opponent())
	me := g.Seats[1].ID
	g.WithWriteLock(func() {
		if spec.PlayerOK(g, me, g.Seats[0]) {
			t.Error("a teammate is a legal \"target opponent\"")
		}
		if !spec.PlayerOK(g, me, g.Seats[3]) {
			t.Error("an opponent is not a legal \"target opponent\"")
		}
	})
	ffa := effectstest.NewCatalogGame(t)
	if !spec.PlayerOK(ffa, ffa.Seats[0].ID, ffa.Seats[1]) {
		t.Error("at a free-for-all table every other player is an opponent")
	}
}

// CR 801.10: spells and abilities can't affect players outside their
// controller's range of influence, and CR 102.3: a teammate is not an
// opponent. "Each opponent loses 2 life" from the emperor on seat 1
// reaches the opposing generals on seats 3 and 5, not its own generals
// and not the other emperor three seats away.
func TestEachOpponentIsWithinRange(t *testing.T) {
	g := newEmperorCatalogGame(t)
	item := &game.StackItem{Controller: g.Seats[1].ID}
	ctx := effects.NewContext(g, item)
	want := []uuid.UUID{g.Seats[3].ID, g.Seats[5].ID}
	if got := ctx.Opponents(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the emperor's opponents %v, want seats 3 and 5 %v", got, want)
	}
	before := make([]int, len(g.Seats))
	for i, p := range g.Seats {
		before[i] = p.Life
	}
	if err := effects.EachOpponentLosesLifeNow(g, item, 2); err != nil {
		t.Fatal(err)
	}
	for i, p := range g.Seats {
		lost := before[i] - p.Life
		if (i == 3 || i == 5) != (lost == 2) {
			t.Errorf("seat %d lost %d life", i, lost)
		}
	}
	// The general on seat 2 reaches only seat 3 (range 1).
	if got := effects.NewContext(g, &game.StackItem{Controller: g.Seats[2].ID}).Opponents(); len(got) != 1 || got[0] != g.Seats[3].ID {
		t.Errorf("the general's opponents %v, want seat 3 alone", got)
	}
}
