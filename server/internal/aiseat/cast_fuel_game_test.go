package aiseat_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cast_fuel_game_test.go is #9299 through the production runner and the
// engine: the catalog's Arcane Bombardment and Aetherize, played on from the
// bot's main phase to its next one, so a hold is judged by what becomes of
// the held card.

// fuelCast is one instant or sorcery card the bot cast from hand.
type fuelCast struct {
	name string
	seat int // whose turn it was: 0 the bot, then in turn order
	step game.Step
}

func (c fuelCast) String() string { return fmt.Sprintf("%s in seat %d's %s", c.name, c.seat, c.step) }

type fuelSetup struct {
	seats  int
	lands  int
	hand   []game.Card
	swarm  int         // how many 3/3s each opponent has
	theirs []game.Card // what the seat after the bot has besides
	draws  bool        // its graveyard is Harmonizes, not Hordeling Outbursts
}

// graveyard is the sorcery the bot's graveyard is full of.
func (s fuelSetup) graveyard() game.Card {
	if s.draws {
		return giftCard("Harmonize", "7eff84f1-f772-497a-b350-bbc93d0230f7", "Sorcery", "{2}{G}{G}")
	}
	return giftCard("Hordeling Outburst", "a6450b8e-eb18-431c-9eb7-7daf107978b2", "Sorcery", "{1}{R}{R}")
}

func fuelOff(c *heuristic.Config) { c.HoldCastFuel = false }

// fuelResult is one turn cycle of the bot's.
type fuelResult struct {
	casts  []fuelCast // the instants and sorceries it cast from hand
	copies int        // the cards Arcane Bombardment exiled
	alive  bool
	bears  int // the bot's creatures that are no tokens
}

