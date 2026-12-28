package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
)

// life_cant_after_replacement_test.go: "can't lose life" and "can't gain
// life" asked again once a replacement has turned the change around
// (#9711, CR 614.17). The cards are in cards/effects.

// turnedAround makes `only`'s gain a loss of the same amount, or the other
// way when from is negative.
func turnedAround(only uuid.UUID, from int) ReplacementEffect {
	return ReplacementEffect{
		Watches: []EventKind{EventChangeLife},
		AppliesTo: func(ev *ReplacementEvent, _ *Game, _ *Card) bool {
			return ev.Kind == RepEventLife && ev.LifePlayer == only && ev.LifeDelta*from > 0
		},
		Replace: func(ev *ReplacementEvent, _ *Game, _ *Card) error {
			ev.LifeDelta = -ev.LifeDelta
			return nil
		},
		Label: "the other way instead",
	}
}

func forbidLoss(g *Game) {
	g.PlayersCantLoseLifeForEffect(uuid.Nil, g.UntilEndOfTurnDuration(), "can't lose life")
}

func forbidGain(g *Game) {
	g.PlayersCantGainLifeForEffect(uuid.Nil, uuid.Nil, CantGainLifeEveryone, g.UntilEndOfTurnDuration(), "can't gain life")
}

// Both directions: no life moves, no event says it did, the rest of the
// effect runs once and is told zero, and the preview says the same.
func TestATurnedAroundLifeChangeThatCantHappenMovesNothing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		delta  int
		forbid func(*Game)
		free   int // the change without the "can't"
	}{
		{"a gain made a loss", 4, forbidLoss, -4},
		{"a loss made a gain", -4, forbidGain, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			p := g.Seats[0]
			start := p.Life
			var told []int
			g.WithWriteLock(func() {
				g.RegisterReplacementForTest(turnedAround(p.ID, tc.delta))
				if got := g.lifeChangePreviewLocked(p.ID, uuid.Nil, tc.delta); got != tc.free {
					t.Errorf("preview without the rule: %d, want %d", got, tc.free)
				}
				tc.forbid(g)
				if got := g.lifeChangePreviewLocked(p.ID, uuid.Nil, tc.delta); got != 0 {
					t.Errorf("preview: %d, want 0", got)
				}
				if err := g.ChangePlayerLifeKeyedForEffect(uuid.Nil, p.ID, tc.delta, recordTotalsTail(&told)); err != nil {
					t.Fatal(err)
				}
			})
			if p.Life != start {
				t.Errorf("life %d, want %d", p.Life, start)
			}
			if got := lifeEventsFor(g, p.ID); len(got) != 0 {
				t.Errorf("life events %v, want none", got)
			}
			if len(told) != 1 || told[0] != 0 {
				t.Errorf("the rest of the effect was told %v, want [0]", told)
			}
			if len(g.replacementsAppliedThisEvent) != 0 {
				t.Error("the settled event left its once-per-event entry behind")
			}
		})
	}
}

// A loss that can't happen is not replaced again (CR 614.17c): "your life
// total becomes 3 ... you lose the game" never sees it.
func TestATurnedAroundLossThatCantHappenIsNotReplacedAgain(t *testing.T) {
	g := newActiveGameWithSeats(t, 3)
	p := g.Seats[1]
	p.Life = 2
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(turnedAround(p.ID, 1))
		g.RegisterReplacementForTest(becomesThreeInstead(p.ID, true))
		forbidLoss(g)
		if err := g.ChangePlayerLifeForEffect(uuid.Nil, p.ID, 5); err != nil {
			t.Fatal(err)
		}
	})
	if p.Life != 2 || p.Eliminated {
		t.Errorf("life %d, eliminated %v; want 2 and still in the game", p.Life, p.Eliminated)
	}
}

// The life damage costs: under "can't lose life" nothing replaces the loss,
// and under "can't gain life" a loss made a gain is not gained. The damage
// is dealt either way.
func TestDamageLifeThatCantChangeMovesNothing(t *testing.T) {
	for _, tc := range []struct {
		name   string
		forbid func(*Game)
		rep    func(uuid.UUID) ReplacementEffect
	}{
		{"can't lose", forbidLoss, func(id uuid.UUID) ReplacementEffect { return becomesThreeInstead(id, true) }},
		{"can't gain", forbidGain, func(id uuid.UUID) ReplacementEffect { return turnedAround(id, -1) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGameWithSeats(t, 3)
			p := g.Seats[1]
			p.Life = 2
			g.WithWriteLock(func() {
				g.RegisterReplacementForTest(tc.rep(p.ID))
				tc.forbid(g)
				if err := g.DealDamageToPlayerForEffect(uuid.Nil, p.ID, 5); err != nil {
					t.Fatal(err)
				}
			})
			if p.Life != 2 || p.Eliminated {
				t.Errorf("life %d, eliminated %v; want 2 and in the game", p.Life, p.Eliminated)
			}
			if got := lifeEventsFor(g, p.ID); len(got) != 0 {
				t.Errorf("life events %v, want none", got)
			}
			dealt := 0
			for _, ev := range g.Events {
				if ev.Kind == EventDealDamage && ev.Target == p.ID {
					dealt += ev.Amount
					if ev.DamageLifeLoss() != 0 {
						t.Errorf("the damage event says %d life was lost", ev.DamageLifeLoss())
					}
				}
			}
			if dealt != 5 {
				t.Errorf("%d damage dealt, want 5", dealt)
			}
		})
	}
}

