package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f102_helpers.go — shared pieces of the GAP7 phenomena batches
// f102–f103 (seam S7-01, ADR 0216 slice 5, #6479).

// EntropyToken is Omenpath Instability's "Entropy enchantment token with
// 'Sacrifice this enchantment: Chaos ensues. Activate only as a
// sorcery'": colorless (no colour is named), no subtype. No printed token
// card exists for it.
func EntropyToken() game.Card { return TokenFromCatalog(printedEntropyToken) }

func printedEntropyToken() TokenTemplate {
	return TokenTemplate{
		Slug: "entropy",
		Card: game.Card{
			Name:     "Entropy",
			TypeLine: "Token Enchantment",
		},
		Text: "Sacrifice this enchantment: Chaos ensues. Activate only as a sorcery.",
		Activated: []game.ActivatedAbilityShape{{
			Label:        "Sacrifice this enchantment: Chaos ensues",
			Cost:         game.AbilityCost{SacrificeSelf: true},
			SorcerySpeed: true,
			// CR 311.7: every face-up plane's chaos ability triggers,
			// controlled by the planar controller.
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := NewContext(g, item)
				g.ChaosEnsuesForEffect(ctx.Controller(), ctx.Source())
				return nil
			},
		}},
	}
}

// OmenpathToken is Omenpath Instability's "Omenpath enchantment token
// with 'Sacrifice this enchantment: Planeswalk. Activate only as a
// sorcery.'": colorless, no subtype. No printed token card exists for it.
// Only the planar controller may planeswalk (CR 701.31a), so the ability
// does nothing for anyone else, as Will of the Planeswalkers reads it.
func OmenpathToken() game.Card { return TokenFromCatalog(printedOmenpathToken) }

func printedOmenpathToken() TokenTemplate {
	return TokenTemplate{
		Slug: "omenpath",
		Card: game.Card{
			Name:     "Omenpath",
			TypeLine: "Token Enchantment",
		},
		Text: "Sacrifice this enchantment: Planeswalk. Activate only as a sorcery.",
		Activated: []game.ActivatedAbilityShape{{
			Label:        "Sacrifice this enchantment: Planeswalk",
			Cost:         game.AbilityCost{SacrificeSelf: true},
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				if ps := g.Planechase; ps == nil || ps.Controller != item.Controller {
					return nil
				}
				return g.PlaneswalkForEffect(item.Controller)
			},
		}},
	}
}

// RevealedPlanes is the plane cards (not phenomena) among the planar
// deck's cards `revealed`, in that order.
func RevealedPlanes(g *game.Game, revealed []uuid.UUID) []game.Card {
	var out []game.Card
	for _, id := range revealed {
		if c, ok := g.PlanarDeckCardForEffect(id); ok && !game.IsPhenomenonCard(&c) {
			out = append(out, c)
		}
	}
	return out
}
