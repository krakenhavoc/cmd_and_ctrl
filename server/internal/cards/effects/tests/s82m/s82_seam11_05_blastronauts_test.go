package testss82m

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam11_05_blastronauts_test.go — Goblin Blastronauts (S82 gap11
// k016, #6479), built on seam S11-05 under owner answer Q30 (a): "Whenever
// you roll a 6, you may copy the spell, ability, or Attraction visit that
// caused you to roll that die." Every roll here is a real one through the
// dice door, repeated until it comes up 6.

const (
	k016Blastronauts = "d6581fa6-d2a2-4a19-8a7a-1de7e236e3bf"
	k016Booth        = "2155f3d8-c876-42bc-b546-a476425a4133" // Information Booth
	k016Box          = "017f1f83-18a8-4523-917d-98f6ca7838b7" // Box of Free-Range Goblins
	k016Subject      = "a1630207-a661-40c4-8164-367a24dd92f0" // Willing Test Subject
)

func k016Permanent(g *game.Game, owner uuid.UUID, name, typeLine, oracle string, p, th int) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: name, TypeLine: typeLine, OracleID: oracle,
		Power: p, Toughness: th, Owner: owner, Controller: owner,
	})
}

func k016Blast(g *game.Game, owner uuid.UUID) uuid.UUID {
	// The tests roll the same die again and again until it shows a 6, up
	// to 200 times. At the default loop threshold (25) a run of 24 or more
	// non-sixes, about one test in eighty, trips the loop breaker and
	// queues a loop_shortcut prompt that none of them is about. Raise the
	// threshold past those 200 rolls so the breaker stays out of it.
	g.LoopThreshold = 1000
	return k016Permanent(g, owner, "Goblin Blastronauts", "Creature — Goblin Employee", k016Blastronauts, 5, 4)
}

// k016Rolls counts the dice `player` has rolled.
func k016Rolls(g *game.Game, player uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, ev := range g.Events {
			if ev.Kind == game.EventRollDie && ev.Actor == player {
				n++
			}
		}
	})
	return n
}

// k016LastRoll is the result of `player`'s latest die.
func k016LastRoll(g *game.Game, player uuid.UUID) (game.Event, bool) {
	var out game.Event
	found := false
	g.ReadSnapshot(func() {
		for i := len(g.Events) - 1; i >= 0; i-- {
			if ev := g.Events[i]; ev.Kind == game.EventRollDie && ev.Actor == player {
				out, found = ev, true
				return
			}
		}
	})
	return out, found
}

// k016Settle answers every prompt and passes priority until the stack is
// empty. Blastronauts' "you may" is answered `copyFirst` the first time it
// is asked and no after that; a trigger order is answered as offered, or
// reversed. It returns how many times the "you may" was asked.
func k016Settle(t *testing.T, g *game.Game, copyFirst, reverse bool) int {
	t.Helper()
	asked := 0
	for i := 0; i < 256; i++ {
		var open *game.PendingChoice
		for _, c := range g.PendingChoices {
			if c != nil {
				open = c
				break
			}
		}
		if open != nil {
			var err error
			switch open.Kind {
			case game.PendingChoiceTriggerOrder:
				ids := append([]uuid.UUID(nil), open.TriggerOrderIDs...)
				if reverse {
					slices.Reverse(ids)
				}
				err = g.ResolveTriggerOrder(open.ID, open.Chooser, ids)
			case game.PendingChoiceTriggerPrompt:
				err = g.ResolveTriggerPrompt(open.ID, open.Chooser, copyFirst && asked == 0)
				asked++
			default:
				t.Fatalf("unexpected prompt %s: %+v", open.Kind, open)
			}
			if err != nil {
				t.Fatalf("answering %s: %v", open.Kind, err)
			}
			continue
		}
		if effectstest.StackFullyEmpty(g) {
			return asked
		}
		if len(g.PendingTriggers) > 0 {
			// Triggers go on the stack before a player gets priority.
			g.RunStateChecksForTest()
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v (step %v, stack %d meta %d pending %d, prompts %d)", err, g.Turn.Step, g.Stack.Size(), len(g.StackMeta), len(g.PendingTriggers), len(g.PendingChoices))
		}
	}
	t.Fatal("the stack did not settle")
	return asked
}

