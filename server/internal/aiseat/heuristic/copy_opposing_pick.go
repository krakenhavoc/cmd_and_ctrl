package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// copy_opposing_pick.go is Config.PriceOpposingCopyPicks (#7256): a
// trigger that creates token copies of a permanent another player controls
// picks the one whose copies are worth the most to the bot.
//
// copy_pick.go prices such a pick among the bot's own permanents. A pick
// that reaches another player's fell through to targetsValue, which reads
// every opposing permanent as removed: the best one to destroy won. Venser,
// Fervent Forger ("Create two tokens that are copies of target permanent an
// opponent controls") aimed at an opponent's Venser that way. Each copy's
// own trigger asked the same question and got the same answer, the legend
// rule put every spare copy into the graveyard, and the game never ended.
// The loop breaker does not see it (ADR 0055 §3): every time round has a
// new token as its source and two answered prompts in it.
//
// Each candidate is worth its body as a copy (copyBody) times the copies
// the bot keeps. The legend rule (CR 704.5j) keeps one of a legendary
// permanent, and nothing is gained when the bot already controls one with
// that name, so copying the same legend twice in a row is never the pick
// while anything else is on offer.

// tokenCopyOfTarget matches wording that makes token copies of its target:
// "create two tokens that are copies of target permanent an opponent
// controls", "create a tapped token that's a copy of up to one target
// creature". The target follows "of" directly, so "a token that's a copy of
// this creature" beside some other target is not read as one.
var tokenCopyOfTarget = regexp.MustCompile(`(?:\b(two|three|four|five)\b[^.]*?)?\btokens? that(?:'s|’s| is| are) (?:a )?cop(?:y|ies) of (?:up to one )?(?:an)?(?:other )?target\b`)

// tokenCopiesOfTarget is how many token copies of its target the wording
// makes, zero when it makes none.
func tokenCopiesOfTarget(text string) int {
	m := tokenCopyOfTarget.FindStringSubmatch(text)
	if m == nil {
		return 0
	}
	switch m[1] {
	case "two":
		return 2
	case "three":
		return 3
	case "four":
		return 4
	case "five":
		return 5
	}
	return 1
}

// opposingCopyPickValue prices a pick a token copies when another player's
// permanent is among the candidates. ok is false when the prompt is not one.
func (p *Policy) opposingCopyPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceOpposingCopyPicks || ch == nil || ch.PickTarget == nil ||
		len(ch.PickTarget.Cards) == 0 || len(ch.PickTarget.Players) > 0 {
		return 0, false
	}
	opposing := false
	for _, id := range ch.PickTarget.Cards {
		c := st.bf[id]
		if c == nil {
			return 0, false
		}
		opposing = opposing || c.Controller != st.me
	}
	if !opposing {
		return 0, false
	}
	// A modal trigger's prompt names the chosen bullet; any other's
	// wording is its row's.
	text := strings.ToLower(ch.TargetModeLabel)
	if text == "" {
		text = st.ownPickText(ch)
	}
	n := tokenCopiesOfTarget(text)
	if n == 0 {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil {
			continue
		}
		body := copyBody(c)
		v += float64(st.copiesKept(c, n)) * st.w.permanentValue(&body)
	}
	return v, true
}

// copiesKept is how many of n token copies of c stay on the bot's
// battlefield under the legend rule (CR 704.5j).
func (st *state) copiesKept(c *protocol.CardView, n int) int {
	if !isLegendaryLine(c.TypeLine) {
		return n
	}
	for _, b := range st.bfCards() {
		if b.Controller == st.me && b.Name == c.Name && isLegendaryLine(b.TypeLine) {
			return 0
		}
	}
	return min(n, 1)
}
