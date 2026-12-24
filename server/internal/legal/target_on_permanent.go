package legal

import (
	"regexp"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// target_on_permanent.go is #7357 (the owner's decision of 2026-12-23,
// ADR 0009's amendment of that day to Q4 (a)): an opponent's item that
// targets a permanent of the seat's matches the saving kinds unless the
// item does the permanent no harm they could save it from. A goad, a tap
// or a stun counter, "can't attack or block", removal from combat and a
// flood counter on a land are such items, and so are a phase-out (#7917:
// Teferi, Master of Time's −3), since the permanent phases back in as it
// was, and an untap (#7918). An ability with one chosen mode is read by
// that mode (#7918).
//
// It reads the item's Oracle text, as target_on_you.go does. Every clause
// of the text has to be one it knows; one unknown clause keeps the match,
// since a missed response costs the player more than an extra stop. So a
// modal spell, a copy, a granted ability and a hidden source keep it too.

// harmlessToItsTarget reports whether the opponent's item `e` does
// nothing to a permanent it targets that a saving kind could answer.
func harmlessToItsTarget(g *game.Game, e stackEntry) bool {
	// Several chosen modes are several effects; the label picks out one.
	if e.item != nil && len(e.item.Modes) > 1 {
		return false
	}
	// An ability with one chosen mode does only that mode (#7918): its
	// printed line is every bullet behind a "choose one —" no clause
	// reads, so read the chosen bullet instead (Lost Jitte's "Target
	// creature can't block this turn."). A spell keeps its whole text,
	// which can hold lines beside the modes.
	if !e.spell() && len(e.item.Modes) == 1 {
		if _, _, ok := stackEntryText(g, e); ok {
			if labels := e.item.ModeLabels(); len(labels) == 1 {
				return readHarmlessText(labels[0], "", false)
			}
		}
	}
	text, label, ok := stackEntryText(g, e)
	return ok && readHarmlessText(text, label, e.spell())
}

// The clause patterns match lowercased text with its reminder text cut.
const (
	// harmlessTarget is a permanent-targeting phrase: "target creature an
	// opponent controls", "up to two target creatures".
	harmlessTarget = `(?:(?:up to )?(?:one|two|three|four|five|x|that many|one or two) )?(?:an)?(?:other )?target [^,"]+`
	// harmlessIt refers back to what an earlier clause targeted.
	harmlessIt = `(?:it|them|each of them|they|that [a-z]+|those [a-z]+)`
	harmlessN  = `(?:an?|one|two|three|four|five|x|that many)`
)

var (
	harmlessClauseRE = regexp.MustCompile(`^(?:` + strings.Join([]string{
		`(?:goad|tap) (?:` + harmlessTarget + `|` + harmlessIt + `)`,
		`put ` + harmlessN + ` (?:stun|flood) counters? on (?:` + harmlessTarget + `|` + harmlessIt + `)`,
		`remove (?:` + harmlessTarget + `|` + harmlessIt + `) from combat`,
		// A phased-out permanent is treated as though it doesn't exist
		// until it phases back in, unchanged (CR 702.26): no harm, as a
		// tap or "can't block" is none (#7917).
		`(?:` + harmlessTarget + `|` + harmlessIt + `) phases? out`,
		// An untap takes nothing from what it untaps (#7918: Lost Jitte's
		// "Untap target land.").
		`untap (?:` + harmlessTarget + `|` + harmlessIt + `)`,
		`(?:` + harmlessTarget + `|` + harmlessIt + `) can't (?:attack|block|attack or block)(?: (?:this turn|this combat|until your next turn|you|you or planeswalkers you control))*`,
		harmlessIt + ` (?:doesn't|don't) untap during (?:its|their) controllers?(?:'s|') (?:next )?untap steps?`,
		// The flood counter's own sentence (Xolatoyac, Quicksilver Fountain).
		`(?:it's|that land is|those lands are) an? island in addition to its other types for as long as it has a flood counter on it`,
	}, `|`) + `)$`)
	// ownGainClauseRE is what the item does for its own controller.
	ownGainClauseRE = regexp.MustCompile(`^(?:you )?(?:draw (?:an?|one|two|three|that many) cards?|scry \d+|surveil \d+|investigate|gain \d+ life)$`)
	// textKeywordRE is a spell's keyword line, which is no effect.
	textKeywordRE = regexp.MustCompile(`^(?:flashback|cycling|convoke|flash|storm|buyback|foretell|jump-start|retrace|improvise|affinity for [a-z]+|escape)\b[^.]*$`)
	// clauseLeadRE is what can stand before a clause and change nothing.
	clauseLeadRE  = regexp.MustCompile(`^(?:then |you may |when you do, |if you do, |until end of turn, |until your next turn, )`)
	clauseSplitRE = regexp.MustCompile(`[.;]\s*|, then |, and | and `)
	triggerLeadRE = regexp.MustCompile(`^(?:when|whenever|at) `)
	// triggerHarmRE stops a trigger's condition from being cut past an
	// effect: "When this enters, each opponent sacrifices a creature, …".
	triggerHarmRE = regexp.MustCompile(`\b(?:deals?|damage|destroys?|exiles?|sacrifices?|loses?|gets?|each|return|gain control|targets?)\b`)
	// targetWordRE is a line that targets something.
	targetWordRE = regexp.MustCompile(`(?i)\btarget\b`)
	// playerOrSpellTargetRE is a target phrase that is no permanent.
	playerOrSpellTargetRE = regexp.MustCompile(`\btarget (?:players?|opponents?|spells?|cards?|activated|triggered)\b|\bor (?:player|opponent)\b|\bany target\b`)
)

// readHarmlessText reads a card's or an ability's Oracle text. A spell
// does everything its text says, so every line has to be harmless. For an
// ability, only the lines that target are read, and `label`, its stack
// item's label, picks one of several (abilityLine).
func readHarmlessText(text, label string, spell bool) bool {
	text = reminderTextRE.ReplaceAllString(strings.NewReplacer("−", "-", "’", "'").Replace(text), "")
	var lines []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || (!spell && !targetWordRE.MatchString(line)) {
			continue
		}
		if i := strings.Index(line, ":"); !spell && i >= 0 && !strings.Contains(line[:i], ".") {
			line = line[i+1:]
		}
		lines = append(lines, line)
	}
	if !spell {
		if i := abilityLine(lines, label); i >= 0 {
			lines = lines[i : i+1]
		}
	}
	targets := false
	for _, line := range lines {
		line = strings.ToLower(strings.TrimSpace(line))
		if spell && textKeywordRE.MatchString(line) {
			continue
		}
		if !harmlessLine(line) {
			return false
		}
		targets = targets || targetWordRE.MatchString(line)
	}
	return targets
}

