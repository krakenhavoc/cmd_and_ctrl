package effects

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

// F079ShadeToken is Throw Shade's 1/1 black and red Shade creature token with
// haste and "{B}: This token gets +1/+1 until end of turn."
func F079ShadeToken() game.Card { return TokenFromCatalog(printedF079ShadeToken) }

// printedF079ShadeToken is the token as PRINTED — the ability included,
// registered in TokenTemplates. No printed token card is in the dump; the key
// is the slug, an on-disk identity that is never renamed.
func printedF079ShadeToken() TokenTemplate {
	return TokenTemplate{
		Slug: "shade-black-red",
		Card: game.Card{
			Name:      "Shade",
			TypeLine:  "Token Creature — Shade",
			Power:     1,
			Toughness: 1,
			Colors:    []string{"B", "R"},
			Keywords:  []string{"haste"},
		},
		Text: "Haste\n{B}: This token gets +1/+1 until end of turn.",
		Activated: []game.ActivatedAbilityShape{{
			Label:   "{B}: This token gets +1/+1 until end of turn.",
			Cost:    game.AbilityCost{Mana: "{B}"},
			Purpose: game.Purpose{Answers: game.AnswerPump},
			Effect:  ThisGetsUntilEndOfTurn(1, 1, "Shade — +1/+1 until end of turn"),
		}},
	}
}
