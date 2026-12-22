package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// become_copy_pick.go is Config.PriceBecomeCopyPicks (#7315): a trigger
// that has one of the bot's permanents become a copy of another it
// controls copies the one with the best body.
//
// copy_pick.go reads the same kind of pick for a token copy, but only
// "token … copy of" wording, and own_pick_gain.go leaves any "copy" alone.
// Sunfrill Imitator's "become a copy of another target Dinosaur you
// control" kept the flat OwnPermanentTarget for every candidate, and the
// first offer won: Ripjaw Raptor over a 7/7 Wakening Sun's Avatar
// (judged-7edad8b7-2084-s0).
//
// Each candidate counts at its body as a copy (copyBody: no counters, CR
// 707.2) on copyPickTie's tiebreak, so ownership still decides first. A
// legendary candidate adds nothing, since the legend rule keeps one of two
// with the same name (CR 704.5j). A copy that keeps its own name, as the
// Imitator's does, would stay, but the prompt does not carry the "except
// its name is" clause, so such a pick is undersold.

// becomeCopyOfTarget matches "become(s) a copy of [up to one] [other]
// target …": what is picked is what is copied.
var becomeCopyOfTarget = regexp.MustCompile(`\bbecomes? a copy of (?:up to one )?(?:an)?(?:other )?target\b`)

// becomeCopyText reports whether a prompt's wording has something become a
// copy of its pick. Wording with a second "target" is left alone: the pick
// may be the permanent that changes ("target artifact you control becomes a
// copy of another target artifact").
func becomeCopyText(text string) bool {
	loc := becomeCopyOfTarget.FindStringIndex(text)
	return loc != nil && !strings.Contains(text[:loc[0]], "target")
}

// becomeCopyPickValue prices a pick among the bot's own permanents for
// something to become a copy of. ok is false when the prompt is not one.
func (p *Policy) becomeCopyPickValue(st *state, ch *protocol.PendingChoiceView, targets []targetRef) (float64, bool) {
	if !p.cfg.PriceBecomeCopyPicks || ch == nil || ch.PickTarget == nil || ch.PickTarget.Harmful ||
		len(ch.PickTarget.Cards) == 0 || len(ch.PickTarget.Players) > 0 {
		return 0, false
	}
	for _, id := range ch.PickTarget.Cards {
		if c := st.bf[id]; c == nil || c.Controller != st.me {
			return 0, false
		}
	}
	// The row's label, not the prompt's reason: the reason is the bare
	// clause ("another target Dinosaur you control"), whose "target" would
	// read as a second one.
	text := strings.ToLower(ch.TargetModeLabel)
	if text == "" {
		text = strings.ToLower(outcomeLabel(ch, st.bf[ch.Source]))
	}
	if !becomeCopyText(text) {
		return 0, false
	}
	var v float64
	for _, t := range targets {
		c := st.bf[t.ID]
		if t.Kind != "card" || c == nil {
			continue
		}
		v += p.cfg.OwnPermanentTarget
		if !isLegendaryLine(c.TypeLine) {
			body := copyBody(c)
			v += copyPickTie(p.cfg, st.w.permanentValue(&body))
		}
	}
	return v, true
}
