package game

import "testing"

// A yes/no a departed player owed somebody else's card runs its "no"
// branch once: the rest of the card, a later player's question included,
// belongs to a player who is still in the game.
func TestDroppedConfirmRunsTheRestOfTheCard(t *testing.T) {
	for _, own := range []bool{false, true} {
		g := newFourPlayerActiveGame(t)
		caster, leaver := g.Seats[0], g.Seats[1]
		controller := caster.ID
		if own {
			controller = leaver.ID
		}
		source := departureTestSource(g, controller, "Tempting Offer")
		yes, no := 0, 0
		g.WithWriteLock(func() {
			queueConfirmHooked(g, ConfirmPrompt{
				Chooser: leaver.ID, Source: source, Question: "take the offer?",
			}, func(*Game) error { yes++; return nil }, func(*Game) error { no++; return nil })
		})
		if err := g.Concede(leaver.ID); err != nil {
			t.Fatalf("Concede: %v", err)
		}
		want := 1
		if own {
			want = 0 // the card left with them (CR 800.4a)
		}
		if yes != 0 || no != want {
			t.Errorf("own=%v: yes ran %d times and no %d, want 0 and %d", own, yes, no, want)
		}
		if len(g.PendingChoices) != 0 {
			t.Errorf("own=%v: the question is still open", own)
		}
	}
}
