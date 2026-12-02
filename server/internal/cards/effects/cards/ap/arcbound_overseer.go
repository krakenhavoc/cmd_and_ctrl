package cardsap

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Arcbound Overseer — Artifact Creature — Golem {8}, 0/0 (Darksteel, S82 OLD, #5605):
//
//	"At the beginning of your upkeep, put a +1/+1 counter on each creature you
//	 control with modular.
//	 Modular 6 (This creature enters with six +1/+1 counters on it. When it
//	 dies, you may put its +1/+1 counters on target artifact creature.)"
//
// Modular is an engine keyword (CR 702.43a). The creatures with it are read as the
// trigger resolves, through the layered view, so one that gained or lost modular
// is counted as it then is; the Overseer is one of them.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:        "d57eb294-9707-4f93-82ad-b22d5f68c6c9",
		Name:            "Arcbound Overseer",
		Completeness:    effects.CompletenessFull,
		PrintedKeywords: []string{"modular 6"},
		Triggered: []game.TriggeredAbility{
			effects.AtYourUpkeep("Arcbound Overseer — put a +1/+1 counter on each creature you control with modular", arcboundOverseerUpkeep),
		},
	})
}

func arcboundOverseerUpkeep(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item).AsGroupMember()
	var ids []uuid.UUID
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller && c.IsCreature() && len(game.ModularAmounts(&c)) > 0 {
			ids = append(ids, c.InstanceID)
		}
	}
	for _, id := range ids {
		if err := (effects.AddCounter{Target: id, Kind: game.CounterPlusOne, N: 1}).Apply(ctx); err != nil {
			return err
		}
	}
	return nil
}
