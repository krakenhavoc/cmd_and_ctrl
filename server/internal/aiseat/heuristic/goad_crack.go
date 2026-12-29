package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// goad_crack.go — #7170: the crack-back reads goad
// (Config.CrackBackReadsGoad).
//
// The crack-back (crack_back.go, race.go) has every opponent swing
// everything at the bot into the creatures it keeps home. Goad (CR
// 701.15) breaks both halves of that picture, and the heuristic read
// neither:
//
//   - A creature of the bot's that owes an attack this combat (the
//     view's MustAttack: goaded, "attacks each combat if able") is not
//     home on the opponents' turns, whatever the bot decides for its
//     other creatures. It was counted as a blocker, so the keep-home
//     price could let the last real blocker go beside it. In seed 154505
//     (mkc precons) round 10, at 9 life, the goaded Final-Word Phantom
//     was the blocker that kept the bot off a lethal crack-back; read as
//     leaving, the bot is dead on board either way.
//   - An opponent's creature the bot goaded attacks a player other than
//     the bot if able (CR 701.15b) until the bot's next turn, which is
//     the whole crack-back window. While its controller has another
//     opponent it could attack, it was still counted as attacking the
//     bot. In seed 154504 round 7 the bot had goaded Morska, Undersea
//     Sleuth (8/9 menace) and Overseer of the Damned (5/5 flier); counted
//     at it, they made its swing look unsafe, and a fresh read passed the
//     attack that the goad had paid for.

// leavesHome reports whether c, a creature of the bot's that is untapped
// now, will be tapped by an attack it owes this combat, or is another
// player's again by then.
func (st *state) leavesHome(c *protocol.CardView) bool {
	// #7640 (home_worth.go): nor one that goes back to its owner first.
	// #9988 (leaving_home.go): nor one a delayed trigger removes first.
	return st.borrowed[c.InstanceID] || (st.readGoad && c.MustAttack && !hasKeyword(c, "vigilance")) || st.leavesBeforeBlocks(c)
}

// goadedAway reports whether c, an opposing creature, is goaded by the
// bot and so must attack another player than the bot on its controller's
// next turn: some live seat other than its controller is not among its
// goaders.
func (st *state) goadedAway(c *protocol.CardView) bool {
	if !st.readGoad || len(c.Goaders) == 0 {
		return false
	}
	mine := false
	for _, g := range c.Goaders {
		if g == st.me {
			mine = true
			break
		}
	}
	if !mine {
		return false
	}
	for _, s := range st.view.Seats {
		if s.ID == c.Controller || s.Eliminated || s.Life <= 0 {
			continue
		}
		goader := false
		for _, g := range c.Goaders {
			if g == s.ID {
				goader = true
				break
			}
		}
		if !goader {
			return true
		}
	}
	return false
}
