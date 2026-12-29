package heuristic

import (
	"reflect"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// spare_land_tutor.go is #9965's Config.SpareRampSeesLandTutors (bot301,
// seed 30100006 round 10). DiscardSeesDeadCards prices ramp past the need
// just over a surplus land, but only a spell that declares lands onto the
// battlefield and nothing else. Cultivate also puts a land into the hand
// (`tutors_land_to_hand`), so at 11 mana sources, every card in hand
// castable, it kept 3.00, its mana value, above Amulet of Vigor and
// Fertilid. A spell whose only other part is that land tutor now counts
// both lands as spare ramp.

// landTutorRamp reports a purpose whose only parts are lands onto the
// battlefield and the same search's lands into the hand (Cultivate), and
// the lands it gets in all.
func landTutorRamp(ps *protocol.PurposeView) (int, bool) {
	if ps == nil || ps.Lands <= 0 || ps.TutorsLandToHand <= 0 || ps.Tutors != ps.TutorsLandToHand {
		return 0, false
	}
	rest := *ps
	rest.Lands, rest.LandsUntapped, rest.Answers = 0, 0, nil
	rest.TutorsLandToHand, rest.Tutors, rest.SearchesLibrary = 0, 0, false
	if !reflect.DeepEqual(rest, protocol.PurposeView{}) {
		return 0, false
	}
	return ps.Lands + ps.TutorsLandToHand, true
}
