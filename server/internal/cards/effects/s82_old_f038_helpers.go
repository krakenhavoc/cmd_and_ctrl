package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// F038YouAreAFlagbearer is "You are a Flagbearer." (Enroll in the Coalition,
// S82 gap7 f038, #6479): a layer-6 self static that marks the permanent so its
// controller is a Flagbearer player (game.Characteristic.FlagbearerPlayer). The
// engine's Flagbearer gate (game/flagbearer.go) counts that player as a
// Flagbearer, so an opponent bound by a FlagbearerTargetRule must choose them as
// a target if able.
func F038YouAreAFlagbearer() game.StaticAbility {
	return game.StaticAbility{
		Label: "You are a Flagbearer.",
		Layer: game.Layer6Ability,
		AppliesTo: func(target *game.Card, _ *game.Game, source *game.Card) bool {
			return target.InstanceID == source.InstanceID
		},
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.FlagbearerPlayer = true
		},
	}
}

// F038EachTargetLandBecomesIndefinitely is "<N> target lands become <type>s"
// with no duration printed (CR 611.2a), each pinned to its land (CR 400.7):
// Cyclopean Giant's change (TargetLandBecomesIndefinitely) for every target
// that is still legal as the ability resolves (CR 608.2b).
func F038EachTargetLandBecomesIndefinitely(name, landType string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		for _, id := range LegalTargetCards(item, g) {
			if err := landBecomeType(ctx, id, textSubtypes(ctx, []string{landType})[0], name, landIndefinitely, false); err != nil {
				return err
			}
		}
		return nil
	}
}

// F038TapTargetThenReturnThis is "Tap target creature, then return this
// <permanent> to its owner's hand." Nothing happens when the target is gone
// (CR 608.2b); the permanent comes back only while it is still the object that
// was activated (CR 400.7).
func F038TapTargetThenReturnThis(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	ids := LegalTargetCards(item, g)
	if len(ids) == 0 {
		return nil
	}
	for _, id := range ids {
		if err := (TapTarget{Target: id}).Apply(ctx); err != nil {
			return err
		}
	}
	return StdB9ReturnThisToHand(ctx)
}

// F038EnchantmentizeTypes is Enchantmentize's layer-4 effect: the enchanted
// permanent is an enchantment and loses all other card types. A new card type
// replaces the old ones (CR 205.1a), and a subtype that corresponds to no
// remaining card type is removed with it (CR 205.3d): the creature, artifact
// and land subtypes go, an enchantment subtype (Aura, Saga, Curse…) stays.
func F038EnchantmentizeTypes() game.StaticAbility {
	return game.StaticAbility{
		Label:     "Enchanted permanent is an enchantment and loses all other card types.",
		Layer:     game.Layer4Type,
		AppliesTo: AttachedToSource,
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Types = []string{"Enchantment"}
			var kept []string
			for _, s := range c.Subtypes {
				if f038EnchantmentSubtypes[s] {
					kept = append(kept, s)
				}
			}
			c.SetSubtypes(kept)
		},
	}
}

// f038EnchantmentSubtypes are CR 205.3h's enchantment types.
var f038EnchantmentSubtypes = map[string]bool{
	"Aura": true, "Background": true, "Cartouche": true, "Case": true, "Class": true,
	"Curse": true, "Role": true, "Rune": true, "Saga": true, "Shard": true, "Shrine": true,
}

// F038DomesticatedMammothPacifism is the "token copy of Pacifism" a Mammoth
// enters with: Pacifism's printed record (the conjurable records, ADR 0099)
// as a token's copiable values (CR 707.2).
func F038DomesticatedMammothPacifism() (game.Card, bool) {
	src, ok := game.ConjurableTemplate("Pacifism")
	if !ok {
		return game.Card{}, false
	}
	return TokenCopyTemplateFromCard(src), true
}

// F038AttachPacifismTokenTo creates the token copy of Pacifism attached to
// `host`, as the host enters (CR 303.4j: an Aura that can't enchant the host
// would stay off the battlefield).
func F038AttachPacifismTokenTo(g *game.Game, host *game.Card) error {
	tmpl, ok := F038DomesticatedMammothPacifism()
	if !ok {
		return nil
	}
	_, err := g.CreateTokensForEffect(host.Controller, CopiedToken(tmpl), 1, game.TokenEntryOptions{
		AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host.InstanceID},
	})
	return err
}
