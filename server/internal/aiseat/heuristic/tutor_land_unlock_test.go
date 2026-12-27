package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_land_unlock_test.go — #9126: a tutor to hand prices a land by what
// it unlocks in the hand the bot holds.

var tutorLandFlat = func(c *heuristic.Config) { c.TutorLandUnlocksHand = false }

// screwedTutor is Demonic Tutor resolving with `lands` Swamps out and hand
// held, offering a Swamp, a castable 2/2, Sheoldred and Wurmcoil Engine.
func screwedTutor(t *testing.T, lands int, hand []protocol.CardView) aiseat.Input {
	t.Helper()
	sheoldred := creature(cardID(1), 0, "Sheoldred, the Apocalypse", 4, 5, withCost("{2}{B}{B}"), withAbilities("deathtouch"))
	swamp := manaLand(cardID(2), 0, "Swamp", "Basic Land — Swamp", "{B}")
	bear := creature(cardID(3), 0, "Typhoid Rats", 2, 2, withCost("{1}{B}"))
	wurmcoil := creature(cardID(4), 0, "Wurmcoil Engine", 6, 6, withCost("{6}"), withAbilities("deathtouch", "lifelink"))
	in := tutorToHand(t, tutorSpell("Demonic Tutor", "{1}{B}"), "Demonic Tutor — search your library for a card",
		swamps(lands, 30), hand, sheoldred, swamp, bear, wurmcoil)
	in.View.Turn.Number = 5
	return in
}

// stuckHand is a three-, a five- and a six-drop.
func stuckHand() []protocol.CardView {
	return []protocol.CardView{
		creature(cardID(60), 0, "Plague Belcher", 5, 4, withCost("{2}{B}")),
		creature(cardID(61), 0, "Gray Merchant of Asphodel", 2, 4, withCost("{3}{B}{B}")),
		creature(cardID(62), 0, "Butcher of Malakir", 5, 4, withCost("{4}{B}{B}")),
	}
}

// bot255's audit: two Swamps on turn five, no land in hand, a three-, a
// five- and a six-drop held. The flat land price (1.61) lost to the 2/2
// (2.91); the Swamp casts Plague Belcher next turn.
func TestATutorTakesTheLandAStuckHandNeeds(t *testing.T) {
	for _, lands := range []int{1, 2} {
		in := screwedTutor(t, lands, stuckHand())
		checkPick(t, in, heuristic.New(), "take Swamp")
		checkPick(t, in, withConfig(tutorLandFlat), "take Typhoid Rats")
	}
}

// What must not change: a hand it can cast, a hand that holds its next
// drops, and a bot with the mana it wants gain nothing from one more land.
func TestATutorLeavesTheLandWhenTheHandIsFed(t *testing.T) {
	castable := []protocol.CardView{
		creature(cardID(60), 0, "Carrion Feeder", 1, 1, withCost("{B}")),
		creature(cardID(61), 0, "Viscera Seer", 1, 1, withCost("{B}")),
	}
	fed := append(stuckHand(),
		manaLand(cardID(70), 0, "Swamp", "Basic Land — Swamp", "{B}"),
		manaLand(cardID(71), 0, "Swamp", "Basic Land — Swamp", "{B}"))
	for name, in := range map[string]aiseat.Input{
		"castable hand":   screwedTutor(t, 2, castable),
		"drops in hand":   screwedTutor(t, 2, fed),
		"mana it wants":   screwedTutor(t, 7, stuckHand()),
		"three lands out": screwedTutor(t, 3, stuckHand()),
	} {
		t.Run(name, func(t *testing.T) {
			want := chose(t, in, decide(t, withConfig(tutorLandFlat), in))
			if want == "take Swamp" {
				t.Fatalf("the flat price already takes the Swamp")
			}
			checkPick(t, in, heuristic.New(), want)
		})
	}
}