// Several players in one instruction: the total counts only what moved.
func TestLoseLifeEachCountsNothingForATurnedAroundLossThatCantHappen(t *testing.T) {
	g := newActiveGameWithSeats(t, 3)
	a, b := g.Seats[1], g.Seats[2]
	aLife, bLife := a.Life, b.Life
	var total []int
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(turnedAround(a.ID, -1))
		forbidGain(g)
		if err := g.LoseLifeEachKeyedForEffect(uuid.Nil, []uuid.UUID{a.ID, b.ID}, 3, recordTotalsTail(&total)); err != nil {
			t.Fatal(err)
		}
	})
	if a.Life != aLife || b.Life != bLife-3 {
		t.Errorf("life %d and %d, want %d and %d", a.Life, b.Life, aLife, bLife-3)
	}
	if len(total) != 1 || total[0] != 3 {
		t.Errorf("total lost %v, want [3]", total)
	}
}

// The rule is asked after the answer to a CR 616 prompt too.
func TestATurnedAroundLifeChangeIsAskedAgainAfterAnOrderingPrompt(t *testing.T) {
	g := newActiveGame(t)
	p := g.Seats[0]
	start := p.Life
	var told []int
	g.WithWriteLock(func() {
		g.RegisterReplacementForTest(plusOneLifeReplacement(p.ID))
		g.RegisterReplacementForTest(turnedAround(p.ID, 1))
		forbidLoss(g)
		if err := g.ChangePlayerLifeKeyedForEffect(uuid.Nil, p.ID, 4, recordTotalsTail(&told)); err != nil {
			t.Fatal(err)
		}
	})
	if len(g.PendingChoices) != 1 {
		t.Fatalf("%d prompts, want the ordering prompt", len(g.PendingChoices))
	}
	c := g.PendingChoices[0]
	if err := g.ResolveReplacementOrder(c.ID, c.Chooser, c.ReplacementEffectIDs); err != nil {
		t.Fatal(err)
	}
	if p.Life != start || len(lifeEventsFor(g, p.ID)) != 0 || len(told) != 1 || told[0] != 0 {
		t.Errorf("life %d (want %d), events %v, told %v", p.Life, start, lifeEventsFor(g, p.ID), told)
	}
}

// A payment that can't happen can't be made (CR 119.7, 119.8, 614.17b). One
// that could, and was replaced by something that can't, is still paid: the
// impossible part is ignored (CR 614.6).
func TestLifePaymentsUnderCantGainAndCantLose(t *testing.T) {
	for _, tc := range []struct {
		name       string
		gain, turn bool
		forbid     func(*Game)
		paid       bool
	}{
		{"pay life, can't lose", false, false, forbidLoss, false},
		{"pay life, turned into a gain, can't gain", false, true, forbidGain, true},
		{"give life, can't gain", true, false, forbidGain, false},
		{"give life, turned into a loss, can't lose", true, true, forbidLoss, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newActiveGame(t)
			p := g.Seats[0]
			start := p.Life
			var err error
			g.WithWriteLock(func() {
				tc.forbid(g)
				from, pay := -1, g.payLifeAsCostLocked
				if tc.gain {
					from, pay = 1, g.gainLifeAsCostLocked
				}
				if tc.turn {
					g.RegisterReplacementForTest(turnedAround(p.ID, from))
				}
				err = pay(uuid.Nil, p.ID, 2)
			})
			if tc.paid && err != nil {
				t.Errorf("refused: %v", err)
			}
			if !tc.paid && !errors.Is(err, ErrInvalidParam) {
				t.Errorf("got %v, want ErrInvalidParam", err)
			}
			if p.Life != start || len(lifeEventsFor(g, p.ID)) != 0 {
				t.Errorf("life %d (want %d), events %v", p.Life, start, lifeEventsFor(g, p.ID))
			}
		})
	}
}
