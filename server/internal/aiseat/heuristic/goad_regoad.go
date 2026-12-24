package heuristic

import (
	"regexp"
	"slices"
	"strings"
)

// goad_regoad.go is Config.GoadSkipsGoaded (#3615 judged25): a goad the
// bot puts on a creature it has already goaded changes nothing. Goad
// lasts until the goading player's next turn, and a goad by the same
// player ends at that same point, so the second one adds no attack and
// no duration. Laurine, the Diversion still paid {2} and a sacrifice to
// goad Nelly Borca again (judged-7dd0826f-3023-s1), and a third goad on
// an already goaded Zinnia spent the last Blood (judged23's
// judged-061a0ad8-2520-s2). A goad by another player is different: the
// bot's own goad adds itself to the seats the creature must not attack,
// so only the bot's own earlier goad makes the pick worth nothing.

// goadOnlyEffect matches an ability text whose whole effect on its
// target is to goad it.
var goadOnlyEffect = regexp.MustCompile(`^goad (?:up to one )?target creature(?: an opponent controls| you don't control| defending player controls)?\.?$`)

// goadOnlyLabel reports a row label whose effect only goads its pick:
// "{2}, Sacrifice an artifact or creature: Goad target creature."
func goadOnlyLabel(label string) bool {
	l := strings.ToLower(strings.TrimSpace(label))
	if i := strings.Index(l, "\u2014 "); i >= 0 {
		l = l[i+len("\u2014 "):]
	}
	if i := strings.Index(l, ": "); i >= 0 {
		l = l[i+2:]
	}
	return goadOnlyEffect.MatchString(strings.TrimSpace(l))
}

// goadedByMe reports a creature on the battlefield the bot has already
// goaded.
func (st *state) goadedByMe(id string) bool {
	c := st.bf[id]
	if c == nil {
		return false
	}
	return c.GoadedBy == st.me || slices.Contains(c.Goaders, st.me)
}

// dropRegoads leaves out the picks the bot has already goaded.
func (st *state) dropRegoads(targets []targetRef) []targetRef {
	out := targets[:0:0]
	for _, t := range targets {
		if t.Kind != "player" && st.goadedByMe(t.ID) {
			continue
		}
		out = append(out, t)
	}
	return out
}

// goadOnlyPick reports a trigger pick's wording that goads and does not
// suspect (a suspect by the bot is not a goad).
func goadOnlyPick(text string) bool {
	return strings.Contains(text, "goad") && !strings.Contains(text, "suspect")
}

// suspectsPick reports a trigger pick's wording that suspects its pick
// (Nelly Borca's "suspect target creature, then goad all suspected
// creatures"; Config.SuspectSkipsSuspected, #7534).
func suspectsPick(text string) bool {
	return strings.Contains(text, "suspect target")
}
