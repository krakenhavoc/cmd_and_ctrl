package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Ageless Sentinels — Creature — Wall {3}{W}, 4/4 (Scourge, S82 older-set
// gap d025, #5608):
//
//	"Defender
//	 Flying
//	 When this creature blocks, it becomes a Bird Giant, and it loses
//	 defender. (It's no longer a Wall. This effect lasts indefinitely.)"
//
// One trigger when it blocks (CR 509.3a). It resolves as a layer 4 change of
// creature types to Bird Giant (it stays a creature) and a layer 6 loss of
// defender, both with no end (CR 611.2a). A Sentinels that has left the
// battlefield by then is skipped.
//
// No simplification.
func init() {
	const label = "Ageless Sentinels — it becomes a Bird Giant and loses defender"
	effects.Register(effects.Spec{
		OracleID:        "9023c530-f329-4301-8b24-4cf676194265",
		Name:            "Ageless Sentinels",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"defender", "flying"},
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventBlock, func(ev game.Event, source *game.Card, _ game.Characteristic, _ *game.Game) bool {
				return effects.SelfBlocksOnce(ev, source)
			}, label, func(g *game.Game, item *game.StackItem) error {
				if !effects.OnBattlefield(g, item.SourceCardID) {
					return nil
				}
				ctx := effects.NewContext(g, item)
				return effects.ScopedEffectFor{
					Target: item.SourceCardID,
					Mods: []game.Mod{
						game.SetTypesMod([]string{"Creature"}, []string{"Bird", "Giant"}),
						game.RemoveKeywordsMod("defender"),
					},
					Duration: game.IndefiniteDuration(),
					Label:    label,
				}.Apply(ctx)
			}),
		},
	})
}
