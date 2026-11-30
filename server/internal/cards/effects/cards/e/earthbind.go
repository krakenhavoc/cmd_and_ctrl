package cardse

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Earthbind — Enchantment — Aura {R} (Limited Edition Alpha, S82 OLD b897, #5642):
//
//	"Enchant creature
//	 When this Aura enters, if enchanted creature has flying, this Aura deals
//	 2 damage to that creature and this Aura gains \"Enchanted creature loses
//	 flying.\""
//
// An intervening "if" (CR 603.4) read as it triggers and as it resolves. The
// gained ability is a layer 6 loss of flying on the enchanted creature for as
// long as the Aura remains on the battlefield.
//
// No simplification.
func init() {
	const label = "Earthbind — 2 damage to the enchanted flier; it loses flying"
	t := effects.WhenThisEnters(label, effects.EarthbindHitsAFlier)
	when := t.AppliesTo
	t.AppliesTo = func(ev game.Event, source *game.Card, lki game.Characteristic, g *game.Game) bool {
		return source != nil && effects.EnchantedCreatureHasFlying(g, source) && (when == nil || when(ev, source, lki, g))
	}
	effects.Register(effects.Spec{
		OracleID:     "e8e35b49-8cfb-4fb5-89aa-8050f15b11bf",
		Name:         "Earthbind",
		Completeness: effects.CompletenessFull,
		Targets:      effects.EnchantCreature(),
		Purpose:      game.Purpose{Aura: game.AuraHarm},
		Triggered: []game.TriggeredAbility{effects.InterveningIf(effects.CondBoard{
			Name: "enchanted creature has flying",
			Test: func(ctx *effects.Context) bool {
				src, ok := ctx.Game.LookupCardForEffect(ctx.Item.SourceCardID)
				return ok && effects.EnchantedCreatureHasFlying(ctx.Game, &src)
			}}, t)},
	})
}
