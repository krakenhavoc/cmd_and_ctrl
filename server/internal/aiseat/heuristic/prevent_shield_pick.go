package heuristic

import (
	"regexp"
	"strings"
)

// prevent_shield_pick.go is #7448's Config.PreventShieldsHelpPick: an
// activated row whose whole text is a prevention shield for the permanent
// or player it targets ("Prevent the next 1 damage that would be dealt to
// any target this turn", Elvish Healer) helps what it picks, as a clause
// declared Beneficial does (#6715). The catalog declares such a row
// `Answers: prevent` and leaves its target clause undeclared, so moves.go
// priced its pick as harm, by the target's threat: judged43's Elvish
// Healer shielded heuristic0's Vein Ripper 6/5 in the bot's own upkeep
// with nothing coming (+11.37) and then paid the Ripper's ward with a
// sacrifice (judged-17b51a55-1398-s1). With the switch an opponent's pick,
// or an opponent, is priced below nothing by beneficialPickValue; the
// bot's own keeps the price the row always gave it. Off, as the arena's
// `heuristic-preventshieldharm`, every pick keeps that price.
//
// "Prevent … damage that would be dealt by target creature" (a shield
// against the pick) does not match, nor does a row that also does
// something else to its target.

// preventShieldRe is a row text (lower-cased, without its cost) that only
// prevents damage dealt to its target this turn.
var preventShieldRe = regexp.MustCompile(`^prevent (?:the next (?:\d+|x|one|two|three) |all (?:combat )?)damage that would be dealt to (?:any target|target [a-z ,]+?) this turn\.(?: if it's [^.]*, prevent the next \d+ damage instead\.)?$`)

// preventShieldLabel reports whether an activated row's label is a
// prevention shield for its target and nothing else.
func preventShieldLabel(label string) bool {
	l := strings.ToLower(strings.TrimSpace(label))
	if i := strings.Index(l, ": "); i >= 0 && strings.HasPrefix(l[i+2:], "prevent ") {
		l = l[i+2:]
	}
	return preventShieldRe.MatchString(l)
}

// splitHelpsOpponent splits picks into those that keep their price and
// those that help an opponent (an opponent, or an opponent's permanent).
func (st *state) splitHelpsOpponent(targets []targetRef) (rest, opposing []targetRef) {
	for _, t := range targets {
		if st.helpsAnOpponent(t) {
			opposing = append(opposing, t)
			continue
		}
		rest = append(rest, t)
	}
	return rest, opposing
}
