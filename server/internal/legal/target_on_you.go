package legal

import (
	"regexp"
	"strings"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// target_on_you.go is #7334 (ADR 0009's amendment of 2026-12-22 to Q4
// (a)): what an opponent's item that targets the seat lets protect,
// prevent and sac_outlet answer.
//
// Q4 (a) matched all three for any item aimed at you (targetOnYou). The
// owner narrowed it: sac_outlet matches only when the item makes you
// sacrifice, and protect and prevent only when it harms you (damage, life
// loss, discard, mill, a sacrifice). Go-Shintai's damage still matches
// protect and prevent but no sacrifice outlet; Ms. Bumbleflower's "target
// opponent draws a card" matches none of them.
//
// The engine declares what an item does to a targeted player only in
// places (Purpose.Targets), so the reading is the item's Oracle text. An
// ability's own printed clause comes first (oracletext.AbilityText, the
// text the stack shows, #3830). Otherwise, for a spell or an ability no
// single clause answers (a reflexive trigger), it is the card's text
// from the card database the server installs at boot
// (game.OracleRulesText). When it cannot tell (no text, a token with no
// oracle ID, a face-down, hidden or granted source, a player-targeting
// clause whose verb it does not know) it keeps all three: a missed
// response costs the player more than an extra stop.

// targetOnYouKinds is what the opponent's item `e`, which targets the
// seat, lets the saving kinds answer through that target.
func targetOnYouKinds(g *game.Game, e stackEntry) game.Answers {
	text, label, ok := stackEntryText(g, e)
	if !ok {
		return targetOnYou
	}
	r := readTargetOnYouText(text, label)
	if !r.known {
		return targetOnYou
	}
	var k game.Answers
	if r.harms {
		k |= game.AnswerProtect | game.AnswerPrevent
	}
	if r.sacrifices {
		k |= game.AnswerSacOutlet
	}
	return k
}

// stackEntryText is the Oracle text the item is read from, and for a
// card's whole text read for an ability, the item's label to pick its
// line with. false when nothing can be read.
func stackEntryText(g *game.Game, e stackEntry) (text, label string, ok bool) {
	c := e.card
	if c == nil && e.item != nil {
		if e.item.GrantedBy != uuid.Nil || e.item.IsCopy {
			return "", "", false
		}
		c = cardAnywhere(g, e.item.SourceCardID)
		if c == nil || hiddenSource(g, c) {
			return "", "", false
		}
		if ref := e.item.Params.Ability; ref != nil {
			if t := oracletext.AbilityText(*ref); t != "" {
				return t, "", true
			}
		}
		label = e.item.Label
	}
	if c == nil || c.FaceDown || c.OracleID == "" || game.OracleRulesText == nil {
		return "", "", false
	}
	text, ok = game.OracleRulesText(c.OracleID)
	return text, label, ok
}

// hiddenSource: the ability's source is face down, or in a hand or a
// library, where reading its text could tell the seat what it is (the
// stack view's ability_text hides the same, protocol.abilityTextOf).
func hiddenSource(g *game.Game, c *game.Card) bool {
	if c.FaceDown {
		return true
	}
	z := g.FindCardZoneForEffect(c.InstanceID)
	return z != nil && (z.Kind == game.ZoneHand || z.Kind == game.ZoneLibrary)
}

// cardAnywhere is the card with this id in whatever zone holds it, or nil.
// The caller holds the game's lock, as an enumeration does.
func cardAnywhere(g *game.Game, id uuid.UUID) *game.Card {
	if c := battlefieldCardByID(g, id); c != nil {
		return c
	}
	if id == uuid.Nil {
		return nil
	}
	z := g.FindCardZoneForEffect(id)
	if z == nil {
		return nil
	}
	for i := range z.Cards {
		if z.Cards[i].InstanceID == id {
			return &z.Cards[i]
		}
	}
	return nil
}

// targetOnYouReading is what a card's player-targeting abilities do to
// the targeted player, read from its text.
type targetOnYouReading struct {
	// known is set when the text has a clause that targets a player and
	// every such ability either harms or is read as harmless.
	known bool
	// harms: some such ability deals damage, makes a player lose life,
	// discard, mill, sacrifice or exile.
	harms bool
	// sacrifices: some such ability has a player sacrifice.
	sacrifices bool
}

var (
	reminderTextRE = regexp.MustCompile(`\([^)]*\)`)
	// playerTargetRE is a clause that can target a player.
	playerTargetRE = regexp.MustCompile(`(?i)\btarget (?:player|opponent)s?\b|\bany target\b|\bor (?:player|opponent)\b`)
	sacrificeRE    = regexp.MustCompile(`(?i)\bsacrific`)
	harmRE         = regexp.MustCompile(`(?i)\bdamage\b|\blos(?:e|es)\b|\bdiscards?\b|\bmills?\b|\bexiles?\b|\bdestroys?\b`)
	// harmlessAfterRE is what may follow the player-targeting phrase in a
	// clause that does the player no harm: "target opponent draws a card",
	// "target player gains 3 life", "creates a Treasure token", "scries 2".
	// "Gains" is harmless only for life: "target opponent gains control of
	// this artifact" (Jinxed Idol, Sleeper Agent) is not read.
	harmlessAfterRE = regexp.MustCompile(`(?i)^\s*(?:may\s+)?(?:draws?\b|gains?\b[^.;]*?\blife\b|creates?\b|scry\b|scries\b|investigates?\b|untaps?\b)`)
	// otherThanRE ends a text just before "target player" in "each player
	// other than target player" (Death by Dragons), which is not read.
	otherThanRE = regexp.MustCompile(`(?i)\bother than\s*$`)
)

// readTargetOnYouText reads a card's Oracle text. Each line is one
// ability; an activated ability's cost (before the first colon) is left
// out, so Atogatog's "Sacrifice an Atog:" is no sacrifice it makes you do.
// For an ability, `label` is its stack item's label: when one
// player-targeting line matches it best (abilityLine), only that line is
// read, so Lord Xander's discard trigger is not read as its dies
// trigger's sacrifice. Otherwise every player-targeting line is.
func readTargetOnYouText(text, label string) targetOnYouReading {
	var r targetOnYouReading
	text = reminderTextRE.ReplaceAllString(strings.ReplaceAll(text, "−", "-"), "")
	var effects []string
	for _, line := range strings.Split(text, "\n") {
		effect := line
		if i := strings.Index(line, ":"); i >= 0 && !strings.Contains(line[:i], ".") {
			effect = line[i+1:]
		}
		if playerTargetRE.MatchString(effect) {
			effects = append(effects, effect)
		}
	}
	if i := abilityLine(effects, label); i >= 0 {
		effects = effects[i : i+1]
	}
	found, allRead := false, true
	for _, effect := range effects {
		found = true
		harmful := false
		if sacrificeRE.MatchString(effect) {
			r.sacrifices, harmful = true, true
		}
		if harmRE.MatchString(effect) {
			harmful = true
		}
		if harmful {
			r.harms = true
			continue
		}
		for _, loc := range playerTargetRE.FindAllStringIndex(effect, -1) {
			if !harmlessAfterRE.MatchString(effect[loc[1]:]) || otherThanRE.MatchString(effect[:loc[0]]) {
				allRead = false
			}
		}
	}
	r.known = found && (r.harms || allRead)
	return r
}

var wordRE = regexp.MustCompile(`[a-z0-9+/-]+`)

// abilityLine is the index of the line in `lines` whose words cover the
// most of the label's (the part after "Name — "), when that line covers
// at least half of them and no other line covers as many; -1 otherwise.
func abilityLine(lines []string, label string) int {
	if len(lines) < 2 {
		return -1
	}
	if i := strings.Index(label, " — "); i >= 0 {
		label = label[i+len(" — "):]
	}
	want := wordRE.FindAllString(strings.ToLower(label), -1)
	if len(want) == 0 {
		return -1
	}
	best, bestScore, second := -1, -1, -1
	for i, line := range lines {
		have := map[string]bool{}
		for _, w := range wordRE.FindAllString(strings.ToLower(line), -1) {
			have[w] = true
		}
		score := 0
		for _, w := range want {
			if have[w] {
				score++
			}
		}
		switch {
		case score > bestScore:
			second, best, bestScore = bestScore, i, score
		case score > second:
			second = score
		}
	}
	if 2*bestScore < len(want) || bestScore == second {
		return -1
	}
	return best
}
