package game

import (
	"encoding/json"
	"testing"
)

// last_strike_test.go — S8-17 (#6479): the last-strike combat damage
// step for last strike and triple strike (last_strike.go).

func TestLastStrikeDealsDamageInAThirdStepAfterRegularDamage(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	slow := pushDamageStepCreature(g, atk, "Extremely Slow Zombie", 3, 3, KeywordLastStrike)
	bear := pushDamageStepCreature(g, atk, "Grizzly Bears", 2, 2)
	declareAttacks(t, g, slow, bear)

	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	if g.Turn.Step != StepCombatDamage {
		t.Fatalf("step after declare_blockers %q, want combat_damage (no first strike)", g.Turn.Step)
	}
	if got := StartingLife - def.Life; got != 2 {
		t.Fatalf("defender lost %d in the regular step, want 2 — the last striker waits", got)
	}
	if !g.lastStrikeStepParticipants[slow] || g.lastStrikeStepParticipants[bear] {
		t.Fatalf("last-strike record %v", g.lastStrikeStepParticipants)
	}
	passUntilStep(t, g, StepLastStrikeDamage)
	if g.Turn.PriorityHolder != g.Turn.ActiveSeat {
		t.Errorf("no priority in the last-strike step")
	}
	if got := StartingLife - def.Life; got != 5 {
		t.Fatalf("defender lost %d after the last-strike step, want 5", got)
	}
	if stepBeganSeq(t, g, StepLastStrikeDamage) <= stepBeganSeq(t, g, StepCombatDamage) {
		t.Error("the last-strike step did not begin after the regular step")
	}
	if stepBeganSeq(t, g, StepFirstStrikeDamage) != 0 {
		t.Error("a first-strike step began with no first strike in combat")
	}
	ev, ok := lastEvent(g, EventDealDamage)
	if !ok || ev.CombatStep != CombatStepLastStrike || ev.Source != slow {
		t.Errorf("last damage event %+v, want the last striker's, tagged last_strike", ev)
	}
	passUntilStep(t, g, StepEndCombat)
}

func TestNoLastStrikeStepWithoutTheKeywords(t *testing.T) {
	g := newActiveGame(t)
	bear := pushDamageStepCreature(g, g.Seats[0], "Grizzly Bears", 2, 2)
	declareAttacks(t, g, bear)
	passUntilStep(t, g, StepEndCombat)
	if seq := stepBeganSeq(t, g, StepLastStrikeDamage); seq != 0 {
		t.Errorf("the last-strike step began at seq %d", seq)
	}
	for _, ev := range g.Events {
		if ev.Kind == EventDealDamage && ev.CombatStep != "" {
			t.Errorf("combat damage tagged %q in a one-step combat", ev.CombatStep)
		}
	}
}

func TestALastStrikerKilledByRegularDamageDealsNone(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	slow := pushDamageStepCreature(g, atk, "Extremely Slow Zombie", 3, 3, KeywordLastStrike)
	wall := pushDamageStepCreature(g, def, "Big Blocker", 4, 4)
	declareAttacks(t, g, slow)
	if err := g.DeclareBlocker(wall, slow); err != nil {
		t.Fatal(err)
	}
	passUntilStep(t, g, StepEndCombat)
	if onBattlefield(g, slow) {
		t.Fatal("the last striker survived 4 regular damage")
	}
	if c := findBattlefieldCard(g, wall); c == nil || c.DamageMarked != 0 {
		t.Errorf("the blocker took damage from a last striker that died first: %+v", c)
	}
}

func TestALastStrikerThatSurvivesKillsItsBlockerAfterwards(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	slow := pushDamageStepCreature(g, atk, "Extremely Slow Zombie", 3, 3, KeywordLastStrike)
	bear := pushDamageStepCreature(g, def, "Grizzly Bears", 2, 2)
	declareAttacks(t, g, slow)
	if err := g.DeclareBlocker(bear, slow); err != nil {
		t.Fatal(err)
	}
	passUntilStep(t, g, StepLastStrikeDamage)
	if onBattlefield(g, bear) {
		t.Fatal("the blocker died before the last-strike step")
	}
	if c := findBattlefieldCard(g, slow); c == nil || c.DamageMarked != 2 {
		t.Fatalf("the last striker should carry the blocker's 2 regular damage: %+v", c)
	}
	_ = def
}

