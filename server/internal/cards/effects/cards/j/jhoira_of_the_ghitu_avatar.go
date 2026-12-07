package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Jhoira of the Ghitu Avatar — Vanguard (MTGO Vanguard, hand +1, life +0):
//
//	"{3}, Discard a card: Copy three instant cards chosen at random. You may
//	 cast one of the copies without paying its mana cost.
//	 {3}, Discard a card: Copy three sorcery cards chosen at random. You may
//	 cast one of the copies without paying its mana cost. Activate only as a
//	 sorcery."
//
// Two activated abilities of a vanguard, from its owner's command zone (CR
// 902.7, ADR 0232). Three different instant (or sorcery) cards are drawn from
// the C2 catalog (Q2 a) on the keyed pick stream; each is copied outside the
// game from its catalog template (CR 707.13, seam S8-03), and the three
// copies share one offer that allows one free cast while the ability
// resolves (CR 707.12, CR 608.2g). The two not cast, or all three if none
// is, cease to exist (CR 707.10a). No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "5dba9290-d617-4b93-b5b5-f45d801a5b7b",
		Name:         "Jhoira of the Ghitu Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label: "{3}, Discard a card: Copy three instant cards chosen at random. You may cast one of the copies without paying its mana cost.",
			Zones: effects.VanguardZone,
			Cost:  effects.Plus(effects.ManaCost("{3}"), effects.DiscardACard()),
			// A random instant: nothing the controller can aim at a
			// spell on the stack, so card value (ADR 0142).
			Purpose: game.Purpose{Answers: game.AnswerValue},
			Effect:  jhoiraAvatarCopyThree("instant"),
		}, {
			Label:        "{3}, Discard a card: Copy three sorcery cards chosen at random. You may cast one of the copies without paying its mana cost. Activate only as a sorcery.",
			Zones:        effects.VanguardZone,
			Cost:         effects.Plus(effects.ManaCost("{3}"), effects.DiscardACard()),
			SorcerySpeed: true,
			Effect:       jhoiraAvatarCopyThree("sorcery"),
		}},
	})
}

func jhoiraAvatarCopyThree(cardType string) effects.Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := effects.NewContext(g, item)
		picks := g.RandomCatalogCardsForEffect(effects.RandomDraw(ctx), game.CatalogCardFilter{CardType: cardType}, 3)
		effects.CopyCatalogCardsAndOfferCast(ctx, picks, true, 1)
		return nil
	}
}