// fuelCycle plays from the bot's precombat main phase to its next one.
func fuelCycle(t *testing.T, s fuelSetup, off ...func(*heuristic.Config)) (r fuelResult) {
	t.Helper()
	room := newRoom(t, s.seats, 9299)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	first := g.Turn.ActiveSeat
	seats := make([]*game.Player, s.seats)
	for i := range seats {
		seats[i] = g.Seats[(first+i)%s.seats]
	}
	inHand := map[uuid.UUID]string{}
	g.WithWriteLock(func() {
		for _, p := range seats {
			p.Hand.Cards, p.Command.Cards, p.Graveyard.Cards = nil, nil, nil
			// Nothing but lands to draw.
			for i := range p.Library.Cards {
				p.Library.Cards[i].Name, p.Library.Cards[i].TypeLine = "Mountain", "Basic Land — Mountain"
				p.Library.Cards[i].ManaCost, p.Library.Cards[i].OracleID = "", ""
			}
		}
		for range s.lands {
			seedBattlefield(g, seats[0], game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
		}
		seedBattlefield(g, seats[0], giftCard("Arcane Bombardment", "1e36a42f-58e2-49bc-8c14-7f75e1d8ef98", "Enchantment", "{4}{R}{R}"))
		for _, c := range s.theirs {
			seedBattlefield(g, seats[1], c)
		}
		for range 6 {
			seedGraveyard(g, seats[0], s.graveyard())
		}
		for i, p := range seats {
			for range s.swarm {
				if i > 0 {
					seedBattlefield(g, p, stealBear("Ogre", "{2}{R}", 3))
				}
			}
		}
		for _, c := range s.hand {
			inHand[seedHand(g, seats[0], c)] = c.Name
		}
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	for _, f := range off {
		f(&cfg)
	}
	at := func() int { return (g.Turn.ActiveSeat - first + s.seats) % s.seats }
	bots := make([]*aiseat.Runner, s.seats)
	for i, p := range seats {
		pol := heuristic.New()
		if i == 0 {
			pol = heuristic.NewWithConfig(cfg)
		}
		bots[i] = aiseat.NewStepped(room, p.ID, pol, aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	}
	left := false
	for range 4000 {
		if at() != 0 {
			left = true
		} else if left && g.Turn.Step == game.StepPrecombatMain {
			break
		}
		if seats[0].Eliminated {
			return r
		}
		for _, b := range bots {
			b.Step(context.Background())
			for _, c := range seats[0].Graveyard.Cards {
				if name, ok := inHand[c.InstanceID]; ok {
					delete(inHand, c.InstanceID)
					r.casts = append(r.casts, fuelCast{name, at(), g.Turn.Step})
				}
			}
		}
		r.copies = 0
		for i := range g.Exile.Cards {
			if n := g.Exile.Cards[i].Name; n == s.graveyard().Name || n == "Aetherize" || n == "Ponder" {
				r.copies++
			}
		}
	}
	if n := bots[0].Stats().Rejected; n != 0 {
		t.Errorf("the engine refused %d of the bot's moves", n)
	}
	r.alive = true
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.Controller == seats[0].ID && c.IsCreature() && !c.IsToken() {
			r.bears++
		}
	}
	return r
}

func aetherizeCard() game.Card {
	return giftCard("Aetherize", "7c779721-cd1b-4696-9ae9-68ccc284ed2a", "Instant", "{3}{U}")
}

func aetherizes(n int) []game.Card {
	var out []game.Card
	for range n {
		out = append(out, aetherizeCard())
	}
	return out
}

func fuelPonder() game.Card {
	return giftCard("Ponder", "02090581-61aa-4348-ad57-451be8ee91c2", "Sorcery", "{U}")
}

// check plays s with the switch off and then on, and compares the casts.
func (s fuelSetup) check(t *testing.T, off, on string, copies int) {
	t.Helper()
	if r := fuelCycle(t, s, fuelOff); fmt.Sprint(r.casts) != off {
		t.Errorf("switch off: cast %v, want %s (the test shows no difference)", r.casts, off)
	}
	if r := fuelCycle(t, s); fmt.Sprint(r.casts) != on || r.copies != copies || !r.alive {
		t.Errorf("cast %v with %d copies made, still in the game %v; want %s and %d", r.casts, r.copies, r.alive, on, copies)
	}
}

// With nothing attacking, Aetherize waits for the last end step before the
// bot's turn, and Arcane Bombardment triggers there all the same.
func TestAetherizeWaitsAndStillMakesTheCopy(t *testing.T) {
	const main = "[Aetherize in seat 0's precombat_main]"
	fuelSetup{seats: 2, lands: 11, hand: aetherizes(1)}.check(t, main, "[Aetherize in seat 1's end]", 1)
	fuelSetup{seats: 4, lands: 11, hand: aetherizes(1)}.check(t, main, "[Aetherize in seat 3's end]", 1)
}

// Five Ogres a seat attack in between: the held card answers them, and the
// copy is made then.
func TestTheHeldAetherizeAnswersTheAttack(t *testing.T) {
	const main = "[Aetherize in seat 0's precombat_main]"
	fuelSetup{seats: 2, lands: 11, swarm: 5, hand: aetherizes(1)}.check(t, main, "[Aetherize in seat 1's declare_attackers]", 1)
	fuelSetup{seats: 4, lands: 11, swarm: 5, hand: aetherizes(1)}.check(t, main, "[Aetherize in seat 1's declare_attackers]", 1)
}

// Two Aetherizes are worth two triggers: one in each of two turns, the bot's
// own only when no opponent's turn is left for it. Heads-up that is what the bot
// did before too, and the switch rightly changes nothing.
func TestTwoAetherizesTakeTwoTurnsTriggers(t *testing.T) {
	const both = "[Aetherize in seat 0's precombat_main Aetherize in seat 1's end]"
	fuelSetup{seats: 2, lands: 11, hand: aetherizes(2)}.check(t, both, both, 2)
	fuelSetup{seats: 4, lands: 11, hand: aetherizes(2)}.check(t, "[Aetherize in seat 0's precombat_main Aetherize in seat 3's end]", "[Aetherize in seat 2's end Aetherize in seat 3's end]", 2)
}

// Ponder takes the bot's own turn's trigger and Aetherize a later one.
// With draws in the graveyard the copy is worth more, and the switch-off bot
// spends the Aetherize at once in the next seat's upkeep.
func TestPonderAndAetherizeTakeTwoTriggers(t *testing.T) {
	fuelSetup{seats: 4, lands: 11, draws: true, hand: append(aetherizes(1), fuelPonder())}.check(t,
		"[Ponder in seat 0's precombat_main Aetherize in seat 1's upkeep]", "[Ponder in seat 0's precombat_main Aetherize in seat 3's end]", 2)
}

// Grand Abolisher stops the bot casting in the only other turn.
func TestAetherizeIsNotHeldForATurnItCannotBeCastIn(t *testing.T) {
	lock := giftCard("Grand Abolisher", "c749f23c-40c0-4159-b84c-a70cbb062c14", "Creature — Human Cleric", "{W}{W}")
	lock.Power, lock.Toughness = 2, 2
	const main = "[Aetherize in seat 0's precombat_main]"
	fuelSetup{seats: 2, lands: 11, hand: aetherizes(1), theirs: []game.Card{lock}}.check(t, main, main, 1)
}

// The hold does not cost the bot its turn: the creature is cast, and the
// Aetherize too when the mana pays for both.
func TestTheFuelHoldDevelopsFirst(t *testing.T) {
	for lands, want := range map[int]string{9: "[Aetherize in seat 1's end]", 5: "[]"} {
		r := fuelCycle(t, fuelSetup{seats: 2, lands: lands, hand: append(aetherizes(1), stealBear("Big Bear", "{3}{U}", 4))})
		if fmt.Sprint(r.casts) != want || r.bears != 1 {
			t.Errorf("%d lands: cast %v and %d creatures, want %s and the Bear", lands, r.casts, r.bears, want)
		}
	}
}

// Three cards drawn now, with seven lands left to spend on them, are worth more
// than a kept answer while nothing attacks. Against five Ogres a seat they are
// not.
func TestACopyThatDrawsIsTakenAtOnceWhenNothingThreatens(t *testing.T) {
	const main = "[Aetherize in seat 0's precombat_main]"
	fuelSetup{seats: 4, lands: 11, draws: true, hand: aetherizes(1)}.check(t, main, main, 1)
	s := fuelSetup{seats: 4, lands: 11, draws: true, swarm: 5, hand: aetherizes(1)}
	s.check(t, main, "[Aetherize in seat 1's declare_attackers]", 1)
	if fuelCycle(t, s, fuelOff).alive {
		t.Error("switch off: the bot lived through three attacks; the test shows no difference")
	}
}
