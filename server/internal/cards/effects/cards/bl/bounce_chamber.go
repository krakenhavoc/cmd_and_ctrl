package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Bounce Chamber — Artifact — Attraction (Unfinity, S82 #6479):
//
//	"Visit — Return a creature you don't control with the lowest toughness
//	 among creatures you don't control to its owner's hand. (If multiple
//	 creatures are tied, choose any one of them.)"
//
// No target: as the visit resolves the creatures its controller doesn't control
// are read, those with the lowest current toughness are the candidates, and the
// controller picks one of them when there are several (a keyed choose-cards
// prompt, so a table waiting on it is a restore point). Nothing to return when
// they control all the creatures.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "b0b9d116-6776-40eb-8191-50fa570419eb",
		Name:         "Bounce Chamber",
		Completeness: effects.CompletenessFull,
		Triggered: []game.TriggeredAbility{
			effects.Visit("Bounce Chamber", bounceChamberReturn),
		},
	})
}

func bounceChamberReturn(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	g.RecomputeLayersIfStaleLocked()
	var lowest []uuid.UUID
	least := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == item.Controller || !c.IsCreature() {
			continue
		}
		switch t := c.CurrentToughness(); {
		case len(lowest) == 0 || t < least:
			lowest, least = []uuid.UUID{c.InstanceID}, t
		case t == least:
			lowest = append(lowest, c.InstanceID)
		}
	}
	switch len(lowest) {
	case 0:
		return nil
	case 1:
		return effects.BounceToHand{Target: lowest[0]}.Apply(ctx.AsGroupMember())
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  item.Controller,
		Source:   ctx.Source(),
		Question: "Bounce Chamber — return which of the creatures tied for the lowest toughness?",
		Cards:    lowest,
		Min:      1,
		Max:      1,
		LiveZone: game.ZoneBattlefield,
		ThenKey:  bounceChamberPicked,
		Asked:    game.NewAskedItem(item),
	})
	return nil
}

// bounceChamberPicked returns the creature the controller chose. An on-disk
// key: never renamed, never reused.
var bounceChamberPicked = effects.AskedPickRule("choose-cards/f015-bounce-chamber-pick", nil,
	func(ctx *effects.Context, r game.CardsChosen) error {
		if len(r.Picked) == 0 {
			return nil
		}
		return effects.BounceToHand{Target: r.Picked[0]}.Apply(ctx.AsGroupMember())
	})
