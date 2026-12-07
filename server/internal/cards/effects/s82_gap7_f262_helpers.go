package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// s82_gap7_f262_helpers.go — the Red Beard token The Bringer of the Red Beard
// makes, and Kamigawa Charm's hand half (S82 gap7 batch f262, #6479). They
// live in the core because the token catalog lists the token and the tail
// registry keys are on-disk identities.

// RedBeardEquipmentToken is the token The Bringer of the Red Beard creates:
// "a red Equipment artifact token named Red Beard with 'Equipped creature is
// red' and equip {1}".
func RedBeardEquipmentToken() game.Card { return TokenFromCatalog(printedRedBeardEquipmentToken) }

// printedRedBeardEquipmentToken is the catalog's entry for Red Beard. No token
// card was printed for it: the template follows the card's oracle text. Its
// slug is an on-disk identity and is never renamed.
func printedRedBeardEquipmentToken() TokenTemplate {
	return TokenTemplate{
		Slug: "red-beard-equipment",
		Card: game.Card{
			Name:     "Red Beard",
			TypeLine: "Token Artifact — Equipment",
			Colors:   []string{"R"},
		},
		Text: "Equipped creature is red.\nEquip {1}",
		Static: []game.StaticAbility{
			EquippedCreatureIs(game.Layer5Color, "Equipped creature is red.", func(c *game.Characteristic) {
				c.Colors = []string{"R"}
			}),
		},
		Activated: ActivatedShapes([]ActivatedAbility{EquipAbility("{1}")}),
	}
}

// RedCreaturesYouControl matches "red creatures you control", the colour read
// as the creature is now (CR 105.2, layer 5).
func RedCreaturesYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	if !target.IsCreature() || target.Controller != source.Controller {
		return false
	}
	want := source.TextColor("R")
	for _, c := range target.EffectiveColors() {
		if c == want {
			return true
		}
	}
	return false
}

// KamigawaCharmHandSearch is the hand half of Kamigawa Charm's Kodama's Reach
// mode: one basic land card into your hand, then the shuffle. The key is an
// on-disk identity.
var KamigawaCharmHandSearch = CultivateHandTail("kamigawa-charm/basic-land-to-hand", "Kamigawa Charm")
