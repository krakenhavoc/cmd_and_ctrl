package cardsgr

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Great Fang Chroniclers — Creature — Ape Druid {1}{G}, 2/2 (Alchemy:
// Aetherdrift; S82 GAP7 batch f191, #6479):
//
//	"Double team
//	 {3}{G}: Conjure a card named Muraganda Petroglyphs onto the battlefield,
//	 then this creature loses this ability. Activate only as a sorcery."
//
// The conjure is Conjure onto the battlefield (Muraganda Petroglyphs
// is a catalog enchantment with a conjurable record). "Then this creature
// loses this ability" is a layer-6 loss of this one activated row (the
// game.LoseOwnAbilityMod of Glittering Lion's pair) with no duration, so it
// lasts as long as this object stays (CR 611.2a, 400.7): pinned to it. The
// loss is part of the resolving ability, so one that was countered (Stifle)
// does not lose it, and a creature that left in response loses nothing. A
// double team duplicate is a new card with the ability again.
//
// No simplification.
func init() {
	const label = "{3}{G}: Conjure a card named Muraganda Petroglyphs onto the battlefield, then this creature loses this ability. Activate only as a sorcery."
	const row = 0
	conjure := effects.CheckConjure("Great Fang Chroniclers", effects.Conjure{Names: []string{"Muraganda Petroglyphs"}, Zone: game.ZoneBattlefield})
	effects.Register(effects.Spec{
		OracleID:        "89faf26a-1a52-4d14-8069-483e61fd68c6",
		Name:            "Great Fang Chroniclers",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{game.KeywordDoubleTeam},
		Activated: []effects.ActivatedAbility{{
			Label:        label,
			Cost:         effects.ManaCost("{3}{G}"),
			SorcerySpeed: true,
			Effect: func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				if err := conjure.Apply(ctx); err != nil {
					return err
				}
				if !effects.SourceIsStillThisPermanent(g, item) {
					return nil
				}
				self := item.SourceCardID
				return effects.ScopedEffectFor{
					Target:   self,
					Mods:     []game.Mod{game.LoseOwnAbilityMod(game.AbilitySlotActivated, row)},
					Duration: g.PinnedTo(game.IndefiniteDuration(), self),
					Label:    "Great Fang Chroniclers — loses its conjure ability",
				}.Apply(ctx)
			},
		}},
	})
}
