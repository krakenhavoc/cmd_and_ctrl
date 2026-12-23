package heuristic

import (
	"regexp"
	"strconv"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// draw_pick.go is #7472's Config.PricePlayerDrawPicks: an undeclared
// "target player draws N cards" pick goes to the bot, not to an opponent.
//
// Dire Undercurrents' "you may have target player draw a card" declares no
// Beneficial (#6572), so the pick was priced as harm and the card went to
// the opponent the bot feared most: in judged45 the bot gave heuristic1,
// the last opponent, a card each time a blue creature entered
// (judged-ee95b865-1798-s2). Bloodgift Demon, Vault Plunderer, Unscrupulous
// Contractor, Fell Stinger and Saltwater Stalwart word it the same way.
//
// With the switch the bot's own pick is worth Weights.Hand a card, less
// the life the clause makes it lose (LifeCostValue), and an opponent's is
// worth a little below nothing (drawPickOpponent a card), the same for
// every opponent. Two cases turn it round: an opponent whose library
// holds fewer cards than the draw, or whose life the clause's loss takes
// to 0, loses the game (CR 704.5b, 704.5a), and that pick is worth
// drawPickKill; and the bot never draws itself out (fewer than
// drawPickSelfLibrary cards left) or loses its last life. A clause that
// also deals damage to the player it picks (Cerebral Vortex) is left to
// the usual price.

const (
	// drawPickOpponent is what one card an opponent draws is worth to us.
	drawPickOpponent = -0.05
	// drawPickKill is a pick that makes an opponent lose the game.
	drawPickKill = 10.0
	// drawPickSelfLibrary is the least library the bot keeps after
	// drawing itself.
	drawPickSelfLibrary = 2
)

var (
	drawPickRe     = regexp.MustCompile(`target player draws? (a|one|two|three|four|five|x|\d+) cards?`)
	drawPickLoseRe = regexp.MustCompile(`loses? (a|one|two|three|four|five|x|\d+) life`)
	drawPickHurtRe = regexp.MustCompile(`damage to (that|target) player`)
)

// drawPickCount reads a count word; X (unknown here) reads as 1.
func drawPickCount(w string) int {
	if n, ok := millPickWords[w]; ok {
		return n
	}
	if w == "x" {
		return 1
	}
	n, _ := strconv.Atoi(w)
	return n
}

// drawPickValue prices a one-player pick of a "target player draws" clause.
// ok is false for every other pick.
func (p *Policy) drawPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, string, bool) {
	if !p.cfg.PricePlayerDrawPicks || ch == nil || ch.Kind != "pick_target" || len(targets) != 1 || targets[0].Kind != "player" {
		return 0, "", false
	}
	text := st.ownPickText(ch)
	m := drawPickRe.FindStringSubmatch(text)
	if m == nil || drawPickHurtRe.MatchString(text) {
		return 0, "", false
	}
	n := drawPickCount(m[1])
	if n <= 0 {
		return 0, "", false
	}
	loss := 0
	if l := drawPickLoseRe.FindStringSubmatch(text); l != nil {
		loss = drawPickCount(l[1])
		if l[1] == "x" {
			loss = n
		}
	}
	ev := st.evals[targets[0].ID]
	if ev == nil {
		return 0, "", false
	}
	if targets[0].ID == st.me {
		if ev.Library-n < drawPickSelfLibrary || (loss > 0 && ev.Life <= loss && !ev.CantLoseLife) {
			return -drawPickKill, "pick target: drawing would lose us the game", true
		}
		return st.w.Hand*float64(n) - st.w.LifeCostValue(ev.Life, loss), "pick target: the cards are ours", true
	}
	if ev.Library < n || (loss > 0 && ev.Life <= loss && !ev.CantLoseLife) {
		return drawPickKill, "pick target: the draw loses them the game", true
	}
	return drawPickOpponent * float64(n), "pick target: an opponent's draw helps them", true
}
