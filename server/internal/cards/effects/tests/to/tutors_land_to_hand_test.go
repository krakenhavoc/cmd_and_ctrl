package teststo

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutors_land_to_hand_test.go — #7632: Purpose.TutorsLandToHand. That every
// card declares what it prints is TestLandTutorsMatchThePrintedCard
// (internal/cards/coverage).

func TestTutorsLandToHandGuard(t *testing.T) {
	const why = "TutorsLandToHand"
	for _, c := range []struct {
		name string
		p    game.Purpose
		want string
	}{
		{"one of one", game.Purpose{Tutors: 1, TutorsLandToHand: 1}, ""},
		{"beside one put onto the battlefield", game.Purpose{Tutors: 2, TutorsOntoBattlefield: 1, TutorsLandToHand: 1}, ""},
		{"below zero", game.Purpose{Tutors: 1, TutorsLandToHand: -1}, why},
		{"without Tutors", game.Purpose{TutorsLandToHand: 1}, why},
		{"more than Tutors", game.Purpose{Tutors: 1, TutorsLandToHand: 2}, why},
		{"the one put onto the battlefield", game.Purpose{Tutors: 1, TutorsOntoBattlefield: 1, TutorsLandToHand: 1}, why},
	} {
		msg := effectstest.Refusal(func() { effects.CheckPurpose("Test Card", "card", effects.PurposeOnCard, c.p) })
		if c.want == "" && msg != "" || c.want != "" && !strings.Contains(msg, c.want) {
			t.Errorf("%s: got %q, want a refusal naming %q", c.name, msg, c.want)
		}
	}
}

func TestLandTypecyclingFindsOnlyLands(t *testing.T) {
	for keyword, want := range map[string]int{
		"Basic landcycling": 1, "Landcycling": 1, "Artifact landcycling": 1, "Plainscycling": 1, "Swampcycling": 1,
		"Wizardcycling": 0, "Slivercycling": 0, "Affinitycycling": 0, "Halflingcycling": 0,
	} {
		p := effects.Typecycling(keyword, "{2}", "a card", effects.IsBasicLand).Purpose
		if p.Tutors != 1 || p.TutorsLandToHand != want {
			t.Errorf("%s declares Tutors %d, TutorsLandToHand %d; want 1, %d", keyword, p.Tutors, p.TutorsLandToHand, want)
		}
	}
}

// The wire: a Sylvan Scrying in hand says its card is a land, and Demonic
// Tutor does not.
func TestTutorsLandToHandIsOnTheWire(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	want := map[string]int{
		effectstest.HandCardOf(g, me, "Sylvan Scrying", "Sorcery", "{1}{G}", "ee24bf27-484d-4e1c-998e-6a74e3d3f6c4").String(): 1,
		effectstest.HandCardOf(g, me, "Grim Tutor", "Sorcery", "{1}{B}{B}", "e62f8d69-a559-4f13-a5c9-5fb750b4af2c").String():  0,
	}
	seen := 0
	for _, s := range protocol.ViewOfGameFor(g, me.ID.String()).Seats {
		for _, c := range s.Hand.Cards {
			n, ok := want[c.InstanceID]
			if !ok {
				continue
			}
			seen++
			if c.Purpose == nil || c.Purpose.Tutors != 1 || c.Purpose.TutorsLandToHand != n {
				t.Errorf("%s: purpose %+v, want tutors 1 and tutors_land_to_hand %d", c.Name, c.Purpose, n)
			}
		}
	}
	if seen != len(want) {
		t.Fatalf("found %d of %d hand cards", seen, len(want))
	}
}