func TestGoblinBlastronautsIsRegisteredFullUnderItsQ30Reading(t *testing.T) {
	spec, ok := effects.Lookup(k016Blastronauts)
	if !ok {
		t.Fatal("Goblin Blastronauts is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || !spec.CaveatIsReading || len(spec.Caveats) != 1 {
		t.Errorf("completeness %v, reading %v, caveats %q", spec.Completeness, spec.CaveatIsReading, spec.Caveats)
	}
}

// k016VisitUntilSix rolls to visit (the CR 505.5 roll, no source) until a
// 6 comes up, settling each non-6 roll's visits, and returns the hand size
// before the 6's visits resolve.
func k016VisitUntilSix(t *testing.T, g *game.Game, me *game.Player) int {
	t.Helper()
	for i := 0; i < 200; i++ {
		before := me.Hand.Size()
		if effectstest.RollToVisit(t, g, me.ID) == 6 {
			return before
		}
		if asked := k016Settle(t, g, false, false); asked != 0 {
			t.Fatalf("Blastronauts asked on a roll that was not a 6")
		}
	}
	t.Fatal("no 6 in 200 rolls")
	return 0
}

func TestGoblinBlastronautsCopiesEachVisitOfTheRoll(t *testing.T) {
	// Blastronauts' trigger and the visit trigger go on the stack together;
	// in one order the visit is still on the stack when the copy is made,
	// in the other it has resolved and is copied from last-known
	// information.
	for _, reverse := range []bool{false, true} {
		g := effectstest.InMainPhase(t)
		me := g.Seats[0]
		effectstest.StockLibraryFor(g, me, 150)
		k016Blast(g, me.ID)
		effectstest.PushAttraction(g, me.ID, "Information Booth", k016Booth, effectstest.EveryNumber...)
		before := k016VisitUntilSix(t, g, me)
		if asked := k016Settle(t, g, true, reverse); asked != 1 {
			t.Fatalf("reverse=%v: the 6 asked %d times, want 1", reverse, asked)
		}
		// The visit drew one; its copy, prize and all, drew another.
		if got := me.Hand.Size(); got != before+2 {
			t.Errorf("reverse=%v: hand %d, want %d (the visit and its copy)", reverse, got, before+2)
		}
	}
}

func TestGoblinBlastronautsDeclinedCopiesNothing(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	effectstest.StockLibraryFor(g, me, 150)
	k016Blast(g, me.ID)
	effectstest.PushAttraction(g, me.ID, "Information Booth", k016Booth, effectstest.EveryNumber...)
	before := k016VisitUntilSix(t, g, me)
	if asked := k016Settle(t, g, false, false); asked != 1 {
		t.Fatalf("the 6 asked %d times, want 1", asked)
	}
	if got := me.Hand.Size(); got != before+1 {
		t.Errorf("hand %d, want %d (the visit only)", got, before+1)
	}
}

func TestGoblinBlastronautsCopiesTheSpellThatRolled(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	k016Blast(g, me.ID)
	for i := 0; i < 200; i++ {
		effectstest.CastCatalogSpell(t, g, "Box of Free-Range Goblins", "Sorcery", k016Box, nil)
		rolls := k016Rolls(g, me.ID)
		goblins := effectstest.TokensNamedControlledBy(g, "Goblin", me.ID)
		// Resolve the spell alone, then look at its roll.
		for k := 0; k < 8 && k016Rolls(g, me.ID) == rolls; k++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		ev, ok := k016LastRoll(g, me.ID)
		if !ok || k016Rolls(g, me.ID) != rolls+1 {
			t.Fatal("the Box rolled no die")
		}
		if ev.RollCause == nil || ev.RollCause.Kind != game.RollCauseSpell {
			t.Fatalf("the Box's roll names cause %+v, want the spell", ev.RollCause)
		}
		if ev.Amount+ev.Modifier != 6 {
			if asked := k016Settle(t, g, false, false); asked != 0 {
				t.Fatalf("Blastronauts asked on a %d", ev.Amount)
			}
			continue
		}
		// A 6: six Goblins, and the copy (from last-known information: the
		// Box has resolved) rolls once more and makes that many more.
		k016Settle(t, g, true, false)
		if got := k016Rolls(g, me.ID); got < rolls+2 {
			t.Fatalf("the copy rolled no die: %d rolls, want at least %d", got, rolls+2)
		}
		if got := effectstest.TokensNamedControlledBy(g, "Goblin", me.ID); got < goblins+7 {
			t.Errorf("%d Goblins, want at least %d (six and the copy's)", got, goblins+7)
		}
		return
	}
	t.Fatal("no 6 in 200 casts")
}

// k016ActivateSubjectUntilSix activates Willing Test Subject's "{6}: Roll a
// six-sided die" until it rolls a 6 and returns the roll count before it.
func k016ActivateSubjectUntilSix(t *testing.T, g *game.Game, me *game.Player, subject uuid.UUID) int {
	t.Helper()
	for i := 0; i < 200; i++ {
		effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}{C}")
		if err := g.ActivateCatalogAbility(me.ID, subject, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
			t.Fatalf("activate: %v", err)
		}
		rolls := k016Rolls(g, me.ID)
		for k := 0; k < 8 && k016Rolls(g, me.ID) == rolls; k++ {
			if err := g.PassPriority(); err != nil {
				t.Fatalf("PassPriority: %v", err)
			}
		}
		ev, ok := k016LastRoll(g, me.ID)
		if !ok || k016Rolls(g, me.ID) != rolls+1 {
			t.Fatal("the ability rolled no die")
		}
		if ev.RollCause == nil || ev.RollCause.Kind != game.RollCauseAbility {
			t.Fatalf("the ability's roll names cause %+v, want the ability", ev.RollCause)
		}
		if ev.Amount+ev.Modifier == 6 {
			return rolls + 1
		}
		if asked := k016Settle(t, g, false, false); asked != 0 {
			t.Fatalf("Blastronauts asked on a %d", ev.Amount)
		}
	}
	t.Fatal("no 6 in 200 activations")
	return 0
}

