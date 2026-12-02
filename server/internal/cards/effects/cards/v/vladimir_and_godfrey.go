package cardsv

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Vladimir and Godfrey — Legendary Creature — Zombie Knight {2}{W}, 3/2
// (Alchemy: Baldur's Gate, S82 GAP7 f114, #6479):
//
//	"Rejuvenation — {2}{W}: Return Vladimir and Godfrey from your
//	 graveyard to the battlefield tapped. It perpetually gets +1/+1.
//	 Activate only if you control a 1/1 creature."
//
// An ability that functions from the graveyard (Bone Dragon's return, one
// of CR 113.6's exceptions), gated on a creature you control whose current
// power and toughness are both 1 (CR 602.1b). The card returns tapped,
// and the permanent it becomes perpetually gets +1/+1 (S7-04,
// game/perpetual.go), so each return makes it larger for good. If it
// has left the graveyard by resolution nothing happens. "Rejuvenation"
// is an ability word with no rules meaning (CR 207.2c).
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "55fb7c1c-84da-4a64-8410-1d30ab3cc9cd",
		Name:         "Vladimir and Godfrey",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:     "Rejuvenation — {2}{W}: Return Vladimir and Godfrey from your graveyard to the battlefield tapped. It perpetually gets +1/+1. Activate only if you control a 1/1 creature.",
			Purpose:   game.Purpose{Answers: game.AnswerValue},
			Cost:      effects.ManaCost("{2}{W}"),
			Zones:     []game.ZoneKind{game.ZoneGraveyard},
			Condition: vladimirAndGodfreyControlsOneOne,
			Effect: func(g *game.Game, item *game.StackItem) error {
				id := item.SourceCardID
				if z := g.FindCardZoneForEffect(id); z == nil || z.Kind != game.ZoneGraveyard {
					return nil
				}
				ctx := effects.NewContext(g, item)
				if err := (effects.ReturnFromGraveyard{Target: id, Dest: game.ZoneBattlefield, Tapped: true}).Apply(ctx); err != nil {
					return err
				}
				if !effects.OnBattlefield(g, id) {
					return nil
				}
				return effects.PerpetuallyModifyCard(ctx, id, game.ModifyPTMod(1, 1))
			},
		}},
	})
}

// vladimirAndGodfreyControlsOneOne is "Activate only if you control a 1/1
// creature".
func vladimirAndGodfreyControlsOneOne(g *game.Game, controller, _ uuid.UUID) bool {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.IsCreature() && c.CurrentPower() == 1 && c.CurrentToughness() == 1 {
			return true
		}
	}
	return false
}
