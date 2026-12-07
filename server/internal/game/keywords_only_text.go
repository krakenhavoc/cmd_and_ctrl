package game

import "strings"

// keywords_only_text.go — "if it has any abilities other than keywords"
// (TL;DR, S82 GAP6, #5465).
//
// A keyword is an ability the object lists only by name (CR 702.1); every
// other ability is written out. game.Card carries no oracle text, and the
// catalog runs some keywords as triggered or replacement rows (flanking,
// ward, ingest), so its rows cannot tell the two apart. So the deck
// importer reads the text once and stamps Card.KeywordsOnlyText, the way it
// stamps NoAbilitiesText, and SetFace re-derives it from the face that is
// up.

// keywordAbilityNames are the keyword abilities of CR 702, lower-cased, with
// the variants whose names are not a prefix of their keyword's: totem armor
// (umbra armor's older name, CR 702.89b), megamorph (CR 702.37b), the
// partner variants (CR 702.124j-m), hexproof from (CR 702.11d) and bands
// with other (CR 702.22b). Landwalk, typecycling and offering are read by suffix
// (keywordPiece).
var keywordAbilityNames = []string{
	"deathtouch", "defender", "double strike", "enchant", "equip",
	"first strike", "flash", "flying", "haste", "hexproof", "indestructible",
	"intimidate", "landwalk", "lifelink", "protection", "reach", "shroud",
	"trample", "vigilance", "ward", "banding", "rampage", "cumulative upkeep",
	"flanking", "phasing", "buyback", "shadow", "cycling", "echo",
	"horsemanship", "fading", "kicker", "flashback", "madness", "fear", "morph",
	"amplify", "provoke", "storm", "affinity", "entwine", "modular", "sunburst",
	"bushido", "soulshift", "splice", "offering", "ninjutsu", "epic", "convoke",
	"dredge", "transmute", "bloodthirst", "haunt", "replicate", "forecast",
	"graft", "recover", "ripple", "split second", "suspend", "vanishing",
	"absorb", "aura swap", "delve", "fortify", "frenzy", "gravestorm",
	"poisonous", "transfigure", "champion", "changeling", "evoke", "hideaway",
	"prowl", "reinforce", "conspire", "persist", "wither", "retrace", "devour",
	"exalted", "unearth", "cascade", "annihilator", "level up", "rebound",
	"umbra armor", "infect", "battle cry", "living weapon", "undying",
	"miracle", "soulbond", "overload", "scavenge", "unleash", "cipher",
	"evolve", "extort", "fuse", "bestow", "tribute", "dethrone",
	"hidden agenda", "outlast", "prowess", "dash", "exploit", "menace",
	"renown", "awaken", "devoid", "ingest", "myriad", "surge", "skulk",
	"emerge", "escalate", "melee", "crew", "fabricate", "partner", "undaunted",
	"improvise", "aftermath", "embalm", "eternalize", "afflict", "ascend",
	"assist", "jump-start", "mentor", "afterlife", "riot", "spectacle",
	"escape", "companion", "mutate", "encore", "boast", "foretell",
	"demonstrate", "daybound", "nightbound", "disturb", "decayed", "cleave",
	"training", "compleated", "reconfigure", "blitz", "casualty", "enlist",
	"read ahead", "ravenous", "squad", "space sculptor", "visit", "prototype",
	"living metal", "more than meets the eye", "for mirrodin!", "toxic",
	"backup", "bargain", "craft", "disguise", "solved", "plot", "saddle",
	"spree", "freerunning", "gift", "offspring", "impending", "exhaust",
	"max speed", "start your engines!", "harmonize", "mobilize", "job select",
	"tiered", "station", "warp", "∞", "mayhem", "web-slinging", "firebending",
	"sneak", "increment", "paradigm", "power-up", "teamwork", "storied",
	"totem armor", "megamorph", "partner with", "hexproof from",
	"choose a background", "doctor's companion",
	"bands with other",
}

// KeywordsOnlyInText reports whether every ability the texts (the card's
// and each face's) print is a keyword ability: each line, with its reminder
// text cut, is a list of keywords ("Flying, vigilance", "Ward {2}",
// "Protection from red", "Islandwalk", "Mountaincycling {2}") or one keyword
// followed by a dash and its cost or condition ("Ward—Pay 3 life.",
// "Escape—{3}{B}, Exile five other cards from your graveyard."). Anything
// else, an ability word's line included ("Landfall — …"), is an ability
// that is not a keyword. Empty text has no abilities at all, so it has none
// other than keywords either.
func KeywordsOnlyInText(texts ...string) bool {
	for _, t := range texts {
		for _, line := range strings.Split(t, "\n") {
			if !keywordLine(line) {
				return false
			}
		}
	}
	return true
}

