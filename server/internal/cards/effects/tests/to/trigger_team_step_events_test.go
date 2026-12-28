package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_team_step_events_test.go: CR 805.4d with real catalog cards at
// a Two-Headed Giant table (ADR 0248 §7, slice 2c). Under shared team
// turns the step events are emitted once per active player; an "each
// player's" ability triggers for each of them only when it refers to
// "that player".

const (
	howlingMineOracle  = "d26b27db-a567-4631-b4b6-7294222fbdd1"
	balefulForceOracle = "f26fa9e4-f528-4e22-8f7c-329fc3b633e4"
)

// teamsOf splits the seats into the active team and the other team, the
// other team's primary player (the seat its turns are taken on) first.
func teamsOf(g *game.Game) (ours, theirs []int) {
	me := g.Seats[g.Turn.ActiveSeat].ID
	for i, p := range g.Seats {
		if p.ID == me || g.AreTeammates(me, p.ID) {
			ours = append(ours, i)
		} else {
			theirs = append(theirs, i)
		}
	}
	if primary := g.PrimaryPlayerLocked(g.Seats[theirs[0]].Team); g.Seats[theirs[1]].ID == primary {
		theirs[0], theirs[1] = theirs[1], theirs[0]
	}
	return ours, theirs
}

// CR 805.4d: Howling Mine's "At the beginning of each player's draw
// step, if this artifact is untapped, that player draws an additional
// card" refers to that player, so in the other team's draw step it
// triggers once for each of its players, and each draws the extra card
// (CR 805.4b's draw first).
func TestHowlingMineTriggersForEachPlayerOfTheActiveTeam(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		howlingMineOracle: "At the beginning of each player's draw step, if this artifact is untapped, that player draws an additional card.",
	})
	g := newTwoHeadedGiantCatalogGame(t)
	ours, theirs := teamsOf(g)
	effectstest.PushCatalogPermanent(g, g.Seats[ours[0]].ID, "Howling Mine", "Artifact", howlingMineOracle, false)
	effectstest.AdvanceToStepOf(t, g, theirs[0], game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	before := []int{g.Seats[theirs[0]].Hand.Size(), g.Seats[theirs[1]].Hand.Size()}
	effectstest.AdvanceToStepOf(t, g, theirs[0], game.StepDraw)
	effectstest.PassPriorityAroundTable(t, g)
	for i, s := range theirs {
		if got := g.Seats[s].Hand.Size(); got != before[i]+2 {
			t.Errorf("seat %d drew %d cards in its team's draw step, want 2 (the draw and the Mine's)", s, got-before[i])
		}
	}
}

// CR 805.4d: Sorin, Solemn Visitor's emblem, "At the beginning of each
// opponent's upkeep, that player sacrifices a creature of their choice",
// refers to that player, so each opponent on the active team sacrifices
// one. An emblem has no card text in the database, only its own.
func TestSorinsEmblemTriggersForEachOpponentOfTheActiveTeam(t *testing.T) {
	g := newTwoHeadedGiantCatalogGame(t)
	ours, theirs := teamsOf(g)
	me := g.Seats[ours[0]].ID
	sorin := effectstest.PushCatalogPermanent(g, me, "Sorin, Solemn Visitor", "Legendary Planeswalker — Sorin", effectstest.SorinSolemnOracle, false)
	g.WithWriteLock(func() {
		if err := g.CreateEmblemForEffect(me, sorin); err != nil {
			t.Fatal(err)
		}
	})
	var bears []uuid.UUID
	for _, s := range theirs {
		bears = append(bears, effectstest.PushVanillaCreature(g, g.Seats[s].ID, "Bear", 2, 2))
	}
	effectstest.AdvanceToStepOf(t, g, theirs[0], game.StepUpkeep)
	for range theirs {
		effectstest.MonSettle(t, g)
		for _, c := range g.PendingChoices {
			if c.Kind != game.PendingChoiceSacrifice {
				t.Fatalf("unexpected prompt %s", c.Kind)
			}
			for i, s := range theirs {
				if c.Chooser == g.Seats[s].ID {
					effectstest.AnswerSacrifice(t, g, c.Chooser, bears[i])
				}
			}
			break
		}
	}
	for i, s := range theirs {
		if z := effectstest.E2Zone(g, bears[i]); z != game.ZoneGraveyard {
			t.Errorf("seat %d's creature is in %q, want the graveyard", s, z)
		}
	}
}

// CR 805.4d: Baleful Force's "At the beginning of each upkeep, you draw
// a card and you lose 1 life" does not refer to that player, so the other
// team's upkeep triggers it once, not once per player of that team.
func TestBalefulForceTriggersOnceInATeamsUpkeep(t *testing.T) {
	effectstest.InstallRulesTexts(t, map[string]string{
		balefulForceOracle: "At the beginning of each upkeep, you draw a card and you lose 1 life.",
	})
	g := newTwoHeadedGiantCatalogGame(t)
	ours, theirs := teamsOf(g)
	me := g.Seats[ours[0]]
	effectstest.PushCatalogPermanent(g, me.ID, "Baleful Force", "Creature — Elemental", balefulForceOracle, false)
	effectstest.AdvanceToStepOf(t, g, ours[0], game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	hand, life := me.Hand.Size(), me.Life
	effectstest.AdvanceToStepOf(t, g, theirs[0], game.StepUpkeep)
	effectstest.PassPriorityAroundTable(t, g)
	if got := me.Hand.Size() - hand; got != 1 {
		t.Errorf("Baleful Force drew %d cards in the other team's upkeep, want 1", got)
	}
	if got := life - me.Life; got != 1 {
		t.Errorf("Baleful Force's team lost %d life, want 1", got)
	}
}
