package game

import (
	"errors"
	"slices"
	"testing"

	"github.com/google/uuid"
)

// team_rules_more_test.go: the Two-Headed Giant rules ADR 0248 cites that
// had no test of their own (CR 805.4c, 805.5, 805.5a, 805.5b, 805.6,
// 805.6a, 805.10e, 810.9b), each checked against the pinned CR
// (2026-09-25).

// landInHandForTest puts a basic land in p's hand.
func landInHandForTest(g *Game, p *Player, name string) uuid.UUID {
	c := NewCard(name, p.ID)
	c.TypeLine = "Basic Land — Forest"
	g.WithWriteLock(func() {
		p.Hand.PushTop(c)
		g.markCardKnownInZoneLocked(p.Hand, c.InstanceID)
	})
	return c.InstanceID
}

// CR 805.4c: "Each player on a team may play a land during each of that
// team's turns." Each teammate has their own land play; the other team
// has none.
func TestEachPlayerOnTheActiveTeamPlaysALand(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 0, StepPrecombatMain)
	for _, seat := range []int{0, 1} {
		p := g.Seats[seat]
		if err := g.CastSpell(p.ID, landInHandForTest(g, p, "Forest"), CastSpellParams{}); err != nil {
			t.Fatalf("seat %d's land play on its team's turn: %v", seat, err)
		}
		second := landInHandForTest(g, p, "Second Forest")
		if err := g.CastSpell(p.ID, second, CastSpellParams{}); !errors.Is(err, ErrLandDropUnavailable) {
			t.Errorf("seat %d's second land play = %v, want ErrLandDropUnavailable", seat, err)
		}
	}
	other := g.Seats[2]
	g.WithWriteLock(func() {
		if g.LandPlayOpenForEffect(other.ID) {
			t.Error("a player on the nonactive team may play a land")
		}
	})
}

// CR 805.5, 805.5a, 805.5b: teams have priority. ADR 0248 §7 passes it
// seat by seat in turn order, so each team's players hold it back to back
// and either may act in their team's window; all four passing in
// succession, from whoever acted last, is both teams passing, which
// resolves the top object and gives the active team priority.
func TestTeamsHavePriority(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	if g.Turn.PriorityHolder != 2 {
		t.Fatalf("team 2's upkeep: seat %d holds priority, want the primary seat 2", g.Turn.PriorityHolder)
	}
	passAs(t, g, 2)
	// CR 805.5a: the nonprimary player acts while their team holds it.
	spell := castFreeInstant(t, g, 3, "Teammate's Instant")
	passAs(t, g, 3)
	passAs(t, g, 0)
	passAs(t, g, 1)
	if !onStack(g, spell) {
		t.Fatal("the spell resolved before the active team's primary player passed over it")
	}
	passAs(t, g, 2)
	if onStack(g, spell) {
		t.Fatal("both teams passed in succession and the spell is still on the stack (CR 805.5b)")
	}
	if g.Turn.PriorityHolder != 2 || g.Turn.Step != StepUpkeep {
		t.Errorf("after the resolution: seat %d holds priority in %s, want the active team's seat 2 in upkeep",
			g.Turn.PriorityHolder, g.Turn.Step)
	}
	for _, seat := range []int{2, 3, 0} {
		passAs(t, g, seat)
	}
	if g.Turn.Step != StepUpkeep {
		t.Fatal("the step ended before both teams passed")
	}
	passAs(t, g, 1)
	if g.Turn.Step == StepUpkeep {
		t.Error("both teams passed in succession with an empty stack and the step did not end (CR 805.5b)")
	}
}

// CR 805.6: when several players choose at once, the active team's
// players go first, then the nonactive team's.
func TestTheActiveTeamChoosesFirst(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	ids := func(seats ...int) []uuid.UUID {
		out := make([]uuid.UUID, len(seats))
		for i, s := range seats {
			out[i] = g.Seats[s].ID
		}
		return out
	}
	g.WithWriteLock(func() {
		if got, want := g.apnapSeatsExceptLocked(uuid.Nil), ids(0, 1, 2, 3); !slices.Equal(got, want) {
			t.Errorf("team 1's turn: APNAP order %v, want %v", got, want)
		}
	})
	passTurnT(t, g)
	g.WithWriteLock(func() {
		if got, want := g.apnapSeatsExceptLocked(uuid.Nil), ids(2, 3, 0, 1); !slices.Equal(got, want) {
			t.Errorf("team 2's turn: APNAP order %v, want %v", got, want)
		}
	})
}

// CR 805.6a: when several players draw, each player on the active team
// draws first. In team 2's draw step its two players draw, primary
// first, and nobody on team 1 does.
func TestTheActiveTeamDrawsFirst(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	advanceToStepOfSeat(t, g, 2, StepUpkeep)
	before := len(g.Events)
	advanceToStepOfSeat(t, g, 2, StepPrecombatMain)
	var drawers []uuid.UUID
	for _, ev := range g.Events[before:] {
		if ev.Kind == EventDrawCard {
			drawers = append(drawers, ev.Actor)
		}
	}
	if want := []uuid.UUID{g.Seats[2].ID, g.Seats[3].ID}; !slices.Equal(drawers, want) {
		t.Errorf("team 2's draw step drew for %v, want seats 2 then 3 %v", drawers, want)
	}
}

