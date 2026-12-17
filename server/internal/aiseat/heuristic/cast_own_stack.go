package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// cast_own_stack.go is #6696's Config.CastWaitsForOwnStack: a cast waits
// while the stack holds only the bot's own items.
//
// #6692 (sink_stack.go) made a mana sink wait for the stack. A cast had
// no such rule, and in round 9's judged priority windows the bot cast
// with only its own items on the stack, before they changed what the
// cast was worth: Dig Through Time with its own Mana Drain trigger (six
// colourless mana) still to resolve, where the judge let the mana arrive
// and cast Consecrated Sphinx; Beast Within at Vile Entomber with its own
// Hydroid Krasis trigger (draw ten) on the stack, where the judge kept
// the instant.
//
// With only the bot's items on the stack there is nothing to answer: no
// opponent's spell or ability is there to respond to. Priority comes
// back once they resolve (CR 117.3b; the step does not end until every
// player passes in succession with the stack empty, CR 500.2), with the
// same casts on offer and the mana or cards the items add. So a cast
// waits, and the bot passes when nothing else clears the bar, while one
// of the bot's own abilities on the stack adds mana or draws cards: the
// two things the done-when of #6696 names, and the two that only make a
// later cast better. Not every own item does: Havoc Eater's trigger puts
// +1/+1 counters on it, and a Showstopping Surprise aimed at it after
// that kills the bot's own commander too (counted-sweep-5b90cd0c-1019-s1),
// so the cast is made now. Neither Mana Drain's delayed trigger nor
// Hydroid Krasis's cast trigger declares a purpose on the wire; the
// item's label and printed ability text say what it does ("add {C} ×
// 6", "draw half X cards"), and that is what is read. Activations are
// left alone: a sacrifice in response to the bot's own trigger can be
// its point.

// castWaitsForOwnStack reports whether cast m waits for the bot's own
// items on the stack to resolve.
func (p *Policy) castWaitsForOwnStack(st *state, m legal.Move) bool {
	if !p.cfg.CastWaitsForOwnStack || m.Kind != legal.KindCast || len(st.view.StackItems) == 0 {
		return false
	}
	adds := false
	for i := range st.view.StackItems {
		it := &st.view.StackItems[i]
		if it.Controller != st.me {
			return false
		}
		if it.Kind != "spell" && addsManaOrCards(it) {
			adds = true
		}
	}
	return adds
}

// addsManaOrDraws matches an ability's text that adds mana or draws
// cards: "add {C} × 6", "Add {G}{G}", "draw a card", "draws two cards",
// "draw half X cards".
var addsManaOrDraws = regexp.MustCompile(`\badd \{|\bdraws? (a|an|one|two|three|four|five|six|seven|x|half|that many|cards)\b`)

// addsManaOrCards reports whether stack item it, an ability, says it
// adds mana or draws cards.
func addsManaOrCards(it *protocol.StackItemView) bool {
	return addsManaOrDraws.MatchString(strings.ToLower(it.Label + " " + it.AbilityText))
}
