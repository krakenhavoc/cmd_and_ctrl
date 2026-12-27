package testscr

import (
	"reflect"
	"slices"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// TestCycledPayoffRows is #8705's catalog half: a cycling row declares
// CycledPayoff only on a card with a "when you cycle this card" trigger
// fired from its graveyard (CR 702.29c), and the three cards whose
// trigger's effect the row can say declare it.
func TestCycledPayoffRows(t *testing.T) {
	cycled := func(p game.Purpose) game.Purpose {
		p.Answers, p.Draws, p.CycledPayoff = game.AnswerValue, 1, true
		return p
	}
	want := map[string]game.Purpose{
		"Shark Typhoon":    cycled(game.Purpose{CreatureTokenSizeX: true, CreatureTokenKeywords: "flying"}),
		"Decree of Pain":   cycled(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepMinus, Amount: 2}}),
		"Valor's Flagship": cycled(game.Purpose{TokensCounted: game.TokenCountX, CreatureTokenPower: 1, CreatureTokenToughness: 1}),
		"Slice and Dice":   cycled(game.Purpose{Sweep: game.Sweep{Matches: game.SweepCreatures, How: game.SweepDamage, Amount: 1}}),
		"Fractured Sanity": cycled(game.Purpose{EachOpponentMills: 4}),
		"Warped Tusker":    cycled(game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenToughness: 1}),
		"Stir the Sands":   cycled(game.Purpose{Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 2, CreatureTokenToughness: 2}),
		"Renewed Faith":    cycled(game.Purpose{LifeGain: 2}),
		"Krosan Tusker":    cycled(game.Purpose{Tutors: 1, TutorsLandToHand: 1}),
	}
	seen := map[string]bool{}
	for _, s := range effects.All() {
		cycleTrigger := false
		for _, tr := range s.Triggered {
			cycleTrigger = cycleTrigger || (slices.Contains(tr.Zones, game.ZoneGraveyard) && slices.Contains(tr.Watches, game.EventCycle))
		}
		for _, a := range s.Activated {
			if !a.Purpose.CycledPayoff {
				continue
			}
			if !a.Cycling || !cycleTrigger {
				t.Errorf("%s: %q declares CycledPayoff, but it is not a cycling row of a card with a cycle trigger from its graveyard", s.Name, a.Label)
			}
			w, ok := want[s.Name]
			if !ok {
				continue
			}
			seen[s.Name] = true
			if !reflect.DeepEqual(a.Purpose, w) {
				t.Errorf("%s: cycling row purpose %+v, want %+v", s.Name, a.Purpose, w)
			}
		}
	}
	for name := range want {
		if !seen[name] {
			t.Errorf("%s: no cycling row declares CycledPayoff", name)
		}
	}
}