func TestTripleStrikeDealsDamageInAllThreeSteps(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	goblin := pushDamageStepCreature(g, atk, "Three-Headed Goblin", 3, 3, KeywordTripleStrike)
	declareAttacks(t, g, goblin)
	if _, err := g.AdvanceStep(); err != nil {
		t.Fatal(err)
	}
	if g.Turn.Step != StepFirstStrikeDamage {
		t.Fatalf("step %q, want first_strike_damage", g.Turn.Step)
	}
	if got := StartingLife - def.Life; got != 3 {
		t.Fatalf("after the first-strike step the defender lost %d, want 3", got)
	}
	passUntilStep(t, g, StepCombatDamage)
	if got := StartingLife - def.Life; got != 6 {
		t.Fatalf("after the regular step the defender lost %d, want 6", got)
	}
	passUntilStep(t, g, StepLastStrikeDamage)
	if got := StartingLife - def.Life; got != 9 {
		t.Fatalf("after the last-strike step the defender lost %d, want 9", got)
	}
	tags := map[string]int{}
	for _, ev := range g.Events {
		if ev.Kind == EventDealDamage && ev.Combat {
			tags[ev.CombatStep]++
		}
	}
	if tags[CombatStepFirstStrike] != 1 || tags[CombatStepRegular] != 1 || tags[CombatStepLastStrike] != 1 {
		t.Errorf("combat damage tags %v, want one of each step", tags)
	}
}

func TestLastStrikeAlongsideFirstStrikeIsThreeSteps(t *testing.T) {
	g := newActiveGame(t)
	atk, def := g.Seats[0], g.Seats[1]
	fast := pushDamageStepCreature(g, atk, "Youthful Knight", 2, 1, "first strike")
	bear := pushDamageStepCreature(g, atk, "Grizzly Bears", 2, 2)
	slow := pushDamageStepCreature(g, atk, "Extremely Slow Zombie", 3, 3, KeywordLastStrike)
	declareAttacks(t, g, fast, bear, slow)
	passUntilStep(t, g, StepFirstStrikeDamage)
	if got := StartingLife - def.Life; got != 2 {
		t.Fatalf("first-strike step: lost %d, want 2", got)
	}
	passUntilStep(t, g, StepCombatDamage)
	if got := StartingLife - def.Life; got != 4 {
		t.Fatalf("regular step: lost %d, want 4", got)
	}
	passUntilStep(t, g, StepLastStrikeDamage)
	if got := StartingLife - def.Life; got != 7 {
		t.Fatalf("last-strike step: lost %d, want 7", got)
	}
}

func TestSnapshotBeforeTheLastStrikeStepKeepsItsRecord(t *testing.T) {
	g := newActiveGame(t)
	atk := g.Seats[0]
	slow := pushDamageStepCreature(g, atk, "Extremely Slow Zombie", 3, 3, KeywordLastStrike)
	declareAttacks(t, g, slow)
	passUntilStep(t, g, StepCombatDamage)
	if c := g.Clone(); !c.lastStrikeStepParticipants[slow] {
		t.Error("Clone lost the last-strike record")
	}
	raw, err := json.Marshal(g.CaptureSnapshot())
	if err != nil {
		t.Fatal(err)
	}
	var snap GameSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	restored, err := snap.Restore()
	if err != nil {
		t.Fatal(err)
	}
	if !restored.lastStrikeStepParticipants[slow] {
		t.Fatal("the restored game lost the last-strike record")
	}
	passUntilStep(t, restored, StepLastStrikeDamage)
	if got := StartingLife - restored.Seats[1].Life; got != 3 {
		t.Errorf("restored defender lost %d, want 3", got)
	}
	passUntilStep(t, restored, StepPostcombatMain)
	if len(restored.lastStrikeStepParticipants) != 0 {
		t.Errorf("the record survived the end of combat")
	}
}

func TestLastStrikeKeywordsAreCanonical(t *testing.T) {
	for _, kw := range []string{"Last strike", "Triple strike"} {
		if got, ok := CanonicalKeywords(kw); !ok || len(got) != 1 {
			t.Errorf("CanonicalKeywords(%q) = %v, %v", kw, got, ok)
		}
	}
}
