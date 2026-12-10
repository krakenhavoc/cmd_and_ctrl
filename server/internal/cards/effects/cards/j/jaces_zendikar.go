package cardsj

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Jace's Zendikar — Plane — Zendikar (Unknown Event playtest, GAP10 seam
// S10-06; S82 #6479):
//
//	"Whenever a player taps a permanent for mana, they add one mana of any
//	 type that permanent produced.
//	 A player losing unspent mana causes that player to lose that much
//	 life.
//	 Whenever chaos ensues, drain target player's mana. (They untap each
//	 land they control, then activate a mana ability of each of those
//	 lands, then they lose all unspent mana. Burn! You add the mana they
//	 lost this way.)"
//
// A plane (ADR 0216); "you" is the planar controller. The first ability is
// Eloren Wilds' triggered mana ability (CR 605.1b). The second is Yurlok
// of Scorch Thrash's static (game.ManaPoolLosesLife over every player),
// which S10-06 lets a face-up plane hold (CR 901.7): mana lost as steps and
// phases end (CR 106.4) or to an effect costs that much life. The chaos
// ability drains as its reminder text says: the target untaps each land
// they control, activates a mana ability of each, choosing which and its
// colours (Drain Power's walk, ADR 0200; the plane's own mana trigger adds
// to it), then loses all unspent mana, which burns them for that much, and
// the planar controller adds the mana they lost.
//
// No simplification.
var jacesZendikarAddsTheMana = effects.RegisterLandManaThen("then/jaces-zendikar-add-drained-mana", func(ctx *effects.Context, lost []game.ManaToken) error {
	return effects.AddManaLike(ctx, ctx.Controller(), lost)
})

func init() {
	effects.Register(effects.Spec{
		OracleID:     "da13491e-a6f6-49ec-bcc6-30d70f6c0224",
		Name:         "Jace's Zendikar",
		Completeness: effects.CompletenessFull,
		ManaTriggers: []game.ManaTrigger{
			effects.WheneverAPlayerTapsAPermanentForMana(
				"Jace's Zendikar — add one mana of any type that permanent produced",
				effects.AddsOneManaOfAnyTypeProduced()),
		},
		ManaPool: []game.ManaPoolStatic{{Players: game.ManaPoolEachPlayer, Kind: game.ManaPoolLosesLife}},
		Triggered: []game.TriggeredAbility{
			effects.Targeting(
				effects.WheneverChaosEnsues("Jace's Zendikar — drain target player's mana",
					func(g *game.Game, item *game.StackItem) error {
						ctx := effects.NewContext(g, item)
						target, ok := effects.FirstLegalPlayerTarget(ctx)
						if !ok {
							return nil
						}
						return effects.UntapEachLandThenDrainTheirMana(ctx, target, "Jace's Zendikar", jacesZendikarAddsTheMana)
					}),
				effects.TargetPlayer("target player")),
		},
	})
}