// keywordLine reports whether one line of rules text is only keywords (an
// empty line, or one that was only reminder text, is).
func keywordLine(line string) bool {
	line = strings.ToLower(strings.ReplaceAll(cutReminderText(line), "’", "'"))
	line = strings.TrimSpace(line)
	if line == "" {
		return true
	}
	for _, name := range keywordAbilityNames {
		rest, ok := strings.CutPrefix(line, name)
		if !ok {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(rest), "—") {
			return true
		}
	}
	// "Partner with [name]" (CR 702.124j): the name may hold a comma.
	if strings.HasPrefix(line, "partner with ") && !strings.HasSuffix(line, ".") {
		return true
	}
	prev := ""
	for _, piece := range strings.FieldsFunc(line, func(r rune) bool { return r == ',' || r == ';' }) {
		piece = strings.TrimSpace(piece)
		if strings.HasPrefix(piece, "from ") && (strings.HasPrefix(prev, "protection") || strings.HasPrefix(prev, "hexproof")) {
			continue // "Protection from red, from white"
		}
		if !keywordPiece(piece) {
			return false
		}
		prev = piece
	}
	return true
}

// keywordPiece reports whether one comma-separated piece of a line is a
// keyword with its parameters: the keyword's name, then nothing, a space or
// a cost. A sentence ends with a period, and a keyword list never does.
func keywordPiece(p string) bool {
	if p == "" || strings.HasSuffix(p, ".") {
		return false
	}
	for _, name := range keywordAbilityNames {
		rest, ok := strings.CutPrefix(p, name)
		if ok && (rest == "" || rest[0] == ' ' || rest[0] == '{') {
			return true
		}
	}
	// Landwalk (CR 702.14c: "islandwalk", "nonbasic landwalk"), typecycling
	// (CR 702.29e: "mountaincycling", "basic landcycling") and offering (CR
	// 702.48a: "goblin offering") name their keyword in the first two words.
	words := strings.Fields(p)
	for i := 0; i < len(words) && i < 2; i++ {
		w := words[i]
		if strings.HasSuffix(w, "walk") || strings.HasSuffix(w, "cycling") || strings.HasSuffix(w, "offering") {
			return true
		}
	}
	return false
}

// cutReminderText drops every parenthesised span: reminder text, which is
// italic text with no game function (CR 207.2).
func cutReminderText(s string) string {
	var b strings.Builder
	depth := 0
	for _, r := range s {
		switch {
		case r == '(':
			depth++
		case r == ')' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// HasNonKeywordAbility reports whether the object has any ability other
// than keywords (TL;DR): CR 702.1's line between an ability listed only by
// name and one written out, read on the object as it is now.
//
//   - A layer-6 grant from another effect (GrantedAbilities) and a row
//     lent by "has all activated abilities of" (BorrowedAbilities) are
//     written-out abilities; a granted keyword rides in Abilities and is not.
//   - A land with a basic land type has the intrinsic "{T}: Add [mana
//     symbol]" (CR 305.6) unless an effect took it away.
//   - With its own abilities removed (CR 613.1f), or face down (CR 708.2a),
//     nothing else is left.
//   - Otherwise its printed text answers (Card.KeywordsOnlyText). A card
//     the importer never read (a token, a fixture) is judged by what the
//     engine runs for it: a catalog ability key means it has abilities the
//     engine does not hold as keyword tokens.
//
// A card off the battlefield has only its printed characteristics (CR
// 109.3).
func (c Card) HasNonKeywordAbility() bool {
	ch := c.effective
	if ch == nil {
		if c.FaceDown {
			return false
		}
		switch c.KeywordsOnlyText {
		case PrintedYes:
			return false
		case PrintedNo:
			return true
		}
		return catalogAbilityKeyOf(&c) != ""
	}
	if len(ch.GrantedAbilities) > 0 || len(ch.BorrowedAbilities) > 0 {
		return true
	}
	if !ch.IntrinsicLandManaRemoved && typeListHas(ch.Types, "land") {
		for _, sub := range ch.Subtypes {
			if IsBasicLandType(sub) {
				return true
			}
		}
	}
	if ch.AbilitiesRemoved || c.FaceDownIsPermanent() {
		return false
	}
	switch c.KeywordsOnlyText {
	case PrintedYes:
		return false
	case PrintedNo:
		return true
	}
	return catalogAbilityKeyOf(&c) != ""
}
