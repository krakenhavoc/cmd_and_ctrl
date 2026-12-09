package game

import (
	"testing"

	"github.com/google/uuid"
)

// untap_cause_test.go — S11-05 (#6479, ADR 0239): EventUntapCard names
// who untapped the permanent (Event.UntappedBy).

func untapEventBy(g *Game, cardID uuid.UUID) (uuid.UUID, bool) {
	for i := len(g.Events) - 1; i >= 0; i-- {
		if ev := g.Events[i]; ev.Kind == EventUntapCard && ev.CardID == cardID {
			return ev.UntappedBy, true
		}
	}
	return uuid.Nil, false
}

// A named untapper is stamped; a cost's payer is the one named.
func TestUntapNamesTheGivenPlayer(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	owner, payer := g.Seats[2].ID, g.Seats[1].ID
	id := pushTappedPermanent(g, owner, "Rock", "", "Artifact", true)
	g.WithWriteLock(func() {
		if err := g.UntapTargetForEffectBy(id, payer); err != nil {
			t.Fatalf("untap: %v", err)
		}
	})
	if by, ok := untapEventBy(g, id); !ok || by != payer {
		t.Errorf("UntappedBy %v (event %v), want the named player", by, ok)
	}

	other := pushTappedPermanent(g, owner, "Other Rock", "", "Artifact", true)
	g.WithWriteLock(func() { g.payUntapOthersCostLocked(payer, []uuid.UUID{other}, uuid.Nil) })
	if by, _ := untapEventBy(g, other); by != payer {
		t.Errorf("an untap cost names %v, want its payer", by)
	}
}

// In the untap step the permanent's controller untaps it; a sandbox untap
// outside it names nobody.
func TestUntapStepNamesTheControllerAndASandboxUntapNobody(t *testing.T) {
	g := newFourPlayerActiveGame(t)
	mine := pushTappedPermanent(g, g.Seats[0].ID, "Mine", "", "Artifact", true)
	g.WithWriteLock(func() {
		g.Turn.Step = StepUntap
		g.performUntapStepLocked(0)
	})
	if by, ok := untapEventBy(g, mine); !ok || by != g.Seats[0].ID {
		t.Errorf("the untap step names %v (event %v), want the controller", by, ok)
	}

	g2 := newFourPlayerActiveGame(t)
	theirs := pushTappedPermanent(g2, g2.Seats[2].ID, "Theirs", "", "Artifact", true)
	g2.WithWriteLock(func() { g2.Turn.Step = StepPrecombatMain })
	if err := g2.TapCard(theirs, false); err != nil {
		t.Fatalf("TapCard: %v", err)
	}
	if by, ok := untapEventBy(g2, theirs); !ok || by != uuid.Nil {
		t.Errorf("a sandbox untap names %v (event %v), want nobody", by, ok)
	}
}

// The token-creation replacement takes every token of its subtype off the
// creation and leaves the rest.
func TestTakeReplacedTokensLeavesOtherGroups(t *testing.T) {
	treasure := Card{Name: "Treasure", TypeLine: "Token Artifact — Treasure"}
	food := Card{Name: "Food", TypeLine: "Token Artifact — Food"}
	ev := &ReplacementEvent{Kind: RepEventCreateTokens, TokenGroups: []TokenGroup{
		{Template: treasure, Count: 2}, {Template: food, Count: 1}, {Template: treasure, Count: 1},
	}}
	if n := takeReplacedTokens(ev, &TokenLifeLossInstead{Subtype: "Treasure", Life: 2}); n != 3 {
		t.Errorf("took %d, want 3", n)
	}
	if ev.TokenCount() != 1 || ev.TokenGroups[1].Count != 1 {
		t.Errorf("groups %+v, want only the Food left", ev.TokenGroups)
	}
}
