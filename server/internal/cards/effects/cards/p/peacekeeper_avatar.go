package cardsp

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Peacekeeper Avatar — Vanguard (MTGO Vanguard, hand +0, life +9):
//
//	"{3}: For each opponent who controls a creature, create a token that's
//	 a copy of a card named Arrest and attach it to a creature that player
//	 controls chosen at random."
//
// An activated ability of a vanguard, activated from its owner's command
// zone (CR 902.7, ADR 0232). Arrest is copied by name from the engine's
// Oracle reference (CR 707.13, the printed record conjure keeps), as a token
// (CR 707.2) controlled by the activator, one for each opponent in turn
// order who controls a creature as it resolves. The creature is picked at
// random from that opponent's creatures on the keyed random stream; the Aura
// enters attached to it without asking (CR 303.4f) and is not created if
// that creature is an illegal host (CR 303.4i, protection from white). Not
// targeted. No simplification.
func init() {
	effects.CheckNamedCardCopies("Peacekeeper Avatar", []string{"Arrest"})
	effects.Register(effects.Spec{
		OracleID:     "3253876a-58e9-413a-83fb-4fd6b9185b8b",
		Name:         "Peacekeeper Avatar",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{3}: For each opponent who controls a creature, create a token that's a copy of a card named Arrest and attach it to a creature that player controls chosen at random.",
			Zones:   effects.VanguardZone,
			Cost:    effects.ManaCost("{3}"),
			Purpose: game.Purpose{Answers: game.AnswerRestrict},
			Effect:  peacekeeperAvatarArrests,
		}},
	})
}

func peacekeeperAvatarArrests(g *game.Game, item *game.StackItem) error {
	ctx := effects.NewContext(g, item)
	printed, ok := game.ConjurableTemplate("Arrest")
	if !ok {
		return nil
	}
	for _, opp := range effects.OpponentsInTurnOrder(g, item.Controller) {
		creatures := effects.PermanentsControlledByMatching(g, opp, effects.Creature())
		if len(creatures) == 0 {
			continue
		}
		pick := effects.RandomPick(ctx, creatures, 1)
		if len(pick) == 0 {
			continue
		}
		if _, err := g.CreateTokensForEffect(item.Controller, effects.CopiedToken(effects.TokenCopyTemplateFromCard(printed)), 1,
			game.TokenEntryOptions{AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: pick[0]}}); err != nil {
			return err
		}
	}
	return nil
}
