package cardsap

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arvad, Weatherlight Smuggler — Legendary Creature — Vampire Knight {W}{B},
// 1/1 (Alchemy: Dominaria United, S82 GAP7 f119, #6479):
//
//	"Deathtouch, lifelink
//	 At the beginning of your end step, if a creature died this turn, Arvad
//	 perpetually gets +X/+X where X is the number of creatures that died this
//	 turn. This ability also triggers if Arvad is in your graveyard."
//
// An intervening "if" (CR 603.4): it triggers only if a creature died this
// turn, and its X is counted as it resolves (a count that has grown since still
// counts). It works from the battlefield and from your graveyard, and changes
// the card where it is (S7-04).
//
// No simplification.
func init() {
	t := effects.AtYourEndStepIfAnyCreatureDied("Arvad, Weatherlight Smuggler — it perpetually gets +X/+X, where X is the number of creatures that died this turn",
		func(g *game.Game, item *game.StackItem) error {
			x := effects.B11CreaturesDiedThisTurn(g)
			if x <= 0 {
				return nil
			}
			z := g.FindCardZoneForEffect(item.SourceCardID)
			if z == nil || (z.Kind != game.ZoneBattlefield && z.Kind != game.ZoneGraveyard) {
				return nil
			}
			return effects.PerpetuallyModifyCard(effects.NewContext(g, item), item.SourceCardID, game.ModifyPTMod(x, x))
		})
	t.Zones = []game.ZoneKind{game.ZoneBattlefield, game.ZoneGraveyard}
	effects.Register(effects.Spec{
		OracleID:        "67e8800b-9b74-4010-af04-d619cafedaa6",
		Name:            "Arvad, Weatherlight Smuggler",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"deathtouch", "lifelink"},
		Triggered:       []game.TriggeredAbility{t},
	})
}
