package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_16_helpers.go — S82 GAP9 seam S9-16 (#6479), zone grants II:
// the pieces the batch h028 cards share.

// SneakInHandForSpells is "<cards> in your hand have sneak <cost>"
// (Bobby, Another Dwarf): a granted alternative cost over the hand whose
// offer is sneak's (CR 702.190a), the mana, an unblocked attacker you
// control returned to its owner's hand, and the Sneak bit that brings the
// declare-blockers window and the tapped-and-attacking entry
// (game/sneak.go). Its key is game.AltCostKeyGrantedSneak, the key a
// granted sneak already claims from the graveyard (Ninja Teen), so every
// "if its sneak cost was paid" reader sees it (game.sneakPaid). The cards
// it reaches are a union of filters (SpellsAnyOf), worded by `text`, and
// judged on the face being cast.
func SneakInHandForSpells(cost, text string, anyOf ...game.PermissionFilter) game.GrantedAlternativeCost {
	return game.GrantedAlternativeCost{
		Offer: game.AlternativeCost{
			Key:          game.AltCostKeyGrantedSneak,
			Label:        "Sneak " + cost,
			ManaCost:     cost,
			ReturnToHand: game.SneakReturnSpec(),
			PayLabel:     game.SneakPayLabel,
			Sneak:        true,
		},
		Zones:       []game.ZoneKind{game.ZoneHand},
		SpellsAnyOf: anyOf,
		SpellsText:  text,
	}
}

// SneakedIn reports whether `c` entered with its sneak cost paid ("When
// an Equipment you control sneaks in"): its cast record names a sneak
// offer, its own printed sneak, a granted one, or a catalog sneak row
// under another key. Read off the permanent's cast record
// (Card.Provenance.AltCost, CR 400.7d), so a blinked or reanimated
// permanent, which was not cast, never sneaked in.
func SneakedIn(c game.Card) bool {
	alt := c.Provenance.AltCost
	switch alt {
	case "":
		return false
	case game.AltCostKeyGrantedSneak, SneakAltCostKey:
		return true
	}
	ac := game.AlternativeCostByKey(game.CatalogKey(c), alt)
	return ac != nil && ac.Sneak
}

// ChooseCreatureYouControl is the resolution-time pick of "a creature
// you control" (no target, CR 115.1): exactly one when there is one,
// nothing asked when there is none.
func ChooseCreatureYouControl(g *game.Game, item *game.StackItem, question string, keyed PermanentsThen) error {
	return ChoosePermanents{
		Question:   question,
		Candidates: OneCreatureControlledBy,
		Keyed:      keyed,
	}.Apply(NewContext(g, item))
}

// OneCreatureControlledBy is a ChoosePermanents candidate walk: the
// creatures `of` controls, exactly one to be chosen, and the seat skipped
// when it controls none (Bobby, Another Dwarf; Seize the Spotlight).
func OneCreatureControlledBy(g *game.Game, of uuid.UUID) ([]uuid.UUID, int, int) {
	var out []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == of && c.IsCreature() {
			out = append(out, c.InstanceID)
		}
	}
	if len(out) == 0 {
		return nil, 0, 0
	}
	return out, 1, 1
}

// CardHasWordInNameTypeOrText reports whether `word` is in `c`'s name,
// type line or rules text ("with the chosen word in its name, type line,
// and/or rules text", Bicycle Elemental): each matched as a whole word,
// case-insensitively (game.TextHasWord, the owner's Q17 (a) reading). The
// rules text is the card's Oracle text (game.RulesTextOf). False for an
// empty word, so nothing matches before a word is chosen.
func CardHasWordInNameTypeOrText(c *game.Card, word string) bool {
	if c == nil || word == "" {
		return false
	}
	return game.TextHasWord(c.Name, word) || game.TextHasWord(c.TypeLine, word) || game.RulesTextHasWord(c, word)
}
