package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f061_helpers.go — shared shapes for gap7 batch f061 (#6479).

// F061TokisCoilToken is Koma and Toski, Compleated's Toski's Coil.
func F061TokisCoilToken() game.Card { return TokenFromCatalog(printedF061TokisCoilToken) }

// printedF061TokisCoilToken is Toski's Coil as printed on Koma and Toski,
// Compleated: a colorless 1/1 artifact creature that draws on combat damage to
// a player.
func printedF061TokisCoilToken() TokenTemplate {
	return TokenTemplate{
		Slug: "toskis-coil",
		Card: game.Card{
			Name:      "Toski's Coil",
			TypeLine:  "Token Artifact Creature — Phyrexian Serpent Squirrel",
			Power:     1,
			Toughness: 1,
		},
		Triggered: []game.TriggeredAbility{
			WheneverThisDealsCombatDamageToAPlayer("Toski's Coil — draw a card", Do(DrawCards{N: 1})),
		},
		Text: "Whenever this creature deals combat damage to a player, draw a card.",
	}
}

// F061AttachAllThatGlittersTokenToSource is Kylem All-Star's "create a token
// copy of All That Glitters and attach it to this creature": the Aura's
// printed record (the conjurable records, ADR 0099) as a token's copiable
// values (CR 707.2), created under the trigger's controller attached to the
// creature that made it. A Kylem that has left the battlefield by resolution
// cannot be attached to, so no token is made (CR 303.4j).
func F061AttachAllThatGlittersTokenToSource(g *game.Game, item *game.StackItem) error {
	if !SourceIsStillThisPermanent(g, item) {
		return nil
	}
	host, ok := g.LookupCardForEffect(item.SourceCardID)
	if !ok {
		return nil
	}
	src, ok := game.ConjurableTemplate("All That Glitters")
	if !ok {
		return nil
	}
	_, err := g.CreateTokensForEffect(item.Controller, CopiedToken(TokenCopyTemplateFromCard(src)), 1, game.TokenEntryOptions{
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host.InstanceID},
	})
	return err
}

// F061EnchantmentsYouControl is "enchantments you control": a battlefield
// enchantment its source's controller controls, read through the layers so one
// that has stopped being an enchantment is not.
func F061EnchantmentsYouControl(target *game.Card, _ *game.Game, source *game.Card) bool {
	return target.IsEnchantment() && target.Controller == source.Controller
}
