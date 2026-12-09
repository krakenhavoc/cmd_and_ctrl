package game

import (
	"strconv"
	"strings"
)

// reminder_text_abilities.go — S82 seam S11-08: whether one ABILITY has
// reminder text (The Gaming Explainer).
//
//	"+1: Draw a card. Add two mana of any one color. Spend this mana only
//	 to cast spells or activate abilities that have reminder text."
//
// A spell has reminder text when its card's rules text does: the
// printing's fact (PrintedFacts.ReminderText, Card.PrintedHasReminderText).
// An ability is narrower. Reminder text is the parenthesised text CR 207.2
// describes, printed in the paragraph of the ability it explains, so an
// activated ability has reminder text when its own line does: Cycling's
// "({2}, Discard this card: Draw a card.)", an Equip line's explanation,
// the Explainer's own "(This is reminder text.)".
//
// The line is read off the Oracle text the card database installs
// (OracleTextFacts): OracleFacts carries one entry per printed activated
// ability, mana abilities apart (ReminderActivated, ReminderMana), and an
// activation's row is matched to its line by its position among the
// object's own rows of that kind. The catalog declares a card's rows in
// printed order; where the count differs from the printed lines (a row a
// designation gate hides, a card the catalog models with extra rows) the
// position names nothing, and only an answer every line agrees on is given
// — all of them have reminder text, or none does. A granted or borrowed row
// is the grant's text, not the object's, and a land type's intrinsic
// ability is the rules' (CR 305.6): neither is read, so neither has it.

// ManaRestrictReminderText permits the token only on a spell that has
// reminder text or an activated ability that has reminder text (The Gaming
// Explainer, S11-08): ManaSpendContext.ReminderTextSpell and
// ReminderTextAbility.
const ManaRestrictReminderText = "reminder_text"

// activatedKeywordLines are keyword abilities that ARE activated abilities
// (CR 702) and print with no colon outside their reminder text, by the
// word that opens their line: "Equip {2} (…)", "Cycling {2} (…)".
var activatedKeywordLines = []string{
	"equip", "cycling", "ninjutsu", "commander ninjutsu", "reconfigure", "level up",
	"outlast", "unearth", "scavenge", "embalm", "eternalize", "transmute", "fortify",
	"reinforce", "bloodrush", "crew", "encore", "forecast", "transfigure", "craft",
	"station", "saddle", "auto", "web-slinging",
}

// isActivatedAbilityLine reports whether one printed ability line is an
// activated ability (CR 602.1: "[Cost]: [Effect.]"), reminder text left out:
// a cost and a colon before any quotation (a granted ability in quotes is
// the grant's), or a keyword that is one (activatedKeywordLines). A
// triggered ability ("When", "Whenever", "At") and a mode bullet are not.
func isActivatedAbilityLine(line string) bool {
	s := strings.TrimSpace(stripReminderText(line))
	low := strings.ToLower(s)
	if s == "" || strings.HasPrefix(s, "•") {
		return false
	}
	for _, w := range []string{"when ", "whenever ", "at "} {
		if strings.HasPrefix(low, w) {
			return false
		}
	}
	colon := strings.Index(s, ":")
	if colon > 0 {
		quote := strings.IndexAny(s, "\"“")
		return quote < 0 || quote > colon
	}
	for _, k := range activatedKeywordLines {
		if low == k || strings.HasPrefix(low, k+" ") || strings.HasPrefix(low, k+"—") {
			return true
		}
	}
	// Every typecycling and landcycling keyword (CR 702.29e).
	first, _, _ := strings.Cut(low, " ")
	return strings.HasSuffix(first, "cycling")
}

// activatedReminderLines reads an oracle text's activated abilities in
// printed order, non-mana and mana apart, each as whether its line has
// reminder text.
func activatedReminderLines(text string) (activated, mana []bool) {
	for _, line := range abilityLines(text) {
		if !isActivatedAbilityLine(line) {
			continue
		}
		has := ReminderTextIn(line)
		if manaAbilityLine(stripReminderText(line)) {
			mana = append(mana, has)
		} else {
			activated = append(activated, has)
		}
	}
	return activated, mana
}

// AbilityRowHasReminderText reports whether the activated ability at row
// origin `o` of object c has reminder text (see the file comment): `mana`
// says whether the row is one of c's mana abilities or one of its other
// activated abilities. False when nothing is known.
func AbilityRowHasReminderText(c Card, o AbilityOrigin, mana bool) bool {
	if o.Granted() || o.Borrowed {
		return false
	}
	idx, ok := ownAbilityIndex(o.Ref)
	if !ok {
		return false
	}
	facts, known := CardOracleFacts(c)
	if !known {
		return false
	}
	lines := facts.ReminderActivated
	if mana {
		lines = facts.ReminderMana
	}
	if len(lines) == 0 {
		return false
	}
	all, none := true, true
	for _, has := range lines {
		all = all && has
		none = none && !has
	}
	switch {
	case all:
		return true
	case none:
		return false
	}
	if idx >= len(lines) || ownRowCount(c, mana) != len(lines) {
		return false
	}
	return lines[idx]
}

// ownAbilityIndex parses an own row's ref ("own:<i>").
func ownAbilityIndex(ref string) (int, bool) {
	rest, ok := strings.CutPrefix(ref, abilityRefOwn)
	if !ok {
		return 0, false
	}
	i, err := strconv.Atoi(rest)
	return i, err == nil && i >= 0
}

// ownRowCount is how many of c's own rows of the kind the object has.
func ownRowCount(c Card, mana bool) int {
	var origins AbilityOrigins
	var n int
	if mana {
		var abs []ManaAbilityShape
		abs, origins = ManaAbilitiesWithOrigins(c)
		n = len(abs)
	} else {
		var abs []ActivatedAbilityShape
		abs, origins = ActivatedAbilitiesWithOrigins(c)
		n = len(abs)
	}
	count := 0
	for i := range n {
		if strings.HasPrefix(origins.Ref(i), abilityRefOwn) {
			count++
		}
	}
	return count
}
