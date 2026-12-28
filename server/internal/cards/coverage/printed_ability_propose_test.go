package coverage

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"unicode"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// printed_ability_propose_test.go — the proposer behind
// scripts/printed-ability-rows.sh (S82 GAP12, #6479): for a creature face
// whose printed-ability grouping game.PrintedAbilitiesOf cannot derive,
// propose a declaration for effects/printed_ability_rows.txt from the
// face's Oracle text and the definition's rows and slots.
//
// It reads what it can: an activated row's printed label, a mana row's
// label, the events a triggered row watches against the words of each
// trigger condition, a static row's or replacement's label against each
// paragraph's words, a slot's name against the phrases that print it.
// Where two placements read equally well it keeps the rows in the order
// the card file wrote them (card files write abilities in printed
// order). What it cannot place it reports, and the declaration is
// hand-fixed: TestEveryCreatureFaceHasACompletePrintedGrouping fails on
// any face still without a complete grouping.

// proposal is one face's proposed grouping and what the proposer could
// not place.
type proposal struct {
	rows     []game.PrintedAbilityRows
	problems []string
}

// proposeParagraph is one non-keyword paragraph as the proposer reads it.
type proposeParagraph struct {
	text  string
	norm  string // lower case, reminder and quoted text cut
	class string
	cond  string // a triggered paragraph's trigger condition
}

