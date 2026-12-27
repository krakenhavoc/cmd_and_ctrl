package cardslu

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Memory Theft — Sorcery {2}{B}:
//
//	"Target opponent reveals their hand. You choose a nonland card from
//	 it. That player discards that card. You may put a card that has an
//	 Adventure that player owns from exile into that player's
//	 graveyard."
//
// Thoughtseize's pick (ADR 0116), then an optional second choice. "A
// card that has an Adventure" is any face-up adventurer card in exile
// that the targeted opponent owns, whether or not it was ever cast as
// an Adventure (the 2019-10-04 rulings); a face-down card shows no
// characteristics and is never offered. You may choose one even when
// the hand had nothing to discard, and you may choose none.
//
// The exile choice is printed after the discard and is queued on the
// next line, after the pick (ADR 0116 §6). It neither reads the chosen
// card nor changes which cards may be chosen: the candidates are in
// exile, and a discarded card goes to the graveyard.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "1d60e2a7-2059-48cb-a6ab-36ba25b80b3a",
		Name:         "Memory Theft",
		Completeness: effects.CompletenessFull,
		Targets:      effects.TargetPlayer("target opponent", effects.Opponent()),
		Purpose:      effects.ForTargets(game.TargetPurpose{Slot: 0, Discards: 1}),
		// The Adventure offer waits for the question the choice asks (CR 608.2c, #4155).
		OnResolve: effects.ResolveSteps(
			effects.Instruction(effects.ChooseNonlandFromTargetedHand),
			effects.Instruction(func(ctx *effects.Context) error {
				victim := effects.TargetedPlayer(ctx)
				if victim == uuid.Nil {
					return nil
				}
				return memoryTheftAdventure(ctx.Game, ctx.Item, victim)
			}),
		),
	})
}

// memoryTheftAdventure offers the victim's exiled adventurer cards and
// moves the one chosen, if any, to that player's graveyard.
func memoryTheftAdventure(g *game.Game, item *game.StackItem, victim uuid.UUID) error {
	var offer []uuid.UUID
	if g.Exile != nil {
		for _, c := range g.Exile.Cards {
			if c.Owner == victim && c.Layout == game.LayoutAdventure && !c.FaceDown {
				offer = append(offer, c.InstanceID)
			}
		}
	}
	if len(offer) == 0 {
		return nil
	}
	g.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:    item.Controller,
		FromPlayer: victim,
		Source:     item.SourceCardID,
		Question:   "Memory Theft — you may put a card that has an Adventure from exile into its owner's graveyard",
		Cards:      offer,
		Min:        0,
		Max:        1,
		LiveZone:   game.ZoneExile,
		ThenKey:    memoryTheftBin,
	})
	return nil
}

// memoryTheftBin is the Adventure card put into its owner's graveyard, keyed
// (#4253). It reads nothing but the pick.
var memoryTheftBin = game.RegisterChooseCardsThen("choose-cards/memory-theft-adventure-to-graveyard", func(g *game.Game, r game.CardsChosen) error {
	for _, id := range r.Picked {
		if err := g.PutIntoGraveyardForEffect(id); err != nil {
			return err
		}
	}
	return nil
})
