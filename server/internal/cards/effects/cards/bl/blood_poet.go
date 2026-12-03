package cardsbl

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blood Poet — Creature — Vampire Cleric {2}{B}, 3/2 (Mystery Booster 2
// playtest, S82 gap7 f173, seam S7-12):
//
//	"Spark (Activate spark abilities by spending or giving yourself spark
//	 counters. Activate only one spark ability per turn, and only as a
//	 sorcery.)
//	 +1: Blood Poet gains lifelink until end of turn.
//	 −3: Target opponent discards a card. You gain life equal to its
//	 converted mana cost."
//
// The spark costs are counters on the activating player (SparkCost,
// game.PlayerCounterCost): "+1" gives you one, "−3" spends three and can't be
// activated with fewer (CR 118.3). Both abilities are sorcery-speed and
// share one activation a turn (OnlyOneOfTheseAbilitiesPerTurn), per Blood
// Poet as an object, the way CR 606.3 limits loyalty abilities.
//
// The −3: the opponent chooses the discard (CR 701.9b), and you gain life
// equal to the discarded card's mana value (converted mana cost is mana
// value, CR 202.3), 0 for a land; an empty hand discards nothing and gains
// nothing. A target that is no longer legal gains nothing (CR 608.2b).
//
// No simplification.

const (
	bloodPoetPlus  = "+1: Blood Poet gains lifelink until end of turn."
	bloodPoetMinus = "−3: Target opponent discards a card. You gain life equal to its converted mana cost."
)

func init() {
	once := effects.OnlyOneOfTheseAbilitiesPerTurn(bloodPoetPlus, bloodPoetMinus)
	effects.Register(effects.Spec{
		OracleID:     "c74655d1-25a2-4208-8507-95fccff2a694",
		Name:         "Blood Poet",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:        bloodPoetPlus,
			Cost:         effects.SparkCost(1),
			SorcerySpeed: true,
			Condition:    once,
			Effect: func(g *game.Game, item *game.StackItem) error {
				return effects.GrantKeywordUntilEOT{Target: item.SourceCardID, Keywords: []string{"lifelink"},
					Label: "Blood Poet — lifelink until end of turn"}.Apply(effects.NewContext(g, item))
			},
		}, {
			Label:        bloodPoetMinus,
			Cost:         effects.SparkCost(-3),
			SorcerySpeed: true,
			Condition:    once,
			Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
			Effect: func(g *game.Game, item *game.StackItem) error {
				victim := effects.TargetedPlayer(effects.NewContext(g, item))
				if victim == uuid.Nil {
					return nil
				}
				return g.PlayerDiscardsThenKeyedForEffect(game.DiscardPrompt{
					Player:   victim,
					Source:   item.SourceCardID,
					N:        1,
					Question: "Blood Poet — discard a card",
					Asked:    game.NewAskedItem(item),
				}, bloodPoetDiscarded, nil)
			},
		}},
	})
}

// bloodPoetDiscarded is "You gain life equal to its converted mana cost."
// An on-disk key: never renamed, never reused.
var bloodPoetDiscarded = game.RegisterDiscardThen("choose-cards/s82-seam7-12-blood-poet-gain", func(g *game.Game, r game.DiscardsDone) error {
	discarded := r.Discarded.Cards()
	if r.Item == nil || len(discarded) == 0 || len(r.Item.Targets) == 0 {
		return nil
	}
	ctx := effects.NewContext(g, r.Item)
	if !ctx.IsTargetLegal(r.Item.Targets[0]) {
		return nil
	}
	card, ok := g.LookupCardForEffect(discarded[0])
	if !ok {
		return nil
	}
	return effects.GainLife{Player: r.Item.Controller, Amount: card.ManaValue()}.Apply(ctx)
})
