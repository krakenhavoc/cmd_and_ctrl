package testsp

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pick_your_poison_playtest_test.go — S9-12: "Choose any number of modes that
// total exactly 4. You may choose the same mode more than once."

const pickYourPoisonOracle = "191634b4-42e5-499f-a1a8-1d0407626be8"

func castPickYourPoison(t *testing.T, g *game.Game, modes []int, targets []game.TargetRef) error {
	_, err := effectstest.CastPawprintSpell(t, g, "Pick Your Poison", "Sorcery", "{3}{B}{G}", "{C}{C}{C}{B}{G}", pickYourPoisonOracle, modes, targets)
	return err
}

func TestPickYourPoisonTwoCountersAndASnakeTotalFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)

	if err := castPickYourPoison(t, g, []int{0, 1, 0}, []game.TargetRef{
		effectstest.ModeTargetRef(bear, 0), effectstest.ModeTargetRef(bear, 2),
	}); err != nil {
		t.Fatalf("[1] + [2] + [1] (exactly 4) was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)

	c, ok := g.LookupCardForEffect(bear)
	if !ok || c.Counters[game.CounterPlusOne] != 2 {
		t.Fatalf("the Bear should carry two +1/+1 counters, got %v", c.Counters)
	}
	snakes := 0
	for _, p := range g.Battlefield.Cards {
		if p.Name == "Snake" && p.IsToken() && p.Controller == me.ID {
			snakes++
		}
	}
	if snakes != 1 {
		t.Errorf("created %d Snakes, want 1", snakes)
	}
}

func TestPickYourPoisonTheFourModeAloneShrinksEveryCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%4]
	elf := effectstest.PushVanillaCreature(g, opp.ID, "Elf", 2, 2)
	giant := effectstest.PushVanillaCreature(g, me.ID, "Giant", 4, 4)

	if err := castPickYourPoison(t, g, []int{2}, nil); err != nil {
		t.Fatalf("[4] alone was refused: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(elf) {
		t.Error("the 2/2 should have died to -2/-2")
	}
	if !g.Battlefield.Contains(giant) {
		t.Error("the 4/4 should have survived as a 2/2")
	}
}

func TestPickYourPoisonRefusesATotalOtherThanFour(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)

	for _, modes := range [][]int{{1}, {1, 0}, {2, 0}, {1, 1, 0}, {0, 0, 0, 0, 0}} {
		var targets []game.TargetRef
		for occ, m := range modes {
			if m == 0 {
				targets = append(targets, effectstest.ModeTargetRef(bear, occ))
			}
		}
		if err := castPickYourPoison(t, g, modes, targets); err == nil {
			t.Fatalf("modes %v do not total exactly 4 and were accepted", modes)
		}
		for _, c := range me.Hand.Cards {
			if c.Name == "Pick Your Poison" {
				me.Hand.Remove(c.InstanceID)
				break
			}
		}
		me.ManaPool = nil
	}
}