// harmlessLine reports whether every clause of one lowercased line is
// harmless. A trigger's condition is cut at its comma, or at a later one
// when the source's name holds the first ("Whenever Puppet Master,
// String Puller attacks, …").
func harmlessLine(line string) bool {
	if !triggerLeadRE.MatchString(line) {
		return harmlessClauses(line)
	}
	first := strings.Index(line, ", ")
	for at := first; at >= 0; {
		if at > first && triggerHarmRE.MatchString(line[first:at]) {
			return false
		}
		if effect := line[at+2:]; !targetWordRE.MatchString(effect) {
			return false
		} else if harmlessClauses(effect) {
			return true
		}
		next := strings.Index(line[at+2:], ", ")
		if next < 0 {
			return false
		}
		at += 2 + next
	}
	return false
}

func harmlessClauses(effect string) bool {
	if playerOrSpellTargetRE.MatchString(effect) {
		return false
	}
	some := false
	for _, clause := range clauseSplitRE.Split(effect, -1) {
		clause = strings.TrimSpace(clause)
		for {
			cut := clauseLeadRE.ReplaceAllString(clause, "")
			if cut == clause {
				break
			}
			clause = cut
		}
		if clause == "" {
			continue
		}
		if !harmlessClauseRE.MatchString(clause) && !ownGainClauseRE.MatchString(clause) {
			return false
		}
		some = true
	}
	return some
}
