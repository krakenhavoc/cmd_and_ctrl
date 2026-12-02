package cardsw

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Who's That Praetor? — Sorcery {6} (Mystery Booster 2 playtest, #5465):
//
//	"Choose one at random. Create a token that's a copy of the chosen card.
//	 • Elesh Norn, Mother of Machines
//	 • Jin-Gitaxias, Progress Tyrant
//	 • Sheoldred, the Apocalypse
//	 • Urabrask, Heretic Praetor
//	 • Vorinclex, Monstrous Raider
//	 • Ebon Praetor"
//
// The chosen card is defined by name, not by an object (CR 707.13): the
// copy takes its characteristics from the card's Oracle reference, the
// printed records conjure and Garth One-Eye already read
// (conjurable_cards.go). The token is that record's copiable values with
// the Token supertype (TokenCopyTemplateFromCard), so it carries the
// praetor's oracle ID and runs the catalog's abilities for it. The pick is
// drawn from the keyed pick stream, so a restore replays it.
//
// No simplification.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "fdbf4121-117f-4b08-b074-68e99da58913",
		Name:         "Who's That Praetor?",
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Answers: game.AnswerMakesBlocker},
		OnResolve: func(_ *game.StackItem, ctx *effects.Context) error {
			name := ctx.Game.ConjureRandomNameForEffect(ctx.Controller(), ctx.Source(), whosThatPraetorNames)
			tmpl, ok := game.ConjurableTemplate(name)
			if !ok {
				return nil
			}
			return effects.CreateTokenCopies(ctx, ctx.Controller(), effects.TokenCopyTemplateFromCard(tmpl), 1)
		},
	})
}

// whosThatPraetorNames is the printed list, in printed order.
var whosThatPraetorNames = effects.CheckNamedCardCopies("Who's That Praetor?", []string{
	"Elesh Norn, Mother of Machines",
	"Jin-Gitaxias, Progress Tyrant",
	"Sheoldred, the Apocalypse",
	"Urabrask, Heretic Praetor",
	"Vorinclex, Monstrous Raider",
	"Ebon Praetor",
})
