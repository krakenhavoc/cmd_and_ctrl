package cardsn

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Noble Banneret — Creature — Human Knight {2}{W}{W}, 3/3 (Conspiracy:
// Take the Crown, #5540):
//
//	"Draft this card face up.
//	 As you draft a creature card, you may reveal it, note its name, then
//	 turn this card face down.
//	 As long as you control one or more creatures with a name you noted
//	 for cards named Noble Banneret, this creature and those creatures
//	 get +1/+1 and have lifelink."
//
// The draft-time lines are C2's draft's (internal/draft, #6102, CR
// 905.2c): the Banneret is drafted face up, its drafter may use it on a
// later creature card, which is revealed and its name noted, and the
// Banneret turns face down. At the table the notes are the controller's
// (game.DraftRecord). The +1/+1 (layer 7c) and lifelink (layer 6) apply
// to the Banneret and to each creature its controller controls with a
// noted name, while there is at least one (BanneretApplies). Outside a
// draft no name was noted and the Banneret is a vanilla 3/3 (#5724's
// blank value).
//
// No simplification.
func init() {
	applies := effects.BanneretApplies("Noble Banneret")
	effects.Register(effects.Spec{
		OracleID:     "96d88811-d0d8-4c64-b7f2-8304d81c8cfa",
		Name:         "Noble Banneret",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{
			effects.B16Anthem(applies, 1, 1),
			effects.B16GrantKeywords(applies, "lifelink"),
		},
	})
}
