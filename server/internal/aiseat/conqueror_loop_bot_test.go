package aiseat_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// conqueror_loop_bot_test.go — #9254, through the real card, the real wire
// and the real runner. Two opposing Charismatic Conquerors: the Vampire one
// makes when its offer is declined has the other ask in turn, and each bot
// would sooner give a Vampire than tap the blocker it needs.

const botConquerorOracle = "3dcc35f3-74dc-46a8-8aa9-3411189f0547"

// alwaysDeclines stands in for a person who answers no to every yes-or-no
// prompt and passes otherwise. asked is how many such prompts it was given.
type alwaysDeclines struct{ asked int }

func (*alwaysDeclines) Name() string { return "always-declines" }

func (a *alwaysDeclines) Decide(_ context.Context, in aiseat.Input) (aiseat.Decision, error) {
	for i, m := range in.Moves {
		var c struct {
			Apply *bool `json:"apply"`
		}
		if m.Kind == legal.KindChoice && json.Unmarshal(m.Params, &c) == nil && c.Apply != nil && !*c.Apply {
			a.asked++
			return aiseat.Decision{Index: i}, nil
		}
	}
	for i, m := range in.Moves {
		if m.Kind == legal.KindPass {
			return aiseat.Decision{Index: i}, nil
		}
	}
	return aiseat.Decision{Index: aiseat.Decline}, nil
}

// conquerorMirror has the active seat cast a Conqueror into an opponent's,
// and steps both bots until the stack is empty or maxSteps rounds pass. It
// returns the Vampires each side has and the rounds. active plays the
// casting seat and other the opponent. mine and theirs are the Conquerors each side ends up with. At 6 life each, with three tapped 4/4s
// on each side due to attack next turn, every untapped creature is a
// blocker its controller needs.
func conquerorMirror(t *testing.T, active, other aiseat.Policy, mine, theirs, maxSteps int) (myVampires, theirVampires, rounds int) {
	t.Helper()
	room := newRoom(t, 2, 9254)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
		p.Hand.Cards = nil
		p.Life = 6
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := otherSeat(g, me)
	conqueror := func(p *game.Player) game.Card {
		c := game.Card{InstanceID: uuid.New(), Name: "Charismatic Conqueror", OracleID: botConquerorOracle,
			TypeLine: "Creature — Vampire Soldier", Power: 2, Toughness: 2, Owner: p.ID, Controller: p.ID}
		c.AddKnowersAll(seatIDs(g))
		return c
	}
	for range theirs {
		g.Battlefield.PushTop(conqueror(opp))
	}
	for range mine - 1 {
		g.Battlefield.PushTop(conqueror(me))
	}
	for range 3 {
		putCreature(g, opp, "Colossus", 4, 4)
		putCreature(g, me, "Colossus", 4, 4)
	}
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Name == "Colossus" {
			c.Tapped = true
		}
	}
	cast := conqueror(me)
	me.Hand.PushTop(cast)
	if err := g.CastSpell(me.ID, cast.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	var runners []*aiseat.Runner
	for _, p := range g.Seats {
		pol := other
		if p.ID == me.ID {
			pol = active
		}
		runners = append(runners, aiseat.NewSteppedRunner(room, p.ID, pol, aiseat.Config{MaxActionsPerWake: 1}, testLogger()))
	}
	count := func(p *game.Player) int {
		n := 0
		for i := range g.Battlefield.Cards {
			if c := &g.Battlefield.Cards[i]; c.Name == "Vampire" && c.Controller == p.ID {
				n++
			}
		}
		return n
	}
	for n := 1; n <= maxSteps; n++ {
		for _, r := range runners {
			r.Step(context.Background())
		}
		if len(g.StackMeta) == 0 && len(g.PendingChoices) == 0 && len(g.PendingTriggers) == 0 {
			return count(me), count(opp), n
		}
	}
	return count(me), count(opp), maxSteps
}

// conquerorBot is the heuristic, with StopOptionalLoops as given.
func conquerorBot(stop bool) aiseat.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.StopOptionalLoops = stop
	return heuristic.NewWithConfig(cfg)
}

func TestTwoConquerorsDoNotMakeVampiresForever(t *testing.T) {
	const limit = 300
	for _, c := range []struct {
		name         string
		mine, theirs int
	}{
		{"one each", 1, 1},
		{"two against one", 2, 1},
		{"one against two", 1, 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			if a, b, n := conquerorMirror(t, conquerorBot(true), conquerorBot(true), c.mine, c.theirs, limit); n == limit {
				t.Errorf("after %d rounds, %d Vampires against %d, the stack is not empty: the bots are declining in a loop", n, a, b)
			}
			if a, b, n := conquerorMirror(t, conquerorBot(false), conquerorBot(false), c.mine, c.theirs, limit); n != limit {
				t.Errorf("without StopOptionalLoops the stack emptied after %d rounds, %d Vampires against %d: the test shows nothing", n, a, b)
			}
		})
	}
}

// Against a person who never taps, the bot's own tap ends the loop. The cap
// is the bot's alone: the person is still asked about every creature the bot
// gets, and each no still makes a Vampire.
func TestTheBotAloneEndsTheConquerorLoop(t *testing.T) {
	const limit, declines = 400, 25 // heuristic.optionalLoopCap
	for _, botActive := range []bool{true, false} {
		run := func(stop bool) (bots, persons, rounds, asked int) {
			person, bot := &alwaysDeclines{}, conquerorBot(stop)
			if botActive {
				bots, persons, rounds = conquerorMirror(t, bot, person, 1, 1, limit)
			} else {
				persons, bots, rounds = conquerorMirror(t, person, bot, 1, 1, limit)
			}
			return bots, persons, rounds, person.asked
		}
		bots, persons, n, asked := run(true)
		t.Logf("bot active %v: the bot has %d Vampires, the person %d, after %d rounds; the person was asked %d times", botActive, bots, persons, n, asked)
		if n == limit {
			t.Fatalf("bot active %v: after %d rounds the stack is not empty: the bot's tap did not end the loop", botActive, n)
		}
		// One Vampire for each no: the person has the bot's, the bot the person's.
		if persons != declines || bots != asked {
			t.Errorf("bot active %v: the person has %d Vampires, want %d, and the bot %d for %d declines", botActive, persons, declines, bots, asked)
		}
		if bots, persons, n, _ := run(false); n != limit {
			t.Errorf("bot active %v: without StopOptionalLoops the stack emptied after %d rounds, %d Vampires against %d: the test shows nothing", botActive, n, bots, persons)
		}
	}
}
