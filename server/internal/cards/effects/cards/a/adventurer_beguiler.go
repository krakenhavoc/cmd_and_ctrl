package cardsa

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// AdventurerBeguilerOracle is Adventurer Beguiler's oracle ID.
const AdventurerBeguilerOracle = "64a4041b-f828-4c8d-ab38-297f6cfae242"

// Adventurer Beguiler — Creature — Human Warlock {4}{U}, 4/5 (Unknown Event
// playtest; S82 GAP9 seam S9-22, #6479):
//
//	"When Adventurer Beguiler enters the battlefield, choose target
//	 creature card on an adventure. That card is now on an adventure for
//	 you. (You can cast it from exile and your opponent can't.)"
//
// "On an adventure" is CR 715.3d's permission, marked OnAdventure
// (game/adventure_status.go): the target is a creature card in exile that
// such a permission covers, for any player. As the trigger resolves, the
// permission is handed to Beguiler's controller, so they may cast it as
// the creature and its previous holder may not; its other terms are
// unchanged and it still ends when the card leaves exile. A target no
// longer on an adventure is illegal on resolution (CR 608.2b).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     AdventurerBeguilerOracle,
		Name:         "Adventurer Beguiler",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Targeting(effects.WhenThisEnters("Adventurer Beguiler — that card is now on an adventure for you",
				func(g *game.Game, item *game.StackItem) error {
					ctx := effects.NewContext(g, item)
					t, ok := effects.FirstLegalTarget(ctx)
					if !ok {
						return nil
					}
					g.MoveAdventureToPlayerForEffect(t.ID, item.Controller)
					return nil
				}),
				effects.TargetCardInExile("target creature card on an adventure", effects.Creature(), effects.OnAnAdventure())),
		},
	})
}
