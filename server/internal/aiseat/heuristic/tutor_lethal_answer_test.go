package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_lethal_answer_test.go pins Config.TutorAnswersLethal (#9142): a
// tutor to hand, with the bot dead to the swings before its next turn,
// takes the removal spell that leaves it alive over a castable bomb.

var tutorLethalBlind = func(c *heuristic.Config) { c.TutorAnswersLethal = false }

// lethalTutor is #9142's position: Demonic Tutor resolving on the bot's
// turn, `lands` Swamps untapped, the bot at life with 12 commander damage
// from seat 1's Aurelia (4/4 flying haste), and seat 2's 5/5 flying
// lifelink. The tutor finds Doom Blade, Wurmcoil Engine or a 2/2. Extra
// cards go onto the battlefield.
func lethalTutor(t *testing.T, life, lands int, blade protocol.CardView, board ...protocol.CardView) aiseat.Input {
	t.Helper()
	aurelia := creature(cardID(50), 1, "Aurelia, the Law Above", 4, 4, keywords("flying", "haste"), commander())
	angel := creature(cardID(51), 2, "Lifelink Angel", 5, 5, keywords("flying", "lifelink"))
	wurmcoil := creature(cardID(2), 0, "Wurmcoil Engine", 6, 6, withCost("{6}"), keywords("deathtouch", "lifelink"))
	bear := creature(cardID(3), 0, "Bear", 2, 2, withCost("{1}{G}"))
	seats := []protocol.PlayerView{
		newSeat(0, withLife(life), withCommanderDamage(cardID(50), 12), withLibrary(blade, wurmcoil, bear)),
		newSeat(1, withLife(30)),
		newSeat(2, withLife(30)),
		newSeat(3, withLife(30)),
	}
	ch := libraryChoice("tutor", "Demonic Tutor — search your library for a card", 1, 1, blade, wurmcoil, bear)
	ch.Kind = "search_library"
	ch.SearchDest = "hand"
	bf := append(swamps(lands, 40), aurelia, angel)
	return tutorPick(t, seats, append(bf, board...), "precombat_main", ch)
}

func doomBlade() protocol.CardView {
	return removalSpell(cardID(1), "Doom Blade", "{1}{B}", "creature", nil)
}

func TestATutorFacingLethalTakesTheAnswer(t *testing.T) {
	const answer, bomb = "take Doom Blade", "take Wurmcoil Engine"
	// At 6, the two flyers' 9 kill the bot before it untaps; Doom Blade on
	// either leaves it alive.
	checkPick(t, lethalTutor(t, 6, 4, doomBlade()), heuristic.New(), answer)
	checkPick(t, lethalTutor(t, 6, 4, doomBlade()), withConfig(tutorLethalBlind), bomb)

	// At 12 the swings leave the bot on 3: no lethal, so the bomb.
	checkPick(t, lethalTutor(t, 12, 4, doomBlade()), heuristic.New(), bomb)
	// At 3 either flyer alone kills it, so one Doom Blade doesn't save it.
	checkPick(t, lethalTutor(t, 3, 4, doomBlade()), heuristic.New(), bomb)
	// With one Swamp left, Doom Blade can't be cast before the swings: the
	// pick is the one the switch off makes (the castable 2/2).
	checkPick(t, lethalTutor(t, 6, 1, doomBlade()), heuristic.New(), "take Bear")
	// A Doom Blade already in hand saves the bot without the tutor.
	held := lethalTutor(t, 6, 4, doomBlade())
	held.View.Seats[0].Hand.Cards = append(held.View.Seats[0].Hand.Cards, removalSpell(cardID(70), "Doom Blade", "{1}{B}", "creature", nil))
	held.View.Seats[0].Hand.Count++
	checkPick(t, held, heuristic.New(), bomb)
	// A 2/2 flyer of the bot's blocks one; the other alone doesn't kill.
	bird := creature(cardID(60), 0, "Bird", 2, 2, keywords("flying"))
	checkPick(t, lethalTutor(t, 6, 4, doomBlade(), bird), heuristic.New(), bomb)
}

// A sorcery-speed answer tutored on an opponent's turn can't be cast
// before that opponent swings.
func TestATutorOnAnOpponentsTurnSkipsASorceryAnswer(t *testing.T) {
	const answer, bomb = "take Doom Blade", "take Wurmcoil Engine"
	onTurnOf1 := func(blade protocol.CardView) aiseat.Input {
		in := lethalTutor(t, 6, 4, blade)
		in.View.Turn.ActiveSeat = 1
		return in
	}
	checkPick(t, onTurnOf1(doomBlade()), heuristic.New(), answer)
	blade := doomBlade()
	blade.TypeLine = "Sorcery"
	checkPick(t, onTurnOf1(blade), heuristic.New(), bomb)
}
