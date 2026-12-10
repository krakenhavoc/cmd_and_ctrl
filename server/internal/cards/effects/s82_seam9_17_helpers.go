package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam9_17_helpers.go — shared pieces of the GAP9 one-offs seam S9-17
// (stack, casting and control; batch h029, #6479).

// ClashWithEachOpponent is "clash with each opponent" (Clash Me Outside):
// the controller and every opponent clash in one clash
// (game.ClashWithEachOpponentForEffect). Then is told the winner and the
// card they revealed (ClashWinner).
type ClashWithEachOpponent struct {
	Then game.KeyedTail
}

func (c ClashWithEachOpponent) Apply(ctx *Context) error {
	return ctx.Game.ClashWithEachOpponentForEffect(ctx.Source(), ctx.Controller(), c.Then)
}

// ClashWinner is the winner of a clash with each opponent and the card
// they revealed, read off its Then's outcome. False when nobody won
// (CR 701.30d).
func ClashWinner(o game.TailOutcome) (winner, card uuid.UUID, ok bool) {
	if len(o.IDs) < 2 || o.IDs[0] == uuid.Nil {
		return uuid.Nil, uuid.Nil, false
	}
	return o.IDs[0], o.IDs[1], true
}

// ClashMeOutsideOmenpathToken is Clash Me Outside's "Omenpath enchantment
// token with 'Sacrifice this enchantment: Choose one - Planeswalk; or chaos
// ensues. Activate only as a sorcery.'": colorless (no colour is named), no
// subtype. No printed token card exists for it. Only the planar controller
// may planeswalk (CR 701.31a), so for anyone else that mode does nothing,
// as Omenpath Instability's Omenpath reads it; chaos ensues for anyone (CR
// 311.7: every face-up plane's chaos ability triggers, controlled by the
// planar controller).
func ClashMeOutsideOmenpathToken() game.Card {
	return TokenFromCatalog(printedClashMeOutsideOmenpathToken)
}

func printedClashMeOutsideOmenpathToken() TokenTemplate {
	return TokenTemplate{
		Slug: "omenpath-planeswalk-or-chaos",
		Card: game.Card{
			Name:     "Omenpath",
			TypeLine: "Token Enchantment",
		},
		Text: "Sacrifice this enchantment: Choose one — Planeswalk; or chaos ensues. Activate only as a sorcery.",
		Activated: []game.ActivatedAbilityShape{{
			Label:        "Sacrifice this enchantment: Choose one — Planeswalk; or chaos ensues",
			Cost:         game.AbilityCost{SacrificeSelf: true},
			SorcerySpeed: true,
			Modes: ChooseOne(
				ModeDoing("Planeswalk.", nil, func(item *game.StackItem, ctx *Context, _ int) error {
					if ps := ctx.Game.Planechase; ps == nil || ps.Controller != item.Controller {
						return nil
					}
					return ctx.Game.PlaneswalkForEffect(item.Controller)
				}),
				ModeDoing("Chaos ensues.", nil, func(_ *game.StackItem, ctx *Context, _ int) error {
					ctx.Game.ChaosEnsuesForEffect(ctx.Controller(), ctx.Source())
					return nil
				}),
			),
		}},
	}
}
