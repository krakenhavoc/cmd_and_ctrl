package game

import (
	"testing"

	"github.com/google/uuid"
)

// #9497: the prune helpers' own edges. The cards' tests are in
// cards/effects/tests/r/revealed_hand_departure_test.go.

func queueRevealedPicks(t *testing.T, g *Game, chooser *Player, from ...*Player) []uuid.UUID {
	t.Helper()
	source := departureTestSource(g, chooser.ID, "Duress")
	var ids []uuid.UUID
	g.WithWriteLock(func() {
		for _, p := range from {
			ids = append(ids, g.QueueDiscardFromRevealedHand(RevealedHandDiscard{
				Chooser: chooser.ID, FromPlayer: p.ID, Source: source, Count: 1,
			}))
		}
	})
	return ids
}

// Losing to a state-based action, and what waits behind the closed pick.
func TestRevealedPickClosesWhenThePlayerLosesToAStateBasedAction(t *testing.T) {
	for name, lose := range map[string]func(p *Player){
		"life":   func(p *Player) { p.Life = 0 },
		"poison": func(p *Player) { p.Poison = 10 },
	} {
		t.Run(name, func(t *testing.T) {
			g := newFourPlayerActiveGame(t)
			me := g.Seats[0]
			ids := queueRevealedPicks(t, g, me, g.Seats[1], g.Seats[2])
			g.WithWriteLock(func() {
				lose(g.Seats[1])
				g.runStateChecksLocked()
			})
			if !g.Seats[1].Eliminated {
				t.Fatal("setup: the player did not lose")
			}
			if findChoice(g, ids[0]) != nil {
				t.Error("the pick from the departed player's hand is still open")
			}
			behind := findChoice(g, ids[1])
			if behind == nil {
				t.Fatal("the pick behind it was lost too")
			}
			if err := g.ResolvePendingChoice(behind.ID, me.ID, behind.DiscardOptions[:1]); err != nil {
				t.Fatalf("the pick behind it cannot be answered: %v", err)
			}
			assertTableIsFree(t, g)
		})
	}
}

// Several players leaving together run the sweep once each.
func TestRevealedPicksCloseWhenSeveralPlayersLeaveTogether(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	queueRevealedPicks(t, g, g.Seats[0], g.Seats[1], g.Seats[2])
	g.WithWriteLock(func() {
		if n, err := g.LoseTheGameTogetherForEffect([]uuid.UUID{g.Seats[1].ID, g.Seats[2].ID}, uuid.Nil); n != 2 || err != nil {
			t.Fatalf("lost %d, err %v", n, err)
		}
	})
	if len(g.PendingChoices) != 0 {
		t.Fatalf("still open: %+v", g.PendingChoices)
	}
	assertTableIsFree(t, g)
}

var (
	departedPickTold []RevealedPick
	departedPickThen = RegisterRevealedPickThen(testEffectKeyPrefix+"9497-departed-pick", func(_ *Game, r RevealedPick) error {
		departedPickTold = append(departedPickTold, r)
		return nil
	})
)

// The rest of the card hears that nothing was chosen when the hand leaves,
// and the departed chooser's own card finishes nothing (CR 800.4a).
func TestClosedRevealedPickRunsTheRestOfTheCard(t *testing.T) {
	for _, chooserLeaves := range []bool{false, true} {
		g := newFourPlayerActiveGame(t)
		me, holder := g.Seats[0], g.Seats[1]
		source := departureTestSource(g, me.ID, "Nightsnare")
		departedPickTold = nil
		g.WithWriteLock(func() {
			if _, err := g.RevealedHandPickForEffect(RevealedHandDiscard{
				Chooser: me.ID, FromPlayer: holder.ID, Source: source, Count: 1, Then: departedPickThen,
			}); err != nil {
				t.Fatal(err)
			}
		})
		want, gone := 1, holder
		if chooserLeaves {
			want, gone = 0, me
		}
		if err := g.Concede(gone.ID); err != nil {
			t.Fatal(err)
		}
		if len(departedPickTold) != want {
			t.Fatalf("chooser leaves %v: the continuation ran %d times, want %d", chooserLeaves, len(departedPickTold), want)
		}
		if want == 1 && len(departedPickTold[0].Chosen) != 0 {
			t.Errorf("told of a chosen card: %+v", departedPickTold[0])
		}
		assertTableIsFree(t, g)
	}
}

// Only the leaver's card comes off a hand that stays, and the lists read by
// position stay in step.
func TestRevealedPickKeepsTheCardsThatAreStillThere(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	me, holder, leaver := g.Seats[0], g.Seats[1], g.Seats[2]
	source := departureTestSource(g, me.ID, "Talara's Bane")
	var pick uuid.UUID
	g.WithWriteLock(func() {
		holder.Hand.Cards = nil
		holder.Hand.PushTop(Card{InstanceID: uuid.New(), Name: "Theirs", Power: 2, Owner: leaver.ID, Controller: leaver.ID})
		holder.Hand.PushTop(Card{InstanceID: uuid.New(), Name: "Own", Power: 5, Owner: holder.ID, Controller: holder.ID})
		var err error
		pick, err = g.RevealedHandPickForEffect(RevealedHandDiscard{
			Chooser: me.ID, FromPlayer: holder.ID, Source: source, Count: 2,
			Measure: func(c Card) int { return c.Power },
		})
		if err != nil {
			t.Fatal(err)
		}
	})
	if err := g.Concede(leaver.ID); err != nil {
		t.Fatal(err)
	}
	c := findChoice(g, pick)
	if c == nil || c.Count != 1 || len(c.DiscardOptions) != 1 || len(c.PickMeasures) != 1 || c.PickMeasures[0] != 5 {
		t.Fatalf("pick after the departure = %+v", c)
	}
	if err := g.ResolvePendingChoice(pick, me.ID, c.DiscardOptions); err != nil {
		t.Fatal(err)
	}
	assertTableIsFree(t, g)
}

// The legend rule asks about permanents its chooser controls, which can be
// somebody else's cards.
func TestLegendRulePromptClosesWhenItsPermanentsLeave(t *testing.T) {
	for _, theirs := range []int{1, 2} {
		g := newFourPlayerActiveGame(t)
		me, leaver := g.Seats[0], g.Seats[1]
		g.WithWriteLock(func() {
			for i := range 2 {
				owner := me.ID
				if i < theirs {
					owner = leaver.ID
				}
				g.Battlefield.PushTop(Card{
					InstanceID: uuid.New(), Name: "Isamaru, Hound of Konda", TypeLine: "Legendary Artifact",
					Owner: owner, Controller: me.ID, BaseController: me.ID,
				})
			}
			g.runStateChecksLocked()
		})
		if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != PendingChoiceLegendRule {
			t.Fatalf("setup: %+v", g.PendingChoices)
		}
		if err := g.Concede(leaver.ID); err != nil {
			t.Fatal(err)
		}
		if len(g.PendingChoices) != 0 {
			t.Fatalf("with %d of 2 gone the prompt is still open over %v", theirs, g.PendingChoices[0].PickTargetCards)
		}
		assertTableIsFree(t, g)
	}
}
