package heuristic

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// counter_picks.go is #7098's Config.PriceUndeclaredCounterPicks: a
// trigger that puts +1/+1 counters on "target creature" (Tenured
// Inkcaster's and Obsessive Skinner's enters triggers, Dusty Parlor's
// cast trigger) whose clause the catalog declares neither Beneficial
// nor Harmful. Without a declaration the pick fell through to the removal price, so the counter
// went on an opponent's biggest creature (judged17: every such pick
// in 240 games where the bot's own creature was on offer). Read from the
// prompt's wording, the clause is priced as a Beneficial one
// (beneficial_pick.go): the bot's own creature first.

// counterPickWording is "put a (or N, X, or a count of) +1/+1
// counter(s) [equal to ...] on [up to one] [another] target creature":
// Tenured Inkcaster's "put a +1/+1 counter on target creature", Dusty
// Parlor's "put +1/+1 counters equal to the spell's mana value on up to
// one target creature".
var counterPickWording = regexp.MustCompile(`put (?:[^.|;]*? )?\+1/\+1 counters?(?: [^.|;]*?)? on (?:up to one )?(?:another )?target creature`)

// counterSummaryWording is counterPickWording's form in a trigger summary,
// which drops "put": Heliod, Sun-Crowned's "heliod, sun-crowned — a +1/+1
// counter on target creature or enchantment" (Config.CounterPickReadsSummary,
// #3615 judged31).
var counterSummaryWording = regexp.MustCompile(`— (?:[^.|;]*? )?\+1/\+1 counters?(?: [^.|;]*?)? on (?:up to one )?(?:another )?target creature`)

// counterPickEachWording is counterPickWording's "each of up to N"
// form: Rishkar, Peema Renegade's, Weftblade Enhancer's and Miles
// Morales' "put a +1/+1 counter on each of up to two target creatures"
// (Config.CounterPickReadsEachOf, #7431).
var counterPickEachWording = regexp.MustCompile(`put (?:[^.|;]*? )?\+1/\+1 counters?(?: [^.|;]*?)? on each of up to (?:two|three|four|five|\d+) (?:other )?target creatures`)

// otherPlayersPick is wording after "target creature" that limits the
// pick to another player's creature.
var otherPlayersPick = []string{" an opponent", " you don't", " that player", " target player", " target opponent", " defending"}

// undeclaredCounterPick reports whether ch is a pick_target the engine
// declares neither Beneficial nor Harmful whose wording only puts +1/+1
// counters on the pick.
func (st *state) undeclaredCounterPick(cfg Config, ch *protocol.PendingChoiceView) bool {
	if !cfg.PriceUndeclaredCounterPicks || ch == nil || ch.PickTarget == nil {
		return false
	}
	if ch.PickTarget.Beneficial || ch.PickTarget.Harmful || ch.PickTarget.ChosenFor != "" {
		return false
	}
	text := st.ownPickText(ch)
	loc := counterPickWording.FindStringIndex(text)
	if loc == nil && cfg.CounterPickReadsSummary {
		loc = counterSummaryWording.FindStringIndex(text)
	}
	if loc == nil && cfg.CounterPickReadsEachOf {
		loc = counterPickEachWording.FindStringIndex(text)
	}
	if loc == nil || ownPickMovesOrHurts(text) {
		return false
	}
	rest := text[loc[1]:]
	for _, w := range otherPlayersPick {
		if strings.HasPrefix(rest, w) {
			return false
		}
	}
	return true
}
