package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counted_pick.go is judged41's Config.PickCountsTargetsPermanents: a
// "target opponent" pick whose X is "the number of <subtype>s target
// opponent controls" goes to the opponent who controls the most of them.
//
// Carpet of Flowers ("you may add X mana of any one color, where X is
// the number of Islands target opponent controls") was aimed at the
// seat the bot feared most, which had no Island, so the trigger added
// nothing while another seat held one (judged-a64e442d-685-s0 and
// judged-7ea0c192-313-s0, judged41). The pick is the bot's own gain, so the count decides it,
// and the usual target price only breaks a tie between seats with as
// many (countedPickTieBreak).
//
// Only a one-word noun that names a subtype on a type line is read
// (Islands, Forests, Goblins); "black permanents" (Reap) and "in excess
// of" (Superior Numbers) keep the ordinary price.
//
// Off, as the arena's `heuristic-countpickflat`, the pick keeps the
// ordinary target price.

const (
	// countedPickBase is a counted pick before what the target controls,
	// and countedPickTieBreak the share of the usual target price that
	// breaks a tie between seats with as many.
	countedPickBase     = 1.0
	countedPickTieBreak = 0.01
)

var countedPickRe = regexp.MustCompile(`where x is the number of ([a-z]+?)s? target opponent controls`)

// countedPickValue prices a one-opponent pick whose X counts a subtype
// the target controls. ok is false for every other pick.
func (p *Policy) countedPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, string, bool) {
	if !p.cfg.PickCountsTargetsPermanents || ch == nil || ch.Kind != "pick_target" || len(targets) != 1 || targets[0].Kind != "player" {
		return 0, "", false
	}
	text := st.ownPickText(ch)
	if strings.Contains(text, "in excess of") {
		return 0, "", false
	}
	m := countedPickRe.FindStringSubmatch(text)
	if m == nil || targets[0].ID == st.me {
		return 0, "", false
	}
	n := st.subtypeCountOf(targets[0].ID, m[1])
	return countedPickBase + float64(n) + countedPickTieBreak*st.targetsValue(p.cfg, targets), "pick target: the opponent with the most it counts", true
}

// subtypeCountOf counts the permanents player controls whose type line
// names subtype sub (lower case, singular).
func (st *state) subtypeCountOf(player, sub string) int {
	n := 0
	for _, c := range st.bfCards() {
		if c != nil && c.Controller == player && hasSubtypeWord(c, sub) {
			n++
		}
	}
	return n
}
