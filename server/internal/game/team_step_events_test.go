package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_step_events_test.go: the "at the beginning of" step events under
// shared team turns (ADR 0248 §7, slice 2c), one test per cited rule of
// the pinned CR (2026-09-25). Seats 0 and 1 are team 1, seats 2 and 3
// team 2 (newTwoHeadedGiantGame).

// stepProbe puts a permanent controlled by `controller` whose one
// triggered ability watches `kind` and passes `applies`; it returns the
// Actor of every event the ability triggered on. The ability builds no
// item, so nothing waits on the stack.
func stepProbe(t *testing.T, g *Game, controller uuid.UUID, kind EventKind, oracle string,
	applies func(ev Event, source *Card) bool) *[]uuid.UUID {
	t.Helper()
	var actors []uuid.UUID
	g.Battlefield.PushTop(Card{
		InstanceID: uuid.New(), Name: "Step Probe " + oracle, OracleID: oracle,
		TypeLine: "Artifact", Owner: controller, Controller: controller,
	})
	prev := CatalogTriggers
	CatalogTriggers = func(id string) []TriggeredAbility {
		if id != oracle {
			if prev != nil {
				return prev(id)
			}
			return nil
		}
		return []TriggeredAbility{{
			Watches: []EventKind{kind},
			Key:     "probe " + oracle,
			AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
				return applies(ev, source)
			},
			Build: func(ev Event, _ *Card, _ Characteristic, _ *Game) *StackItem {
				actors = append(actors, ev.Actor)
				return nil
			},
		}}
	}
	t.Cleanup(func() { CatalogTriggers = prev })
	return &actors
}

func yours(ev Event, source *Card) bool { return ev.Actor == source.Controller }

func countActor(actors []uuid.UUID, id uuid.UUID) int {
	n := 0
	for _, a := range actors {
		if a == id {
			n++
		}
	}
	return n
}

// CR 805.4, 503.1a: it is the team's upkeep, so the teammate's "at the
// beginning of your upkeep" triggers in it (and goes on the stack before
// the active player gets priority, like the active seat's), and the
// teammate's upkeep is counted. Before slice 2c the event named only the
// active seat and the teammate's ability never triggered.
func TestTeammatesUpkeepTriggersAtTheTeamsUpkeep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[1]
	actors := stepProbe(t, g, mate.ID, EventBeginUpkeep, "probe-your-upkeep", yours)
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	if len(*actors) != 0 {
		t.Fatalf("triggered on the other team's upkeep: %v", *actors)
	}
	begun := mate.UpkeepsBegun
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	if got := countActor(*actors, mate.ID); got != 1 || len(*actors) != 1 {
		t.Errorf("the teammate's \"your upkeep\" triggered %d times (%v), want once on its own event", got, *actors)
	}
	if mate.UpkeepsBegun != begun+1 {
		t.Errorf("teammate's UpkeepsBegun %d, want %d", mate.UpkeepsBegun, begun+1)
	}
}

// CR 504.2 (with 805.4b): the triggers of the beginning of the draw step
// go on the stack when the active player gets priority, after each
// player on the team has drawn; the teammate's "at the beginning of your
// draw step" is one of them.
func TestTeammatesDrawStepTriggersAtTheTeamsDrawStep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[3]
	var handAtTrigger int
	actors := stepProbe(t, g, mate.ID, EventBeginDrawStep, "probe-your-draw", func(ev Event, source *Card) bool {
		handAtTrigger = mate.Hand.Size()
		return yours(ev, source)
	})
	before := mate.Hand.Size()
	advanceToStepOfSeat(t, g, 2, StepDraw)
	if got := countActor(*actors, mate.ID); got != 1 || len(*actors) != 1 {
		t.Errorf("the teammate's \"your draw step\" triggered %v, want once for it", *actors)
	}
	if handAtTrigger != before+1 {
		t.Errorf("hand at the trigger %d, want %d: the turn-based draw comes first", handAtTrigger, before+1)
	}
}

