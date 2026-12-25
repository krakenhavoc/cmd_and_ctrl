package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// steal_x_game_test.go is #8259 through the production runner: the bot's
// XOffer reaches the enumerator, the policy picks among the moves, the
// engine charges the X on the chosen one and the trigger takes its target.

const oracleThievingSkydiverBot = "f509ac02-f22e-4d1a-9fe1-afa96dd7806d"

// skydiverTurn plays the bot's precombat main phase with `islands` Islands
// and a Thieving Skydiver in hand, beside `others`, against an opponent
// who controls `artifacts`. It returns the names of the artifacts taken,
// the names of the creatures cast, and the untapped lands left.
func skydiverTurn(t *testing.T, stealX bool, islands int, others, artifacts []game.Card) (stolen, cast map[string]bool, left int) {
	t.Helper()
	room := newRoom(t, 2, 8259)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	bot := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	theirs := map[uuid.UUID]string{}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
		for i := 0; i < islands; i++ {
			seedBattlefield(g, bot, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
		}
		for _, a := range artifacts {
			theirs[seedBattlefield(g, opp, a)] = a.Name
		}
		seedHand(g, bot, game.Card{Name: "Thieving Skydiver", TypeLine: "Creature — Merfolk Rogue", ManaCost: "{1}{U}",
			OracleID: oracleThievingSkydiverBot, Power: 2, Toughness: 1})
		for _, c := range others {
			seedHand(g, bot, c)
		}
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	cfg.StealAtCheapestX = stealX
	ctx := context.Background()
	me := aiseat.NewStepped(room, bot.ID, heuristic.NewWithConfig(cfg), aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	them := aiseat.NewStepped(room, opp.ID, passPolicy{}, aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	for i := 0; i < 60 && g.Turn.Step == game.StepPrecombatMain; i++ {
		me.Step(ctx)
		if g.Turn.Step == game.StepPrecombatMain {
			them.Step(ctx)
		}
	}
	if n := me.Stats().Rejected; n != 0 {
		t.Errorf("the engine refused %d of the bot's moves", n)
	}
	stolen, cast = map[string]bool{}, map[string]bool{}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		switch {
		case c.Controller != bot.ID:
		case theirs[c.InstanceID] != "":
			stolen[c.Name] = true
		case c.Name == "Island":
			if !c.Tapped {
				left++
			}
		default:
			cast[c.Name] = true
		}
	}
	return stolen, cast, left
}

func stealArtifact(name, cost string) game.Card {
	return game.Card{Name: name, TypeLine: "Artifact", ManaCost: cost}
}

func stealSolRing() game.Card {
	c := stealArtifact("Sol Ring", "{1}")
	c.OracleID = "6ad8011d-3471-4369-9d68-b264cc027487"
	return c
}

func stealBear(name, cost string, size int) game.Card {
	return game.Card{Name: name, TypeLine: "Creature — Bear", ManaCost: cost, Power: size, Toughness: size}
}

// Six Islands, a Sol Ring to take and a three-drop beside the Skydiver. At
// X=4, the only X offered before, the Ring costs the whole turn; at X=1 the
// three-drop is cast too.
func TestTheSkydiverTakesASolRingForOneAndTheRestOfTheManaIsSpent(t *testing.T) {
	bear := []game.Card{stealBear("Merfolk Bear", "{2}{U}", 3)}
	ring := []game.Card{stealSolRing()}
	stolen, cast, _ := skydiverTurn(t, true, 6, bear, ring)
	if !stolen["Sol Ring"] || !cast["Thieving Skydiver"] || !cast["Merfolk Bear"] {
		t.Errorf("stole %v and cast %v, want the Sol Ring, the Skydiver and the Bear", stolen, cast)
	}
	stolen, cast, _ = skydiverTurn(t, false, 6, bear, ring)
	if stolen["Sol Ring"] && cast["Merfolk Bear"] {
		t.Errorf("with StealAtCheapestX off it stole %v and cast %v: the test shows no difference", stolen, cast)
	}
}

// With nothing else to cast the Skydiver still costs no more than the Ring
// needs.
func TestTheSkydiverKeepsTheManaTheStealDoesNotNeed(t *testing.T) {
	stolen, _, left := skydiverTurn(t, true, 6, nil, []game.Card{stealSolRing()})
	if !stolen["Sol Ring"] || left != 3 {
		t.Errorf("stole %v with %d Islands untapped, want the Sol Ring and 3", stolen, left)
	}
	if _, _, left = skydiverTurn(t, false, 6, nil, []game.Card{stealSolRing()}); left != 0 {
		t.Errorf("with StealAtCheapestX off %d Islands stay untapped, want 0: the test shows no difference", left)
	}
}

// The mana buys nothing else, so X is not cut below the better artifact.
func TestTheSkydiverPaysForTheBetterArtifactWithNothingElseToCast(t *testing.T) {
	artifacts := []game.Card{stealArtifact("Trinket", "{1}"), stealArtifact("Great Engine", "{4}")}
	stolen, _, _ := skydiverTurn(t, true, 7, nil, artifacts)
	if !stolen["Great Engine"] || stolen["Trinket"] {
		t.Errorf("stole %v, want the Great Engine", stolen)
	}
}

// Nothing in reach of any X: the kick buys nothing and is not paid.
func TestTheSkydiverIsNotKickedForAnArtifactOutOfReach(t *testing.T) {
	stolen, cast, left := skydiverTurn(t, true, 5, nil, []game.Card{stealArtifact("Great Engine", "{4}")})
	if len(stolen) != 0 || (cast["Thieving Skydiver"] && left != 3) {
		t.Errorf("stole %v, cast %v, %d Islands untapped, want an unkicked Skydiver or none", stolen, cast, left)
	}
}
