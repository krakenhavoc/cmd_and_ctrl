package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// tutor_wipe_kill_test.go pins Config.TutorSeesWipeKills (#6610): a
// tutored wipe is credited with the seats its deaths kill through the
// bot's own death drains.

var tutorWipeBlind = func(c *heuristic.Config) { c.TutorSeesWipeKills = false }

func wipeKonrad(controller int) protocol.CardView {
	c := konradOthers(cardID(30))
	c.Owner, c.Controller = seatID(controller).String(), seatID(controller).String()
	return c
}

// wipeTutor is judged-ea817602-1673-s2 at a readable size: Demonic Tutor
// finds Wurmcoil Engine or Damnation, with n opposing creatures out.
func wipeTutor(t *testing.T, life, n, lands int, board ...protocol.CardView) aiseat.Input {
	wurmcoil := creature(cardID(1), 0, "Wurmcoil Engine", 6, 6, withCost("{6}"), keywords("deathtouch", "lifelink"))
	damnation := sorcery(cardID(2), 0, "Damnation", "{2}{B}{B}",
		&protocol.PurposeView{Sweep: &protocol.SweepView{Matches: "creatures", How: "destroy"}})
	bf := append(swamps(lands, 40), board...)
	for i := range n {
		bf = append(bf, creature(cardID(60+i), 1+i%2, "Bear", 2, 2))
	}
	seats := []protocol.PlayerView{newSeat(0, withLibrary(wurmcoil, damnation)), newSeat(1, withLife(life)), newSeat(2, withLife(30))}
	ch := libraryChoice("tutor", "Demonic Tutor — search your library for a card", 1, 1, wurmcoil, damnation)
	ch.Kind = "search_library"
	return tutorPick(t, seats, bf, "precombat_main", ch)
}

func TestDemonicTutorTakesTheWipeThatKills(t *testing.T) {
	const wipe, body = "take Damnation", "take Wurmcoil Engine"
	mine := wipeKonrad(0)
	kill := wipeTutor(t, 7, 7, 6, mine)
	checkPick(t, kill, heuristic.New(), wipe)
	checkPick(t, kill, withConfig(tutorWipeBlind), body)

	// "Another creature": Konrad's own death is not the seventh.
	checkPick(t, wipeTutor(t, 7, 6, 6, mine), heuristic.New(), body)
	// Damnation can't be paid for, now or next turn.
	checkPick(t, wipeTutor(t, 7, 7, 3, mine), heuristic.New(), body)
	// An opponent's Konrad kills nobody for the bot.
	checkPick(t, wipeTutor(t, 7, 7, 6, wipeKonrad(1)), heuristic.New(), body)

	// An indestructible creature does not die, so the seat lives at 1.
	god := creature(cardID(31), 1, "God", 5, 5, keywords("indestructible"))
	checkPick(t, wipeTutor(t, 7, 6, 6, mine, god), heuristic.New(), body)

	// The seat's own Blood Artist gains it life as the creatures die.
	artist := drainer(cardID(32), 1, "Blood Artist", 0, 1)
	checkPick(t, wipeTutor(t, 7, 7, 6, mine, artist), heuristic.New(), body)
}
