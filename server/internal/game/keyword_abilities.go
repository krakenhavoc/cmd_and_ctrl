package game

import (
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/google/uuid"
)

// keyword_abilities.go — keyword abilities as units that can be listed and
// lent (S82 GAP12, #6479; ADR 0155's 2026-12-10 amendment). Two cards drive
// it: Brigid, Who's Seen Some Stuff ("A creature with thoughtweft has all
// printed keyword abilities of other creatures you control with
// thoughtweft") and Some Disassembly Required ("Distribute the sacrificed
// creature's keyword abilities among any number of other target
// creatures").
//
// # Three shapes of one keyword ability
//
// The engine holds a keyword ability (CR 702) in one of three ways:
//
//   - as a TOKEN on the ability list ("flying", "protection from red",
//     "toxic 2"): the engine reads the token itself;
//   - as catalog ROWS (ward is a triggered row, equip and crew activated
//     rows, bloodthirst a replacement): each such row carries a MARK, the
//     keyword's CR 702 name (RowKeyword). A constructor stamps it, or it is
//     read off the row's printed text, which for a keyword ability starts
//     with the keyword's name and then its cost or number ("Ward {2}",
//     "Crew 3", "Equip—Pay 3 life");
//   - as NOTHING the battlefield reads: kicker, flashback, convoke and the
//     rest work while the card is cast or in another zone (CR 113.6), so a
//     permanent that has one has nothing for it to do. Its name is still
//     the object's: read off its oracle text through the card database
//     (CardOracleFacts), the way KeywordAndAbilityWordNames reads it.
//
// TestEveryPrintedKeywordAbilityIsATokenOrAMarkedRow (cards/coverage)
// holds the catalog to this against Scryfall's keyword lists: every
// keyword ability a catalogued card prints that works on the battlefield
// is a token or has a marked row.
//
// # Lending one
//
// A keyword ability moves as a KeywordAbility: its tokens, and one
// granted-ability PART naming the rows (KeywordPartKey(name, lender)),
// which the catalog answers with a definition holding exactly the
// lender's rows marked with that name (KeywordRowsDef). Granted in layer 6
// (Characteristic.GrantAbility, or ModGrantAbilities for a resolved
// effect), the part composes into the recipient's ability key like any
// grant, so every reader — the trigger harvest, the activation and mana
// paths, granted statics, replacements — sees the rows as the
// recipient's, with the recipient as their source (CR 201.5b). A keyword
// with no rows is a part whose definition has no rows: the recipient has
// the keyword (its granted-abilities line says so, and
// KeywordAndAbilityWordNames counts it) and nothing on the battlefield
// for it to do, exactly as the lender had. Nothing is stored and no func
// is reached from Game: the part is a string, so the closure census does
// not move.

// KeywordPartPrefix marks a granted-ability part as "the keyword ability
// <name> of the catalog entry <lender>". It carries GrantKeyPrefix, so
// GrantKey leaves it alone.
const KeywordPartPrefix = GrantKeyPrefix + "keyword:"

// keywordPartLenderSep separates the keyword's name from the lender's
// key in a part. No CR 702 name contains it, and the lender is a catalog
// key (an oracle ID, a face key, a token key or a grant bundle's key),
// none of which does either.
const keywordPartLenderSep = "@"

// KeywordPartKey is the part for the keyword ability `name` (a CR 702
// name, lower case) as the rows of the catalog entry `lender` mark it. An
// empty lender is the keyword with no rows. Empty for an empty name.
func KeywordPartKey(name, lender string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return ""
	}
	return KeywordPartPrefix + name + keywordPartLenderSep + BaseCatalogKey(lender)
}

// KeywordPartLender splits a KeywordPartKey part into the keyword's name
// and the lender's key; false for any other key.
func KeywordPartLender(part string) (name, lender string, ok bool) {
	rest, found := strings.CutPrefix(part, KeywordPartPrefix)
	if !found {
		return "", "", false
	}
	name, lender, found = strings.Cut(rest, keywordPartLenderSep)
	if !found || name == "" {
		return "", "", false
	}
	return name, lender, true
}

