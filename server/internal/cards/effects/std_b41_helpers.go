package effects

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// std_b41_helpers.go — shared pieces of Standard set batch 41 (#4452).

// AskExcluding is CollectEvidence.Ask for a source that is itself a card
// in the graveyard and may not pay for its own collection (Lamplight
// Phoenix, whose ruling says it can't be exiled to pay): `exclude` is
// never offered, and a graveyard whose other cards total under N asks
// nothing (CR 701.59b).
func (ce CollectEvidence) AskExcluding(ctx *Context, exclude uuid.UUID, question string) error {
	if ce.n <= 0 {
		return fmt.Errorf("%w: collect evidence of %d", game.ErrInvalidParam, ce.n)
	}
	cards := ctx.Game.CollectEvidenceOptionsForEffect(ctx.Controller(), exclude, ce.n)
	if len(cards) == 0 {
		return nil
	}
	ctx.Game.QueueChooseCardsForEffect(game.ChooseCardsPrompt{
		Chooser:  ctx.Controller(),
		Source:   ctx.Item.SourceCardID,
		Question: question,
		Cards:    cards,
		Min:      0,
		Max:      len(cards),
		LiveZone: game.ZoneGraveyard,
		ThenKey:  ce.pick,
		Asked:    game.NewAskedItem(ctx.Item),
	})
	return nil
}

// RevealSecretChoice is "Reveal the creature type you chose" as a cost
// component (A Killer Among Us, game.AbilityCost.RevealSecretChoice): the
// word the controller secretly chose for the source is shown to the table
// as the cost is paid. It claims no X and names no card, so it composes
// with any other component; pair it with ActivatedAbility.Condition
// YouSecretlyChoseForThis so the ability is not offered to anyone else.
func RevealSecretChoice() game.AbilityCost { return game.AbilityCost{RevealSecretChoice: true} }

// TheRevealedPlayer is "the chosen player" in the resolving ability of a
// permanent that secretly chose one (QueueSecretPlayerChoiceForEffect), read
// from the permanent as it is or as it last existed (CR 608.2h, #9113):
// removing it in response doesn't undo the reveal. uuid.Nil when it chose none.
func TheRevealedPlayer(ctx *Context) uuid.UUID {
	src, ok := ctx.SourcePermanent()
	if !ok {
		return uuid.Nil
	}
	id, err := uuid.Parse(src.SecretChoice)
	if err != nil {
		return uuid.Nil
	}
	return id
}

// TheChosenType is "the chosen type" in the resolving ability of a permanent
// that named a creature type, read from the permanent as it is or as it last
// existed (CR 608.2h, #9113). "" when it named none.
func TheChosenType(ctx *Context) string {
	src, _ := ctx.SourcePermanent()
	return src.NamedTribe
}

// YouSecretlyChoseForThis is the activation condition of a reveal-the-
// choice ability: a choice was made for the source and the activator is
// the player who made it (the printed ruling).
func YouSecretlyChoseForThis(g *game.Game, controller, source uuid.UUID) bool {
	return g.CanRevealSecretChoiceForEffect(controller, source)
}
