package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Your commander" is a commander you own (CR 903.3). One you have taken
// from an opponent is "a commander you control" and not yours.

const (
	yourCommanderJocasta = "787e6a7b-64f9-48ba-bccd-68dda3489b0f"
	yourCommanderWKabi   = "66950068-adf4-42d7-ad72-fdb4a0e58922"
)

// yourCommanderBoard is a 3/3 commander `owner` owns under the first
// seat's control, able to attack.
func yourCommanderBoard(t *testing.T, g *game.Game, owner uuid.UUID) uuid.UUID {
	t.Helper()
	me := g.Seats[0].ID
	id := effectstest.B21Commander(g, owner, "A Commander", "Legendary Creature — Human", 3, 3)
	if owner != me {
		effectstest.StealForTest(t, g, id, me)
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardByID(g, id).SummonedThisTurn = false })
	}
	return id
}

func TestJocastaCountsOnlyYourOwnCommandersDamage(t *testing.T) {
	for _, tc := range []struct {
		name  string
		owner int
		want  int
	}{{"your commander", 0, 1}, {"a stolen commander", 1, 0}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			jocasta := effectstest.B12Push(g, g.Seats[0].ID, "Jocasta, Automaton Avenger", "Legendary Artifact Creature — Robot Hero", yourCommanderJocasta, 2, 2)
			effectstest.AttackWith(t, g, g.Seats[2].ID, yourCommanderBoard(t, g, g.Seats[tc.owner].ID))
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.FindBattlefieldCardByID(g, jocasta).Counters[game.CounterPlusOne]; got != tc.want {
				t.Errorf("Jocasta has %d +1/+1 counters, want %d", got, tc.want)
			}
		})
	}
}

func TestJocastaGrowsWhenYourStolenCommanderConnects(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	thief := g.Seats[0]
	owner := g.Seats[1]
	jocasta := effectstest.B12Push(g, owner.ID, "Jocasta, Automaton Avenger", "Legendary Artifact Creature — Robot Hero", yourCommanderJocasta, 2, 2)
	effectstest.AttackWith(t, g, g.Seats[2].ID, yourCommanderBoard(t, g, owner.ID))
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.FindBattlefieldCardByID(g, jocasta).Counters[game.CounterPlusOne]; got != 1 {
		t.Errorf("%s attacked with the commander Jocasta's controller owns: %d counters, want 1", thief.Name, got)
	}
}

func TestWKabiNeedsYourOwnCommanderAttacking(t *testing.T) {
	for _, tc := range []struct {
		name  string
		owner int
		want  bool
	}{{"your commander", 0, true}, {"a stolen commander", 1, false}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.B12Push(g, me.ID, "W'Kabi, Shield of the Nation", "Legendary Creature — Human Warrior Hero", yourCommanderWKabi, 2, 3)
			effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
				InstanceID: uuid.New(), Name: "Big Artifact", TypeLine: "Artifact", ManaCost: "{5}", Owner: me.ID, Controller: me.ID,
			})
			effectstest.AttackWith(t, g, g.Seats[2].ID, yourCommanderBoard(t, g, g.Seats[tc.owner].ID))
			effectstest.PassPriorityAroundTable(t, g)
			if got := effectstest.FindBattlefieldByName(g, "Rhino") != uuid.Nil; got != tc.want {
				t.Errorf("Rhino created = %v, want %v", got, tc.want)
			}
		})
	}
}
