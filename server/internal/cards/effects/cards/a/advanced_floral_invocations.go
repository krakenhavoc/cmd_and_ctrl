package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Advanced Floral Invocations — Enchantment — Class {B/G} (Alchemy: Secrets of
// Strixhaven, S82 GAP7 f130, #6479):
//
//	"(Gain the next level as a sorcery to add its ability.)
//	 Landfall — Whenever a land you control enters, mill two cards.
//	 {B/G}: Level 2
//	 Whenever a land you control enters, creature cards in your graveyard
//	 perpetually get +1/+1.
//	 {4}{B/G}{B/G}: Level 3
//	 You may play lands and cast creature spells from your graveyard. If you
//	 cast a spell this way, that creature enters with a finality counter on
//	 it."
//
// A Class (CR 716): the level-ups are sorcery-speed activated abilities, level
// 2's trigger and level 3's permissions are gated on the level. Level 3 is two
// standing graveyard permissions (Zask's lands and Haakon's creature spells),
// the second with the finality counter rider on the spell it casts. The
// level-2 pump is a perpetual +1/+1 on each creature card in the graveyard as
// the trigger resolves (S7-04).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "bedcb58e-7958-4364-8783-790ab52f92ea",
		Name:         "Advanced Floral Invocations",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{
			effects.LevelUp(2, effects.ManaCost("{B/G}")),
			effects.LevelUp(3, effects.ManaCost("{4}{B/G}{B/G}")),
		},
		Triggered: []game.TriggeredAbility{
			effects.Landfall("Advanced Floral Invocations — landfall: mill two cards", effects.Do(effects.MillCards{N: 2})),
			effects.AtLevel(2, effects.Landfall("Advanced Floral Invocations — creature cards in your graveyard perpetually get +1/+1",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					ids := effects.Gap7F128YourCardsInZones(g, item.Controller, func(c game.Card) bool { return c.IsCreature() }, false, false, true)
					return effects.Gap7F128PerpetuallyEach(ctx, ids, game.ModifyPTMod(1, 1))
				})),
		},
		GatedCastPermissions: []game.CastPermissionGate{
			{
				Permission: game.CastPermission{
					Zone:   game.ZoneGraveyard,
					Filter: game.PermissionFilter{LandsOnly: true},
					Label:  "Play a land from your graveyard (Advanced Floral Invocations)",
				},
				ActiveWhen: effects.Level(3),
			},
			{
				Permission: game.CastPermission{
					Zone:                  game.ZoneGraveyard,
					Filter:                game.PermissionFilter{CreatureOnly: true},
					EntersWithCounterKind: game.CounterFinality,
					EntersWithCounters:    1,
					Label:                 "Cast a creature spell from your graveyard; it enters with a finality counter (Advanced Floral Invocations)",
				},
				ActiveWhen: effects.Level(3),
			},
		},
	})
}