// CR 513.1a: "at the beginning of the end step" (and "your end step")
// is the end step's trigger; under shared team turns the teammate's
// "your end step" triggers at the team's.
func TestTeammatesEndStepTriggersAtTheTeamsEndStep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[1]
	actors := stepProbe(t, g, mate.ID, EventBeginEndStep, "probe-your-end", yours)
	advanceToStepOfSeat(t, g, 0, StepEnd)
	if got := countActor(*actors, mate.ID); got != 1 || len(*actors) != 1 {
		t.Errorf("the teammate's \"your end step\" triggered %v, want once for it", *actors)
	}
}

// CR 725.2: "At the beginning of the monarch's end step, that player
// draws a card." The team's end step is the monarch's when the monarch
// is the active seat's teammate.
func TestTeammateMonarchDrawsAtTheTeamsEndStep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[1]
	g.WithWriteLock(func() { g.Monarch = mate.ID })
	advanceToStepOfSeat(t, g, 0, StepEnd)
	found := false
	for _, it := range g.PendingTriggers {
		if it != nil && it.Controller == mate.ID {
			found = true
		}
	}
	for _, it := range g.StackMeta {
		if it != nil && it.Controller == mate.ID {
			found = true
		}
	}
	if !found {
		t.Error("the teammate monarch's end-step draw did not trigger")
	}
}

// CR 805.4d: an "each player's" step ability triggers once for each
// active player only when it refers to "that player"; otherwise once.
// Both kinds sit with the other team, so both match both of team 1's
// upkeep events.
func TestEachPlayersStepTriggerOncePerPlayerOnlyIfItNamesThatPlayer(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	opp := g.Seats[2]
	prev := OracleRulesText
	OracleRulesText = func(id string) (string, bool) {
		switch id {
		case "probe-each-that-player":
			return "At the beginning of each player's upkeep, this artifact deals 1 damage to that player.", true
		case "probe-each-opponent":
			return "Flying\nAt the beginning of each opponent's upkeep, you gain 1 life.\nWhenever that player attacks, draw a card.", true
		}
		return "", false
	}
	t.Cleanup(func() { OracleRulesText = prev })
	any := func(Event, *Card) bool { return true }
	named := stepProbe(t, g, opp.ID, EventBeginUpkeep, "probe-each-that-player", any)
	once := stepProbe(t, g, opp.ID, EventBeginUpkeep, "probe-each-opponent", func(ev Event, source *Card) bool {
		return ev.Actor != source.Controller && !g.AreTeammates(ev.Actor, source.Controller)
	})
	plain := stepProbe(t, g, opp.ID, EventBeginUpkeep, "probe-each-upkeep-no-text", any)
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	*named, *once, *plain = nil, nil, nil
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	if countActor(*named, g.Seats[0].ID) != 1 || countActor(*named, g.Seats[1].ID) != 1 || len(*named) != 2 {
		t.Errorf("\"each player's upkeep … that player\" triggered for %v, want once for each of team 1", *named)
	}
	if len(*once) != 1 || (*once)[0] != g.Seats[0].ID {
		t.Errorf("\"each opponent's upkeep, you gain\" triggered for %v, want once (the active seat's event)", *once)
	}
	if len(*plain) != 1 {
		t.Errorf("a step ability with no \"that player\" triggered %d times, want once", len(*plain))
	}
}

// CR 805.4 with a free-for-all table: one active player, one event, and
// an "each upkeep" ability triggers once, as before slice 2c.
func TestFreeForAllUpkeepEmitsOneEvent(t *testing.T) {
	g := newActiveGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	actors := stepProbe(t, g, me.ID, EventBeginUpkeep, "probe-ffa", func(Event, *Card) bool { return true })
	advanceIntoStep(t, g, StepEnd)
	*actors = nil
	from := len(g.Events)
	next := (g.Turn.ActiveSeat + 1) % len(g.Seats)
	advanceToStepOfSeat(t, g, next, StepUpkeep)
	n := 0
	for _, ev := range g.Events[from:] {
		if ev.Kind == EventBeginUpkeep {
			n++
			if ev.Actor != g.Seats[next].ID {
				t.Errorf("upkeep event names %s, want the active seat", ev.Actor)
			}
		}
	}
	if n != 1 || len(*actors) != 1 {
		t.Errorf("%d upkeep events and %d triggers, want 1 and 1", n, len(*actors))
	}
}

