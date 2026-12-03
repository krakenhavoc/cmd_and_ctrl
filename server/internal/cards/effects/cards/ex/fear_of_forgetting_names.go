package cardsex

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Fear of Forgetting Names — Enchantment Creature — Nightmare {3}{U}, 3/4 (Unknown
// Event playtest, gap7 f179, #6479):
//
//	"When this creature enters, target creature loses its name.
//	 Creatures you control have protection from creatures with no names."
//
// "Loses its name" is game.ModLoseName, a layer-3 mod (CR 612.8) with no duration
// printed, so it lasts indefinitely (CR 611.2a), pinned to that object so it ends
// when the object leaves the battlefield (CR 400.7). The grant is a layer-6 static
// of the closed-grammar quality game.ProtectionQualityNamelessCreatures: a
// creature source, a creature spell included, whose name the layers left empty (a
// face-down creature has none, CR 708.2). The target must still be legal as the
// trigger resolves (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "483c4edb-fcb2-4f47-8ff2-3601499fcbc7",
		Name:         "Fear of Forgetting Names",
		Completeness: effects.CompletenessFull,
		Static: []game.StaticAbility{func() game.StaticAbility {
			ab := effects.KeywordGrant(func(target *game.Card, _ *game.Game, source *game.Card) bool {
				return target.IsCreature() && target.Controller == source.Controller
			}, game.ProtectionFromNamelessCreatures)
			ab.Label = "Creatures you control have protection from creatures with no names."
			return ab
		}()},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WhenThisEnters("Fear of Forgetting Names — target creature loses its name", func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := ctx.ClauseTarget(0)
					if !ok || t.Kind != game.TargetCard || !ctx.IsTargetLegal(t) || !effects.OnBattlefield(g, t.ID) {
						return nil
					}
					return effects.ScopedEffectFor{
						Target:   t.ID,
						Mods:     []game.Mod{game.LoseNameMod()},
						Duration: g.PinnedTo(game.IndefiniteDuration(), t.ID),
						Label:    "Fear of Forgetting Names — loses its name",
					}.Apply(ctx)
				}),
				effects.TargetCreature("target creature")),
		},
	})
}
