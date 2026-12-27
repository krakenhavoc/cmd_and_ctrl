package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// convoke_cap_view_test.go — #7734: a hand card's convoke picker is capped
// by the total cost after the board's cost modifiers, the number CastSpell
// holds tap_ids to (CR 702.51a), not by the printed cost.

const (
	stokeTheFlamesViewOracle = "2249001c-08d5-4c0a-86f8-d97519a39f37" // {2}{R}{R}, convoke
	thaliaViewOracle         = "9b7f1d05-707c-4ed3-9f0e-8ced1232c2ee" // noncreature spells cost {1} more
)

func TestConvokePickerCapCountsACostIncrease(t *testing.T) {
	for _, tc := range []struct {
		name   string
		thalia bool
		want   int
	}{
		{"printed {2}{R}{R}", false, 4},
		{"Thalia's {1} more", true, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := buildActiveGame(t)
			me := g.Seats[0].ID
			for i := 0; i < 5; i++ {
				seatCreature(g, me, "Red Bear", 2, false, false)
			}
			if tc.thalia {
				g.Battlefield.PushTop(game.Card{InstanceID: uuid.New(), Name: "Thalia, Guardian of Thraben", OracleID: thaliaViewOracle,
					TypeLine: "Legendary Creature — Human Soldier", ManaCost: "{1}{W}", Power: 2, Toughness: 1,
					Owner: g.Seats[1].ID, Controller: g.Seats[1].ID})
			}
			stoke := game.NewCard("Stoke the Flames", me)
			stoke.OracleID = stokeTheFlamesViewOracle
			stoke.ManaCost = "{2}{R}{R}"
			stoke.TypeLine = "Instant"
			stoke.KnownBy = map[uuid.UUID]bool{me: true}
			g.Seats[0].Hand.PushTop(stoke)
			hand := handCardView(t, ViewOfGameFor(g, me.String()), 0, stoke.InstanceID)
			if hand.TapCost == nil || hand.TapCost.Key != "convoke" {
				t.Fatalf("tap_cost = %+v, want convoke", hand.TapCost)
			}
			if hand.TapCost.Max != tc.want {
				t.Fatalf("tap_cost.max = %d, want %d", hand.TapCost.Max, tc.want)
			}
		})
	}
}