// CR 805.4: a delayed "at the beginning of your next upkeep" of the
// active seat's teammate fires in the team's upkeep: the team's turn is
// the teammate's turn too.
func TestTeammatesDelayedYourUpkeepFiresAtTheTeamsUpkeep(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	mate := g.Seats[1]
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	fired := 0
	g.WithWriteLock(func() {
		g.ScheduleDelayedTriggerForEffect(DelayedTrigger{
			Controller:         mate.ID,
			Label:              "probe — your next upkeep",
			At:                 StepUpkeep,
			ControllerTurnOnly: true,
			Body: testBody(func(_ *Game, _ *StackItem) error {
				fired++
				return nil
			}),
		})
	})
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	queued := false
	for _, it := range g.PendingTriggers {
		if it != nil && it.Label == "probe — your next upkeep" {
			queued = true
		}
	}
	for _, it := range g.StackMeta {
		if it != nil && it.Label == "probe — your next upkeep" {
			queued = true
		}
	}
	if !queued && fired == 0 {
		t.Error("the teammate's delayed \"your next upkeep\" did not fire at the team's upkeep")
	}
}

// teammateCombatEvents is the Actor of every EventTeammateBeginCombat since
// `from`; the first must follow the step's own EventStepBegan at once.
func teammateCombatEvents(t *testing.T, g *Game, from int) []uuid.UUID {
	t.Helper()
	var actors []uuid.UUID
	for i := from; i < len(g.Events); i++ {
		if g.Events[i].Kind != EventTeammateBeginCombat {
			continue
		}
		if prev := g.Events[i-1]; len(actors) == 0 && (prev.Kind != EventStepBegan || prev.Step != StepBeginCombat) {
			t.Errorf("EventTeammateBeginCombat follows %s, want the step's EventStepBegan", prev.Kind)
		}
		actors = append(actors, g.Events[i].Actor)
	}
	return actors
}

// CR 805.4d, #9037: the beginning of combat is announced once for the active
// seat and once more for its teammate, so an ability that watches both events
// triggers for each player and an "each combat" one triggers once.
func TestTeammateBeginCombatNamesTheOtherActivePlayer(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	opp := g.Seats[2]
	combat := func(ev Event, _ *Card) bool {
		return ev.Kind == EventTeammateBeginCombat || ev.Step == StepBeginCombat
	}
	each := stepProbe(t, g, opp.ID, EventStepBegan, "probe-each-combat", combat)
	mate := stepProbe(t, g, opp.ID, EventTeammateBeginCombat, "probe-teammate-combat", combat)
	for _, seat := range []int{2, 0} {
		advanceToStepOfSeat(t, g, seat, StepUpkeep)
		*each, *mate = nil, nil
		from := len(g.Events)
		advanceToStepOfSeat(t, g, seat, StepPostcombatMain)
		first, second := []uuid.UUID{g.Seats[seat].ID}, []uuid.UUID{g.Seats[seat+1].ID}
		if got := teammateCombatEvents(t, g, from); !slices.Equal(got, second) {
			t.Errorf("seat %d's combat: EventTeammateBeginCombat named %v, want the teammate alone (%v)", seat, got, second)
		}
		if !slices.Equal(*each, first) || !slices.Equal(*mate, second) {
			t.Errorf("seat %d's combat: triggers for %v and %v, want %v and %v", seat, *each, *mate, first, second)
		}
	}
}

// No shared team turns, no teammate event: a free-for-all or Emperor game logs
// nothing new in any player's combat.
func TestNoTeammateBeginCombatWithoutSharedTeamTurns(t *testing.T) {
	for name, g := range map[string]*Game{"free-for-all": newFourPlayerActiveGame(t), "Emperor": newEmperorGame(t)} {
		start := g.Turn.ActiveSeat
		combats := 0
		for i := range g.Seats {
			from := len(g.Events)
			advanceToStepOfSeat(t, g, g.SeatInTurnOrderForEffect(start, i), StepPostcombatMain)
			for _, ev := range g.Events[from:] {
				if ev.Kind == EventStepBegan && ev.Step == StepBeginCombat {
					combats++
				}
			}
			if got := teammateCombatEvents(t, g, from); len(got) != 0 {
				t.Errorf("%s: EventTeammateBeginCombat for %v", name, got)
			}
		}
		if combats != len(g.Seats) {
			t.Fatalf("%s: %d combats, want one for each of the %d players", name, combats, len(g.Seats))
		}
	}
}
