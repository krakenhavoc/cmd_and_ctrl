package testss82v

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// seam9_03_dice_three_test.go — S9-03 dice III (#6479) and the h009–h010
// cards built on it. Every roll goes through the dice door and every answer
// through the prompt a player would see.

const (
	s903BigIdea = "976fb4c7-f330-4b8b-8f87-e6839d9a2880"
)

func TestSeam9_03CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		s903BigIdea: "The Big Idea",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// s903Roll has `who` roll n d<sides> through the dice door.
func s903Roll(t *testing.T, g *game.Game, who uuid.UUID, sides, n int) {
	t.Helper()
	g.WithWriteLock(func() {
		if err := g.RollDiceThenForEffect(game.DiceRoll{Player: who, Sides: sides, N: n}); err != nil {
			t.Fatalf("roll: %v", err)
		}
	})
}

// s903Rolls are the EventRollDie announced since `from`.
func s903Rolls(g *game.Game, from int) []game.Event {
	var out []game.Event
	g.ReadSnapshot(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				out = append(out, ev)
			}
		}
	})
	return out
}

// s903Prompt is the open option pick whose key starts with prefix, or nil.
func s903Prompt(g *game.Game, prefix string) *game.PendingChoice {
	var out *game.PendingChoice
	g.ReadSnapshot(func() {
		for _, c := range g.PendingChoices {
			if c != nil && strings.HasPrefix(c.PickThen, prefix) {
				cp := *c
				out = &cp
			}
		}
	})
	return out
}

func s903Answer(t *testing.T, g *game.Game, c *game.PendingChoice, i int) {
	t.Helper()
	if err := g.ResolveOptionPick(c.ID, c.Chooser, i); err != nil {
		t.Fatalf("answer %d to %q: %v", i, c.Reason, err)
	}
}

// s903Restore round-trips the table through a snapshot.
func s903Restore(t *testing.T, g *game.Game) *game.Game {
	t.Helper()
	return effectstest.RestoreThroughJSON(t, g)
}

func s903Tokens(g *game.Game, owner uuid.UUID, name string) []uuid.UUID {
	var out []uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == owner && c.IsToken() && c.Name == name {
				out = append(out, c.InstanceID)
			}
		}
	})
	return out
}

// --- The Big Idea -----------------------------------------------------------

func s903PushBigIdea(t *testing.T, g *game.Game, me *game.Player) (uuid.UUID, []uuid.UUID) {
	t.Helper()
	idea := effectstest.PushCatalogPermanent(g, me.ID, "The Big Idea", "Legendary Creature — Brainiac Villain", s903BigIdea, false)
	var brains []uuid.UUID
	for i := 0; i < 2; i++ {
		brains = append(brains, effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
			InstanceID: uuid.New(), Name: "Brainiac", TypeLine: "Token Creature — Brainiac",
			PrintedPTKnown: true, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID,
		}))
	}
	return idea, brains
}

// Tapping three Brainiacs (The Big Idea among them) makes the next d6 two
// d6 totalled: one die is announced, its result 2 to 12, and the next roll
// after that is an ordinary d6. A d20 in between leaves it waiting.
func TestBigIdeaNextSixSidedDieIsTwoTotalled(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	idea, brains := s903PushBigIdea(t, g, me)
	if err := g.ActivateCatalogAbility(me.ID, idea, 1, game.ActivateAbilityParams{TapIDs: brains[:1]}); err == nil {
		t.Fatal("activated tapping two Brainiacs")
	}
	big := 0
	for round := 0; round < 12; round++ {
		g.WithWriteLock(func() {
			for _, id := range append([]uuid.UUID{idea}, brains...) {
				_ = g.UntapTargetForEffect(id)
			}
		})
		if err := g.ActivateCatalogAbility(me.ID, idea, 1, game.ActivateAbilityParams{TapIDs: append([]uuid.UUID{idea}, brains...)}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		from := len(g.Events)
		s903Roll(t, g, me.ID, 20, 1)
		if ev := s903Rolls(g, from); len(ev) != 1 || ev[0].Amount > 20 {
			t.Fatalf("d20 %+v", ev)
		}
		from = len(g.Events)
		s903Roll(t, g, me.ID, 6, 2)
		ev := s903Rolls(g, from)
		if len(ev) != 2 {
			t.Fatalf("announced %+v, want two dice", ev)
		}
		if ev[0].Amount < 2 || ev[0].Amount > 12 || ev[1].Amount < 1 || ev[1].Amount > 6 {
			t.Fatalf("dice %d and %d: want a total of two d6 and a d6", ev[0].Amount, ev[1].Amount)
		}
		if ev[0].Amount > 6 {
			big++
		}
		from = len(g.Events)
		s903Roll(t, g, me.ID, 6, 1)
		if ev := s903Rolls(g, from); len(ev) != 1 || ev[0].Amount > 6 {
			t.Fatalf("the replacement was not spent: %+v", ev)
		}
	}
	if big == 0 {
		t.Error("twelve totals and none above 6")
	}
}

// An opponent's d6 is not "you"; the replacement survives a restore.
func TestBigIdeaWaitsForItsControllersRollAcrossARestore(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, them := g.Seats[0], g.Seats[1]
	idea, brains := s903PushBigIdea(t, g, me)
	if err := g.ActivateCatalogAbility(me.ID, idea, 1, game.ActivateAbilityParams{TapIDs: append([]uuid.UUID{idea}, brains...)}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for i := 0; i < 20; i++ {
		from := len(g.Events)
		s903Roll(t, g, them.ID, 6, 1)
		if ev := s903Rolls(g, from); len(ev) != 1 || ev[0].Amount > 6 {
			t.Fatalf("an opponent's d6 used it: %+v", ev)
		}
	}
	g = s903Restore(t, g)
	me = g.Seats[0]
	seen := false
	for i := 0; i < 30 && !seen; i++ {
		// A fresh record each time until a total above 6 shows.
		from := len(g.Events)
		s903Roll(t, g, me.ID, 6, 1)
		ev := s903Rolls(g, from)
		if len(ev) != 1 {
			t.Fatalf("announced %+v", ev)
		}
		if i == 0 && ev[0].Amount < 2 {
			t.Fatalf("restored replacement rolled %d, want a total of two dice", ev[0].Amount)
		}
		seen = ev[0].Amount > 6
		g.WithWriteLock(func() { g.RollTwoSummedNextTimeForEffect(idea, me.ID, "test") })
	}
	if !seen {
		t.Error("no total above 6")
	}
}

// The first ability makes as many Brainiacs as the d6 shows.
func TestBigIdeaRollsForBrainiacs(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	idea, _ := s903PushBigIdea(t, g, me)
	g.WithWriteLock(func() {
		me.ManaPool.AddMana(game.ManaToken{Color: "R"}, game.ManaToken{Color: "B"}, game.ManaToken{Color: "C"}, game.ManaToken{Color: "C"})
	})
	before := len(s903Tokens(g, me.ID, "Brainiac"))
	from := len(g.Events)
	if err := g.ActivateCatalogAbility(me.ID, idea, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, idea, 6)
	if len(rolls) != 1 {
		t.Fatalf("rolled %v", rolls)
	}
	if got := len(s903Tokens(g, me.ID, "Brainiac")) - before; got != rolls[0] {
		t.Errorf("%d Brainiacs, want %d", got, rolls[0])
	}
}