func proposePrintedRows(d *game.CardDef, text string, full bool) proposal {
	var paras []proposeParagraph
	for _, t := range game.PrintedAbilityParagraphs(text) {
		p := proposeParagraph{text: t, norm: proposeNorm(t), class: game.PrintedParagraphClass(t)}
		p.cond = triggerCondition(p.norm)
		paras = append(paras, p)
	}
	tokens := game.PrintedAbilityKeywordTokens(text)
	pr := proposal{rows: make([]game.PrintedAbilityRows, len(paras))}
	if len(paras) == 0 {
		return pr
	}
	if d == nil {
		pr.problems = append(pr.problems, "no catalog definition for this face")
		return pr
	}
	keywordPrinted := func(kw string) bool {
		kw = strings.ToLower(kw)
		for _, t := range tokens {
			if t == kw || strings.HasPrefix(t, kw+" ") {
				return true
			}
		}
		return false
	}
	byKeyword := func(kw string) int {
		kw = strings.ToLower(kw)
		found := -1
		for j, p := range paras {
			if strings.HasPrefix(p.norm, kw) {
				if found >= 0 {
					return -1
				}
				found = j
			}
		}
		if found >= 0 {
			return found
		}
		for j, p := range paras {
			if containsWord(p.norm, kw) {
				if found >= 0 {
					return -1
				}
				found = j
			}
		}
		return found
	}

	// Activated rows: by printed label.
	for i, a := range d.Activated {
		j := matchActivated(a.Label, paras)
		if j < 0 {
			pr.problems = append(pr.problems, fmt.Sprintf("activated row %d %q matches no paragraph", i, a.Label))
			continue
		}
		pr.rows[j].Activated = append(pr.rows[j].Activated, i)
	}

	// Mana rows: the mana paragraphs, by label, else in order.
	var manaParas []int
	for j, p := range paras {
		if p.class == "mana" || (strings.Contains(p.norm, ": add ") && p.class != "triggered") {
			manaParas = append(manaParas, j)
		}
	}
	if len(d.ManaAbilities) > 0 {
		switch {
		case len(manaParas) == 1:
			pr.rows[manaParas[0]].Mana = indexesTo(len(d.ManaAbilities))
		case len(manaParas) == len(d.ManaAbilities):
			for i, j := range manaParas {
				pr.rows[j].Mana = append(pr.rows[j].Mana, i)
			}
		default:
			for i, m := range d.ManaAbilities {
				j := bestOverlap(m.Label+" "+m.Produced, paras, manaParas)
				if j < 0 {
					// A triggered mana ability ("whenever you tap a land
					// for mana, add …") or a mana line of an ability
					// word paragraph.
					j = bestOverlap(m.Label+" "+m.Produced, paras, nil)
				}
				if j < 0 {
					pr.problems = append(pr.problems, fmt.Sprintf("mana row %d %q matches no paragraph", i, m.Label))
					continue
				}
				pr.rows[j].Mana = append(pr.rows[j].Mana, i)
			}
		}
	}

	// Triggered rows: a keyword's to its keyword; the rest by the
	// events they watch, in order.
	var trigRows []int
	for i, r := range d.Triggered {
		if r.Keyword != "" {
			if keywordPrinted(r.Keyword) {
				continue
			}
			if j := byKeyword(r.Keyword); j >= 0 {
				pr.rows[j].Triggered = append(pr.rows[j].Triggered, i)
				continue
			}
			if len(tokens) > 0 {
				continue
			}
		}
		trigRows = append(trigRows, i)
	}
	// An unmarked row of a keyword the card prints as a keyword line
	// (melee, soulbond) is that keyword's, unless a paragraph's condition
	// names its event.
	if len(tokens) > 0 {
		var mine []int
		for _, i := range trigRows {
			best := -1.0
			for _, p := range paras {
				if c := triggerCompat(d.Triggered[i], p); c > best {
					best = c
				}
			}
			owned := false
			for _, tok := range tokens {
				for kw, re := range triggerKeywords {
					if re != nil && (tok == kw || strings.HasPrefix(tok, kw+" ")) && watchesMatch(d.Triggered[i].Watches, re) {
						owned = true
					}
				}
			}
			if owned && best < 1 {
				continue
			}
			mine = append(mine, i)
		}
		trigRows = mine
	}
	if len(trigRows) > 0 {
		var cands []int
		for j, p := range paras {
			if p.class == "triggered" || p.cond != "" || triggerKeywordOf(p.norm) != "" {
				cands = append(cands, j)
			}
		}
		if len(cands) == 0 {
			// A triggered ability written inside a keyword paragraph or
			// a static one ("Partner with …", "Ward—…").
			for j := range paras {
				cands = append(cands, j)
			}
		}
		score := func(row, j int) float64 { return triggerCompat(d.Triggered[row], paras[j]) }
		got, conflicts := alignRows(trigRows, cands, score, pr.rows, func(r *game.PrintedAbilityRows) bool { return len(r.Triggered) > 0 })
		for k, j := range got {
			pr.rows[j].Triggered = append(pr.rows[j].Triggered, trigRows[k])
		}
		for _, c := range conflicts {
			pr.problems = append(pr.problems, fmt.Sprintf("triggered row %d (watches %v) placed on a paragraph whose condition names another event", trigRows[c], d.Triggered[trigRows[c]].Watches))
		}
	}

	// Static rows and replacements: a keyword's to its keyword; the rest
	// to the static paragraphs by label, in order.
	type staticItem struct {
		repl  bool
		i     int
		label string
	}
	var items []staticItem
	for i, s := range d.Static {
		if len(s.Keywords) > 0 {
			owned := false
			for _, kw := range s.Keywords {
				if keywordPrinted(kw) {
					owned = true
					break
				}
				if j := byKeyword(kw); j >= 0 {
					pr.rows[j].Static = append(pr.rows[j].Static, i)
					owned = true
					break
				}
			}
			if owned {
				continue
			}
		}
		items = append(items, staticItem{i: i, label: s.Label + " " + strings.Join(s.Keywords, " ")})
	}
	for i, r := range d.Replacements {
		items = append(items, staticItem{repl: true, i: i, label: r.Label + " " + r.RowLabel})
	}
	if len(items) > 0 {
		var cands []int
		for j, p := range paras {
			if p.class == "static" {
				cands = append(cands, j)
			}
		}
		if len(cands) == 0 {
			for j := range paras {
				cands = append(cands, j)
			}
		}
		idx := make([]int, len(items))
		for k := range idx {
			idx[k] = k
		}
		score := func(k, j int) float64 {
			it := items[k]
			s := overlapScore(it.label, paras[j].norm)
			if it.repl && regexp.MustCompile(`\b(enters|instead|would|if|as)\b`).MatchString(paras[j].norm) {
				s += 0.2
			}
			return s
		}
		got, _ := alignRows(idx, cands, score, pr.rows, func(r *game.PrintedAbilityRows) bool { return len(r.Static)+len(r.Replacements) > 0 })
		for k, j := range got {
			if items[k].repl {
				pr.rows[j].Replacements = append(pr.rows[j].Replacements, items[k].i)
			} else {
				pr.rows[j].Static = append(pr.rows[j].Static, items[k].i)
			}
		}
	}

	// Slots: by the phrases that print them.
	var unplacedSlots []string
	for _, slot := range game.PrintedAbilitySlotsOf(d) {
		placed := placeSlot(d, slot, paras, pr.rows)
		if !placed {
			unplacedSlots = append(unplacedSlots, slot)
		}
	}
	// A slot no phrase names goes to the one paragraph nothing implements
	// yet, when there is exactly one.
	if len(unplacedSlots) > 0 {
		var empty []int
		for j := range pr.rows {
			if emptyRows(pr.rows[j]) {
				empty = append(empty, j)
			}
		}
		var withSlots []int
		for j := range pr.rows {
			if len(pr.rows[j].Slots) > 0 {
				withSlots = append(withSlots, j)
			}
		}
		switch {
		case len(empty) == 1:
			pr.rows[empty[0]].Slots = append(pr.rows[empty[0]].Slots, unplacedSlots...)
		case len(empty) == 0 && len(withSlots) == 1:
			// Slots that work together (a casting permission and its
			// cost) print as one paragraph.
			pr.rows[withSlots[0]].Slots = append(pr.rows[withSlots[0]].Slots, unplacedSlots...)
		case len(tokens) > 0:
			// The keyword line's own (convoke, delve, …).
		default:
			pr.problems = append(pr.problems, fmt.Sprintf("slots %v match no paragraph", unplacedSlots))
		}
	}

	// A paragraph that is a printed keyword the definition carries.
	for j := range pr.rows {
		if !emptyRows(pr.rows[j]) {
			continue
		}
		for i, kw := range d.PrintedKeywords {
			if keywordSpelledBy(strings.ToLower(kw), paras[j].norm) {
				pr.rows[j].Slots = append(pr.rows[j].Slots, fmt.Sprintf("PrintedKeywords~%d", i))
			}
		}
	}
	// A paragraph that is the payoff of another's keyword, implemented by
	// that keyword's row ("when this creature exploits a creature").
	for j := range pr.rows {
		if !emptyRows(pr.rows[j]) {
			continue
		}
		for o := range pr.rows {
			if o == j || emptyRows(pr.rows[o]) || pr.rows[o].Shared {
				continue
			}
			keyword, payoff := paras[o].norm, paras[j].norm
			if !keywordish(keyword) {
				keyword, payoff = payoff, keyword
			}
			if !keywordish(keyword) || keywordish(payoff) {
				continue
			}
			kw := strings.Trim(strings.FieldsFunc(keyword, func(r rune) bool { return r == ' ' || r == '—' })[0], ",")
			if len(kw) < 5 || !regexp.MustCompile(`\b`+regexp.QuoteMeta(kw[:5])).MatchString(payoff) {
				continue
			}
			pr.rows[j] = pr.rows[o]
			pr.rows[j].Shared = true
			break
		}
	}
	for j := range pr.rows {
		sortRows(&pr.rows[j])
		if !emptyRows(pr.rows[j]) {
			continue
		}
		switch {
		case outsideGameRE.MatchString(paras[j].norm):
			pr.rows[j].NoRows = true
		case !full:
			// The card's caveats say what it does not implement.
			pr.rows[j].NoRows = true
		default:
			pr.problems = append(pr.problems, fmt.Sprintf("paragraph %d %q has no row or slot", j, paras[j].text))
		}
	}
	return pr
}

