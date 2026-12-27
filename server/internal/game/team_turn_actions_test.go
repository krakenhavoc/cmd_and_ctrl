package game

import (
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_turn_actions_test.go: the turn-based actions of the precombat main
// phase, the end step and the end of the first combat under shared team
// turns (CR 805.4, #8955): each active player takes them, the active seat
// first. Seats 0 and 1 are team 1, seats 2 and 3 team 2.

// eventActors is the Actor of every event of `kind` logged since `from`.
func eventActors(g *Game, from int, kind EventKind) []uuid.UUID {
	var out []uuid.UUID
	for _, ev := range attrEvents(g, from, kind) {
		out = append(out, ev.Actor)
	}
	return out
}

// sagaPerSeat gives every seat one Saga, the last seat's first in
// battlefield order, so an order seen in seat order is not that one.
func sagaPerSeat(g *Game, oracle string) []uuid.UUID {
	out := make([]uuid.UUID, len(g.Seats))
	g.WithWriteLock(func() {
		for i := len(g.Seats) - 1; i >= 0; i-- {
			out[i] = pushBattlefieldForTest(g, g.Seats[i].ID, "Saga", "Enchantment — Saga", oracle)
		}
		g.layerVersion.Add(1)
	})
	return out
}

func wantLore(t *testing.T, g *Game, when string, sagas []uuid.UUID, want ...int) {
	t.Helper()
	for i, id := range sagas {
		if got := counterOn(g, id, CounterLore); got != want[i] {
			t.Errorf("%s: seat %d's Saga has %d lore counters, want %d", when, i, got, want[i])
		}
	}
}

// CR 714.3c: as the team's precombat main phase begins, each active
// player puts a lore counter on each Saga they control, once.
func TestTeamSagasAdvanceAtTheTeamsPrecombatMain(t *testing.T) {
	withBedtimeCatalog(t)
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	sagas := sagaPerSeat(g, ordinaryOracle)
	before := len(g.Events)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	wantLore(t, g, "team 1's precombat main", sagas, 1, 1, 0, 0)
	if got, want := eventActors(g, before, EventSagaChapter), []uuid.UUID{g.Seats[0].ID, g.Seats[1].ID}; !slices.Equal(got, want) {
		t.Errorf("chapters in order %v, want the active seat's then its teammate's %v", got, want)
	}
	advanceToStepOfSeat(t, g, 2, StepPrecombatMain)
	wantLore(t, g, "team 2's precombat main", sagas, 1, 1, 1, 1)
}

// Bedtime story moves the same action to the beginning of its
// controller's end step, and the team's end step is each player's.
func TestTeamBedtimeStorySagasAdvanceAtTheTeamsEndStep(t *testing.T) {
	withBedtimeCatalog(t)
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	sagas := sagaPerSeat(g, bedtimeOracle)
	before := len(g.Events)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	wantLore(t, g, "team 1's precombat main", sagas, 0, 0, 0, 0)
	advanceToStepOfSeat(t, g, 0, StepEnd)
	wantLore(t, g, "team 1's end step", sagas, 1, 1, 0, 0)
	if got, want := eventActors(g, before, EventSagaChapter), []uuid.UUID{g.Seats[0].ID, g.Seats[1].ID}; !slices.Equal(got, want) {
		t.Errorf("chapters in order %v, want %v", got, want)
	}
}

// CR 703.4g: each active player who controls an Attraction rolls to
// visit; one who controls none does not.
func TestTeamRollsToVisitAttractions(t *testing.T) {
	for _, tc := range []struct {
		name  string
		seats []int
		want  []int
	}{
		{"both", []int{3, 2, 1, 0}, []int{0, 1}},
		{"the teammate only", []int{1}, []int{1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTwoHeadedGiantGame(t)
			advanceToStepOfSeat(t, g, 0, StepUpkeep)
			for _, s := range tc.seats {
				putAttraction(g, g.Seats[s].ID, "Booth", 1, 2, 3, 4, 5, 6)
			}
			before := len(g.Events)
			advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
			var want []uuid.UUID
			for _, s := range tc.want {
				want = append(want, g.Seats[s].ID)
			}
			if got := eventActors(g, before, EventRollToVisit); !slices.Equal(got, want) {
				t.Errorf("rolled to visit: %v, want %v", got, want)
			}
			if got := eventActors(g, before, EventVisitAttraction); !slices.Equal(got, want) {
				t.Errorf("visited: %v, want %v", got, want)
			}
		})
	}
}

// A roll that stops to ask its player a question does not cost the
// teammate theirs, whichever is answered first.
func TestTeamRollToVisitSurvivesAPausedRoll(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	for _, p := range g.Seats[:2] {
		putAttraction(g, p.ID, "Booth", 1, 2, 3, 4, 5, 6)
		g.WithWriteLock(func() {
			g.RollExtraDieNextTimeForEffect(uuid.Nil, p.ID, p.ID, "one more die")
		})
	}
	before := len(g.Events)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	for _, p := range []*Player{g.Seats[1], g.Seats[0]} {
		c := contraptionPending(t, g, p.ID, PendingChoiceOptionPick)
		if err := g.ResolveOptionPick(c.ID, p.ID, 0); err != nil {
			t.Fatalf("ResolveOptionPick: %v", err)
		}
	}
	want := []uuid.UUID{g.Seats[1].ID, g.Seats[0].ID}
	if got := eventActors(g, before, EventRollToVisit); !slices.Equal(got, want) {
		t.Errorf("rolled to visit: %v, want %v in the order answered", got, want)
	}
}

// Each active player's crank counter moves and each is asked about their
// own Contraptions; neither answer costs the other player theirs.
func TestTeamCranksContraptions(t *testing.T) {
	for _, first := range []int{0, 1} {
		g := newTwoHeadedGiantGame(t)
		advanceToStepOfSeat(t, g, 0, StepUpkeep)
		ids := make([]uuid.UUID, len(g.Seats))
		for i, p := range g.Seats {
			ids[i] = putContraption(g, p.ID, "Gadget", 1)
		}
		before := len(g.Events)
		advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
		for i, want := range []int{1, 1, 0, 0} {
			if got := g.Seats[i].CrankSprocket; got != want {
				t.Errorf("seat %d's crank counter on %d, want %d", i, got, want)
			}
		}
		var asked []uuid.UUID
		for _, c := range g.PendingChoices {
			asked = append(asked, c.Chooser)
		}
		if want := []uuid.UUID{g.Seats[0].ID, g.Seats[1].ID}; !slices.Equal(asked, want) {
			t.Fatalf("asked %v, want %v", asked, want)
		}
		for _, s := range []int{first, 1 - first} {
			p := g.Seats[s]
			c := contraptionPending(t, g, p.ID, PendingChoiceChooseCards)
			if !slices.Equal(c.ChooseCards, []uuid.UUID{ids[s]}) {
				t.Fatalf("seat %d offered %v, want its own Contraption", s, c.ChooseCards)
			}
			if err := g.ResolveChooseCards(c.ID, p.ID, []uuid.UUID{ids[s]}); err != nil {
				t.Fatalf("ResolveChooseCards: %v", err)
			}
		}
		if got, want := eventActors(g, before, EventCrankContraption), []uuid.UUID{g.Seats[first].ID, g.Seats[1-first].ID}; !slices.Equal(got, want) {
			t.Errorf("cranked %v, want %v", got, want)
		}
	}
}

// combatsOfTurn walks the rest of the turn and returns its combat phases
// in order; at each declare attackers step after the first it calls again.
func combatsOfTurn(t *testing.T, g *Game, again func()) []int {
	t.Helper()
	var out []int
	for turn := g.Turn.Seq; g.Turn.Seq == turn; {
		if PhaseOf(g.Turn.Step) == PhaseCombat && !slices.Contains(out, g.Turn.PhaseID) {
			out = append(out, g.Turn.PhaseID)
		}
		if g.Turn.Step == StepDeclareAttackers && len(out) > 1 && again != nil {
			again()
		}
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// The team's turn is each active player's, so a teammate's permanent with
// aggressive adds the combat phase, and only creatures with aggressive may
// attack in it, whichever teammate controls them.
func TestTeammatesAggressiveAddsTheCombat(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	mine, mate, opp := g.Seats[0], g.Seats[1], g.Seats[2]
	aggressive := aggressiveCreature(g, mate, KeywordAggressive)
	plain := []uuid.UUID{aggressiveCreature(g, mine), aggressiveCreature(g, mate)}
	combats := combatsOfTurn(t, g, func() {
		for _, id := range plain {
			if err := g.DeclareAttacker(id, opp.ID); err == nil {
				t.Error("a creature without aggressive attacked in the aggressive combat")
			}
		}
		if err := g.DeclareAttacker(aggressive, opp.ID); err != nil {
			t.Errorf("the teammate's aggressive creature can't attack in its combat: %v", err)
		}
	})
	if len(combats) != 2 {
		t.Errorf("%d combat phases, want the first and one aggressive combat", len(combats))
	}
}

// Both teammates' instances state the same fact about the one turn: one
// additional combat phase, and both players' aggressive creatures may
// attack in it. An opponent's instance adds none.
func TestTeamAggressiveAddsOneCombat(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepUpkeep)
	opp := g.Seats[2]
	a := aggressiveCreature(g, g.Seats[0], KeywordAggressive)
	b := aggressiveCreature(g, g.Seats[1], KeywordAggressive)
	combats := combatsOfTurn(t, g, func() {
		for _, id := range []uuid.UUID{a, b} {
			if err := g.DeclareAttacker(id, opp.ID); err != nil {
				t.Errorf("an aggressive creature can't attack: %v", err)
			}
		}
	})
	if len(combats) != 2 {
		t.Errorf("%d combat phases, want 2: one additional combat for the team", len(combats))
	}
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	if combats := combatsOfTurn(t, g, nil); len(combats) != 1 {
		t.Errorf("%d combat phases on the other team's turn, want 1", len(combats))
	}
}

// At a table without shared team turns the active player alone takes these
// actions. An Emperor team takes separate turns (CR 809.4).
func TestTurnActionsAreTheActivePlayersAloneWithoutSharedTurns(t *testing.T) {
	for _, tc := range []struct {
		name string
		make func(*testing.T) *Game
	}{
		{"free-for-all", newActiveGame},
		{"Emperor", newEmperorGame},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withBedtimeCatalog(t)
			g := tc.make(t)
			seat := g.Turn.ActiveSeat
			active := g.Seats[seat]
			day, night := sagaPerSeat(g, ordinaryOracle), sagaPerSeat(g, bedtimeOracle)
			for i, p := range g.Seats {
				putAttraction(g, p.ID, "Booth", 1)
				putContraption(g, p.ID, "Gadget", 1)
				if i != seat {
					aggressiveCreature(g, p, KeywordAggressive)
				}
			}
			before := len(g.Events)
			advanceToStepOfSeat(t, g, seat, StepPrecombatMain)
			want := make([]int, len(g.Seats))
			wantLore(t, g, "precombat main", night, want...)
			want[seat] = 1
			wantLore(t, g, "precombat main", day, want...)
			if got := eventActors(g, before, EventRollToVisit); !slices.Equal(got, []uuid.UUID{active.ID}) {
				t.Errorf("rolled to visit: %v, want the active player", got)
			}
			if len(g.PendingChoices) != 1 {
				t.Fatalf("%d crank questions, want 1", len(g.PendingChoices))
			}
			c := contraptionPending(t, g, active.ID, PendingChoiceChooseCards)
			if err := g.ResolveChooseCards(c.ID, active.ID, nil); err != nil {
				t.Fatal(err)
			}
			for i, p := range g.Seats {
				if p.CrankSprocket != want[i] {
					t.Errorf("seat %d's crank counter on %d, want %d", i, p.CrankSprocket, want[i])
				}
			}
			if combats := combatsOfTurn(t, g, nil); len(combats) != 1 {
				t.Errorf("%d combat phases, want 1: no other player's aggressive counts", len(combats))
			}
			wantLore(t, g, "after the turn", night, want...)
		})
	}
}
