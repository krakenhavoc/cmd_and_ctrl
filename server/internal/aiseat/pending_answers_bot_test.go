package aiseat_test

import (
	"context"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// pending_answers_bot_test.go is #9690's two boards on the real engine: at a
// Two-Headed Giant table the bot's teammate has an answer on the stack, and
// the bot holds one of its own for the same permanent.

// teamPendingTable is a Two-Headed Giant table in the first team's main
// phase: mate and bot against foe and foe2, no hands, no commanders.
func teamPendingTable(t *testing.T) (g *game.Game, mate, bot, foe *game.Player) {
	t.Helper()
	g = game.NewGame()
	for range 4 {
		if _, err := g.AddPlayer("Bot", monoRedDeck(uuid.Nil)); err != nil {
			t.Fatal(err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatal(err)
	}
	if err := g.Start(rand.New(rand.NewPCG(7, 9))); err != nil {
		t.Fatal(err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatal(err)
		}
	}
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
	})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	for _, land := range []string{"Island", "Island", "Swamp", "Forest"} {
		giveUpPut(g, g.Seats[1], game.Card{Name: land, TypeLine: "Basic Land — " + land})
	}
	return g, g.Seats[0], g.Seats[1], g.Seats[2]
}

// giveHand puts c in p's hand.
func giveHand(g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	c.InstanceID, c.Owner, c.Controller = uuid.New(), p.ID, p.ID
	c.AddKnower(p.ID)
	g.WithWriteLock(func() { p.Hand.PushTop(c) })
	return c.InstanceID
}

// passToBot hands priority on until bot has it, the stack untouched.
func passToBot(t *testing.T, g *game.Game, bot *game.Player) {
	t.Helper()
	items := len(g.StackMeta)
	for range len(g.Seats) {
		if g.Turn.PriorityHolder >= 0 && g.Seats[g.Turn.PriorityHolder].ID == bot.ID {
			break
		}
		if err := g.PassPriority(); err != nil {
			t.Fatal(err)
		}
	}
	if g.Seats[g.Turn.PriorityHolder].ID != bot.ID || len(g.StackMeta) != items || items == 0 {
		t.Fatalf("priority with seat %d and %d items on the stack, want the bot's and %d", g.Turn.PriorityHolder, len(g.StackMeta), items)
	}
}

func pendingAnswerPick(t *testing.T, g *game.Game, bot uuid.UUID, off bool) string {
	t.Helper()
	pol := giveUpPolicy(func(c *heuristic.Config) { c.ReadsPendingAnswers = !off })
	in := giveUpWindow(g, pol, bot)
	d, tr, err := pol.DecideTraced(context.Background(), in)
	if err != nil || d.Index < 0 {
		t.Fatalf("decision %+v, error %v", d, err)
	}
	for _, c := range tr.Candidates {
		t.Logf("off %v: %+.2f %s (%s)", off, c.Value, in.Moves[c.Index].Label, c.Reason)
	}
	return in.Moves[d.Index].Label
}

func wantPendingPicks(t *testing.T, g *game.Game, bot uuid.UUID, on, off string) {
	t.Helper()
	if got := pendingAnswerPick(t, g, bot, false); !strings.Contains(got, on) {
		t.Errorf("chose %q, want %q", got, on)
	}
	if got := pendingAnswerPick(t, g, bot, true); !strings.Contains(got, off) {
		t.Errorf("switch off: chose %q, want %q", got, off)
	}
}

var (
	putrefy     = game.Card{Name: "Putrefy", TypeLine: "Instant", ManaCost: "{1}{B}{G}", OracleID: "9b271430-f53d-42d6-a547-2f286dd9bcb6"}
	dispersal   = game.Card{Name: "Ephara's Dispersal", TypeLine: "Instant", ManaCost: "{3}{U}", OracleID: "1e0bb57a-f5c7-45e9-b5b9-5bb3ec930108"}
	mutation    = game.Card{Name: "Darksteel Mutation", TypeLine: "Enchantment — Aura", ManaCost: "{1}{W}", OracleID: "05a4f8ff-49da-42af-add5-6248c4b0644b"}
	horror      = game.Card{Name: "Hullbreaker Horror", TypeLine: "Creature — Kraken Horror", ManaCost: "{5}{U}{U}", OracleID: "d4a84e78-d9b9-4c67-8a4b-4329e65f0f15", Power: 7, Toughness: 8}
	frogLizard  = game.Card{Name: "Frog Lizard", TypeLine: "Token Creature — Frog Lizard", Power: 6, Toughness: 6}
	oblivionSow = game.Card{Name: "Oblivion Sower", TypeLine: "Creature — Eldrazi", ManaCost: "{6}", OracleID: "d39b9f64-dc9b-413f-8d05-e21ef46d6756", Power: 5, Toughness: 8}
)

// Seed 12012400, round 8: the teammate's Hullbreaker Horror is returning a
// token to its owner's hand. A nontoken creature it returns comes back, so
// removal at one is priced as before.
func TestNoRemovalAtATokenATeammateIsReturning(t *testing.T) {
	grizzly := game.Card{Name: "Colossal Dreadmaw", TypeLine: "Creature — Dinosaur", ManaCost: "{4}{G}{G}", Power: 6, Toughness: 6}
	for _, tc := range []struct {
		name    string
		pick    game.Card
		on, off string
	}{
		{"a token", frogLizard, "Pass", "targeting Frog Lizard"},
		{"a card", grizzly, "targeting Colossal Dreadmaw", "targeting Colossal Dreadmaw"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, mate, bot, foe := teamPendingTable(t)
			giveUpPut(g, mate, horror)
			pick := giveUpPut(g, foe, tc.pick)
			giveHand(g, bot, putrefy)
			castFor(t, g, mate, giveHand(g, mate, game.Card{Name: "Ornithopter", TypeLine: "Artifact Creature — Thopter", Toughness: 2}))
			effectstest.AnswerMode(t, g, effectstest.ModePickChoiceFor(g, mate.ID), mate.ID, 1)
			effectstest.AnswerPickTarget(t, g, pick)
			passToBot(t, g, bot)
			wantPendingPicks(t, g, bot.ID, tc.on, tc.off)
		})
	}
}

func castFor(t *testing.T, g *game.Game, p *game.Player, id uuid.UUID, targets ...game.TargetRef) {
	t.Helper()
	if err := g.CastSpell(p.ID, id, game.CastSpellParams{Targets: targets}); err != nil {
		t.Fatalf("cast: %v", err)
	}
}

// Seed 12012206, round 11: the teammate's Darksteel Mutation is about to turn
// the Oblivion Sower into a 0/1.
func TestNoBounceUnderATeammatesAura(t *testing.T) {
	g, mate, bot, foe := teamPendingTable(t)
	sower := giveUpPut(g, foe, oblivionSow)
	giveHand(g, bot, dispersal)
	castFor(t, g, mate, giveHand(g, mate, mutation), game.TargetRef{Kind: game.TargetCard, ID: sower})
	passToBot(t, g, bot)
	wantPendingPicks(t, g, bot.ID, "Pass", "targeting Oblivion Sower")
}
