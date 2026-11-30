package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// mana_chosen_player_fixed_test.go — #5458 (S82): "Choose a player. That
// player adds {G}{G}{G}" (Valleymaker) and "A player of your choice adds
// {C}" (Victory Chimes). A printed output with nothing to pick goes into
// the chosen player's pool as the ability resolves (CR 605.3b: "it
// resolves immediately after it is activated"; CR 106.4: "When an effect
// instructs a player to add mana, that mana goes into a player's mana
// pool").

const (
	testChosenGGGOracle = "test-s82-chosen-ggg"
	testChosenCOracle   = "test-s82-chosen-c"
)

func chosenFixedHook(oracleID string) []ManaAbilityShape {
	switch oracleID {
	case testChosenGGGOracle:
		return []ManaAbilityShape{{TapCost: true, ChosenPlayerAdds: true, Produced: "{G}{G}{G}", Label: "Choose a player. That player adds {G}{G}{G}"}}
	case testChosenCOracle:
		return []ManaAbilityShape{{TapCost: true, ChosenPlayerAdds: true, Produced: "{C}", Label: "A player of your choice adds {C}"}}
	}
	return nil
}

func chosenFixedTable(t *testing.T) (*Game, *Player, *Player) {
	t.Helper()
	withCatalogHook(t, chosenFixedHook)
	g := newActiveGameWithSeats(t, 4)
	return g, g.Seats[0], g.Seats[1]
}

func chosenFixedTapped(t *testing.T, g *Game, id uuid.UUID) bool {
	t.Helper()
	c := findBattlefieldCard(g, id)
	if c == nil {
		t.Fatalf("source %s not on the battlefield", id)
	}
	return c.Tapped
}

// CR 605.3b, CR 106.4: the chosen opponent gets {G}{G}{G} at once, with
// no prompt, and the activator's pool stays empty.
func TestChosenPlayerFixedOutputGoesToTheChosenPlayer(t *testing.T) {
	g, me, opp := chosenFixedTable(t)
	src := pushBattlefieldForTest(g, me.ID, "Giant", "Creature — Giant Shaman", testChosenGGGOracle)
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{ChosenPlayer: opp.ID}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if !chosenFixedTapped(t, g, src) {
		t.Error("the cost was not paid")
	}
	if opp.ManaPool.CountColor("G") != 3 || opp.ManaPool.Total() != 3 {
		t.Errorf("opponent's pool = %v, want {G}{G}{G}", opp.ManaPool)
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("activator's pool = %v, want empty", me.ManaPool)
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("a printed output asked something: %+v", g.PendingChoices)
	}
	for _, u := range opp.ManaPool.Units() {
		if u.Source != src {
			t.Errorf("token %+v not sourced from the ability's permanent", u)
		}
	}
}

// Choosing yourself, or naming nobody, is an ordinary "Add {C}".
func TestChosenPlayerFixedOutputChoosingYourself(t *testing.T) {
	g, me, opp := chosenFixedTable(t)
	src := pushBattlefieldForTest(g, me.ID, "Chimes", "Artifact", testChosenCOracle)
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{ChosenPlayer: me.ID}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if me.ManaPool.CountColor("C") != 1 || opp.ManaPool.Total() != 0 {
		t.Errorf("pools: me %v opp %v, want one {C} in mine", me.ManaPool, opp.ManaPool)
	}
	src2 := pushBattlefieldForTest(g, me.ID, "Chimes", "Artifact", testChosenCOracle)
	if err := g.ActivateManaAbility(me.ID, src2, 0, ManaAbilityParams{}); err != nil {
		t.Fatalf("activate with no player named: %v", err)
	}
	if me.ManaPool.CountColor("C") != 2 {
		t.Errorf("pool = %v, want two {C}", me.ManaPool)
	}
}

// Refusals cost nothing: a stranger, a player who has left the game, and
// a colour named for a fixed output going to someone else.
func TestChosenPlayerFixedOutputRefusalsCostNothing(t *testing.T) {
	g, me, opp := chosenFixedTable(t)
	third := g.Seats[2]
	src := pushBattlefieldForTest(g, me.ID, "Chimes", "Artifact", testChosenCOracle)
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{ChosenPlayer: uuid.New()}); !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("a stranger: err = %v, want ErrPlayerNotFound", err)
	}
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{ChosenPlayer: opp.ID, Colors: []string{"C"}}); err == nil {
		t.Error("a colour named for a printed output going to the opponent was accepted")
	}
	if err := g.Concede(third.ID); err != nil {
		t.Fatalf("Concede: %v", err)
	}
	if err := g.ActivateManaAbility(me.ID, src, 0, ManaAbilityParams{ChosenPlayer: third.ID}); !errors.Is(err, ErrPlayerNotFound) {
		t.Errorf("a player who has left: err = %v, want ErrPlayerNotFound", err)
	}
	if chosenFixedTapped(t, g, src) || me.ManaPool.Total()+opp.ManaPool.Total() != 0 {
		t.Error("a refused activation paid or produced")
	}
}

// The auto-tapper never plans a "choose a player" row, fixed output or
// not: which player is the activator's decision.
func TestChosenPlayerFixedOutputIsNeverAutoTapped(t *testing.T) {
	g, me, _ := chosenFixedTable(t)
	pushBattlefieldForTest(g, me.ID, "Chimes", "Artifact", testChosenCOracle)
	if plan, ok := g.AutoTapForCost(me.ID, costFor(t, "{1}"), 0); ok {
		t.Errorf("{1} planned on a choose-a-player row: %v", plan)
	}
}
