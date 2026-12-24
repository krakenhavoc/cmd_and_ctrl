package legal_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #7634: "untap up to three lands" over ten tapped lands is capped at
// twelve sets, four of each size, so without an order no set of three
// holds the last land. Options.OrderUntap puts the lands the seat ranks
// highest first; with no hook the list is what it always was. The hook is
// for untap prompts alone.
func TestUntapPromptOffersTheBestLandsFirst(t *testing.T) {
	for _, tc := range []struct {
		name        string
		destination game.ChooseDestination
		want        bool
	}{
		{"an untap prompt", game.ChooseUntap, true},
		{"any other prompt", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTable(t)
			me := g.Seats[0]
			var lands []uuid.UUID
			for range 10 {
				lands = append(lands, battlefieldCard(g, me, game.Card{Name: "Forest", TypeLine: "Basic Land — Forest", Tapped: true}))
			}
			g.WithWriteLock(func() {
				g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
					Chooser: me.ID, Question: "Untap up to three lands", Cards: lands, Max: 3,
					LiveZone: game.ZoneBattlefield, Destination: tc.destination,
				}, func(*game.Game, []uuid.UUID) error { return nil }, nil))
			})
			best := lands[7:]
			offers := func(opts legal.Options) bool {
				for _, m := range legal.EnumerateForWithOptions(g, me.ID, opts) {
					ids := pickedCardIDs(t, m)
					if len(ids) == 3 && slices.Contains(ids, best[0]) && slices.Contains(ids, best[1]) && slices.Contains(ids, best[2]) {
						return true
					}
				}
				return false
			}
			if offers(legal.Options{}) {
				t.Fatal("without the hook the cap should not reach the last three lands")
			}
			order := func(c legal.TargetCandidate) float64 {
				if slices.Contains(best, c.ID) {
					return 1
				}
				return 0
			}
			if got := offers(legal.Options{OrderUntap: order}); got != tc.want {
				t.Errorf("the last three lands on offer = %v, want %v", got, tc.want)
			}
		})
	}
}