func TestGoblinBlastronautsCopiesTheAbilityThatRolled(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	k016Blast(g, me.ID)
	subject := k016Permanent(g, me.ID, "Willing Test Subject", "Creature — Spider Monkey Scientist", k016Subject, 2, 2)
	rolls := k016ActivateSubjectUntilSix(t, g, me, subject)
	// The ability has resolved; the copy is made from its last-known
	// information and rolls again.
	k016Settle(t, g, true, false)
	if got := k016Rolls(g, me.ID); got < rolls+1 {
		t.Errorf("%d rolls after the copy, want at least %d", got, rolls+1)
	}
}

func TestGoblinBlastronautsCopiesFromARestoredTable(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me := g.Seats[0]
	k016Blast(g, me.ID)
	subject := k016Permanent(g, me.ID, "Willing Test Subject", "Creature — Spider Monkey Scientist", k016Subject, 2, 2)
	rolls := k016ActivateSubjectUntilSix(t, g, me, subject)
	// Pass until the "you may" is open, then take a strict restore: the
	// ability's record and the roll's cause are data, so the restored
	// table still copies it.
	for i := 0; i < 64; i++ {
		if c := effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt); c != nil {
			break
		}
		if c := effectstest.PendingOfKind(g, game.PendingChoiceTriggerOrder); c != nil {
			if err := g.ResolveTriggerOrder(c.ID, c.Chooser, append([]uuid.UUID(nil), c.TriggerOrderIDs...)); err != nil {
				t.Fatalf("trigger order: %v", err)
			}
			continue
		}
		if len(g.PendingTriggers) > 0 {
			g.RunStateChecksForTest()
			continue
		}
		if err := g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
	}
	if effectstest.PendingOfKind(g, game.PendingChoiceTriggerPrompt) == nil {
		t.Fatal("Blastronauts never asked")
	}
	g2 := effectstest.RestoreRoundTrip(t, g, true)
	k016Settle(t, g2, true, false)
	if got := k016Rolls(g2, me.ID); got < rolls+1 {
		t.Errorf("%d rolls after the restored copy, want at least %d", got, rolls+1)
	}
}

func TestGoblinBlastronautsIgnoresAnOpponentsSix(t *testing.T) {
	g := effectstest.InMainPhase(t)
	me, opp := g.Seats[0], g.Seats[1]
	k016Blast(g, me.ID)
	for i := 0; i < 200; i++ {
		effectstest.RollToVisit(t, g, opp.ID)
		ev, _ := k016LastRoll(g, opp.ID)
		asked := k016Settle(t, g, true, false)
		if asked != 0 {
			t.Fatalf("an opponent's %d asked Blastronauts", ev.Amount)
		}
		if ev.Amount == 6 {
			return
		}
	}
	t.Fatal("no 6 in 200 rolls")
}