// KeywordRowsDef is the definition a KeywordPartKey part resolves to: the
// lender's activated, mana, triggered, static and replacement rows
// and cost modifiers marked
// `name`, and nothing else, with `text` as the line a player reads. A nil
// lender, or one with no such row, is the keyword with no rows: a
// definition with only the text. The triggered rows keep the lender's
// catalog stamp, so a trigger harvested off the recipient is keyed under
// the lender's own row (as a TriggersOfKey part's is) and restores with no
// lender and no new effect key; the result is NOT passed to
// IdentifyCatalogRows.
func KeywordRowsDef(lender *CardDef, name, text string) *CardDef {
	d := &CardDef{GrantText: text}
	if lender == nil {
		return d
	}
	for i := range lender.Activated {
		if ActivatedRowKeyword(&lender.Activated[i]) == name {
			d.Activated = append(d.Activated, lender.Activated[i])
		}
	}
	for i := range lender.ManaAbilities {
		if lender.ManaAbilities[i].Keyword == name {
			d.ManaAbilities = append(d.ManaAbilities, lender.ManaAbilities[i])
		}
	}
	for i := range lender.CostModifiers {
		if lender.CostModifiers[i].Keyword == name {
			d.CostModifiers = append(d.CostModifiers, lender.CostModifiers[i])
		}
	}
	for i := range lender.Triggered {
		if TriggeredRowKeyword(&lender.Triggered[i]) == name {
			d.Triggered = append(d.Triggered, lender.Triggered[i])
		}
	}
	for i := range lender.Static {
		// A static a layer-6 grant cannot give (ADR 0093 Decision 10)
		// is left out: as a grant it would not apply.
		if StaticRowKeyword(&lender.Static[i]) == name && GrantedStaticProblem(lender.Static[i]) == "" {
			d.Static = append(d.Static, lender.Static[i])
		}
	}
	// A granted part's replacements are the recipient's own as
	// GrantedReplacements (copy_grants.go): the recipient is their
	// source, so "this permanent enters with" is the recipient entering.
	for i := range lender.Replacements {
		if ReplacementRowKeyword(&lender.Replacements[i]) == name {
			d.GrantedReplacements = append(d.GrantedReplacements, lender.Replacements[i])
		}
	}
	for i := range lender.GrantedReplacements {
		if ReplacementRowKeyword(&lender.GrantedReplacements[i]) == name {
			d.GrantedReplacements = append(d.GrantedReplacements, lender.GrantedReplacements[i])
		}
	}
	d.EquipCostAlternatives = costAlternativesMarked(lender.EquipCostAlternatives, name)
	d.CyclingCostAlternatives = costAlternativesMarked(lender.CyclingCostAlternatives, name)
	d.UnearthCostAlternatives = costAlternativesMarked(lender.UnearthCostAlternatives, name)
	return d
}

// keywordNameSet is keywordAbilityNames as a set, built once.
var keywordNameSet = func() map[string]bool {
	m := make(map[string]bool, len(keywordAbilityNames))
	for _, n := range keywordAbilityNames {
		m[n] = true
	}
	return m
}()

// IsKeywordAbilityName reports whether `name` (any case) is the name of a
// keyword ability (CR 702), as opposed to a keyword action (CR 701) or an
// ability word (CR 207.2c), which Scryfall's keyword lists also carry.
// The engine's own keyword tokens (an Un card's nimble or thoughtweft)
// count too.
func IsKeywordAbilityName(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if keywordNameSet[n] || canonicalKeywords[n] {
		return true
	}
	// Landwalk and typecycling are read by suffix, as keywordPiece does.
	if strings.HasSuffix(n, " walk") {
		return false
	}
	return strings.HasSuffix(n, "walk") || (strings.HasSuffix(n, "cycling") && !strings.Contains(n, " "))
}

// keywordWordFollowed lists the keywords whose name is followed by a word
// rather than a cost or a number: "Equip Knight {1}", "Champion a
// Faerie", "Affinity for artifacts", "Enchant creature", "Splice onto
// Arcane", "Fortify {3}" (by analogy with equip).
var keywordWordFollowed = map[string]bool{
	"equip": true, "fortify": true, "champion": true, "affinity": true,
	"enchant": true, "splice": true, "protection": true, "hexproof from": true,
	"partner with": true, "offering": true, "bands with other": true,
}

