package cardso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Out of Town — Enchantment {W} (Unknown Event, S82 gap7 f065, #6479):
//
//	"When this enchantment enters, exile target creature an opponent controls
//	 until this enchantment leaves the battlefield.
//	 When a Town controlled by the owner of the exiled card enters, sacrifice
//	 this enchantment."
//
// Banisher Priest's exile (CR 610.3), stamped with the "exiled with this" link
// (CR 607.2a) so the second ability can read the exiled card's owner. The Town
// trigger watches every permanent entering: it fires when the entering
// permanent is a Town whose controller owns a card still exiled with this
// enchantment. A Town that enters for someone else, or after the exiled card
// has come back, does nothing.
//
// No simplification.
func init() {
	exileLabel := "Out of Town — exile target creature an opponent controls until this enchantment leaves the battlefield"
	effects.Register(effects.Spec{
		OracleID:     "3c0ab275-d31f-4ded-8330-40cf0ce9a88b",
		Name:         "Out of Town",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.TriggerWithPurpose(effects.Targeting(effects.WhenThisEnters(exileLabel, func(g *game.Game, item *game.StackItem) error {
				ctx := effects.NewContext(g, item)
				for _, t := range ctx.LegalTargets() {
					if t.Kind != game.TargetCard {
						continue
					}
					return effects.ExileUntil{Target: t.ID, ThisLeaves: true, Linked: true, Label: exileLabel}.Apply(ctx)
				}
				return nil
			}), effects.TargetCreature("target creature an opponent controls", effects.OpponentControls())), game.Purpose{ExilesUntilLeaves: true}),
			effects.On(game.EventETB, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				if ev.CardID == source.InstanceID {
					return false
				}
				town, ok := g.LookupCardForEffect(ev.CardID)
				if !ok || !town.HasSubtype("Town") {
					return false
				}
				ref := game.PermissionCardRef(game.ObjectRef{ID: source.InstanceID, Epoch: g.ObjectEpochForEffect(source.InstanceID)})
				for _, c := range g.ExiledWithForEffect(ref) {
					if c.Owner == town.Controller {
						return true
					}
				}
				return false
			}, "Out of Town — sacrifice this enchantment", effects.SacrificeThisIfStillOnBattlefield),
		},
	})
}
