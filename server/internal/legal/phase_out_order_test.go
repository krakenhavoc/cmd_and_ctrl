package legal_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #8313: a phase-out pick (Ripples of Potential) over eight planeswalkers
// offers the two an opposing creature is attacking together, though they
// are last in the prompt: the cap would otherwise keep that pair out. Any
// other pick keeps the prompt's order.
func TestPhaseOutPromptOffersTheThreatenedFirst(t *testing.T) {
	for _, tc := range []struct {
		name        string
		destination game.ChooseDestination
		want        bool
	}{
		{"a phase-out prompt", game.ChoosePhaseOut, true},
		{"any other prompt", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newTable(t)
			me, them := g.Seats[0], g.Seats[1]
			var walkers []uuid.UUID
			for range 8 {
				walkers = append(walkers, battlefieldCard(g, me, game.Card{Name: "Walker", TypeLine: "Legendary Planeswalker — Test",
					Counters: map[string]int{game.CounterLoyalty: 3}}))
			}
			hit := walkers[6:]
			for _, w := range hit {
				battlefieldCard(g, them, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, AttackingTarget: w})
			}
			g.WithWriteLock(func() {
				g.QueueChooseCardsForEffect(chooseCardsHooked(game.ChooseCardsPrompt{
					Chooser: me.ID, Question: "Phase out any number", Cards: walkers, Max: 8,
					LiveZone: game.ZoneBattlefield, Destination: tc.destination,
				}, func(*game.Game, []uuid.UUID) error { return nil }, nil))
			})
			got := false
			for _, m := range legal.EnumerateForWithOptions(g, me.ID, legal.Options{}) {
				ids := pickedCardIDs(t, m)
				if len(ids) == 2 && slices.Contains(ids, hit[0]) && slices.Contains(ids, hit[1]) {
					got = true
				}
			}
			if got != tc.want {
				t.Errorf("the two attacked planeswalkers together on offer = %v, want %v", got, tc.want)
			}
		})
	}
}
