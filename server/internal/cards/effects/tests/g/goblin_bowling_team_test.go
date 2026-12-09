package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// goblin_bowling_team_test.go — S11-05 (#6479): "If this creature would
// deal damage to a permanent or player, it deals that much damage plus the
// result of a six-sided die roll to that permanent or player instead."

const goblinBowlingTeamOracle = "29d6b745-97be-4f38-88f7-9408302aae74"

func TestGoblinBowlingTeamIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(goblinBowlingTeamOracle)
	if !ok {
		t.Fatal("Goblin Bowling Team is not registered")
	}
	if spec.Name != "Goblin Bowling Team" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
}

func gbtGame(t *testing.T) (*game.Game, *game.Player, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], effectstest.OpponentOf(g)
	goblin := effectstest.B12Push(g, me.ID, "Goblin Bowling Team", "Creature — Goblin", goblinBowlingTeamOracle, 1, 1)
	return g, me, opp, goblin
}

// Unblocked, it deals its 1 combat damage plus a d6 its controller rolls.
func TestGoblinBowlingTeamCombatDamageIsPlusADieRoll(t *testing.T) {
	g, me, opp, goblin := gbtGame(t)
	before := opp.Life
	effectstest.DeclareAttack(t, g, opp.ID, goblin)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	effectstest.FinishBlockDeclarations(t, g)
	from := len(g.Events)
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	rolls := effectstest.S5682Rolls(t, g, from, me.ID, goblin, 6)
	if len(rolls) != 1 {
		t.Fatalf("rolled %v, want one d6", rolls)
	}
	if got, want := before-opp.Life, 1+rolls[0]; got != want {
		t.Errorf("the defending player lost %d, want 1 plus the roll, %d", got, want)
	}
	var combat int
	g.WithWriteLock(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventDealDamage && ev.Source == goblin && ev.Target == opp.ID && ev.Combat {
				combat += ev.Amount
			}
		}
	})
	if combat != 1+rolls[0] {
		t.Errorf("combat damage events total %d, want %d", combat, 1+rolls[0])
	}
}

// Noncombat damage is replaced too, and a roll that asks a question
// (Squid Fire Knight's sticker) holds the damage until it is answered. The
// open question is a restore point, and the damage is the kept roll plus
// that much.
func TestGoblinBowlingTeamDamageWaitsForAPausedRoll(t *testing.T) {
	g, me, opp, goblin := gbtGame(t)
	bear := effectstest.B12Creature(g, opp.ID, "Big Bear", "Creature — Bear", 2, 20)
	ok := false
	g.WithWriteLock(func() { ok = g.RollExtraDieNextTimeForEffect(uuid.New(), opp.ID, me.ID, "Squid Fire Knight") })
	if !ok {
		t.Fatal("the shield was not registered")
	}
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.DealDamageToCreatureForEffect(goblin, bear, 2); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	if n := effectstest.DamageMarkedOn(g, bear); n != 0 {
		t.Fatalf("%d damage marked before the roll was settled", n)
	}
	c := effectstest.SfkPrompt(g, "dice/ignore-roll")
	if c == nil || c.Chooser != opp.ID {
		t.Fatalf("no roll-to-ignore question for the shield's controller: %+v", c)
	}
	dice := effectstest.SfkRolls(t, c)
	if len(dice) != 2 {
		t.Fatalf("%d dice rolled, want 2", len(dice))
	}

	restored := effectstest.RestoreRoundTrip(t, g, true)
	rc := effectstest.SfkPrompt(restored, "dice/ignore-roll")
	if rc == nil || !effectstest.SameInts(effectstest.SfkRolls(t, rc), dice) {
		t.Fatalf("the restored question: %+v, want dice %v", rc, dice)
	}
	effectstest.SfkAnswer(t, restored, rc, opp.ID, 0)
	if got := effectstest.S5682Rolls(t, restored, from, me.ID, goblin, 6); !effectstest.SameInts(got, dice[1:]) {
		t.Fatalf("announced %v, want the kept roll %v", got, dice[1:])
	}
	if n, want := effectstest.DamageMarkedOn(restored, bear), 2+dice[1]; n != want {
		t.Errorf("%d damage marked, want 2 plus the kept roll, %d", n, want)
	}

	// The same answer on the live table.
	effectstest.SfkAnswer(t, g, c, opp.ID, 1)
	if n, want := effectstest.DamageMarkedOn(g, bear), 2+dice[0]; n != want {
		t.Errorf("live table: %d damage marked, want 2 plus the kept roll, %d", n, want)
	}
}

// Damage another source deals is not this creature's: no roll.
func TestGoblinBowlingTeamOnlyReplacesItsOwnDamage(t *testing.T) {
	g, _, opp, _ := gbtGame(t)
	other := effectstest.B12Creature(g, opp.ID, "Other Rat", "Creature — Rat", 1, 1)
	before := opp.Life
	from := len(g.Events)
	g.WithWriteLock(func() {
		if err := g.DealDamageToPlayerForEffect(other, opp.ID, 3); err != nil {
			t.Fatalf("damage: %v", err)
		}
	})
	g.WithWriteLock(func() {
		for _, ev := range g.Events[from:] {
			if ev.Kind == game.EventRollDie {
				t.Errorf("a die was rolled: %+v", ev)
			}
		}
	})
	if before-opp.Life != 3 {
		t.Errorf("lost %d, want 3", before-opp.Life)
	}
}
