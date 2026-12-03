package cardsa

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Alora, Cheerful Thief — Legendary Creature — Halfling Rogue {3}{U}{U},
// 4/4 (Alchemy: Baldur's Gate, S82 GAP7 f113, #6479):
//
//	"Whenever you attack, up to one target attacking creature can't be
//	 blocked this turn. At the beginning of the next end step, return that
//	 creature to its owner's hand. If you do, a creature of your choice an
//	 opponent controls perpetually gets -1/-0."
//
// As Alora, Cheerful Scout, but the rider is a choice, not a target: when
// the creature has reached a hand, you pick one creature an opponent
// controls (hexproof and protection do not matter) and it perpetually gets
// -1/-0 (S7-04). No opposing creature, no choice.
//
// No simplification.
func init() {
	const label = "Alora, Cheerful Thief — up to one target attacking creature can't be blocked this turn; return it to its owner's hand at the beginning of the next end step"
	effects.Register(effects.Spec{
		OracleID:     "e53b46ab-3705-4f77-8477-b9f90d34526f",
		Name:         "Alora, Cheerful Thief",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Gap7AttackingCreatureTrigger("Alora, Cheerful Thief", label,
				effects.Gap7ReturnThen("delayed/gap7-f113-alora-thief-return", aloraThiefChoose)),
		},
	})
}

var aloraThiefPick = game.RegisterChooseCardsThen("choose-cards/gap7-f113-alora-thief-shrink", func(g *game.Game, r game.CardsChosen) error {
	if len(r.Picked) == 0 {
		return nil
	}
	return g.PerpetuallyModifyForEffect(r.Picked[0], "Alora, Cheerful Thief", game.ModifyPTMod(-1, 0))
})

func aloraThiefChoose(g *game.Game, o game.TailOutcome) error {
	if len(o.IDs) == 0 {
		return nil
	}
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.IsCreature() && c.Controller != o.Tail.Player {
			ids = append(ids, c.InstanceID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  o.Tail.Player,
		Source:   o.Tail.Source,
		Question: "Alora, Cheerful Thief — choose a creature an opponent controls; it perpetually gets -1/-0",
		Cards:    ids,
		Min:      1,
		Max:      1,
		ThenKey:  aloraThiefPick,
		LiveZone: game.ZoneBattlefield,
	})
	return nil
}
