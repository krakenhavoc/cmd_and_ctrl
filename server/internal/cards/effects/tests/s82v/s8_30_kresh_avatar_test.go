package testss82v

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s8_30_kresh_avatar_test.go — seam S8-30 (#6479): the devoured event and
// Kresh the Bloodbraided Avatar.

const (
	s830Kresh    = "545661d2-e2bd-4823-9cd3-90a8821cde51"
	s830Mycoloth = "d7fd16ce-282d-49cd-b2b4-0d25935e7a72"
)

func s830Oozes(g *game.Game, owner uuid.UUID) []int {
	var out []int
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Ooze" && c.Controller == owner && c.IsToken() {
			out = append(out, c.Power)
		}
	}
	return out
}

func TestS830KreshMakesAnOozeOfEachDevouredCreaturesPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.GiveVanguard(t, g, me, s830Kresh, 0, 0)
	big := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Big Goblin", TypeLine: "Creature — Goblin",
		Power: 3, Toughness: 3, Owner: me.ID, Controller: me.ID})
	small := effectstest.PushDevourFodder(g, me.ID, "Goblin A")
	effectstest.CastDevourer(t, g, "Mycoloth", s830Mycoloth)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID, big, small)
	effectstest.PassPriorityAroundTable(t, g)
	got := s830Oozes(g, me.ID)
	if len(got) != 2 || got[0]+got[1] != 4 || (got[0] != 3 && got[1] != 3) {
		t.Errorf("Oozes %v, want a 3/3 and a 1/1", got)
	}
}

func TestS830KreshIgnoresASacrificeThatIsNotADevour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.GiveVanguard(t, g, me, s830Kresh, 0, 0)
	goblin := effectstest.PushDevourFodder(g, me.ID, "Goblin A")
	effectstest.AvB9Sacrifice(t, g, goblin)
	if got := s830Oozes(g, me.ID); len(got) != 0 {
		t.Errorf("an ordinary sacrifice made Oozes %v", got)
	}
}

func TestS830KreshDeclinedDevourMakesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.GiveVanguard(t, g, me, s830Kresh, 0, 0)
	effectstest.PushDevourFodder(g, me.ID, "Goblin A")
	effectstest.CastDevourer(t, g, "Mycoloth", s830Mycoloth)
	effectstest.AnswerEntryChoice(t, g, game.PendingChoiceEntrySacrifice, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := s830Oozes(g, me.ID); len(got) != 0 {
		t.Errorf("a declined devour made Oozes %v", got)
	}
}