// CR 805.10e: "the defending player" of an attacking creature is the one
// player it attacks, not both players of the defending team.
func TestTheDefendingPlayerIsThePlayerAttacked(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	var atTwo, atThree uuid.UUID
	g.WithWriteLock(func() {
		atTwo = pushReadyAttackerForTest(g, g.Seats[0].ID, "At Seat 2", 2)
		atThree = pushReadyAttackerForTest(g, g.Seats[1].ID, "At Seat 3", 2)
	})
	advanceToStepOfSeat(t, g, 0, StepDeclareAttackers)
	if _, err := g.DeclareAttackers([]AttackDeclaration{
		{Attacker: atTwo, Target: g.Seats[2].ID},
		{Attacker: atThree, Target: g.Seats[3].ID},
	}); err != nil {
		t.Fatal(err)
	}
	g.WithWriteLock(func() {
		if got := g.defendingPlayerForAttackerLocked(findBattlefieldCard(g, atTwo)); got != g.Seats[2].ID {
			t.Errorf("the defending player of the creature attacking seat 2 is %v, want seat 2", got)
		}
		if got := g.defendingPlayerForAttackerLocked(findBattlefieldCard(g, atThree)); got != g.Seats[3].ID {
			t.Errorf("the defending player of the creature attacking seat 3 is %v, want seat 3", got)
		}
	})
}

// CR 810.9b: if both members of a team pay life at once, the total may
// not exceed the team's life. CR 119.4a: one player alone may pay up to
// the team's total. CR 119.4b: 0 is always payable.
func TestTeammatesPayLifeTogetherFromTheTeamsTotal(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	a, b, opp := g.Seats[0], g.Seats[1], g.Seats[2]
	g.WithWriteLock(func() {
		life := a.Life // 30
		pay := func(p *Player, n int) JointLifePayment { return JointLifePayment{Player: p.ID, Amount: n} }
		if !g.CanPayLifeLocked(b, life) {
			t.Errorf("one player may pay the team's whole %d alone (CR 119.4a)", life)
		}
		if g.CanPayLifeTogetherLocked([]JointLifePayment{pay(a, 20), pay(b, 20)}) {
			t.Error("teammates paying 20 and 20 from a team life of 30 is allowed")
		}
		if !g.CanPayLifeTogetherLocked([]JointLifePayment{pay(a, 15), pay(b, 15)}) {
			t.Error("teammates paying 15 and 15 from a team life of 30 is refused")
		}
		if !g.CanPayLifeTogetherLocked([]JointLifePayment{pay(a, 20), pay(opp, 20)}) {
			t.Error("players on different teams paying 20 each is refused: each team has 30")
		}
		if !g.CanPayLifeTogetherLocked([]JointLifePayment{pay(a, 0), pay(b, 0)}) {
			t.Error("paying 0 is refused (CR 119.4b)")
		}
		if err := g.PayLifeTogetherForEffect(uuid.New(), []JointLifePayment{pay(a, 20), pay(b, 20)}); !errors.Is(err, ErrInvalidParam) {
			t.Errorf("paying 20 and 20 = %v, want ErrInvalidParam", err)
		}
		if a.Life != life || b.Life != life {
			t.Errorf("a refused joint payment moved life: %d, %d", a.Life, b.Life)
		}
		if err := g.PayLifeTogetherForEffect(uuid.New(), []JointLifePayment{pay(a, 10), pay(b, 5)}); err != nil {
			t.Fatalf("paying 10 and 5: %v", err)
		}
		if a.Life != life-15 || b.Life != life-15 {
			t.Errorf("after paying 10 and 5 the team has %d and %d, want %d", a.Life, b.Life, life-15)
		}
		// Payments made one after the other read what is left.
		if g.CanPayLifeLocked(b, life-10) {
			t.Errorf("after the team paid 15, a teammate may still pay %d", life-10)
		}
	})
}

// At a table without teams each payment is checked on its own.
func TestJointLifePaymentWithoutTeams(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	g.WithWriteLock(func() {
		life := g.Seats[0].Life
		if !g.CanPayLifeTogetherLocked([]JointLifePayment{{g.Seats[0].ID, life}, {g.Seats[1].ID, life}}) {
			t.Error("two free-for-all players each paying their whole life is refused")
		}
		if g.CanPayLifeTogetherLocked([]JointLifePayment{{g.Seats[0].ID, life + 1}}) {
			t.Error("a payment above the player's life is allowed (CR 119.4)")
		}
	})
}

// CR 810.8a, 725.4: a team leaves the game together, so the crown passes
// from the active team's monarch to the next player who stays, never to
// the teammate on the way out.
func TestTheCrownDoesNotStopAtADepartingTeammate(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	monarch := g.Seats[g.Turn.ActiveSeat]
	if err := g.SetMonarch(monarch.ID); err != nil {
		t.Fatal(err)
	}
	from := len(g.Events)
	if err := g.Concede(monarch.ID); err != nil {
		t.Fatal(err)
	}
	var crowned []uuid.UUID
	for _, e := range g.Events[from:] {
		if e.Kind == EventMonarchChanged {
			crowned = append(crowned, e.Actor)
		}
	}
	if len(crowned) != 1 || g.AreTeammates(crowned[0], monarch.ID) || crowned[0] != g.Monarch {
		t.Errorf("crowned %v (monarch %v), want one move, to the other team", crowned, g.Monarch)
	}
}
