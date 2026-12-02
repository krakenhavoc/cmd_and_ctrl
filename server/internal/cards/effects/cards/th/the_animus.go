package cardsth

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Animus — Legendary Artifact {2} (Assassin's Creed, #6124):
//
//	"At the beginning of your end step, exile up to one target legendary
//	 creature card from a graveyard with a memory counter on it.
//	 {T}: Until your next turn, target legendary creature you control
//	 becomes a copy of target creature card in exile with a memory counter
//	 on it. Activate only as a sorcery."
//
// The end-step trigger targets a legendary creature card in any player's
// graveyard ("up to one", so none is fine) and exiles it with a memory
// counter (ExileWithCounterOnIt): the counter goes on once the card is in
// exile, so a commander sent to the command zone instead gets none.
//
// The ability has two different target clauses, as Shapesharer's: slot 0 is
// the legendary creature you control that changes, slot 1 the creature card
// in exile with a memory counter on it, any player's, whoever put the
// counter there (Altaïr's count too). Both are judged again at resolution
// (CR 608.2b): a creature that left in response gets nothing, and a card
// that left exile leaves nothing to copy. The copy is BecomeCopy's: the
// card's copiable values are read as the effect begins and kept (CR 707.2),
// so the copy does not change or end when the exiled card later leaves
// exile, and it lasts until its controller's next turn begins (CR 611.2a).
// Sorcery timing is the ability's own restriction (CR 602.5d).
//
// No simplification.
func init() {
	end := effects.AtYourEndStep("The Animus — exile up to one target legendary creature card from a graveyard with a memory counter on it",
		func(g *game.Game, item *game.StackItem) error {
			ctx := effects.NewContext(g, item)
			id, ok := effects.B16FirstLegalTargetCard(ctx)
			if !ok {
				return nil
			}
			return effects.ExileWithCounterOnIt{Target: id, Kind: game.CounterMemory}.Apply(ctx)
		})
	end.Targets = effects.TargetCardInGraveyard("up to one target legendary creature card from a graveyard", effects.Legendary(), effects.Creature()).WithCount(0, 1)
	effects.Register(effects.Spec{
		OracleID:     "7e0062fb-aff8-4c41-96eb-1af656d8b195",
		Name:         "The Animus",
		Completeness: effects.CompletenessFull,
		Triggered:    []game.TriggeredAbility{end},
		Activated: []effects.ActivatedAbility{{
			Label:        "{T}: Until your next turn, target legendary creature you control becomes a copy of target creature card in exile with a memory counter on it. Activate only as a sorcery.",
			Cost:         effects.TapCost(),
			SorcerySpeed: true,
			Targets: effects.Clauses(
				effects.TargetCreature("target legendary creature you control", effects.YouControl(), effects.Legendary()),
				effects.TargetCardInExileWithCounter("target creature card in exile with a memory counter on it", game.CounterMemory, effects.Creature()),
			),
			Effect: theAnimusCopy,
		}},
	})
}

func theAnimusCopy(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	creature, ok := ctx.ClauseTarget(0)
	if !ok {
		return nil
	}
	card, ok := ctx.ClauseTarget(1)
	if !ok {
		return nil
	}
	return effects.BecomeCopy{
		Targets:  []uuid.UUID{creature.ID},
		Of:       card.ID,
		Duration: effects.CopyUntilYourNextTurn,
		Label:    "The Animus — becomes a copy until your next turn",
	}.Apply(ctx)
}
