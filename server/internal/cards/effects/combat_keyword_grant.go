package effects

import (
	"reflect"
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// combat_keyword_grant.go is #8086: which activated rows only grant a
// creature keywords that act in combat, and so declare `combat_grant`.
//
// Sunhome, Fortress of the Legion's "{2}{R}{W}, {T}: Target creature gains
// double strike until end of turn" declared its target entry
// (BenefitUntilEOT(0, 0, 0, "double strike")) and no answer kind. An
// undeclared row keeps no verdict (ADR 0142 owner answer 3), so smart
// auto-pass stopped for it under every opponent's item in every step: 167
// rows of the catalog were that shape. Boros Charm's double-strike mode
// declares what such a grant answers: `combat_grant`, which matches only
// where a combat involves the seat (#7111) and is narrowed to the
// creatures in it as usual (#7278, #7109).
//
// The registry derives the kind, as edict_sacrifice.go derives
// EdictSacrifices: an instant-speed activated row whose Purpose is only
// its target entries, each a benefit until end of turn of no power or
// toughness whose keywords are all combatGrantKeywords. A row that
// declares any kind of its own, a mode, a cost or a field beside the
// targets keeps what it declared.
//
// Left out on purpose, because they act outside combat too and a missed
// answer costs the player more than an extra stop: haste (it lets a
// creature use a {T} ability, CR 702.10b), lifelink and deathtouch (they
// apply to any damage the creature deals, CR 702.15b, 702.2b), and every
// keyword that protects (shroud, hexproof, protection, indestructible).

// combatGrantKeywords are the keywords that only change how a creature
// attacks, blocks or deals combat damage: evasion (and every landwalk),
// first strike, double strike, trample, vigilance and reach.
var combatGrantKeywords = map[string]bool{
	"flying": true, "menace": true, "fear": true, "intimidate": true,
	"skulk": true, "shadow": true, "horsemanship": true,
	"first strike": true, "double strike": true, "trample": true,
	"vigilance": true, "reach": true,
}

// combatGrantKeyword reports whether k is one of combatGrantKeywords or a
// landwalk ("islandwalk", "nonbasic landwalk").
func combatGrantKeyword(k string) bool {
	k = strings.ToLower(strings.TrimSpace(k))
	return combatGrantKeywords[k] || strings.HasSuffix(k, "walk")
}

// CombatKeywordGrantRow reports whether an activated row only grants
// target creatures combatGrantKeywords until end of turn, at instant
// speed: no answer kind declared, no mode, not a loyalty, equip,
// reconfigure or class-level row, not sorcery speed, no cost that gives
// up a permanent (givesUpPermanent), and a Purpose that
// is a non-empty list of such target entries and nothing else.
func CombatKeywordGrantRow(a game.ActivatedAbilityShape) bool {
	if a.SorcerySpeed || a.Equip || a.Reconfigure || a.ClassLevel || a.Cost.Loyalty != nil || a.Modes != nil {
		return false
	}
	if givesUpPermanent(a.Cost) {
		return false
	}
	p := a.Purpose
	if p.Answers != 0 {
		return false
	}
	list := p.Targets.List()
	if len(list) == 0 {
		return false
	}
	for _, t := range list {
		if !combatKeywordGrantEntry(t) {
			return false
		}
	}
	rest := p
	rest.Targets = nil
	return rest.IsZero()
}

// givesUpPermanent reports whether a cost sacrifices, exiles or returns a
// permanent: such a row is a sacrifice outlet too (#3555's Q1, owner
// answer 4), which keeps the windows it had.
func givesUpPermanent(c game.AbilityCost) bool {
	return c.SacrificeSelf || c.SacrificeOther != nil || c.SacrificeAll || c.SacrificeGrantor ||
		c.ExileSelf || c.ExileGrantor || c.ExilePermanents != nil || c.ExileNamed != nil ||
		c.ReturnSelf || c.ReturnToHand != nil || c.BottomSelf || c.GraveyardSelf || len(c.Either) > 0
}

// combatKeywordGrantEntry reports whether t is a benefit until end of turn
// whose pump is keywords alone, every one of them combatGrantKeyword.
func combatKeywordGrantEntry(t game.TargetPurpose) bool {
	pump := t.Pump
	if pump == nil || pump.Power != 0 || pump.Toughness != 0 || pump.CantBlock {
		return false
	}
	keywords := append(append([]string(nil), pump.Keywords...), pump.OneOf...)
	if len(keywords) == 0 {
		return false
	}
	for _, k := range keywords {
		if !combatGrantKeyword(k) {
			return false
		}
	}
	rest := t
	rest.Pump = nil
	return reflect.DeepEqual(rest, game.TargetPurpose{Slot: t.Slot, UntilEndOfTurn: game.TargetBenefit})
}

// classifyCombatKeywordGrants declares `combat_grant` on every activated
// row of a definition that CombatKeywordGrantRow accepts. It only adds the
// kind to a row that declared none, so a card file's own declaration is
// never overwritten.
func classifyCombatKeywordGrants(d *game.CardDef) {
	if d == nil {
		return
	}
	for i := range d.Activated {
		if CombatKeywordGrantRow(d.Activated[i]) {
			d.Activated[i].Purpose.Answers = game.AnswerCombatGrant
		}
	}
}
