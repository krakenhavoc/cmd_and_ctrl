package heuristic

import (
	"regexp"
	"sort"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// stack_mode_bounce.go is #9690's first half (Config.StackModeBounceTokens):
// a pending modal item whose chosen bullet returns a token to its owner's
// hand removes the token.
//
// A token that leaves the battlefield for a hand ceases to exist the next
// time state-based actions are checked (CR 111.7, CR 704.5d), so "Return
// target nonland permanent to its owner's hand" takes it for good. Hullbreaker
// Horror's trigger declares no purpose on its row, so stackHarmTo
// (stack_doom.go) priced the token it picked as live: at a Two-Headed Giant
// table (judged120, seed 12012400, turn 8) the trigger bounced a Frog Lizard
// token and the trigger's controller's teammate then cast Putrefy at it, a
// card for what the free trigger was already doing.
//
// The item carries its chosen bullets' printed text (StackItemView.ModeLabels,
// #764), and that is what is read: a bullet that returns its target
// permanent to its owner's hand. A pick of a token by such a bullet counts as
// removed. A nontoken permanent the bullet returns comes back to be recast,
// so removal at it still does more; it is left alone.

// bounceBullet matches a bullet that returns a target permanent to its
// owner's hand: "Return target nonland permanent to its owner's hand.",
// "Return up to one target creature to its owner's hand."
var bounceBullet = regexp.MustCompile(`^return (up to (one|two|three) )?(another )?target [^.]*to (its|their) owner'?s'? hands?\b`)

// modeLabelAt is the printed text of the chosen bullet occurrence occ of it
// (TargetRefView.Mode indexes it.Modes). The labels are in printed order
// (game.PrintedModeOrder), so they are mapped back to the occurrence. Empty
// when the item carries no labels for its modes.
func modeLabelAt(it *protocol.StackItemView, occ int) string {
	if occ < 0 || occ >= len(it.Modes) || len(it.ModeLabels) != len(it.Modes) {
		return ""
	}
	order := make([]int, len(it.Modes))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return it.Modes[order[a]] < it.Modes[order[b]] })
	for k, o := range order {
		if o == occ {
			return it.ModeLabels[k]
		}
	}
	return ""
}

// modeBouncesToken reports whether pending item it returns token c to its
// owner's hand by a chosen bullet (Config.StackModeBounceTokens).
func (st *state) modeBouncesToken(it *protocol.StackItemView, c *protocol.CardView) bool {
	if !st.stackModeBounceTokens || c == nil || !c.IsToken || len(it.ModeLabels) == 0 {
		return false
	}
	for _, ref := range it.Targets {
		if ref.ID == c.InstanceID && bounceBullet.MatchString(strings.ToLower(modeLabelAt(it, ref.Mode))) {
			return true
		}
	}
	return false
}