// keywordish reports whether a paragraph is a keyword with its
// parameters ("exploit", "tribute 2", "escape—{3}{b}, exile …"), not a
// sentence.
func keywordish(norm string) bool {
	head, _, _ := strings.Cut(norm, "—")
	return len(strings.Fields(head)) <= 3 && !regexp.MustCompile(`^(when|whenever|at|this|if|as|you|other|each)\b`).MatchString(norm)
}

// keywordSpelledBy reports whether a printed keyword ("hexproof from
// artifacts") is spelled by a paragraph ("hexproof from artifacts and
// enchantments"): its first word begins the paragraph or one of its
// comma-separated parts, and every other word of it is in that part.
func keywordSpelledBy(kw, norm string) bool {
	words := strings.Fields(kw)
	if len(words) == 0 {
		return false
	}
	for _, part := range strings.Split(norm, ", ") {
		pw := strings.Fields(part)
		if len(pw) == 0 || pw[0] != words[0] {
			continue
		}
		have := map[string]bool{}
		for _, w := range pw {
			have[strings.Trim(w, ".,;")] = true
		}
		all := true
		for _, w := range words[1:] {
			if !have[w] {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

// outsideGameRE is a paragraph that works outside a game or that the
// engine reads off the printed card, never through a row: a second
// commander, deck construction, the draft, a prototype's other
// characteristics.
var outsideGameRE = regexp.MustCompile(`^(partner\b|choose a background|doctor's companion|friends forever|companion — |ready to run|draft |as you draft|reveal this card as you draft|during the draft|immediately after the draft|as long as this card is face up during the draft|instead of drafting|each player passes the last card|a deck can have|.*\bcan (also )?be your commander|.*\bas your commanders?\b|prototype \{|hidden agenda|double agenda|rulebreaker\b|remove this card from your deck before playing|before the game begins?\b|during deck ?(construction|building)|if .* is your commander, (choose|your (starting )?deck)|as long as .* is your commander, .* cards in your deck|this card has the color identity)`)

// triggerKeywords are keywords printed as a paragraph of their own whose
// ability is a triggered row, with the events that row watches.
var triggerKeywords = map[string]*regexp.Regexp{
	"ward": regexp.MustCompile(`becomes_target`), "exploit": regexp.MustCompile(`etb`), "evolve": regexp.MustCompile(`etb`),
	"fabricate": regexp.MustCompile(`etb`), "backup": regexp.MustCompile(`etb`), "squad": regexp.MustCompile(`etb`),
	"offspring": regexp.MustCompile(`etb`), "for mirrodin!": regexp.MustCompile(`etb`), "living weapon": regexp.MustCompile(`etb`),
	"champion": regexp.MustCompile(`etb|ltb`), "mentor": regexp.MustCompile(`attack`), "battle cry": regexp.MustCompile(`attack`),
	"myriad": regexp.MustCompile(`attack`), "training": regexp.MustCompile(`attack`), "dethrone": regexp.MustCompile(`attack`),
	"mobilize": regexp.MustCompile(`attack`), "firebending": regexp.MustCompile(`attack`), "melee": regexp.MustCompile(`attack`),
	"enlist": regexp.MustCompile(`attack`), "provoke": regexp.MustCompile(`attack`), "annihilator": regexp.MustCompile(`attack`),
	"bushido": regexp.MustCompile(`block`), "afflict": regexp.MustCompile(`becomes_blocked`), "flanking": regexp.MustCompile(`block`),
	"rampage": regexp.MustCompile(`becomes_blocked`), "frenzy": regexp.MustCompile(`becomes_blocked|attack`),
	"soulshift": regexp.MustCompile(`ltb`), "undying": regexp.MustCompile(`ltb`), "persist": regexp.MustCompile(`ltb`),
	"modular": regexp.MustCompile(`ltb`), "haunt": regexp.MustCompile(`ltb`), "renown": regexp.MustCompile(`deal_damage`),
	"poisonous": regexp.MustCompile(`deal_damage`), "ingest": regexp.MustCompile(`deal_damage`), "toxic": regexp.MustCompile(`deal_damage`),
	"extort": regexp.MustCompile(`cast`), "cascade": regexp.MustCompile(`cast`), "casualty": regexp.MustCompile(`cast`),
	"storm": regexp.MustCompile(`cast`), "echo": regexp.MustCompile(`begin_upkeep`), "cumulative upkeep": regexp.MustCompile(`begin_upkeep`),
	"vanishing": regexp.MustCompile(`begin_upkeep|counter_placed`), "fading": regexp.MustCompile(`begin_upkeep|counter_placed`), "exalted": regexp.MustCompile(`attack`),
	"madness": regexp.MustCompile(`discard_card|zone_move`), "suspend": regexp.MustCompile(`begin_upkeep|counter_placed|cast`),
	"impending": regexp.MustCompile(`begin_end_step|step_began|counter_placed`), "soulbond": regexp.MustCompile(`etb`),
	"undaunted": nil, "bloodrush": nil, "rebound": regexp.MustCompile(`begin_upkeep`), "dredge": nil,
	"gift": regexp.MustCompile(`etb`), "increment": regexp.MustCompile(`cast`), "job select": regexp.MustCompile(`etb`),
	"partner with": regexp.MustCompile(`etb`), "devour": regexp.MustCompile(`etb`), "tribute": regexp.MustCompile(`etb`),
	"sunburst": regexp.MustCompile(`etb`), "bloodthirst": regexp.MustCompile(`etb`), "graft": regexp.MustCompile(`etb`),
	"hideaway": regexp.MustCompile(`etb`), "afterlife": regexp.MustCompile(`ltb`), "decayed": regexp.MustCompile(`attack`),
	"skulk": nil, "prowess": regexp.MustCompile(`cast`), "outlast": nil, "visit": regexp.MustCompile(`roll_to_visit`),
	"embalm": nil, "eternalize": nil, "disguise": nil, "morph": nil, "megamorph": nil,
}

// grantsWardRE is a static paragraph granting ward, which the catalog
// implements as a ward trigger watching the permanents it grants it to
// ("other creatures you control have ward {2}"; quoted text is cut, so
// `have ""` is "have \"Ward—…\"").
var grantsWardRE = regexp.MustCompile(`\bha(ve|s) (ward\b|"")`)

// watchesMatch reports whether a row watches an event re names.
func watchesMatch(watches []game.EventKind, re *regexp.Regexp) bool {
	for _, w := range watches {
		if re.MatchString(string(w)) {
			return true
		}
	}
	return false
}

// triggerKeywordOf is the trigger keyword a paragraph begins with, ""
// when it begins with none (or with one whose ability is no trigger).
func triggerKeywordOf(norm string) string {
	if grantsWardRE.MatchString(norm) {
		return "ward"
	}
	if strings.HasSuffix(norm, ".") {
		return ""
	}
	for _, part := range strings.Split(norm, ", ") {
		best := ""
		for kw, re := range triggerKeywords {
			if re == nil || len(kw) <= len(best) {
				continue
			}
			if part == kw || strings.HasPrefix(part, kw+" ") || strings.HasPrefix(part, kw+"—") {
				best = kw
			}
		}
		if best != "" {
			return best
		}
	}
	return ""
}

// placeSlot gives a slot to the paragraph that prints it; a slice slot
// whose elements match as many paragraphs is shared out element by
// element. False when no paragraph prints it.
func placeSlot(d *game.CardDef, slot string, paras []proposeParagraph, rows []game.PrintedAbilityRows) bool {
	re := slotPhrase(slot)
	var cands []int
	for j, p := range paras {
		if re.MatchString(p.norm) {
			cands = append(cands, j)
		}
	}
	if len(cands) == 0 {
		return false
	}
	if len(cands) == 1 {
		rows[cands[0]].Slots = append(rows[cands[0]].Slots, slot)
		return true
	}
	f := reflect.ValueOf(d).Elem().FieldByName(slot)
	if f.Kind() == reflect.Slice && f.Len() == len(cands) {
		for k, j := range cands {
			rows[j].Slots = append(rows[j].Slots, fmt.Sprintf("%s~%d", slot, k))
		}
		return true
	}
	// Prefer a paragraph nothing else implements.
	for _, j := range cands {
		if emptyRows(rows[j]) {
			rows[j].Slots = append(rows[j].Slots, slot)
			return true
		}
	}
	rows[cands[0]].Slots = append(rows[cands[0]].Slots, slot)
	return true
}

// slotPhrases are the words that print a slot's ability, on lower-cased
// text with reminder and quoted text cut. A slot not listed is matched
// by the words of its name.
var slotPhrases = map[string]string{
	"BlockRules":                 `\bblock`,
	"AlternativeCosts":           `^(morph|megamorph|disguise|evoke|dash|bestow|emerge|prowl|surge|spectacle|blitz|madness|escape|plot|prototype|foretell|overload|freerunning|sneak|warp|impending|cleave|ninjutsu|awaken|mobilize|harmonize|miracle|embalm|eternalize|encore|unearth|disturb|flashback|jump-start|retrace|aftermath|transmute|suspend|mayhem|craft|web-slinging|disturb|mayhem)\b|rather than pay|without paying|\bmay cast this card from\b`,
	"GrantedAlternativeCosts":    `rather than pay|without paying|\bmay cast\b`,
	"OptionalCosts":              `^(kicker|multikicker|buyback|squad|offspring|bargain|replicate|casualty|gift|entwine|conspire|tiered|strive|escalate)\b|additional cost`,
	"GrantedOptionalCosts":       `kicker|additional cost`,
	"CostModifiers":              `costs? .*\b(less|more)\b`,
	"SelfCostModifiers":          `(this spell|it) costs|^(affinity|convoke|improvise|undaunted|assist)\b|costs? .*\bless\b`,
	"EntersWithCountersFromCast": `enters with|counters? on it`,
	"AsEnters":                   `\bas .*\benters\b`,
	"EntryForms":                 `\bas .*\benters\b`,
	"AsTransformsInto":           `\bas .*\btransforms\b`,
	"CastPermissions":            `\bmay (cast|play)\b`,
	"GatedCastPermissions":       `\bmay (cast|play)\b`,
	"CastableZones":              `\bcast (this card|this spell|it|.*) from\b|from your graveyard|^(disturb|mayhem|flashback|escape|unearth|retrace|embalm|eternalize|encore|scavenge|aftermath|jump-start)\b`,
	"CastableZonesIf":            `\bcast (this card|this spell|it|.*) from\b|from your graveyard|^(disturb|mayhem|flashback|escape|unearth|retrace|embalm|eternalize|encore|scavenge|aftermath|jump-start)\b`,
	"CantBeCountered":            `can't be countered`,
	"SpellsCantBeCountered":      `can't be countered`,
	"LibraryTopVisible":          `top card of your library`,
	"AdditionalCost":             `additional cost`,
	"CastRestrictions":           `\bcast\b`,
	"CastCondition":              `\bcast\b`,
	"UntapStepRestrictions":      `\buntap`,
	"UntapOptOuts":               `\buntap`,
	"UntapStep":                  `\buntap`,
	"CastTimings":                `as though it had flash|any time you could cast|\bflash\b`,
	"FlashIf":                    `as though it had flash|\bflash\b`,
	"TriggerDoublers":            `additional time`,
	"TriggerSuppressors":         `(don't|doesn't) cause abilities to trigger`,
	"ExertOnAttack":              `\bexert`,
	"HandSize":                   `hand size`,
	"AttackLimits":               `\battack`,
	"AttackTaxes":                `\battack`,
	"BlockTaxes":                 `\bblock`,
	"ManaTriggers":               `\badd\b`,
	"AdditionalLandPlays":        `additional land`,
	"Delve":                      `^delve\b`,
	"CantGainLife":               `can't gain life`,
	"TargetingRestrictions":      `\btarget`,
	"ActivationRestrictions":     `\bactivat`,
	"OpeningHand":                `opening hand`,
	"ManaPool":                   `mana pool|\bempt|lose unspent`,
	"GrantedTapCosts":            `\btap\b|\bconvoke\b`,
	"TapCost":                    `\btap\b|^(convoke|improvise|waterbend)\b`,
	"LegendRuleExemptions":       `legend rule`,
	"DiceModifiers":              `\broll`,
	"HasIntensity":               `intensity`,
	"StartingIntensity":          `intensity`,
	"AnyColorSpend":              `as though it were mana of any`,
	"DiscardByOpponent":          `\bdiscard`,
	"GameEndGates":               `lose the game|win the game`,
	"DamageCantBePrevented":      `can't be prevented`,
	"ExtraVote":                  `\bvot`,
	"CastAs":                     `\bcast\b.*\bas\b`,
	"DrawLimits":                 `\bdraw`,
	"SplitSecondGrants":          `split second`,
	"ChoosesCommanderColor":      `\bcolou?r\b`,
	"SpecialActions":             `\bspecial action|^(foretell|plot|suspend|craft|exhaust|forecast)\b|any time you could cast|\bturn .* face up\b|\bexile .* from your hand\b`,
	"ReturnedAura":               `\baura\b`,
	"AugmentTrigger":             `^augment\b|\bwhenever\b`,
	"PlayerKeywords":             `\byou have\b|\bplayers? have\b`,
	"Pregame":                    `\bbegin(ning of)? the game\b|opening hand|\bstart(ing)? the game\b`,
	"DraftPregameExile":          `\bdraft`,
	"SpecialActionGrants":        `\bspecial action\b|\bmay\b`,
}

var slotPhraseCache = map[string]*regexp.Regexp{}

// slotPhrase is the slot's phrase as a regexp: slotPhrases', else the
// words of its name.
func slotPhrase(slot string) *regexp.Regexp {
	if re, ok := slotPhraseCache[slot]; ok {
		return re
	}
	p, ok := slotPhrases[slot]
	if !ok {
		var words []string
		for _, w := range splitCamel(slot) {
			if len(w) > 3 {
				words = append(words, regexp.QuoteMeta(strings.ToLower(strings.TrimSuffix(w, "s"))))
			}
		}
		if len(words) == 0 {
			p = `^\b$`
		} else {
			p = `\b(` + strings.Join(words, "|") + `)`
		}
	}
	re := regexp.MustCompile(p)
	slotPhraseCache[slot] = re
	return re
}

func splitCamel(s string) []string {
	var out []string
	start := 0
	for i, r := range s {
		if i > 0 && unicode.IsUpper(r) {
			out = append(out, s[start:i])
			start = i
		}
	}
	return append(out, s[start:])
}

// matchActivated is the paragraph an activated row's label names: the
// paragraph's text or a part of it, else its cost, else its leading
// keyword, else the paragraph sharing most of its words. -1 for none.
func matchActivated(label string, paras []proposeParagraph) int {
	l := proposeNorm(label)
	if l == "" {
		return -1
	}
	lcost, _ := costOf(l)
	readings := []func(p proposeParagraph) bool{
		func(p proposeParagraph) bool {
			if p.norm == l {
				return true
			}
			if _, body, ok := strings.Cut(p.norm, " — "); ok && body == l {
				return true
			}
			for _, part := range strings.FieldsFunc(p.norm, func(r rune) bool { return r == ',' || r == ';' }) {
				if strings.TrimSpace(part) == l {
					return true
				}
			}
			return false
		},
		func(p proposeParagraph) bool {
			c, ok := costOf(p.norm)
			return ok && lcost != "" && c == lcost
		},
		func(p proposeParagraph) bool {
			first := strings.Fields(l)[0]
			return lcost == "" && !strings.ContainsAny(first, "{:") && (strings.HasPrefix(p.norm, first) || strings.Contains(p.norm, " "+first))
		},
	}
	for _, reads := range readings {
		found, n := -1, 0
		for j, p := range paras {
			if reads(p) {
				if found < 0 {
					found = j
				}
				n++
			}
		}
		if n == 1 {
			return found
		}
		if n > 1 {
			// Several read alike: the one sharing most words.
			var cands []int
			for j, p := range paras {
				if reads(p) {
					cands = append(cands, j)
				}
			}
			return bestOverlap(label, paras, cands)
		}
	}
	return bestOverlap(label, paras, nil)
}

// costOf is "cost" of "cost: effect" after any ability word.
func costOf(norm string) (string, bool) {
	body := norm
	if w, rest, ok := strings.Cut(norm, " — "); ok && !strings.ContainsAny(w, "{:.\"") {
		body = rest
	}
	c, _, ok := strings.Cut(body, ": ")
	if !ok || strings.ContainsAny(c, "\".") {
		return "", false
	}
	return strings.TrimSpace(c), true
}

// bestOverlap is the paragraph (of cands, or of all when nil) sharing
// the most of the label's words; -1 when none shares a third.
func bestOverlap(label string, paras []proposeParagraph, cands []int) int {
	if cands == nil {
		for j := range paras {
			cands = append(cands, j)
		}
	}
	best, bestScore := -1, 0.33
	for _, j := range cands {
		if s := overlapScore(label, paras[j].norm); s > bestScore {
			best, bestScore = j, s
		}
	}
	return best
}

var wordRE = regexp.MustCompile(`[a-z0-9{}/+\-']+`)

// overlapScore is the share of the label's words found in the text.
func overlapScore(label, norm string) float64 {
	words := wordRE.FindAllString(proposeNorm(label), -1)
	if len(words) == 0 {
		return 0
	}
	have := map[string]bool{}
	for _, w := range wordRE.FindAllString(norm, -1) {
		have[w] = true
	}
	n := 0
	for _, w := range words {
		if have[w] {
			n++
		}
	}
	return float64(n) / float64(len(words))
}

// alignRows places rows (in card-file order) on candidate paragraphs,
// keeping the order (row k+1 never on an earlier paragraph than row k)
// and preferring, in this order: no conflicting placement, a paragraph
// for every candidate that has none of this kind yet, the higher score.
// It returns each row's paragraph and the rows placed on a conflict.
func alignRows(rows, cands []int, score func(row, j int) float64, current []game.PrintedAbilityRows, has func(*game.PrintedAbilityRows) bool) ([]int, []int) {
	n, m := len(rows), len(cands)
	// Paragraphs that still want one of these rows.
	want := make([]bool, m)
	for c, j := range cands {
		want[c] = !has(&current[j]) && emptyRows(current[j])
	}
	const neg = -1e9
	// f[k][c]: best value with row k on candidate c.
	f := make([][]float64, n)
	from := make([][]int, n)
	val := func(k, c int, newPara bool) float64 {
		s := score(rows[k], cands[c])
		v := s * 100
		if s < 0 {
			v -= 1000
		}
		if newPara && want[c] {
			v += 60
		}
		return v
	}
	for k := range f {
		f[k] = make([]float64, m)
		from[k] = make([]int, m)
		for c := range f[k] {
			f[k][c] = neg
			if k == 0 {
				f[k][c] = val(0, c, true)
				continue
			}
			for pc := 0; pc <= c; pc++ {
				if f[k-1][pc] == neg {
					continue
				}
				v := f[k-1][pc] + val(k, c, pc != c)
				if v > f[k][c] {
					f[k][c], from[k][c] = v, pc
				}
			}
		}
	}
	bestC := 0
	for c := range f[n-1] {
		if f[n-1][c] > f[n-1][bestC] {
			bestC = c
		}
	}
	got := make([]int, n)
	var conflicts []int
	for k, c := n-1, bestC; k >= 0; k-- {
		got[k] = cands[c]
		if score(rows[k], cands[c]) < 0 {
			conflicts = append(conflicts, k)
		}
		c = from[k][c]
	}
	// The card file may have written these rows out of printed order:
	// place each on its best paragraph, a paragraph still wanting one
	// first, and keep that when it reads clearly better.
	free := make([]int, n)
	var freeConflicts []int
	taken := make([]bool, m)
	freeV := 0.0
	for k := range rows {
		best, bestV := 0, neg
		for c := range cands {
			v := val(k, c, !taken[c])
			if v > bestV {
				best, bestV = c, v
			}
		}
		free[k] = cands[best]
		taken[best] = true
		freeV += bestV
		if score(rows[k], cands[best]) < 0 {
			freeConflicts = append(freeConflicts, k)
		}
	}
	if len(freeConflicts) < len(conflicts) || (len(freeConflicts) == len(conflicts) && freeV > f[n-1][bestC]+20) {
		return free, freeConflicts
	}
	return got, conflicts
}

// eventPhrases are the words of a trigger condition that name a watched
// event.
var eventPhrases = map[game.EventKind]*regexp.Regexp{
	"etb":                  regexp.MustCompile(`\benters?\b|\bturned face up\b`),
	"attack":               regexp.MustCompile(`\battack`),
	"ltb":                  regexp.MustCompile(`\bdies\b|\bdie\b|leaves the battlefield|put into (a|your|an opponent's|their) graveyard from the battlefield`),
	"cast":                 regexp.MustCompile(`\bcasts?\b`),
	"deal_damage":          regexp.MustCompile(`\bdeals?\b.*\bdamage|\bdealt damage`),
	"begin_upkeep":         regexp.MustCompile(`\bupkeep\b`),
	"becomes_target":       regexp.MustCompile(`becomes the target`),
	"begin_end_step":       regexp.MustCompile(`\bend step\b`),
	"step_began":           regexp.MustCompile(`\bbeginning of\b`),
	"turned_face_up":       regexp.MustCompile(`turned face up`),
	"discard_card":         regexp.MustCompile(`\bdiscards?\b`),
	"counter_placed":       regexp.MustCompile(`\bcounters?\b`),
	"block":                regexp.MustCompile(`\bblocks?\b`),
	"draw_card":            regexp.MustCompile(`\bdraws?\b`),
	"zone_move":            regexp.MustCompile(`graveyard|\bexiled?\b|\breturn|\bput into|leaves|\bdies\b|\bmilled\b|\bhand\b|\blibrary\b`),
	"becomes_blocked":      regexp.MustCompile(`becomes blocked`),
	"sacrifice":            regexp.MustCompile(`\bsacrific`),
	"change_life":          regexp.MustCompile(`\blife\b`),
	"mill":                 regexp.MustCompile(`\bmill|graveyard from (your|a|their) library`),
	"mutate":               regexp.MustCompile(`\bmutates?\b`),
	"exert":                regexp.MustCompile(`\bexert`),
	"begin_precombat_main": regexp.MustCompile(`main phase`),
	"specialize":           regexp.MustCompile(`speciali`),
	"counter_spell":        regexp.MustCompile(`\bcounter`),
	"transform":            regexp.MustCompile(`transform`),
	"tap_card":             regexp.MustCompile(`\btap|\btapped\b`),
	"untap_card":           regexp.MustCompile(`\buntap`),
	"saga_chapter":         regexp.MustCompile(`.`),
}

// triggerCondition is a triggered paragraph's condition: from When,
// Whenever or At to the first comma.
var triggerStartRE = regexp.MustCompile(`(^|— |\. )(when|whenever|at)\b`)

func triggerCondition(norm string) string {
	loc := triggerStartRE.FindStringIndex(norm)
	if loc == nil {
		return ""
	}
	rest := norm[loc[0]:]
	if c, _, ok := strings.Cut(rest, ", "); ok {
		return c
	}
	return rest
}

// triggerCompat scores a triggered row against a paragraph: positive
// when the condition names an event the row watches, negative when it
// names only events the row does not watch, 0 when it cannot tell.
func triggerCompat(row game.TriggeredAbility, p proposeParagraph) float64 {
	watches := row.Watches
	if row.Chapter > 0 && isChapterPara(p.text) {
		for _, n := range chapterNumbers(p.text) {
			if n == row.Chapter {
				return 2
			}
		}
		return -1
	}
	if kw := triggerKeywordOf(p.norm); kw != "" && p.cond == "" {
		for _, w := range watches {
			if triggerKeywords[kw].MatchString(string(w)) {
				return 1
			}
		}
		return -1
	}
	cond := p.cond
	if cond == "" {
		if isChapterPara(p.text) {
			for _, w := range watches {
				if w == "saga_chapter" {
					return 1
				}
			}
			return -1
		}
		return 0
	}
	for _, w := range watches {
		re, known := eventPhrases[w]
		if known && w != "saga_chapter" && re.MatchString(cond) {
			return 1
		}
		if !known && strings.Contains(cond, strings.Split(string(w), "_")[0]) {
			return 0.5
		}
	}
	for w, re := range eventPhrases {
		if w == "saga_chapter" || w == "zone_move" || w == "step_began" || w == "counter_placed" || w == "change_life" || w == "tap_card" {
			continue
		}
		if re.MatchString(cond) {
			for _, mine := range watches {
				if _, known := eventPhrases[mine]; !known {
					return 0
				}
			}
			return -1
		}
	}
	return 0
}

var chapterRE = regexp.MustCompile(`^[IVX]+(, [IVX]+)* —`)

func isChapterPara(text string) bool { return chapterRE.MatchString(text) }

// chapterNumbers are the chapter numbers a chapter paragraph prints.
func chapterNumbers(text string) []int {
	head, _, _ := strings.Cut(text, " —")
	var out []int
	for _, r := range strings.Split(head, ",") {
		out = append(out, romanValue(strings.TrimSpace(r)))
	}
	return out
}

func romanValue(s string) int {
	vals := map[byte]int{'I': 1, 'V': 5, 'X': 10}
	n := 0
	for i := 0; i < len(s); i++ {
		v := vals[s[i]]
		if i+1 < len(s) && vals[s[i+1]] > v {
			n -= v
		} else {
			n += v
		}
	}
	return n
}

// proposeNorm is text as the proposer compares it: lower case, reminder
// and quoted text cut, curly apostrophes straightened, a final period
// dropped.
func proposeNorm(s string) string {
	s = strings.ReplaceAll(s, "’", "'")
	s = reminderRE.ReplaceAllString(s, "")
	s = quotedRE.ReplaceAllString(s, `""`)
	s = strings.ToLower(strings.Join(strings.Fields(s), " "))
	return strings.TrimSuffix(s, ".")
}

var (
	reminderRE = regexp.MustCompile(`\([^()]*\)`)
	quotedRE   = regexp.MustCompile(`"[^"]*"|\x{201c}[^\x{201d}]*\x{201d}`)
)

func containsWord(text, w string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(w) + `\b`).MatchString(text)
}

func indexesTo(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

func emptyRows(r game.PrintedAbilityRows) bool {
	return len(r.Triggered)+len(r.Activated)+len(r.Mana)+len(r.Static)+len(r.Replacements)+len(r.Slots) == 0
}

// sortRows keeps each kind's indexes ascending, as a reader expects.
func sortRows(r *game.PrintedAbilityRows) {
	for _, s := range [][]int{r.Triggered, r.Activated, r.Mana, r.Static, r.Replacements} {
		for i := 1; i < len(s); i++ {
			for k := i; k > 0 && s[k] < s[k-1]; k-- {
				s[k], s[k-1] = s[k-1], s[k]
			}
		}
	}
}