// KeywordOfText is the keyword ability a printed ability text is, read off
// its start: the longest CR 702 name it begins with, followed by the end
// of the text, a cost, a number, a dash, reminder text or the next
// keyword ("Ward {2}", "Crew 3", "Equip—Pay 3 life.", "Exhaust — {2}: …",
// "Bushido 1 (When this …)", "Living weapon"). Empty for every other text
// ("{T}: Add {G}.", "Flying creatures you control get +1/+1.").
func KeywordOfText(text string) string {
	t := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(text, "’", "'")))
	best := ""
	for _, name := range keywordAbilityNames {
		if len(name) <= len(best) {
			continue
		}
		rest, ok := strings.CutPrefix(t, name)
		if !ok {
			continue
		}
		if keywordTextFollows(rest, keywordWordFollowed[name]) {
			best = name
		}
	}
	if best == "totem armor" {
		return "umbra armor"
	}
	if best == "megamorph" {
		return "morph"
	}
	return best
}

// keywordTextFollows reports whether `rest`, the text after a keyword's
// name, is what a keyword ability's text continues with.
func keywordTextFollows(rest string, wordOK bool) bool {
	if rest == "" {
		return true
	}
	switch {
	case strings.HasPrefix(rest, "—"), strings.HasPrefix(rest, " —"), strings.HasPrefix(rest, "-"),
		strings.HasPrefix(rest, " {"), strings.HasPrefix(rest, "{"), strings.HasPrefix(rest, " ("),
		strings.HasPrefix(rest, ","), strings.HasPrefix(rest, "."), strings.HasPrefix(rest, ":"),
		strings.HasPrefix(rest, " x"), strings.HasPrefix(rest, " n "):
		return true
	}
	if rest[0] != ' ' || len(rest) < 2 {
		return false
	}
	r := rune(rest[1])
	if unicode.IsDigit(r) {
		return true
	}
	return wordOK && unicode.IsLetter(r)
}

// ActivatedRowKeyword is the keyword ability an activated row is part of:
// its constructor's mark, else the keyword its flags name, else the one
// its printed text starts with. Empty for a row that is no keyword's.
func ActivatedRowKeyword(a *ActivatedAbilityShape) string {
	switch {
	case a.Keyword != "":
		return a.Keyword
	case a.Equip:
		return "equip"
	case a.Reconfigure:
		return "reconfigure"
	case a.Ninjutsu:
		return "ninjutsu"
	case a.Unearth:
		return "unearth"
	case a.Cycling:
		return "cycling"
	case a.Exhaust:
		return "exhaust"
	case a.Boast:
		return "boast"
	case a.PowerUp:
		return "power-up"
	}
	return KeywordOfText(a.Label)
}

// TriggeredRowKeyword is the keyword ability a triggered row is part of:
// its constructor's mark, else the keyword its stack label (Key, "<card> —
// ward {2}" or "Fading — remove a fade counter …") starts with. Empty for
// a row that is no keyword's.
func TriggeredRowKeyword(t *TriggeredAbility) string {
	if t.Keyword == "" && t.KeywordRow != "" {
		return t.KeywordRow
	}
	return labelledRowKeyword(t.Keyword, t.Key)
}

// costAlternativesMarked keeps the clauses whose label names `name`.
func costAlternativesMarked(in []EquipCostAlternative, name string) []EquipCostAlternative {
	var out []EquipCostAlternative
	for _, a := range in {
		if labelledRowKeyword("", a.Label) == name {
			out = append(out, a)
		}
	}
	return out
}

// labelledRowKeyword is the keyword a row's mark or one of its labels
// names: the mark, else the keyword the first label that has one starts
// with, either whole or after its "<card> — " prefix.
func labelledRowKeyword(mark string, labels ...string) string {
	if mark != "" {
		return strings.ToLower(mark)
	}
	for _, l := range labels {
		if l == "" {
			continue
		}
		if k := KeywordOfText(l); k != "" {
			return k
		}
		if _, after, ok := strings.Cut(l, " — "); ok {
			if k := KeywordOfText(after); k != "" {
				return k
			}
		}
	}
	return ""
}

// StaticRowKeyword is the keyword ability a static row is part of: its
// constructor's mark, else the keyword its label starts with.
func StaticRowKeyword(s *StaticAbility) string { return labelledRowKeyword(s.Keyword, s.Label) }

// ReplacementRowKeyword is the keyword ability a replacement row is part
// of: its constructor's mark, else the keyword its row label ("Bloodthirst
// 2: enters with …") or its stack label ("<card> — devour 2: …") starts
// with.
func ReplacementRowKeyword(r *ReplacementEffect) string {
	return labelledRowKeyword(r.Keyword, r.RowLabel, r.Label)
}

