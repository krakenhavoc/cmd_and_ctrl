package game

import "strings"

// text_box_grant.go — "this creature has the text box of <another card>
// in addition to its own" (S82 seam S11-01, #6479; ADR 0155's 2026-12-09
// amendment). Do-It-Yourself Seraph is the card: "This creature has the
// text box of each card exiled with this creature in addition to its
// own."
//
// # Why it is not a borrow row
//
// ADR 0155's borrow lends rows one at a time (activated, mana, and with
// Koh's flag triggered), and its file says statics, replacements and cost
// modifiers are never lent. A text box is all of them at once. The engine
// already has a part that means "every ability of that card": ADR 0223's
// merged part (mutate.go), which a mutated permanent and S8-18's combined
// creature carry as a COPY grant. The same definition, carried as a
// LAYER-6 grant (Characteristic.GrantAbility), is "has the text box of":
// every reader that already composes a layer-6 grant into the object's
// ability key (the trigger harvest, the activation and mana paths, the
// granted-static steps of granted_statics.go, replacements, cost
// modifiers and the other merged slots of mergeCatalogParts) sees the
// lender's abilities as the borrower's, with the borrower as their
// source, so "this creature" and "you" are the borrower and its
// controller (CR 201.5b). Nothing is stored: the grant is layer-6 output,
// rebuilt on every pass, and the key names the lender's catalog entry,
// so the closure census does not grow.
//
// The part gets its own prefix, TextBoxPartPrefix, only so the line a
// player reads says "The text box of X" rather than mutate's "under it";
// it resolves to exactly MergedPartDef.
//
// # What it lends, and what it cannot
//
//   - Keyword abilities ride the ability LIST, not a catalog row (a deck
//     stamps Card.Keywords), so GiveTextBoxOf appends the lender's
//     ability tokens itself, in the same layer-6 step.
//   - Statics follow ADR 0093 Decision 10 for a granted static: layer 6
//     and 7b, 7c, 7e apply; a static in layers 1-5, or one that removes,
//     grants or borrows abilities, is not applied (CR 613.6 does not reach
//     back), exactly as for every other layer-6 grant.
//   - A face-down lender has no text (CR 708.2a) and lends nothing.

// TextBoxPartPrefix marks a granted-ability part as "the text box of the
// card whose catalog key follows". It carries GrantKeyPrefix, so GrantKey
// leaves it alone.
const TextBoxPartPrefix = GrantKeyPrefix + "text-box:"

// TextBoxPartKey is the part for the card whose catalog key is `key` (a
// grant riding on that key is not the card's text and is dropped). Empty
// for an empty key.
func TextBoxPartKey(key string) string {
	base := BaseCatalogKey(key)
	if base == "" {
		return ""
	}
	return TextBoxPartPrefix + base
}

// TextBoxPartLender is the catalog key a TextBoxPartKey part names.
func TextBoxPartLender(part string) (string, bool) {
	if !strings.HasPrefix(part, TextBoxPartPrefix) {
		return "", false
	}
	return part[len(TextBoxPartPrefix):], true
}

// GiveTextBoxOf is a layer-6 static's Apply half for "has the text box of
// `lender` in addition to its own": the lender's whole catalog definition
// as one granted part, granted by `source` (the static's source, whose
// controller is "you"), and the lender's keyword abilities on the list.
// The lender is read as the object it is where it is (a card in exile has
// its printed text, ADR 0155 Decision 3). A face-down lender gives
// nothing (CR 708.2a); one the catalog has no entry for gives its
// keywords only.
func GiveTextBoxOf(c *Characteristic, lender, source *Card) {
	if c == nil || lender == nil || source == nil || lender.FaceDown {
		return
	}
	if part := TextBoxPartKey(underlyingTextKeyOf(lender)); part != "" && catalogDef(part) != nil {
		c.GrantAbility(part, source.InstanceID, source.Controller)
	}
	forEachAbilityToken(lender, func(tok string) bool {
		c.Abilities = AppendKeywordAbility(c.Abilities, tok)
		return true
	})
}

// TextBoxPartDef is the definition a TextBoxPartKey part resolves to:
// MergedPartDef (every ability of the lender, its replacements and
// printed keywords included), with one change for a lender whose rows
// function from the command zone. A plane's activated and mana
// abilities declare Zones {ZoneCommand} because a face-up plane is in
// the command zone (CR 901.7); lent to a permanent, the same ability is
// the permanent's own and functions where the permanent is, on the
// battlefield (CR 113.6). So a row whose only zone is the command zone
// is handed back with no zone list (the battlefield). Nothing else is
// rewritten: a row that names other zones keeps them. S82 GAP12
// (#6479), Polis the Planeshifter ("has all abilities of the last
// chosen plane"). Nil for a nil lender.
func TextBoxPartDef(lender *CardDef, text string) *CardDef {
	d := MergedPartDef(lender, text)
	if d == nil {
		return nil
	}
	if slicesHasCommandOnlyRow(d) {
		d.Activated = append([]ActivatedAbilityShape(nil), d.Activated...)
		for i := range d.Activated {
			if commandZoneOnly(d.Activated[i].Zones) {
				d.Activated[i].Zones = nil
			}
		}
		d.ManaAbilities = append([]ManaAbilityShape(nil), d.ManaAbilities...)
		for i := range d.ManaAbilities {
			if commandZoneOnly(d.ManaAbilities[i].Zones) {
				d.ManaAbilities[i].Zones = nil
			}
		}
	}
	return d
}

// commandZoneOnly reports whether a row's zone list is the command zone
// alone.
func commandZoneOnly(z []ZoneKind) bool {
	return len(z) == 1 && z[0] == ZoneCommand
}

// slicesHasCommandOnlyRow reports whether any activated or mana row of
// d functions from the command zone alone.
func slicesHasCommandOnlyRow(d *CardDef) bool {
	for i := range d.Activated {
		if commandZoneOnly(d.Activated[i].Zones) {
			return true
		}
	}
	for i := range d.ManaAbilities {
		if commandZoneOnly(d.ManaAbilities[i].Zones) {
			return true
		}
	}
	return false
}
