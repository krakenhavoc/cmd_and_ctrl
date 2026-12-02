package cardsu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// UNIT Headquarters — Plane — Earth (Doctor Who, S82 #5473):
//
//	"When you planeswalk to UNIT Headquarters and at the beginning of your
//	 upkeep, create a tapped 1/1 white Soldier creature token.
//	 Whenever chaos ensues, put a +1/+1 counter on each creature you
//	 control."
//
// A plane (ADR 0216 §6). The first line is the one-ability shape
// WhenYouPlaneswalkToThisAndAtYourUpkeep; the token is the printed white
// Soldier, stamped tapped. The chaos line counts the creatures as it
// resolves (CR 608.2), so it reads the planar controller's board then.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "a7641877-1a61-467c-9365-487cf5a5656d",
		Name:         "UNIT Headquarters",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.WhenYouPlaneswalkToThisAndAtYourUpkeep("UNIT Headquarters — create a tapped 1/1 white Soldier creature token",
				effects.Do(effects.CreateToken{Template: unitHeadquartersSoldier(), N: 1})),
			effects.WheneverChaosEnsues("UNIT Headquarters — put a +1/+1 counter on each creature you control", unitHeadquartersChaos),
		},
	})
}

func unitHeadquartersSoldier() game.Card {
	t := effects.TokenCard("1/1 white Soldier")
	t.Tapped = true
	return t
}

func unitHeadquartersChaos(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsCreature() {
			ids = append(ids, c.InstanceID)
		}
	}
	return effects.B13PutCounterOnEach(ctx, ids)
}