// RowKeywordsOf lists the different keyword abilities a definition's rows
// mark, in the order the rows first name them (activated, mana, cost
// modifier, triggered, static, replacement). Nil for a nil definition.
func RowKeywordsOf(d *CardDef) []string {
	if d == nil {
		return nil
	}
	var out []string
	add := func(k string) {
		if k != "" && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	for i := range d.Activated {
		add(ActivatedRowKeyword(&d.Activated[i]))
	}
	for i := range d.ManaAbilities {
		add(d.ManaAbilities[i].Keyword)
	}
	for i := range d.CostModifiers {
		add(d.CostModifiers[i].Keyword)
	}
	for i := range d.Triggered {
		add(TriggeredRowKeyword(&d.Triggered[i]))
	}
	for i := range d.Static {
		add(StaticRowKeyword(&d.Static[i]))
	}
	for i := range d.Replacements {
		add(ReplacementRowKeyword(&d.Replacements[i]))
	}
	for i := range d.GrantedReplacements {
		add(ReplacementRowKeyword(&d.GrantedReplacements[i]))
	}
	for _, list := range [][]EquipCostAlternative{d.EquipCostAlternatives, d.CyclingCostAlternatives, d.UnearthCostAlternatives} {
		for _, a := range list {
			add(labelledRowKeyword("", a.Label))
		}
	}
	return out
}

// KeywordAbility is one keyword ability an object has, as the unit a lend
// or a division moves (see the file comment).
type KeywordAbility struct {
	// ID names the ability among the object's: "<name>", or "<name>#<n>"
	// for the n-th further instance (two protection tokens). What a
	// division answer keys on.
	ID string `json:"id"`
	// Name is its CR 702 name, lower case ("ward", "protection").
	Name string `json:"name"`
	// Label is how a player reads it: the token ("protection from red"),
	// or the name.
	Label string `json:"label"`
	// Token is the ability-list token, when the engine keeps it as one.
	Token string `json:"token,omitempty"`
	// Part is the granted-ability part carrying its rows (KeywordPartKey),
	// or naming it when it has neither token nor rows. Empty for a
	// further instance of a token whose first instance carries the rows.
	Part string `json:"part,omitempty"`
}

// keywordListBuilder gathers an object's keyword abilities.
type keywordListBuilder struct {
	out    []KeywordAbility
	byName map[string]int // name → index of its first ability
}

func (b *keywordListBuilder) id(name string) string {
	n := 0
	for _, k := range b.out {
		if k.Name == name {
			n++
		}
	}
	if n == 0 {
		return name
	}
	return name + "#" + strconv.Itoa(n+1)
}

func (b *keywordListBuilder) token(tok string) {
	name := keywordFamilyOf(tok)
	if name == "" {
		return
	}
	if b.byName == nil {
		b.byName = map[string]int{}
	}
	if _, ok := b.byName[name]; !ok {
		b.byName[name] = len(b.out)
	}
	b.out = append(b.out, KeywordAbility{ID: b.id(name), Name: name, Label: tok, Token: tok})
}

// rows adds the rows marked `name` under `lender` to the name's first
// ability, or as an ability of their own.
func (b *keywordListBuilder) rows(name, part string) {
	if b.byName == nil {
		b.byName = map[string]int{}
	}
	if i, ok := b.byName[name]; ok {
		if b.out[i].Part == "" {
			b.out[i].Part = part
			return
		}
		// A second catalog entry's rows of the same keyword (a grant
		// and the object's own): a second instance (CR 113.2c).
	} else {
		b.byName[name] = len(b.out)
	}
	b.out = append(b.out, KeywordAbility{ID: b.id(name), Name: name, Label: name, Part: part})
}

// covered reports whether the object already has the keyword Scryfall
// lists as `name`: a token or rows of that family, a landwalk or a
// typecycling for the generic names Scryfall lists beside them.
func (b *keywordListBuilder) covered(name string) bool {
	if _, ok := b.byName[name]; ok {
		return true
	}
	for _, k := range b.out {
		switch {
		case strings.HasPrefix(k.Label, name):
			return true
		case name == "landwalk" && strings.HasSuffix(k.Name, "walk"):
			return true
		case name == "typecycling" && strings.HasSuffix(k.Name, "cycling"):
			return true
		case name == "partner with" && k.Name == KeywordPartner:
			return true
		}
	}
	return false
}

// names adds the keyword abilities of an oracle text's Scryfall list that
// the object has no token or rows for.
func (b *keywordListBuilder) names(keywords []string) {
	for _, raw := range keywords {
		name := strings.ToLower(strings.TrimSpace(raw))
		if !IsKeywordAbilityName(name) || b.covered(name) {
			continue
		}
		if name == "landwalk" || name == "typecycling" {
			// Scryfall lists the family name beside the one printed.
			continue
		}
		b.rows(name, KeywordPartKey(name, ""))
	}
}

// fromKey adds the rows a catalog key's definition marks. A key that is
// itself a keyword part adds itself.
func (b *keywordListBuilder) fromKey(key string) {
	if key == "" {
		return
	}
	if name, _, ok := KeywordPartLender(key); ok {
		b.rows(name, key)
		return
	}
	for _, name := range RowKeywordsOf(catalogDef(key)) {
		b.rows(name, KeywordPartKey(name, key))
	}
}

// PrintedKeywordAbilitiesOf lists the keyword abilities `c` PRINTS:
// thoughtweft's "printed keyword abilities". Its printed keyword tokens
// (the layer-0 list: the card's, or the copiable values a copy effect gave
// it, never a granted one), the rows of its own catalog entry, and the
// names its oracle text lists that have neither. A face-down permanent
// prints nothing (CR 708.2a).
func PrintedKeywordAbilitiesOf(c *Card) []KeywordAbility {
	if c == nil || c.faceDownPermanent() {
		return nil
	}
	var b keywordListBuilder
	for _, tok := range printedShared(c).Abilities {
		b.token(tok)
	}
	b.fromKey(BaseCatalogKey(printedTextKeyOf(c)))
	if f, ok := CardOracleFacts(*c); ok {
		b.names(f.Keywords)
	}
	return b.out
}

// KeywordAbilitiesOf lists every keyword ability the permanent `c` has
// right now, as the last layer pass left it: the keyword tokens on its
// ability list, the rows of its own entry unless an ability-removing
// effect took them (CR 613.1f), of each layer-6 grant, and of each row it
// borrowed, and the names its oracle text lists that have neither.
func KeywordAbilitiesOf(c *Card) []KeywordAbility {
	if c == nil {
		return nil
	}
	var b keywordListBuilder
	forEachAbilityToken(c, func(tok string) bool {
		b.token(tok)
		return true
	})
	removed := c.lostAllAbilities()
	if !removed {
		b.fromKey(BaseCatalogKey(catalogKeyOf(c)))
	}
	for _, g := range layeredGrants(c) {
		b.fromKey(g.Key)
	}
	for _, br := range layeredBorrows(c) {
		if br.Kind != LentCatalog {
			continue
		}
		if name := borrowedRowKeyword(br); name != "" {
			b.rows(name, KeywordPartKey(name, br.Key))
		}
	}
	if !removed && !c.faceDownPermanent() {
		if f, ok := CardOracleFacts(*c); ok {
			b.names(f.Keywords)
		}
	}
	return b.out
}

// borrowedRowKeyword is the keyword a lent catalog row is part of.
func borrowedRowKeyword(br BorrowedAbility) string {
	d := catalogDef(br.Key)
	if d == nil || br.Index < 0 {
		return ""
	}
	switch br.Slot {
	case AbilitySlotActivated:
		if br.Index < len(d.Activated) {
			return ActivatedRowKeyword(&d.Activated[br.Index])
		}
	case AbilitySlotTriggered:
		if br.Index < len(d.Triggered) {
			return TriggeredRowKeyword(&d.Triggered[br.Index])
		}
	case BorrowSlotMana:
		if br.Index < len(d.ManaAbilities) {
			return d.ManaAbilities[br.Index].Keyword
		}
	}
	return ""
}

// giveKeywordAbility puts one keyword ability on a characteristic in
// layer 6: its token on the ability list and its part as a grant from
// `source` under `activator` ("you").
func giveKeywordAbility(c *Characteristic, k KeywordAbility, source, activator uuid.UUID) {
	if k.Token != "" {
		c.Abilities = AppendKeywordAbility(c.Abilities, k.Token)
	}
	if k.Part != "" {
		c.GrantAbility(k.Part, source, activator)
	}
}
