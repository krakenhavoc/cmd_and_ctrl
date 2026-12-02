package cardsst

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Steamflogger Boss — Creature — Goblin Rigger {3}{R}, 3/3 (Future Sight,
// #5594):
//
//	"Other Riggers you control get +1/+0 and have haste.
//	 If a Rigger you control would assemble a Contraption, it assembles two
//	 Contraptions instead."
//
// The first line is two tribal layer statics over the other Rigger
// creatures you control (a 7c +1/+0 and a layer 6 haste grant), read
// through the layers, so a changeling counts.
//
// The second line is a replacement of an event no game the Comprehensive
// Rules govern can produce: CR 701.45a, "Assemble is a keyword action in
// the Unstable set that puts Contraptions onto the battlefield. Outside of
// silver-bordered cards, only one card (Steamflogger Boss) refers to
// assembling a Contraption. Cards and mechanics from the Unstable set
// aren't included in these rules." Nothing in a game here assembles a
// Contraption, so the replacement never has an event to apply to, and the
// card does everything it does in such a game.
func init() {
	riggers := effects.TribeFilter{Tribes: []string{"Rigger"}, Others: true, YoursOnly: true}
	effects.Register(effects.Spec{
		OracleID:     "4d614c79-7934-4662-9ce1-22b57d5137f7",
		Name:         "Steamflogger Boss",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.TribalAnthem(riggers, 1, 0),
			effects.TribalKeywordGrant(riggers, "haste"),
		},
	})
}
