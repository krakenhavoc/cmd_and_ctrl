package effects

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_19_helpers.go — pieces of the S82 gap8 g034 cards on seam S8-19
// (#6479).

// AlienSpellslayerTransform is "put a transformation counter on up to one
// target non-Alien creature. It becomes an Alien that's all colors." (The
// Alien Spellslayer): for as long as it remains that object, its creature
// types are Alien (layer 4) and it is all five colours (layer 5). A target
// gone or no longer legal does nothing (CR 608.2b).
func AlienSpellslayerTransform(g *game.Game, item *game.StackItem) error {
	ctx := NewContext(g, item)
	for _, t := range ctx.LegalTargets() {
		if t.Kind != game.TargetCard {
			continue
		}
		if err := (AddCounter{Target: t.ID, Kind: "transformation", N: 1}).Apply(ctx); err != nil {
			return err
		}
		return ScopedEffectFor{
			Target: t.ID,
			// "Alien" is a word of the card's text (CR 612.2); "all colors"
			// names no colour a text change could swap.
			Mods:     []game.Mod{game.SetCreatureTypesMod(ctx.TextSubtypes("Alien")...), game.SetColorsMod(game.AllColors...)},
			Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
			Label:    "The Alien Spellslayer — an Alien that's all colors",
		}.Apply(ctx)
	}
	return nil
}

// AnAlienYouControlAttacked is "Whenever an Alien you control attacks": the
// attacker is a creature with the Alien type its controller is the source's.
func AnAlienYouControlAttacked(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
	if ev.Kind != game.EventAttack {
		return false
	}
	c, ok := g.LookupCardForEffect(ev.CardID)
	return ok && c.Controller == source.Controller && c.IsCreature() && c.HasSubtype(source.TextSubtype("Alien"))
}

// AttackingCreatureCantBeBlocked is "it can't be blocked this combat" for the
// attacker a trigger names (Sash and Waistcoat's shape).
func AttackingCreatureCantBeBlocked(name string) Effect {
	return func(g *game.Game, item *game.StackItem) error {
		ctx := NewContext(g, item)
		info, ok := ctx.TriggeringPermanent()
		if !ok || info.Left {
			return nil
		}
		return RestrictUntilEOT{
			Target:       ctx.Trigger().Object.Ref().ID,
			Restrictions: game.CantBeBlocked,
			Label:        name + " — can't be blocked this combat",
		}.Apply(ctx)
	}
}
